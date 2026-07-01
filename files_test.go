package xai

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
)

func TestFilesUploadBytesStreamsInitDataChunksAndProgress(t *testing.T) {
	server := newFilesBufconnServer(t)
	defer server.close()

	client := newFilesTestClient(t, server)
	defer client.Close()

	data := bytes.Repeat([]byte("a"), fileUploadChunkSize+2)
	var progress []fileProgressCall
	file, err := client.Files.Upload(
		context.Background(),
		FileBytes("payload.bin", data),
		WithFileExpiresAfter(2*time.Hour),
		WithFileProgress(func(uploaded, total int64) {
			progress = append(progress, fileProgressCall{uploaded: uploaded, total: total})
		}),
	)
	if err != nil {
		t.Fatalf("Upload() err = %v", err)
	}
	if file.GetId() != "file-1" {
		t.Fatalf("file id = %q, want file-1", file.GetId())
	}
	if len(server.uploads) != 3 {
		t.Fatalf("upload chunks len = %d, want init + 2 data chunks", len(server.uploads))
	}
	init := server.uploads[0].GetInit()
	if init == nil {
		t.Fatal("first upload chunk is not init")
	}
	if init.GetName() != "payload.bin" {
		t.Fatalf("init name = %q, want payload.bin", init.GetName())
	}
	if init.ExpiresAfter == nil || init.GetExpiresAfter() != 7200 {
		t.Fatalf("expires_after = %v, want 7200", init.ExpiresAfter)
	}
	if got := len(server.uploads[1].GetData()); got != fileUploadChunkSize {
		t.Fatalf("first data chunk len = %d, want %d", got, fileUploadChunkSize)
	}
	if got := len(server.uploads[2].GetData()); got != 2 {
		t.Fatalf("second data chunk len = %d, want 2", got)
	}
	wantProgress := []fileProgressCall{
		{uploaded: int64(fileUploadChunkSize), total: int64(len(data))},
		{uploaded: int64(len(data)), total: int64(len(data))},
	}
	if !reflect.DeepEqual(progress, wantProgress) {
		t.Fatalf("progress = %+v, want %+v", progress, wantProgress)
	}
}

func TestFilesUploadPathStreamsBasenameAndExactBoundaryChunk(t *testing.T) {
	server := newFilesBufconnServer(t)
	defer server.close()

	client := newFilesTestClient(t, server)
	defer client.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "exact.bin")
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), fileUploadChunkSize), 0o600); err != nil {
		t.Fatalf("WriteFile() err = %v", err)
	}

	_, err := client.Files.Upload(context.Background(), FilePath(path))
	if err != nil {
		t.Fatalf("Upload() err = %v", err)
	}
	if len(server.uploads) != 2 {
		t.Fatalf("upload chunks len = %d, want init + one exact data chunk", len(server.uploads))
	}
	if got := server.uploads[0].GetInit().GetName(); got != "exact.bin" {
		t.Fatalf("init name = %q, want exact.bin", got)
	}
	if got := len(server.uploads[1].GetData()); got != fileUploadChunkSize {
		t.Fatalf("data chunk len = %d, want %d", got, fileUploadChunkSize)
	}
}

func TestFilesUploadReaderRequiresFilenameAndSupportsStreaming(t *testing.T) {
	server := newFilesBufconnServer(t)
	defer server.close()

	client := newFilesTestClient(t, server)
	defer client.Close()

	_, err := client.Files.Upload(context.Background(), FileReader("", bytes.NewReader([]byte("abc"))))
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("Upload() err = %v, want ErrInvalidOption", err)
	}

	_, err = client.Files.Upload(context.Background(), FileReader("reader.txt", bytes.NewReader([]byte("abc"))))
	if err != nil {
		t.Fatalf("Upload(reader) err = %v", err)
	}
	if len(server.uploads) != 2 {
		t.Fatalf("upload chunks len = %d, want init + data", len(server.uploads))
	}
	if server.uploads[0].GetInit().GetName() != "reader.txt" || string(server.uploads[1].GetData()) != "abc" {
		t.Fatalf("upload chunks = %+v, want reader metadata and abc data", server.uploads)
	}
}

func TestFilesUploadEmptyBytesSendsOnlyInit(t *testing.T) {
	server := newFilesBufconnServer(t)
	defer server.close()

	client := newFilesTestClient(t, server)
	defer client.Close()

	_, err := client.Files.Upload(context.Background(), FileBytes("empty.txt", nil))
	if err != nil {
		t.Fatalf("Upload() err = %v", err)
	}
	if len(server.uploads) != 1 {
		t.Fatalf("upload chunks len = %d, want only init for empty file", len(server.uploads))
	}
}

func TestFilesUploadRecordsPythonFileSpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newFilesBufconnServer(t)
	defer server.close()

	client := newFilesTestClient(t, server)
	defer client.Close()

	if _, err := client.Files.Upload(context.Background(), FileBytes("payload.bin", []byte("abc"))); err != nil {
		t.Fatalf("Upload() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "file.upload")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"operation.name": "upload_file",
		"provider.name":  "xai",
		"file.id":        "file-1",
		"file.name":      "payload.bin",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func TestFilesUploadOmitsSensitiveSpanAttributesWhenDisabled(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "true")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newFilesBufconnServer(t)
	defer server.close()

	client := newFilesTestClient(t, server)
	defer client.Close()

	if _, err := client.Files.Upload(context.Background(), FileBytes("secret.bin", []byte("abc"))); err != nil {
		t.Fatalf("Upload() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "file.upload")
	attrs := spanAttributes(span)
	if _, ok := attrs["file.id"]; ok {
		t.Fatalf("sensitive file id attribute present: %v", attrs["file.id"])
	}
	if _, ok := attrs["file.name"]; ok {
		t.Fatalf("sensitive file name attribute present: %v", attrs["file.name"])
	}
	if got := attrs["operation.name"]; got != "upload_file" {
		t.Fatalf("non-sensitive operation.name = %#v, want upload_file", got)
	}
}

func TestFilesBatchUploadReturnsSuccessesAndFailures(t *testing.T) {
	server := newFilesBufconnServer(t)
	defer server.close()

	client := newFilesTestClient(t, server)
	defer client.Close()

	var completed []int
	var completedMu sync.Mutex
	results := client.Files.BatchUpload(
		context.Background(),
		[]FileSource{
			FileBytes("one.txt", []byte("one")),
			FilePath(filepath.Join(t.TempDir(), "missing.txt")),
			FileBytes("two.txt", []byte("two")),
		},
		WithBatchUploadSize(2),
		WithBatchUploadComplete(func(index int, source FileSource, result *xaipb.File, err error) {
			completedMu.Lock()
			defer completedMu.Unlock()
			completed = append(completed, index)
		}),
	)
	if len(results) != 3 {
		t.Fatalf("results len = %d, want 3", len(results))
	}
	if results[0].Err != nil || results[0].File.GetId() == "" {
		t.Fatalf("result[0] = %+v, want success", results[0])
	}
	if results[1].Err == nil {
		t.Fatalf("result[1] = %+v, want failure", results[1])
	}
	if results[2].Err != nil || results[2].File.GetId() == "" {
		t.Fatalf("result[2] = %+v, want success", results[2])
	}
	completedMu.Lock()
	completedLen := len(completed)
	completedSnapshot := append([]int(nil), completed...)
	completedMu.Unlock()
	if completedLen != 3 {
		t.Fatalf("completed callbacks = %v, want 3 calls", completedSnapshot)
	}
}

func TestFilesListGetDeleteContentAndPublicURLMethods(t *testing.T) {
	server := newFilesBufconnServer(t)
	server.content = [][]byte{[]byte("hello "), []byte("world")}
	defer server.close()

	client := newFilesTestClient(t, server)
	defer client.Close()

	list, err := client.Files.List(
		context.Background(),
		WithFilesLimit(25),
		WithFilesOrder(FilesOrderDescending),
		WithFilesSortBy(FilesSortBySize),
		WithFilesPaginationToken("page-2"),
		WithFilesFilter(`name = "report.pdf"`),
	)
	if err != nil {
		t.Fatalf("List() err = %v", err)
	}
	if len(list.GetData()) != 1 || list.GetData()[0].GetId() != "file-1" {
		t.Fatalf("List() = %+v, want file-1", list)
	}
	if server.listRequest.GetLimit() != 25 || server.listRequest.GetOrder() != xaipb.Ordering_DESCENDING {
		t.Fatalf("list request = %+v, want limit/order", server.listRequest)
	}
	if server.listRequest.SortBy == nil || server.listRequest.GetSortBy() != xaipb.FilesSortBy_FILES_SORT_BY_SIZE {
		t.Fatalf("sort_by = %v, want size", server.listRequest.SortBy)
	}
	if server.listRequest.GetPaginationToken() != "page-2" || server.listRequest.GetFilter() != `name = "report.pdf"` {
		t.Fatalf("list request = %+v, want pagination/filter", server.listRequest)
	}

	file, err := client.Files.Get(context.Background(), "file-1")
	if err != nil {
		t.Fatalf("Get() err = %v", err)
	}
	if file.GetFilename() != "file.txt" || server.retrieveRequest.GetFileId() != "file-1" {
		t.Fatalf("Get() file/request = %+v/%+v, want file-1", file, server.retrieveRequest)
	}

	deleted, err := client.Files.Delete(context.Background(), "file-1")
	if err != nil {
		t.Fatalf("Delete() err = %v", err)
	}
	if !deleted.GetDeleted() || server.deleteRequest.GetFileId() != "file-1" {
		t.Fatalf("Delete() response/request = %+v/%+v, want deleted file-1", deleted, server.deleteRequest)
	}

	content, err := client.Files.Content(context.Background(), "file-1")
	if err != nil {
		t.Fatalf("Content() err = %v", err)
	}
	if string(content) != "hello world" || server.contentRequest.GetFileId() != "file-1" {
		t.Fatalf("Content() = %q request=%+v, want hello world file-1", string(content), server.contentRequest)
	}

	publicURL, err := client.Files.CreatePublicURL(context.Background(), "file-1", WithFilePublicURLExpiresAfter(30*time.Minute))
	if err != nil {
		t.Fatalf("CreatePublicURL() err = %v", err)
	}
	if publicURL.GetPublicUrl() != "https://files.example/file-1" {
		t.Fatalf("public URL = %q, want response URL", publicURL.GetPublicUrl())
	}
	if server.createPublicURLRequest.ExpiresAfter == nil || server.createPublicURLRequest.GetExpiresAfter() != 1800 {
		t.Fatalf("create public URL request = %+v, want expires_after 1800", server.createPublicURLRequest)
	}

	revoked, err := client.Files.RevokePublicURL(context.Background(), "file-1")
	if err != nil {
		t.Fatalf("RevokePublicURL() err = %v", err)
	}
	if !revoked.GetRevoked() || server.revokePublicURLRequest.GetFileId() != "file-1" {
		t.Fatalf("revoke response/request = %+v/%+v, want revoked file-1", revoked, server.revokePublicURLRequest)
	}
}

func TestFilesDeleteRecordsPythonFileSpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newFilesBufconnServer(t)
	defer server.close()

	client := newFilesTestClient(t, server)
	defer client.Close()

	if _, err := client.Files.Delete(context.Background(), "file-1"); err != nil {
		t.Fatalf("Delete() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "file.delete")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"operation.name": "delete",
		"provider.name":  "xai",
		"file.id":        "file-1",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

type fileProgressCall struct {
	uploaded int64
	total    int64
}

func newFilesTestClient(t *testing.T, server *filesBufconnServer) *Client {
	t.Helper()
	client, err := NewClient(
		WithAPIKey("test-key"),
		WithHost(server.target),
		WithInsecure(),
		WithDialOption(grpc.WithContextDialer(server.dialer)),
	)
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	return client
}

type filesBufconnServer struct {
	xaipb.UnimplementedFilesServer

	listener *bufconn.Listener
	server   *grpc.Server
	target   string

	mu                     sync.Mutex
	uploads                []*xaipb.UploadFileChunk
	uploadCount            int
	listRequest            *xaipb.ListFilesRequest
	retrieveRequest        *xaipb.RetrieveFileRequest
	deleteRequest          *xaipb.DeleteFileRequest
	contentRequest         *xaipb.RetrieveFileContentRequest
	createPublicURLRequest *xaipb.CreatePublicUrlRequest
	revokePublicURLRequest *xaipb.RevokePublicUrlRequest
	content                [][]byte
}

func newFilesBufconnServer(t *testing.T) *filesBufconnServer {
	t.Helper()
	s := &filesBufconnServer{
		listener: bufconn.Listen(1024 * 1024),
		target:   "passthrough:///xai-files-test",
		content:  [][]byte{[]byte("content")},
	}
	s.server = grpc.NewServer()
	xaipb.RegisterFilesServer(s.server, s)
	go func() {
		if err := s.server.Serve(s.listener); err != nil {
			t.Errorf("bufconn server exited: %v", err)
		}
	}()
	return s
}

func (s *filesBufconnServer) close() {
	s.server.Stop()
	_ = s.listener.Close()
}

func (s *filesBufconnServer) dialer(ctx context.Context, _ string) (net.Conn, error) {
	return s.listener.DialContext(ctx)
}

func (s *filesBufconnServer) UploadFile(stream grpc.ClientStreamingServer[xaipb.UploadFileChunk, xaipb.File]) error {
	var chunks []*xaipb.UploadFileChunk
	for {
		chunk, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		chunks = append(chunks, chunk)
	}
	s.mu.Lock()
	s.uploads = chunks
	s.uploadCount++
	count := s.uploadCount
	s.mu.Unlock()
	var size int64
	var name string
	if len(chunks) > 0 && chunks[0].GetInit() != nil {
		name = chunks[0].GetInit().GetName()
	}
	for _, chunk := range chunks[1:] {
		size += int64(len(chunk.GetData()))
	}
	return stream.SendAndClose(&xaipb.File{
		Id:       fmt.Sprintf("file-%d", count),
		Filename: name,
		Size:     size,
	})
}

func (s *filesBufconnServer) ListFiles(_ context.Context, req *xaipb.ListFilesRequest) (*xaipb.ListFilesResponse, error) {
	s.listRequest = req
	token := "next-page"
	return &xaipb.ListFilesResponse{
		Data:            []*xaipb.File{{Id: "file-1", Filename: "file.txt", Size: 11}},
		PaginationToken: &token,
	}, nil
}

func (s *filesBufconnServer) RetrieveFile(_ context.Context, req *xaipb.RetrieveFileRequest) (*xaipb.File, error) {
	s.retrieveRequest = req
	return &xaipb.File{Id: req.GetFileId(), Filename: "file.txt", Size: 11}, nil
}

func (s *filesBufconnServer) DeleteFile(_ context.Context, req *xaipb.DeleteFileRequest) (*xaipb.DeleteFileResponse, error) {
	s.deleteRequest = req
	return &xaipb.DeleteFileResponse{Id: req.GetFileId(), Deleted: true}, nil
}

func (s *filesBufconnServer) RetrieveFileContent(req *xaipb.RetrieveFileContentRequest, stream grpc.ServerStreamingServer[xaipb.FileContentChunk]) error {
	s.contentRequest = req
	for _, data := range s.content {
		if err := stream.Send(&xaipb.FileContentChunk{Data: data}); err != nil {
			return err
		}
	}
	return nil
}

func (s *filesBufconnServer) CreatePublicUrl(_ context.Context, req *xaipb.CreatePublicUrlRequest) (*xaipb.CreatePublicUrlResponse, error) {
	s.createPublicURLRequest = req
	return &xaipb.CreatePublicUrlResponse{PublicUrl: "https://files.example/" + req.GetFileId()}, nil
}

func (s *filesBufconnServer) RevokePublicUrl(_ context.Context, req *xaipb.RevokePublicUrlRequest) (*xaipb.RevokePublicUrlResponse, error) {
	s.revokePublicURLRequest = req
	url := "https://files.example/" + req.GetFileId()
	return &xaipb.RevokePublicUrlResponse{FileId: req.GetFileId(), Revoked: true, PublicUrl: &url}, nil
}
