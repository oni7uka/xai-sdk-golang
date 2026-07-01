package xai

import (
	"context"
	"fmt"
	"time"

	collpb "github.com/xai-org/xai-sdk-golang/proto/collections"
	ragpb "github.com/xai-org/xai-sdk-golang/proto/rag"
	sharedpb "github.com/xai-org/xai-sdk-golang/proto/shared"
	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"google.golang.org/grpc"
)

type HNSWMetric = ragpb.HNSWMetric

const (
	HNSWMetricUnknown      = ragpb.HNSWMetric_HNSW_METRIC_UNKNOWN
	HNSWMetricCosine       = ragpb.HNSWMetric_HNSW_METRIC_COSINE
	HNSWMetricEuclidean    = ragpb.HNSWMetric_HNSW_METRIC_EUCLIDEAN
	HNSWMetricInnerProduct = ragpb.HNSWMetric_HNSW_METRIC_INNER_PRODUCT
)

type CollectionSortBy = collpb.CollectionsSortBy

const (
	CollectionSortByName = collpb.CollectionsSortBy_COLLECTIONS_SORT_BY_NAME
	CollectionSortByAge  = collpb.CollectionsSortBy_COLLECTIONS_SORT_BY_AGE
)

type DocumentSortBy = collpb.DocumentsSortBy

const (
	DocumentSortByName = collpb.DocumentsSortBy_DOCUMENTS_SORT_BY_NAME
	DocumentSortBySize = collpb.DocumentsSortBy_DOCUMENTS_SORT_BY_SIZE
	DocumentSortByAge  = collpb.DocumentsSortBy_DOCUMENTS_SORT_BY_AGE
)

type Order = sharedpb.Ordering

const (
	OrderUnknown    = sharedpb.Ordering_ORDERING_UNKNOWN
	OrderAscending  = sharedpb.Ordering_ORDERING_ASCENDING
	OrderDescending = sharedpb.Ordering_ORDERING_DESCENDING
)

type CollectionCreateOption interface {
	applyCollectionCreate(*collpb.CreateCollectionRequest) error
}

type collectionCreateOptionFunc func(*collpb.CreateCollectionRequest) error

func (f collectionCreateOptionFunc) applyCollectionCreate(req *collpb.CreateCollectionRequest) error {
	return f(req)
}

type CollectionUpdateOption interface {
	applyCollectionUpdate(*collpb.UpdateCollectionRequest) error
}

type collectionUpdateOptionFunc func(*collpb.UpdateCollectionRequest) error

func (f collectionUpdateOptionFunc) applyCollectionUpdate(req *collpb.UpdateCollectionRequest) error {
	return f(req)
}

type CollectionListOption interface {
	applyCollectionList(*collpb.ListCollectionsRequest) error
}

type collectionListOptionFunc func(*collpb.ListCollectionsRequest) error

func (f collectionListOptionFunc) applyCollectionList(req *collpb.ListCollectionsRequest) error {
	return f(req)
}

func WithCollectionModelName(modelName string) CollectionCreateOption {
	return collectionCreateOptionFunc(func(req *collpb.CreateCollectionRequest) error {
		req.IndexConfiguration = &ragpb.IndexConfiguration{ModelName: modelName}
		return nil
	})
}

func WithCollectionMetric(metric HNSWMetric) CollectionCreateOption {
	return collectionCreateOptionFunc(func(req *collpb.CreateCollectionRequest) error {
		req.MetricSpace = metric.Enum()
		return nil
	})
}

func WithCollectionDescription(description string) interface {
	CollectionCreateOption
	CollectionUpdateOption
} {
	return collectionDescriptionOption(description)
}

type collectionDescriptionOption string

func (o collectionDescriptionOption) applyCollectionCreate(req *collpb.CreateCollectionRequest) error {
	req.CollectionDescription = stringPtr(string(o))
	return nil
}

func (o collectionDescriptionOption) applyCollectionUpdate(req *collpb.UpdateCollectionRequest) error {
	req.CollectionDescription = stringPtr(string(o))
	return nil
}

func WithCollectionChunkConfiguration(config *ragpb.ChunkConfiguration) interface {
	CollectionCreateOption
	CollectionUpdateOption
} {
	return collectionChunkOption{config: config}
}

type collectionChunkOption struct {
	config *ragpb.ChunkConfiguration
}

func (o collectionChunkOption) applyCollectionCreate(req *collpb.CreateCollectionRequest) error {
	if err := validateChunkConfiguration(o.config); err != nil {
		return err
	}
	req.ChunkConfiguration = o.config
	return nil
}

func (o collectionChunkOption) applyCollectionUpdate(req *collpb.UpdateCollectionRequest) error {
	if err := validateChunkConfiguration(o.config); err != nil {
		return err
	}
	req.ChunkConfiguration = o.config
	return nil
}

func WithCollectionFieldDefinitions(fields ...*collpb.FieldDefinition) CollectionCreateOption {
	return collectionCreateOptionFunc(func(req *collpb.CreateCollectionRequest) error {
		req.FieldDefinitions = append(req.FieldDefinitions, fields...)
		return nil
	})
}

func WithCollectionName(name string) CollectionUpdateOption {
	return collectionUpdateOptionFunc(func(req *collpb.UpdateCollectionRequest) error {
		req.CollectionName = stringPtr(name)
		return nil
	})
}

func WithCollectionFieldDefinitionUpdates(updates ...*collpb.FieldDefinitionUpdate) CollectionUpdateOption {
	return collectionUpdateOptionFunc(func(req *collpb.UpdateCollectionRequest) error {
		req.FieldDefinitionUpdates = append(req.FieldDefinitionUpdates, updates...)
		return nil
	})
}

func WithCollectionLimit(limit int) CollectionListOption {
	return collectionListOptionFunc(func(req *collpb.ListCollectionsRequest) error {
		if limit < 0 {
			return fmt.Errorf("%w: collection limit must be non-negative", ErrInvalidOption)
		}
		value := int32(limit)
		req.Limit = &value
		return nil
	})
}

func WithCollectionOrder(order Order) CollectionListOption {
	return collectionListOptionFunc(func(req *collpb.ListCollectionsRequest) error {
		req.Order = order.Enum()
		return nil
	})
}

func WithCollectionSortBy(sortBy CollectionSortBy) CollectionListOption {
	return collectionListOptionFunc(func(req *collpb.ListCollectionsRequest) error {
		req.SortBy = sortBy.Enum()
		return nil
	})
}

func WithCollectionFilter(filter string) CollectionListOption {
	return collectionListOptionFunc(func(req *collpb.ListCollectionsRequest) error {
		req.Filter = stringPtr(filter)
		return nil
	})
}

func WithCollectionPaginationToken(token string) CollectionListOption {
	return collectionListOptionFunc(func(req *collpb.ListCollectionsRequest) error {
		req.PaginationToken = stringPtr(token)
		return nil
	})
}

type FieldOption interface {
	applyField(*collpb.FieldDefinition)
}

type fieldOptionFunc func(*collpb.FieldDefinition)

func (f fieldOptionFunc) applyField(field *collpb.FieldDefinition) {
	f(field)
}

func CollectionField(key string, options ...FieldOption) *collpb.FieldDefinition {
	field := &collpb.FieldDefinition{Key: key}
	for _, option := range options {
		if option != nil {
			option.applyField(field)
		}
	}
	return field
}

func WithFieldRequired() FieldOption {
	return fieldOptionFunc(func(field *collpb.FieldDefinition) {
		field.Required = true
	})
}

func WithFieldInjectIntoChunk() FieldOption {
	return fieldOptionFunc(func(field *collpb.FieldDefinition) {
		field.InjectIntoChunk = true
	})
}

func WithFieldUnique() FieldOption {
	return fieldOptionFunc(func(field *collpb.FieldDefinition) {
		field.Unique = true
	})
}

func WithFieldDescription(description string) FieldOption {
	return fieldOptionFunc(func(field *collpb.FieldDefinition) {
		field.Description = stringPtr(description)
	})
}

func AddCollectionField(field *collpb.FieldDefinition) *collpb.FieldDefinitionUpdate {
	return &collpb.FieldDefinitionUpdate{
		FieldDefinition: field,
		Operation:       collpb.FieldDefinitionOperation_FIELD_DEFINITION_ADD,
	}
}

func DeleteCollectionField(key string) *collpb.FieldDefinitionUpdate {
	return &collpb.FieldDefinitionUpdate{
		FieldDefinition: &collpb.FieldDefinition{Key: key},
		Operation:       collpb.FieldDefinitionOperation_FIELD_DEFINITION_DELETE,
	}
}

type ChunkOption interface {
	applyChunk(*ragpb.ChunkConfiguration)
}

type chunkOptionFunc func(*ragpb.ChunkConfiguration)

func (f chunkOptionFunc) applyChunk(config *ragpb.ChunkConfiguration) {
	f(config)
}

func ChunkByChars(maxSize, overlap int, options ...ChunkOption) *ragpb.ChunkConfiguration {
	config := &ragpb.ChunkConfiguration{
		Config: &ragpb.ChunkConfiguration_CharsConfiguration{CharsConfiguration: &ragpb.CharsConfiguration{
			MaxChunkSizeChars: int32(maxSize),
			ChunkOverlapChars: int32(overlap),
		}},
	}
	applyChunkOptions(config, options...)
	return config
}

func ChunkByTokens(maxSize, overlap int, encodingName string, options ...ChunkOption) *ragpb.ChunkConfiguration {
	config := &ragpb.ChunkConfiguration{
		Config: &ragpb.ChunkConfiguration_TokensConfiguration{TokensConfiguration: &ragpb.TokensConfiguration{
			MaxChunkSizeTokens: int32(maxSize),
			ChunkOverlapTokens: int32(overlap),
			EncodingName:       encodingName,
		}},
	}
	applyChunkOptions(config, options...)
	return config
}

func ChunkByBytes(maxSize, overlap int, options ...ChunkOption) *ragpb.ChunkConfiguration {
	config := &ragpb.ChunkConfiguration{
		Config: &ragpb.ChunkConfiguration_BytesConfiguration{BytesConfiguration: &ragpb.BytesConfiguration{
			MaxChunkSizeBytes: int32(maxSize),
			ChunkOverlapBytes: int32(overlap),
		}},
	}
	applyChunkOptions(config, options...)
	return config
}

func WithChunkStripWhitespace() ChunkOption {
	return chunkOptionFunc(func(config *ragpb.ChunkConfiguration) {
		config.StripWhitespace = true
	})
}

func WithChunkInjectNameIntoChunks() ChunkOption {
	return chunkOptionFunc(func(config *ragpb.ChunkConfiguration) {
		config.InjectNameIntoChunks = true
	})
}

func applyChunkOptions(config *ragpb.ChunkConfiguration, options ...ChunkOption) {
	for _, option := range options {
		if option != nil {
			option.applyChunk(config)
		}
	}
}

func validateChunkConfiguration(config *ragpb.ChunkConfiguration) error {
	if config == nil {
		return nil
	}
	count := 0
	if config.GetCharsConfiguration() != nil {
		count++
	}
	if config.GetTokensConfiguration() != nil {
		count++
	}
	if config.GetBytesConfiguration() != nil {
		count++
	}
	if count != 1 {
		return fmt.Errorf("%w: chunk configuration must specify exactly one chunking strategy", ErrInvalidOption)
	}
	return nil
}

type CollectionSearchOption interface {
	applyCollectionSearch(*xaipb.SearchRequest) error
}

type collectionSearchOptionFunc func(*xaipb.SearchRequest) error

func (f collectionSearchOptionFunc) applyCollectionSearch(req *xaipb.SearchRequest) error {
	return f(req)
}

func WithCollectionSearchLimit(limit int) CollectionSearchOption {
	return collectionSearchOptionFunc(func(req *xaipb.SearchRequest) error {
		if limit < 0 {
			return fmt.Errorf("%w: collection search limit must be non-negative", ErrInvalidOption)
		}
		value := int32(limit)
		req.Limit = &value
		return nil
	})
}

func WithCollectionSearchInstructions(instructions string) CollectionSearchOption {
	return collectionSearchOptionFunc(func(req *xaipb.SearchRequest) error {
		req.Instructions = stringPtr(instructions)
		return nil
	})
}

type SearchRetrievalMode interface {
	applySearchRetrieval(*xaipb.SearchRequest)
}

type searchRetrievalModeFunc func(*xaipb.SearchRequest)

func (f searchRetrievalModeFunc) applySearchRetrieval(req *xaipb.SearchRequest) {
	f(req)
}

func HybridRetrieval() SearchRetrievalMode {
	return searchRetrievalModeFunc(func(req *xaipb.SearchRequest) {
		req.RetrievalMode = &xaipb.SearchRequest_HybridRetrieval{HybridRetrieval: &xaipb.HybridRetrieval{}}
	})
}

func SemanticRetrieval() SearchRetrievalMode {
	return searchRetrievalModeFunc(func(req *xaipb.SearchRequest) {
		req.RetrievalMode = &xaipb.SearchRequest_SemanticRetrieval{SemanticRetrieval: &xaipb.SemanticRetrieval{}}
	})
}

func KeywordRetrieval() SearchRetrievalMode {
	return searchRetrievalModeFunc(func(req *xaipb.SearchRequest) {
		req.RetrievalMode = &xaipb.SearchRequest_KeywordRetrieval{KeywordRetrieval: &xaipb.KeywordRetrieval{}}
	})
}

func WithCollectionSearchRetrievalMode(mode SearchRetrievalMode) CollectionSearchOption {
	return collectionSearchOptionFunc(func(req *xaipb.SearchRequest) error {
		if mode == nil {
			return fmt.Errorf("%w: nil collection search retrieval mode", ErrInvalidOption)
		}
		mode.applySearchRetrieval(req)
		return nil
	})
}

const (
	defaultDocumentIndexingTimeout  = 2 * time.Minute
	defaultDocumentIndexingInterval = 10 * time.Second
)

type DocumentOption interface {
	applyDocument(*collpb.AddDocumentToCollectionRequest) error
}

type DocumentUpdateOption interface {
	applyDocumentUpdate(*collpb.UpdateDocumentRequest) error
}

type DocumentListOption interface {
	applyDocumentList(*collpb.ListDocumentsRequest) error
}

type DocumentUploadOption interface {
	applyDocumentUpload(*documentUploadConfig) error
}

type documentOptionFunc func(*collpb.AddDocumentToCollectionRequest) error

func (f documentOptionFunc) applyDocument(req *collpb.AddDocumentToCollectionRequest) error {
	return f(req)
}

type documentUpdateOptionFunc func(*collpb.UpdateDocumentRequest) error

func (f documentUpdateOptionFunc) applyDocumentUpdate(req *collpb.UpdateDocumentRequest) error {
	return f(req)
}

type documentListOptionFunc func(*collpb.ListDocumentsRequest) error

func (f documentListOptionFunc) applyDocumentList(req *collpb.ListDocumentsRequest) error {
	return f(req)
}

type documentUploadOptionFunc func(*documentUploadConfig) error

func (f documentUploadOptionFunc) applyDocumentUpload(cfg *documentUploadConfig) error {
	return f(cfg)
}

type documentFieldsOption struct {
	fields map[string]string
}

func WithDocumentFields(fields map[string]string) documentFieldsOption {
	return documentFieldsOption{fields: cloneStringMap(fields)}
}

func (o documentFieldsOption) applyDocument(req *collpb.AddDocumentToCollectionRequest) error {
	req.Fields = cloneStringMap(o.fields)
	return nil
}

func (o documentFieldsOption) applyDocumentUpdate(req *collpb.UpdateDocumentRequest) error {
	req.Fields = cloneStringMap(o.fields)
	return nil
}

func (o documentFieldsOption) applyDocumentUpload(cfg *documentUploadConfig) error {
	cfg.fields = cloneStringMap(o.fields)
	return nil
}

func WithDocumentName(name string) DocumentUpdateOption {
	return documentUpdateOptionFunc(func(req *collpb.UpdateDocumentRequest) error {
		req.Name = stringPtr(name)
		return nil
	})
}

func WithDocumentData(data []byte) DocumentUpdateOption {
	return documentUpdateOptionFunc(func(req *collpb.UpdateDocumentRequest) error {
		req.Data = append([]byte(nil), data...)
		return nil
	})
}

func WithDocumentContentType(contentType string) DocumentUpdateOption {
	return documentUpdateOptionFunc(func(req *collpb.UpdateDocumentRequest) error {
		req.ContentType = stringPtr(contentType)
		return nil
	})
}

func WithDocumentLimit(limit int) DocumentListOption {
	return documentListOptionFunc(func(req *collpb.ListDocumentsRequest) error {
		if limit < 0 {
			return fmt.Errorf("%w: document limit must be non-negative", ErrInvalidOption)
		}
		value := int32(limit)
		req.Limit = &value
		return nil
	})
}

func WithDocumentOrder(order Order) DocumentListOption {
	return documentListOptionFunc(func(req *collpb.ListDocumentsRequest) error {
		req.Order = order.Enum()
		return nil
	})
}

func WithDocumentSortBy(sortBy DocumentSortBy) DocumentListOption {
	return documentListOptionFunc(func(req *collpb.ListDocumentsRequest) error {
		req.SortBy = sortBy.Enum()
		return nil
	})
}

func WithDocumentPaginationToken(token string) DocumentListOption {
	return documentListOptionFunc(func(req *collpb.ListDocumentsRequest) error {
		req.PaginationToken = stringPtr(token)
		return nil
	})
}

func WithDocumentFilter(filter string) DocumentListOption {
	return documentListOptionFunc(func(req *collpb.ListDocumentsRequest) error {
		req.Filter = stringPtr(filter)
		return nil
	})
}

type documentUploadConfig struct {
	fields     map[string]string
	wait       bool
	pollConfig pollConfig
}

func WithDocumentWaitForIndexing(options ...PollOption) DocumentUploadOption {
	return documentUploadOptionFunc(func(cfg *documentUploadConfig) error {
		poll, err := newDocumentIndexingPollConfig(options...)
		if err != nil {
			return err
		}
		cfg.wait = true
		cfg.pollConfig = poll
		return nil
	})
}

func newDocumentIndexingPollConfig(options ...PollOption) (pollConfig, error) {
	cfg := pollConfig{
		timeout:  defaultDocumentIndexingTimeout,
		interval: defaultDocumentIndexingInterval,
	}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyPoll(&cfg); err != nil {
			return pollConfig{}, err
		}
	}
	if cfg.timeout <= 0 {
		return pollConfig{}, fmt.Errorf("%w: document indexing timeout must be positive", ErrInvalidOption)
	}
	if cfg.interval <= 0 {
		return pollConfig{}, fmt.Errorf("%w: document indexing poll interval must be positive", ErrInvalidOption)
	}
	return cfg, nil
}

func cloneStringMap(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	clone := make(map[string]string, len(values))
	for key, value := range values {
		clone[key] = value
	}
	return clone
}

func (s *CollectionsService) collectionsClient() (collpb.CollectionsClient, error) {
	if s == nil || s.managementConn == nil {
		return nil, fmt.Errorf("%w: set XAI_MANAGEMENT_KEY or use WithManagementAPIKey", ErrManagementKeyRequired)
	}
	return collpb.NewCollectionsClient(s.managementConn), nil
}

func (s *CollectionsService) documentsClient() xaipb.DocumentsClient {
	return xaipb.NewDocumentsClient(s.conn)
}

func (s *CollectionsService) Create(ctx context.Context, name string, options ...CollectionCreateOption) (*collpb.CollectionMetadata, error) {
	req := &collpb.CreateCollectionRequest{CollectionName: name}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyCollectionCreate(req); err != nil {
			return nil, err
		}
	}
	client, err := s.collectionsClient()
	if err != nil {
		return nil, err
	}
	ctx, span := startCollectionsSpan(ctx, "collections.create_collection", "create_collection")
	collection, err := client.CreateCollection(ctx, req)
	if err != nil {
		finishCollectionsSpan(span, err)
		return nil, err
	}
	span.SetAttributes(collectionSpanResponseAttributes(collection)...)
	finishCollectionsSpan(span, nil)
	return collection, nil
}

func (s *CollectionsService) List(ctx context.Context, options ...CollectionListOption) (*collpb.ListCollectionsResponse, error) {
	client, err := s.collectionsClient()
	if err != nil {
		return nil, err
	}
	req := &collpb.ListCollectionsRequest{}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyCollectionList(req); err != nil {
			return nil, err
		}
	}
	return client.ListCollections(ctx, req)
}

func (s *CollectionsService) Get(ctx context.Context, collectionID string) (*collpb.CollectionMetadata, error) {
	client, err := s.collectionsClient()
	if err != nil {
		return nil, err
	}
	return client.GetCollectionMetadata(ctx, &collpb.GetCollectionMetadataRequest{CollectionId: collectionID})
}

func (s *CollectionsService) Update(ctx context.Context, collectionID string, options ...CollectionUpdateOption) (*collpb.CollectionMetadata, error) {
	if len(options) == 0 {
		return nil, fmt.Errorf("%w: at least one collection update option is required", ErrInvalidOption)
	}
	req := &collpb.UpdateCollectionRequest{CollectionId: collectionID}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyCollectionUpdate(req); err != nil {
			return nil, err
		}
	}
	client, err := s.collectionsClient()
	if err != nil {
		return nil, err
	}
	ctx, span := startCollectionsSpan(ctx, "collections.update_collection", "update_collection")
	collection, err := client.UpdateCollection(ctx, req)
	if err != nil {
		finishCollectionsSpan(span, err)
		return nil, err
	}
	span.SetAttributes(collectionSpanResponseAttributes(collection)...)
	finishCollectionsSpan(span, nil)
	return collection, nil
}

func (s *CollectionsService) Delete(ctx context.Context, collectionID string) error {
	client, err := s.collectionsClient()
	if err != nil {
		return err
	}
	ctx, span := startCollectionsSpan(ctx, "collections.delete_collection", "delete_collection")
	span.SetAttributes(collectionIDSpanAttributes(collectionID)...)
	_, err = client.DeleteCollection(ctx, &collpb.DeleteCollectionRequest{CollectionId: collectionID})
	finishCollectionsSpan(span, err)
	return err
}

func (s *CollectionsService) Search(ctx context.Context, query string, collectionIDs []string, options ...CollectionSearchOption) (*xaipb.SearchResponse, error) {
	req := &xaipb.SearchRequest{
		Query:  query,
		Source: &xaipb.DocumentsSource{CollectionIds: append([]string(nil), collectionIDs...)},
	}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyCollectionSearch(req); err != nil {
			return nil, err
		}
	}
	return s.documentsClient().Search(ctx, req)
}

func (s *CollectionsService) UploadDocument(ctx context.Context, collectionID string, source FileSource, options ...DocumentUploadOption) (*collpb.DocumentMetadata, error) {
	cfg := documentUploadConfig{
		pollConfig: pollConfig{
			timeout:  defaultDocumentIndexingTimeout,
			interval: defaultDocumentIndexingInterval,
		},
	}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyDocumentUpload(&cfg); err != nil {
			return nil, err
		}
	}
	client, err := s.collectionsClient()
	if err != nil {
		return nil, err
	}
	file, err := (&FilesService{conn: s.conn}).upload(ctx, source, collectionUploadDocumentSpanConfig())
	if err != nil {
		return nil, err
	}
	if _, err := client.AddDocumentToCollection(ctx, &collpb.AddDocumentToCollectionRequest{
		CollectionId: collectionID,
		FileId:       file.GetId(),
		Fields:       cloneStringMap(cfg.fields),
	}); err != nil {
		return nil, err
	}
	if cfg.wait {
		return s.waitForIndexing(ctx, client, collectionID, file.GetId(), cfg.pollConfig)
	}
	return client.GetDocumentMetadata(ctx, &collpb.GetDocumentMetadataRequest{
		CollectionId: collectionID,
		FileId:       file.GetId(),
	})
}

func (s *CollectionsService) AddExistingDocument(ctx context.Context, collectionID, fileID string, options ...DocumentOption) error {
	client, err := s.collectionsClient()
	if err != nil {
		return err
	}
	req := &collpb.AddDocumentToCollectionRequest{CollectionId: collectionID, FileId: fileID}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyDocument(req); err != nil {
			return err
		}
	}
	ctx, span := startCollectionsSpan(ctx, "collections.add_existing_document", "add_existing_document")
	span.SetAttributes(collectionFileSpanAttributes(collectionID, fileID)...)
	_, err = client.AddDocumentToCollection(ctx, req)
	finishCollectionsSpan(span, err)
	return err
}

func (s *CollectionsService) ListDocuments(ctx context.Context, collectionID string, options ...DocumentListOption) (*collpb.ListDocumentsResponse, error) {
	client, err := s.collectionsClient()
	if err != nil {
		return nil, err
	}
	req := &collpb.ListDocumentsRequest{CollectionId: collectionID}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyDocumentList(req); err != nil {
			return nil, err
		}
	}
	return client.ListDocuments(ctx, req)
}

func (s *CollectionsService) GetDocument(ctx context.Context, collectionID, fileID string) (*collpb.DocumentMetadata, error) {
	client, err := s.collectionsClient()
	if err != nil {
		return nil, err
	}
	return client.GetDocumentMetadata(ctx, &collpb.GetDocumentMetadataRequest{
		CollectionId: collectionID,
		FileId:       fileID,
	})
}

func (s *CollectionsService) BatchGetDocuments(ctx context.Context, collectionID string, fileIDs []string) (*collpb.BatchGetDocumentsResponse, error) {
	client, err := s.collectionsClient()
	if err != nil {
		return nil, err
	}
	return client.BatchGetDocuments(ctx, &collpb.BatchGetDocumentsRequest{
		CollectionId: collectionID,
		FileIds:      append([]string(nil), fileIDs...),
	})
}

func (s *CollectionsService) RemoveDocument(ctx context.Context, collectionID, fileID string) error {
	client, err := s.collectionsClient()
	if err != nil {
		return err
	}
	ctx, span := startCollectionsSpan(ctx, "collections.remove_document", "remove_document")
	span.SetAttributes(collectionFileSpanAttributes(collectionID, fileID)...)
	_, err = client.RemoveDocumentFromCollection(ctx, &collpb.RemoveDocumentFromCollectionRequest{
		CollectionId: collectionID,
		FileId:       fileID,
	})
	finishCollectionsSpan(span, err)
	return err
}

func (s *CollectionsService) UpdateDocument(ctx context.Context, collectionID, fileID string, options ...DocumentUpdateOption) (*collpb.DocumentMetadata, error) {
	client, err := s.collectionsClient()
	if err != nil {
		return nil, err
	}
	req := &collpb.UpdateDocumentRequest{CollectionId: collectionID, FileId: fileID}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyDocumentUpdate(req); err != nil {
			return nil, err
		}
	}
	ctx, span := startCollectionsSpan(ctx, "collections.update_document", "update_document")
	document, err := client.UpdateDocument(ctx, req)
	if err != nil {
		finishCollectionsSpan(span, err)
		return nil, err
	}
	span.SetAttributes(documentSpanResponseAttributes(document)...)
	finishCollectionsSpan(span, nil)
	return document, nil
}

func (s *CollectionsService) ReindexDocument(ctx context.Context, collectionID, fileID string) error {
	client, err := s.collectionsClient()
	if err != nil {
		return err
	}
	ctx, span := startCollectionsSpan(ctx, "collections.reindex_document", "reindex_document")
	span.SetAttributes(collectionFileSpanAttributes(collectionID, fileID)...)
	_, err = client.ReIndexDocument(ctx, &collpb.ReIndexDocumentRequest{
		CollectionId: collectionID,
		FileId:       fileID,
	})
	finishCollectionsSpan(span, err)
	return err
}

func (s *CollectionsService) GenerateDescription(ctx context.Context, collectionID string) (string, error) {
	client, err := s.collectionsClient()
	if err != nil {
		return "", err
	}
	ctx, span := startCollectionsSpan(ctx, "collections.generate_collection_description", "generate_collection_description")
	span.SetAttributes(collectionIDSpanAttributes(collectionID)...)
	response, err := client.GenerateCollectionDescription(ctx, &collpb.GenerateCollectionDescriptionRequest{CollectionId: collectionID})
	if err != nil {
		finishCollectionsSpan(span, err)
		return "", err
	}
	finishCollectionsSpan(span, nil)
	return response.GetCollectionDescription(), nil
}

type documentMetadataGetter interface {
	GetDocumentMetadata(ctx context.Context, in *collpb.GetDocumentMetadataRequest, opts ...grpc.CallOption) (*collpb.DocumentMetadata, error)
}

func (s *CollectionsService) waitForIndexing(ctx context.Context, client documentMetadataGetter, collectionID, fileID string, cfg pollConfig) (*collpb.DocumentMetadata, error) {
	deadline := time.Now().Add(cfg.timeout)
	for {
		document, err := client.GetDocumentMetadata(ctx, &collpb.GetDocumentMetadataRequest{
			CollectionId: collectionID,
			FileId:       fileID,
		})
		if err != nil {
			return nil, err
		}
		switch document.GetStatus() {
		case collpb.DocumentStatus_DOCUMENT_STATUS_PROCESSED:
			return document, nil
		case collpb.DocumentStatus_DOCUMENT_STATUS_FAILED:
			return nil, fmt.Errorf("%w: document indexing failed: %s", ErrInvalidOption, document.GetErrorMessage())
		}
		wait := cfg.interval
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, fmt.Errorf("%w: document indexing timed out", ErrPollingExpired)
		}
		if wait > remaining {
			wait = remaining
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}
