package xai

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
)

const fileUploadChunkSize = 3 << 20

type FilesOrder = xaipb.Ordering

const (
	FilesOrderAscending  = xaipb.Ordering_ASCENDING
	FilesOrderDescending = xaipb.Ordering_DESCENDING
)

type FilesSortBy = xaipb.FilesSortBy

const (
	FilesSortByCreatedAt = xaipb.FilesSortBy_FILES_SORT_BY_CREATED_AT
	FilesSortByFilename  = xaipb.FilesSortBy_FILES_SORT_BY_FILENAME
	FilesSortBySize      = xaipb.FilesSortBy_FILES_SORT_BY_SIZE
)

type FileSource interface {
	openFileSource() (*fileSourceReader, error)
}

type fileSourceReader struct {
	name  string
	size  *int64
	read  io.ReadCloser
	close func() error
}

func (r *fileSourceReader) Close() error {
	if r == nil {
		return nil
	}
	if r.close != nil {
		return r.close()
	}
	if r.read != nil {
		return r.read.Close()
	}
	return nil
}

type filePathSource string

func FilePath(path string) FileSource {
	return filePathSource(path)
}

func (s filePathSource) openFileSource() (*fileSourceReader, error) {
	path := string(s)
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	size := info.Size()
	return &fileSourceReader{
		name: filepath.Base(path),
		size: &size,
		read: file,
	}, nil
}

type fileBytesSource struct {
	filename string
	data     []byte
}

func FileBytes(filename string, data []byte) FileSource {
	return fileBytesSource{filename: filename, data: append([]byte(nil), data...)}
}

func (s fileBytesSource) openFileSource() (*fileSourceReader, error) {
	if s.filename == "" {
		return nil, fmt.Errorf("%w: filename is required when uploading bytes", ErrInvalidOption)
	}
	size := int64(len(s.data))
	return &fileSourceReader{
		name: s.filename,
		size: &size,
		read: io.NopCloser(bytes.NewReader(s.data)),
	}, nil
}

type fileReaderSource struct {
	filename string
	reader   io.Reader
}

func FileReader(filename string, reader io.Reader) FileSource {
	return fileReaderSource{filename: filename, reader: reader}
}

func (s fileReaderSource) openFileSource() (*fileSourceReader, error) {
	if s.filename == "" {
		return nil, fmt.Errorf("%w: filename is required when uploading a reader", ErrInvalidOption)
	}
	if s.reader == nil {
		return nil, fmt.Errorf("%w: reader is required", ErrInvalidOption)
	}
	var size *int64
	if seeker, ok := s.reader.(io.Seeker); ok {
		current, err := seeker.Seek(0, io.SeekCurrent)
		if err == nil {
			end, err := seeker.Seek(0, io.SeekEnd)
			if err == nil {
				total := end - current
				size = &total
				_, _ = seeker.Seek(current, io.SeekStart)
			}
		}
	}
	readCloser, ok := s.reader.(io.ReadCloser)
	if !ok {
		readCloser = io.NopCloser(s.reader)
	}
	return &fileSourceReader{
		name: s.filename,
		size: size,
		read: readCloser,
	}, nil
}

type FileUploadOption interface {
	applyFileUpload(*fileUploadConfig) error
}

type fileUploadOptionFunc func(*fileUploadConfig) error

func (f fileUploadOptionFunc) applyFileUpload(cfg *fileUploadConfig) error {
	return f(cfg)
}

type fileUploadConfig struct {
	expiresAfter    int64
	expiresAfterSet bool
	progress        func(uploaded, total int64)
}

func WithFileExpiresAfter(duration time.Duration) FileUploadOption {
	return fileUploadOptionFunc(func(cfg *fileUploadConfig) error {
		cfg.expiresAfter = int64(duration.Seconds())
		cfg.expiresAfterSet = true
		return nil
	})
}

func WithFileExpiresAfterSeconds(seconds int64) FileUploadOption {
	return fileUploadOptionFunc(func(cfg *fileUploadConfig) error {
		cfg.expiresAfter = seconds
		cfg.expiresAfterSet = true
		return nil
	})
}

func WithFileProgress(progress func(uploaded, total int64)) FileUploadOption {
	return fileUploadOptionFunc(func(cfg *fileUploadConfig) error {
		cfg.progress = progress
		return nil
	})
}

type BatchUploadOption interface {
	applyBatchUpload(*batchUploadConfig) error
}

type batchUploadOptionFunc func(*batchUploadConfig) error

func (f batchUploadOptionFunc) applyBatchUpload(cfg *batchUploadConfig) error {
	return f(cfg)
}

type batchUploadConfig struct {
	batchSize  int
	onComplete func(index int, source FileSource, file *xaipb.File, err error)
}

func WithBatchUploadSize(size int) BatchUploadOption {
	return batchUploadOptionFunc(func(cfg *batchUploadConfig) error {
		if size < 1 {
			return fmt.Errorf("%w: batch upload size must be at least 1", ErrInvalidOption)
		}
		cfg.batchSize = size
		return nil
	})
}

func WithBatchUploadComplete(callback func(index int, source FileSource, result *xaipb.File, err error)) BatchUploadOption {
	return batchUploadOptionFunc(func(cfg *batchUploadConfig) error {
		cfg.onComplete = callback
		return nil
	})
}

type BatchUploadResult struct {
	File *xaipb.File
	Err  error
}

type FilesListOption interface {
	applyFilesList(*xaipb.ListFilesRequest) error
}

type filesListOptionFunc func(*xaipb.ListFilesRequest) error

func (f filesListOptionFunc) applyFilesList(req *xaipb.ListFilesRequest) error {
	return f(req)
}

func WithFilesLimit(limit int) FilesListOption {
	return filesListOptionFunc(func(req *xaipb.ListFilesRequest) error {
		req.Limit = int32(limit)
		return nil
	})
}

func WithFilesOrder(order FilesOrder) FilesListOption {
	return filesListOptionFunc(func(req *xaipb.ListFilesRequest) error {
		req.Order = order
		return nil
	})
}

func WithFilesSortBy(sortBy FilesSortBy) FilesListOption {
	return filesListOptionFunc(func(req *xaipb.ListFilesRequest) error {
		req.SortBy = filesSortByPtr(sortBy)
		return nil
	})
}

func WithFilesPaginationToken(token string) FilesListOption {
	return filesListOptionFunc(func(req *xaipb.ListFilesRequest) error {
		req.PaginationToken = stringPtr(token)
		return nil
	})
}

func WithFilesFilter(filter string) FilesListOption {
	return filesListOptionFunc(func(req *xaipb.ListFilesRequest) error {
		if filter != "" {
			req.Filter = stringPtr(filter)
		}
		return nil
	})
}

type FilePublicURLOption interface {
	applyFilePublicURL(*xaipb.CreatePublicUrlRequest) error
}

type filePublicURLOptionFunc func(*xaipb.CreatePublicUrlRequest) error

func (f filePublicURLOptionFunc) applyFilePublicURL(req *xaipb.CreatePublicUrlRequest) error {
	return f(req)
}

func WithFilePublicURLExpiresAfter(duration time.Duration) FilePublicURLOption {
	return filePublicURLOptionFunc(func(req *xaipb.CreatePublicUrlRequest) error {
		req.ExpiresAfter = int64Ptr(int64(duration.Seconds()))
		return nil
	})
}

func WithFilePublicURLExpiresAfterSeconds(seconds int64) FilePublicURLOption {
	return filePublicURLOptionFunc(func(req *xaipb.CreatePublicUrlRequest) error {
		req.ExpiresAfter = int64Ptr(seconds)
		return nil
	})
}

func (s *FilesService) Upload(ctx context.Context, source FileSource, options ...FileUploadOption) (*xaipb.File, error) {
	return s.upload(ctx, source, defaultFileUploadSpanConfig(), options...)
}

func (s *FilesService) upload(ctx context.Context, source FileSource, spanConfig fileUploadSpanConfig, options ...FileUploadOption) (*xaipb.File, error) {
	cfg, err := newFileUploadConfig(options...)
	if err != nil {
		return nil, err
	}
	if source == nil {
		return nil, fmt.Errorf("%w: file source is required", ErrInvalidOption)
	}
	reader, err := source.openFileSource()
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	ctx, span := startFileSpan(ctx, spanConfig.name, spanConfig.operation)
	var spanErr error
	defer func() {
		finishFileSpan(span, spanErr)
	}()

	stream, err := s.filesClient().UploadFile(ctx)
	if err != nil {
		spanErr = err
		return nil, err
	}
	init := &xaipb.UploadFileInit{Name: reader.name}
	if cfg.expiresAfterSet {
		init.ExpiresAfter = int64Ptr(cfg.expiresAfter)
	}
	if err := stream.Send(&xaipb.UploadFileChunk{Chunk: &xaipb.UploadFileChunk_Init{Init: init}}); err != nil {
		spanErr = err
		return nil, err
	}
	buffer := make([]byte, fileUploadChunkSize)
	var uploaded int64
	total := int64(0)
	if reader.size != nil {
		total = *reader.size
	}
	for {
		n, readErr := reader.read.Read(buffer)
		if n > 0 {
			chunk := append([]byte(nil), buffer[:n]...)
			if err := stream.Send(&xaipb.UploadFileChunk{Chunk: &xaipb.UploadFileChunk_Data{Data: chunk}}); err != nil {
				spanErr = err
				return nil, err
			}
			uploaded += int64(n)
			if cfg.progress != nil {
				cfg.progress(uploaded, total)
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			spanErr = readErr
			return nil, readErr
		}
	}
	file, err := stream.CloseAndRecv()
	if err != nil {
		spanErr = err
		return nil, err
	}
	if spanConfig.responseAttributes != nil {
		span.SetAttributes(spanConfig.responseAttributes(file)...)
	}
	return file, nil
}

func (s *FilesService) BatchUpload(ctx context.Context, sources []FileSource, options ...BatchUploadOption) []BatchUploadResult {
	cfg := batchUploadConfig{batchSize: 50}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyBatchUpload(&cfg); err != nil {
			return []BatchUploadResult{{Err: err}}
		}
	}
	if len(sources) == 0 {
		return []BatchUploadResult{{Err: fmt.Errorf("%w: files cannot be empty", ErrInvalidOption)}}
	}
	results := make([]BatchUploadResult, len(sources))
	sem := make(chan struct{}, cfg.batchSize)
	var wg sync.WaitGroup
	for i, source := range sources {
		wg.Add(1)
		go func(index int, source FileSource) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			file, err := s.Upload(ctx, source)
			results[index] = BatchUploadResult{File: file, Err: err}
			if cfg.onComplete != nil {
				cfg.onComplete(index, source, file, err)
			}
		}(i, source)
	}
	wg.Wait()
	return results
}

func (s *FilesService) List(ctx context.Context, options ...FilesListOption) (*xaipb.ListFilesResponse, error) {
	req := &xaipb.ListFilesRequest{}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyFilesList(req); err != nil {
			return nil, err
		}
	}
	return s.filesClient().ListFiles(ctx, req)
}

func (s *FilesService) Get(ctx context.Context, fileID string) (*xaipb.File, error) {
	return s.filesClient().RetrieveFile(ctx, &xaipb.RetrieveFileRequest{FileId: fileID})
}

func (s *FilesService) Delete(ctx context.Context, fileID string) (*xaipb.DeleteFileResponse, error) {
	ctx, span := startFileSpan(ctx, "file.delete", "delete")
	response, err := s.filesClient().DeleteFile(ctx, &xaipb.DeleteFileRequest{FileId: fileID})
	if err != nil {
		finishFileSpan(span, err)
		return nil, err
	}
	span.SetAttributes(fileDeleteSpanResponseAttributes(response)...)
	finishFileSpan(span, nil)
	return response, nil
}

func (s *FilesService) Content(ctx context.Context, fileID string) ([]byte, error) {
	stream, err := s.filesClient().RetrieveFileContent(ctx, &xaipb.RetrieveFileContentRequest{FileId: fileID})
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	for {
		chunk, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		_, _ = out.Write(chunk.GetData())
	}
	return out.Bytes(), nil
}

func (s *FilesService) CreatePublicURL(ctx context.Context, fileID string, options ...FilePublicURLOption) (*xaipb.CreatePublicUrlResponse, error) {
	req := &xaipb.CreatePublicUrlRequest{FileId: fileID}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyFilePublicURL(req); err != nil {
			return nil, err
		}
	}
	return s.filesClient().CreatePublicUrl(ctx, req)
}

func (s *FilesService) RevokePublicURL(ctx context.Context, fileID string) (*xaipb.RevokePublicUrlResponse, error) {
	return s.filesClient().RevokePublicUrl(ctx, &xaipb.RevokePublicUrlRequest{FileId: fileID})
}

func (s *FilesService) filesClient() xaipb.FilesClient {
	return xaipb.NewFilesClient(s.conn)
}

func newFileUploadConfig(options ...FileUploadOption) (fileUploadConfig, error) {
	cfg := fileUploadConfig{}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyFileUpload(&cfg); err != nil {
			return fileUploadConfig{}, err
		}
	}
	return cfg, nil
}

func filesSortByPtr(value FilesSortBy) *FilesSortBy {
	return &value
}
