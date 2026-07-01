package xai

import (
	"context"
	"fmt"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"google.golang.org/protobuf/proto"
)

type BatchCreateOption interface {
	applyBatchCreate(*xaipb.CreateBatchRequest) error
}

type batchCreateOptionFunc func(*xaipb.CreateBatchRequest) error

func (f batchCreateOptionFunc) applyBatchCreate(req *xaipb.CreateBatchRequest) error {
	return f(req)
}

func WithBatchInputFileID(fileID string) BatchCreateOption {
	return batchCreateOptionFunc(func(req *xaipb.CreateBatchRequest) error {
		req.InputFileId = fileID
		return nil
	})
}

type BatchListOption interface {
	applyBatchList(*batchListConfig) error
}

type batchListOptionFunc func(*batchListConfig) error

func (f batchListOptionFunc) applyBatchList(cfg *batchListConfig) error {
	return f(cfg)
}

type batchListConfig struct {
	limit           int32
	paginationToken string
	paginationSet   bool
	status          []xaipb.BatchRequestMetadata_State
}

func WithBatchLimit(limit int) BatchListOption {
	return batchListOptionFunc(func(cfg *batchListConfig) error {
		if limit < 0 {
			return fmt.Errorf("%w: batch limit must be non-negative", ErrInvalidOption)
		}
		cfg.limit = int32(limit)
		return nil
	})
}

func WithBatchPaginationToken(token string) BatchListOption {
	return batchListOptionFunc(func(cfg *batchListConfig) error {
		cfg.paginationToken = token
		cfg.paginationSet = true
		return nil
	})
}

func WithBatchRequestStatus(status ...xaipb.BatchRequestMetadata_State) BatchListOption {
	return batchListOptionFunc(func(cfg *batchListConfig) error {
		cfg.status = append([]xaipb.BatchRequestMetadata_State(nil), status...)
		return nil
	})
}

func (c *Chat) batchRequest() (*xaipb.BatchRequest, error) {
	if c == nil || c.request == nil {
		return nil, fmt.Errorf("%w: nil chat batch request", ErrInvalidOption)
	}
	request := proto.Clone(c.request).(*xaipb.GetCompletionsRequest)
	return &xaipb.BatchRequest{
		BatchRequestId: stringPtr(c.batchRequestID),
		Request:        &xaipb.BatchRequest_CompletionRequest{CompletionRequest: request},
	}, nil
}

func (s *BatchService) batchClient() xaipb.BatchMgmtClient {
	return xaipb.NewBatchMgmtClient(s.conn)
}

func (s *BatchService) Create(ctx context.Context, name string, options ...BatchCreateOption) (*xaipb.Batch, error) {
	req := &xaipb.CreateBatchRequest{Name: name}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyBatchCreate(req); err != nil {
			return nil, err
		}
	}
	return s.batchClient().CreateBatch(ctx, req)
}

func (s *BatchService) Add(ctx context.Context, batchID string, requests ...any) error {
	batchRequests := make([]*xaipb.BatchRequest, 0, len(requests))
	for _, request := range requests {
		if request == nil {
			return fmt.Errorf("%w: nil batch request source", ErrInvalidOption)
		}
		batchRequest, err := makeBatchRequest(request)
		if err != nil {
			return err
		}
		batchRequests = append(batchRequests, batchRequest)
	}
	_, err := s.batchClient().AddBatchRequests(ctx, &xaipb.AddBatchRequestsRequest{
		BatchId:       batchID,
		BatchRequests: batchRequests,
	})
	return err
}

func (s *BatchService) AddRaw(ctx context.Context, batchID string, requests ...*xaipb.BatchRequest) error {
	sources := make([]any, 0, len(requests))
	for _, request := range requests {
		sources = append(sources, request)
	}
	return s.Add(ctx, batchID, sources...)
}

func makeBatchRequest(source any) (*xaipb.BatchRequest, error) {
	switch v := source.(type) {
	case *xaipb.BatchRequest:
		if v == nil {
			return nil, fmt.Errorf("%w: nil batch request", ErrInvalidOption)
		}
		return v, nil
	case xaipb.BatchRequest:
		return &v, nil
	case *Chat:
		return v.batchRequest()
	case Chat:
		return (&v).batchRequest()
	default:
		return nil, fmt.Errorf("%w: unsupported batch request source type %T", ErrInvalidOption, source)
	}
}

func (s *BatchService) Get(ctx context.Context, batchID string) (*xaipb.Batch, error) {
	return s.batchClient().GetBatch(ctx, &xaipb.GetBatchRequest{BatchId: batchID})
}

func (s *BatchService) Cancel(ctx context.Context, batchID string) (*xaipb.Batch, error) {
	return s.batchClient().CancelBatch(ctx, &xaipb.CancelBatchRequest{BatchId: batchID})
}

func (s *BatchService) List(ctx context.Context, options ...BatchListOption) (*xaipb.ListBatchesResponse, error) {
	cfg, err := makeBatchListConfig(options...)
	if err != nil {
		return nil, err
	}
	return s.batchClient().ListBatches(ctx, &xaipb.ListBatchesRequest{
		Limit:           cfg.limit,
		PaginationToken: cfg.paginationTokenPtr(),
	})
}

func (s *BatchService) ListRequests(ctx context.Context, batchID string, options ...BatchListOption) (*xaipb.ListBatchRequestMetadataResponse, error) {
	cfg, err := makeBatchListConfig(options...)
	if err != nil {
		return nil, err
	}
	return s.batchClient().ListBatchRequestMetadata(ctx, &xaipb.ListBatchRequestMetadataRequest{
		BatchId:         batchID,
		Limit:           cfg.limit,
		PaginationToken: cfg.paginationTokenPtr(),
		Status:          cfg.status,
	})
}

func (s *BatchService) ListResults(ctx context.Context, batchID string, options ...BatchListOption) (*ListBatchResultsResponse, error) {
	cfg, err := makeBatchListConfig(options...)
	if err != nil {
		return nil, err
	}
	response, err := s.batchClient().ListBatchResults(ctx, &xaipb.ListBatchResultsRequest{
		BatchId:         batchID,
		Limit:           cfg.limit,
		PaginationToken: cfg.paginationTokenPtr(),
	})
	if err != nil {
		return nil, err
	}
	return newListBatchResultsResponse(response), nil
}

func (c batchListConfig) paginationTokenPtr() *string {
	if !c.paginationSet {
		return nil
	}
	return stringPtr(c.paginationToken)
}

func makeBatchListConfig(options ...BatchListOption) (batchListConfig, error) {
	cfg := batchListConfig{}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyBatchList(&cfg); err != nil {
			return cfg, err
		}
	}
	return cfg, nil
}

type ListBatchResultsResponse struct {
	raw *xaipb.ListBatchResultsResponse
}

func newListBatchResultsResponse(raw *xaipb.ListBatchResultsResponse) *ListBatchResultsResponse {
	if raw == nil {
		raw = &xaipb.ListBatchResultsResponse{}
	}
	return &ListBatchResultsResponse{raw: raw}
}

func (r *ListBatchResultsResponse) Raw() *xaipb.ListBatchResultsResponse {
	if r == nil {
		return nil
	}
	return r.raw
}

func (r *ListBatchResultsResponse) Results() []*BatchResult {
	if r == nil || r.raw == nil {
		return nil
	}
	results := make([]*BatchResult, 0, len(r.raw.GetResults()))
	for _, result := range r.raw.GetResults() {
		results = append(results, newBatchResult(result))
	}
	return results
}

func (r *ListBatchResultsResponse) Succeeded() []*BatchResult {
	results := r.Results()
	succeeded := make([]*BatchResult, 0, len(results))
	for _, result := range results {
		if result.IsSuccess() {
			succeeded = append(succeeded, result)
		}
	}
	return succeeded
}

func (r *ListBatchResultsResponse) Failed() []*BatchResult {
	results := r.Results()
	failed := make([]*BatchResult, 0, len(results))
	for _, result := range results {
		if result.HasError() {
			failed = append(failed, result)
		}
	}
	return failed
}

func (r *ListBatchResultsResponse) PaginationToken() string {
	if r == nil || r.raw == nil {
		return ""
	}
	return r.raw.GetPaginationToken()
}

type BatchResult struct {
	raw *xaipb.BatchResult
}

func newBatchResult(raw *xaipb.BatchResult) *BatchResult {
	if raw == nil {
		raw = &xaipb.BatchResult{}
	}
	return &BatchResult{raw: raw}
}

func (r *BatchResult) Raw() *xaipb.BatchResult {
	if r == nil {
		return nil
	}
	return r.raw
}

func (r *BatchResult) BatchRequestID() string {
	if r == nil || r.raw == nil {
		return ""
	}
	return r.raw.GetBatchRequestId()
}

func (r *BatchResult) Response() *Response {
	if r == nil || r.raw == nil {
		return newResponse(nil, nil)
	}
	return newResponse(r.raw.GetResponse().GetCompletionResponse(), nil)
}

func (r *BatchResult) ImageResponse() *ImageResponse {
	if r == nil || r.raw == nil {
		return newImageResponse(nil, 0)
	}
	return newImageResponse(r.raw.GetResponse().GetImageResponse(), 0)
}

func (r *BatchResult) VideoResponse() *VideoResponse {
	if r == nil || r.raw == nil {
		return newVideoResponse(nil)
	}
	return newVideoResponse(r.raw.GetResponse().GetVideoResponse())
}

func (r *BatchResult) HasError() bool {
	if r == nil || r.raw == nil {
		return false
	}
	return r.raw.GetError().GetCode() != 0
}

func (r *BatchResult) IsSuccess() bool {
	return !r.HasError()
}

func (r *BatchResult) ErrorMessage() *string {
	if !r.HasError() {
		return nil
	}
	message := r.raw.GetError().GetMessage()
	return &message
}
