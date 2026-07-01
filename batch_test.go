package xai

import (
	"context"
	"errors"
	"net"
	"testing"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	rpcstatus "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestBatchCreateGetCancelAndListMapRequests(t *testing.T) {
	server := newBatchBufconnServer(t)
	defer server.close()

	client := newBatchTestClient(t, server)
	defer client.Close()

	created, err := client.Batch.Create(context.Background(), "nightly", WithBatchInputFileID("file-1"))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if created.GetBatchId() != "batch-created" {
		t.Fatalf("created batch id = %q, want batch-created", created.GetBatchId())
	}
	if server.createRequest.GetName() != "nightly" || server.createRequest.GetInputFileId() != "file-1" {
		t.Fatalf("create request = %#v, want name/input file", server.createRequest)
	}

	got, err := client.Batch.Get(context.Background(), "batch-1")
	if err != nil {
		t.Fatalf("Get() err = %v", err)
	}
	if got.GetBatchId() != "batch-1" || server.getRequest.GetBatchId() != "batch-1" {
		t.Fatalf("get batch/request = %q/%q, want batch-1", got.GetBatchId(), server.getRequest.GetBatchId())
	}

	cancelled, err := client.Batch.Cancel(context.Background(), "batch-1")
	if err != nil {
		t.Fatalf("Cancel() err = %v", err)
	}
	if cancelled.GetBatchId() != "batch-1" || server.cancelRequest.GetBatchId() != "batch-1" {
		t.Fatalf("cancel batch/request = %q/%q, want batch-1", cancelled.GetBatchId(), server.cancelRequest.GetBatchId())
	}

	list, err := client.Batch.List(context.Background(), WithBatchLimit(25), WithBatchPaginationToken("next"))
	if err != nil {
		t.Fatalf("List() err = %v", err)
	}
	if server.listRequest.GetLimit() != 25 || server.listRequest.GetPaginationToken() != "next" {
		t.Fatalf("list request = %#v, want limit/token", server.listRequest)
	}
	if list.GetPaginationToken() != "after-batches" || len(list.GetBatches()) != 1 {
		t.Fatalf("list response = %#v, want page with token", list)
	}
}

func TestBatchAddAcceptsRawAndChatRequests(t *testing.T) {
	server := newBatchBufconnServer(t)
	defer server.close()

	client := newBatchTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4", WithBatchRequestID("chat-1"), WithMaxTokens(64))
	if err != nil {
		t.Fatalf("Create chat err = %v", err)
	}
	if _, err := chat.Append(User("hello")); err != nil {
		t.Fatalf("Append() err = %v", err)
	}
	imageRequest := &xaipb.BatchRequest{
		BatchRequestId: stringPtr("image-1"),
		Request: &xaipb.BatchRequest_ImageRequest{ImageRequest: &xaipb.GenerateImageRequest{
			Model:  "grok-imagine-image",
			Prompt: "draw a moon",
		}},
	}

	if err := client.Batch.Add(context.Background(), "batch-1", imageRequest, chat); err != nil {
		t.Fatalf("Add() err = %v", err)
	}
	if server.addRequest.GetBatchId() != "batch-1" {
		t.Fatalf("add batch id = %q, want batch-1", server.addRequest.GetBatchId())
	}
	if len(server.addRequest.GetBatchRequests()) != 2 {
		t.Fatalf("add requests len = %d, want 2", len(server.addRequest.GetBatchRequests()))
	}
	if got := server.addRequest.GetBatchRequests()[0].GetImageRequest().GetPrompt(); got != "draw a moon" {
		t.Fatalf("raw image prompt = %q, want draw a moon", got)
	}
	chatRequest := server.addRequest.GetBatchRequests()[1]
	if got := chatRequest.GetBatchRequestId(); got != "chat-1" {
		t.Fatalf("chat batch request id = %q, want chat-1", got)
	}
	if chatRequest.GetCompletionRequest() == nil {
		t.Fatal("chat completion request is nil")
	}
	if chatRequest.GetCompletionRequest().N != nil {
		t.Fatalf("batch completion request n = %v, want nil like Python raw proto", chatRequest.GetCompletionRequest().N)
	}
	if got := chatRequest.GetCompletionRequest().GetMessages()[0].GetContent()[0].GetText(); got != "hello" {
		t.Fatalf("chat message = %q, want hello", got)
	}
}

func TestBatchListRequestsMapsPaginationAndStatus(t *testing.T) {
	server := newBatchBufconnServer(t)
	defer server.close()

	client := newBatchTestClient(t, server)
	defer client.Close()

	response, err := client.Batch.ListRequests(
		context.Background(),
		"batch-1",
		WithBatchLimit(10),
		WithBatchPaginationToken("req-page"),
		WithBatchRequestStatus(xaipb.BatchRequestMetadata_STATE_PENDING, xaipb.BatchRequestMetadata_STATE_FAILED),
	)
	if err != nil {
		t.Fatalf("ListRequests() err = %v", err)
	}
	if server.listMetadataRequest.GetBatchId() != "batch-1" ||
		server.listMetadataRequest.GetLimit() != 10 ||
		server.listMetadataRequest.GetPaginationToken() != "req-page" {
		t.Fatalf("metadata request = %#v, want batch/pagination", server.listMetadataRequest)
	}
	if got := server.listMetadataRequest.GetStatus(); len(got) != 2 ||
		got[0] != xaipb.BatchRequestMetadata_STATE_PENDING ||
		got[1] != xaipb.BatchRequestMetadata_STATE_FAILED {
		t.Fatalf("metadata status = %v, want pending/failed", got)
	}
	if response.GetPaginationToken() != "after-requests" || len(response.GetBatchRequestMetadata()) != 1 {
		t.Fatalf("metadata response = %#v, want page", response)
	}
}

func TestBatchListResultsWrapsSuccessAndFailure(t *testing.T) {
	server := newBatchBufconnServer(t)
	defer server.close()

	client := newBatchTestClient(t, server)
	defer client.Close()

	results, err := client.Batch.ListResults(context.Background(), "batch-1", WithBatchLimit(2), WithBatchPaginationToken("result-page"))
	if err != nil {
		t.Fatalf("ListResults() err = %v", err)
	}
	if server.listResultsRequest.GetBatchId() != "batch-1" ||
		server.listResultsRequest.GetLimit() != 2 ||
		server.listResultsRequest.GetPaginationToken() != "result-page" {
		t.Fatalf("results request = %#v, want batch/pagination", server.listResultsRequest)
	}
	if results.PaginationToken() != "after-results" {
		t.Fatalf("pagination token = %q, want after-results", results.PaginationToken())
	}
	if len(results.Results()) != 3 {
		t.Fatalf("results len = %d, want 3", len(results.Results()))
	}
	if len(results.Succeeded()) != 2 || len(results.Failed()) != 1 {
		t.Fatalf("succeeded/failed = %d/%d, want 2/1", len(results.Succeeded()), len(results.Failed()))
	}

	chat := results.Results()[0]
	if !chat.IsSuccess() || chat.HasError() {
		t.Fatalf("chat success flags = %v/%v, want success/no error", chat.IsSuccess(), chat.HasError())
	}
	if chat.BatchRequestID() != "chat-1" {
		t.Fatalf("chat batch request id = %q, want chat-1", chat.BatchRequestID())
	}
	if got := chat.Response().Content(); got != "hello" {
		t.Fatalf("chat response content = %q, want hello", got)
	}
	if chat.ErrorMessage() != nil {
		t.Fatalf("chat error message = %v, want nil", chat.ErrorMessage())
	}

	image := results.Results()[1]
	if image.ImageResponse().Model() != "grok-imagine-image" {
		t.Fatalf("image model = %q, want grok-imagine-image", image.ImageResponse().Model())
	}

	failed := results.Results()[2]
	if !failed.HasError() || failed.IsSuccess() {
		t.Fatalf("failed flags = %v/%v, want error/not success", failed.HasError(), failed.IsSuccess())
	}
	if msg := failed.ErrorMessage(); msg == nil || *msg != "bad request" {
		t.Fatalf("error message = %v, want bad request", msg)
	}
}

func TestBatchAddRejectsNilRequestSources(t *testing.T) {
	service := &BatchService{}

	err := service.Add(context.Background(), "batch-1", (*xaipb.BatchRequest)(nil))
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("Add(nil) err = %v, want ErrInvalidOption", err)
	}
}

type batchBufconnServer struct {
	xaipb.UnimplementedBatchMgmtServer

	listener *bufconn.Listener
	server   *grpc.Server
	target   string

	createRequest       *xaipb.CreateBatchRequest
	getRequest          *xaipb.GetBatchRequest
	cancelRequest       *xaipb.CancelBatchRequest
	listRequest         *xaipb.ListBatchesRequest
	addRequest          *xaipb.AddBatchRequestsRequest
	listMetadataRequest *xaipb.ListBatchRequestMetadataRequest
	listResultsRequest  *xaipb.ListBatchResultsRequest
}

func newBatchBufconnServer(t *testing.T) *batchBufconnServer {
	t.Helper()

	s := &batchBufconnServer{
		listener: bufconn.Listen(1024 * 1024),
		target:   "passthrough:///xai-batch-test-bufconn",
	}
	s.server = grpc.NewServer()
	xaipb.RegisterBatchMgmtServer(s.server, s)
	go func() {
		if err := s.server.Serve(s.listener); err != nil {
			t.Errorf("bufconn batch server exited: %v", err)
		}
	}()
	return s
}

func (s *batchBufconnServer) close() {
	s.server.Stop()
	_ = s.listener.Close()
}

func (s *batchBufconnServer) dialer(ctx context.Context, _ string) (net.Conn, error) {
	return s.listener.DialContext(ctx)
}

func newBatchTestClient(t *testing.T, server *batchBufconnServer) *Client {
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

func (s *batchBufconnServer) CreateBatch(_ context.Context, req *xaipb.CreateBatchRequest) (*xaipb.Batch, error) {
	s.createRequest = req
	return &xaipb.Batch{BatchId: "batch-created", Name: req.GetName(), InputFileId: stringPtr(req.GetInputFileId())}, nil
}

func (s *batchBufconnServer) GetBatch(_ context.Context, req *xaipb.GetBatchRequest) (*xaipb.Batch, error) {
	s.getRequest = req
	return &xaipb.Batch{BatchId: req.GetBatchId(), Name: "loaded"}, nil
}

func (s *batchBufconnServer) ListBatches(_ context.Context, req *xaipb.ListBatchesRequest) (*xaipb.ListBatchesResponse, error) {
	s.listRequest = req
	return &xaipb.ListBatchesResponse{
		Batches:         []*xaipb.Batch{{BatchId: "batch-1", Name: "listed"}},
		PaginationToken: stringPtr("after-batches"),
	}, nil
}

func (s *batchBufconnServer) CancelBatch(_ context.Context, req *xaipb.CancelBatchRequest) (*xaipb.Batch, error) {
	s.cancelRequest = req
	return &xaipb.Batch{BatchId: req.GetBatchId(), Name: "cancelled"}, nil
}

func (s *batchBufconnServer) AddBatchRequests(_ context.Context, req *xaipb.AddBatchRequestsRequest) (*emptypb.Empty, error) {
	s.addRequest = req
	return &emptypb.Empty{}, nil
}

func (s *batchBufconnServer) ListBatchRequestMetadata(_ context.Context, req *xaipb.ListBatchRequestMetadataRequest) (*xaipb.ListBatchRequestMetadataResponse, error) {
	s.listMetadataRequest = req
	return &xaipb.ListBatchRequestMetadataResponse{
		BatchRequestMetadata: []*xaipb.BatchRequestMetadata{{
			BatchRequestId: "request-1",
			Model:          "grok-4",
			State:          xaipb.BatchRequestMetadata_STATE_PENDING,
		}},
		PaginationToken: stringPtr("after-requests"),
	}, nil
}

func (s *batchBufconnServer) ListBatchResults(_ context.Context, req *xaipb.ListBatchResultsRequest) (*xaipb.ListBatchResultsResponse, error) {
	s.listResultsRequest = req
	return &xaipb.ListBatchResultsResponse{
		Results: []*xaipb.BatchResult{
			{
				BatchRequestId: "chat-1",
				Result: &xaipb.BatchResult_Response{Response: &xaipb.BatchResultData{
					Response: &xaipb.BatchResultData_CompletionResponse{CompletionResponse: &xaipb.GetChatCompletionResponse{
						Outputs: []*xaipb.CompletionOutput{{
							Message: &xaipb.CompletionMessage{
								Role:    xaipb.MessageRole_ROLE_ASSISTANT,
								Content: "hello",
							},
						}},
					}},
				}},
			},
			{
				BatchRequestId: "image-1",
				Result: &xaipb.BatchResult_Response{Response: &xaipb.BatchResultData{
					Response: &xaipb.BatchResultData_ImageResponse{ImageResponse: &xaipb.ImageResponse{
						Model: "grok-imagine-image",
					}},
				}},
			},
			{
				BatchRequestId: "failed-1",
				Result: &xaipb.BatchResult_Error{Error: &rpcstatus.Status{
					Code:    3,
					Message: "bad request",
				}},
			},
		},
		PaginationToken: stringPtr("after-results"),
	}, nil
}
