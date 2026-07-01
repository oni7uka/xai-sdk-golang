package xai

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	collpb "github.com/xai-org/xai-sdk-golang/proto/collections"
	ragpb "github.com/xai-org/xai-sdk-golang/proto/rag"
	sharedpb "github.com/xai-org/xai-sdk-golang/proto/shared"
	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestCollectionsRequireManagementKey(t *testing.T) {
	service := &CollectionsService{}

	_, err := service.Create(context.Background(), "docs")
	if !errors.Is(err, ErrManagementKeyRequired) {
		t.Fatalf("Create() err = %v, want ErrManagementKeyRequired", err)
	}
}

func TestCollectionsCreateListGetUpdateDeleteMapRequests(t *testing.T) {
	server := newCollectionsBufconnServer(t)
	defer server.close()

	client := newCollectionsTestClient(t, server)
	defer client.Close()

	created, err := client.Collections.Create(
		context.Background(),
		"docs",
		WithCollectionModelName("embedding-model"),
		WithCollectionMetric(HNSWMetricCosine),
		WithCollectionDescription("Team knowledge base"),
		WithCollectionChunkConfiguration(ChunkByTokens(512, 64, "cl100k_base", WithChunkStripWhitespace(), WithChunkInjectNameIntoChunks())),
		WithCollectionFieldDefinitions(CollectionField("title", WithFieldRequired(), WithFieldInjectIntoChunk(), WithFieldDescription("Document title"))),
	)
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if created.GetCollectionId() != "collection-created" {
		t.Fatalf("created id = %q, want collection-created", created.GetCollectionId())
	}
	create := server.createRequest
	if create.GetCollectionName() != "docs" {
		t.Fatalf("create collection name = %q, want docs", create.GetCollectionName())
	}
	if create.GetIndexConfiguration().GetModelName() != "embedding-model" {
		t.Fatalf("model name = %q, want embedding-model", create.GetIndexConfiguration().GetModelName())
	}
	if create.GetMetricSpace() != ragpb.HNSWMetric_HNSW_METRIC_COSINE {
		t.Fatalf("metric = %v, want cosine", create.GetMetricSpace())
	}
	if create.GetCollectionDescription() != "Team knowledge base" {
		t.Fatalf("description = %q, want Team knowledge base", create.GetCollectionDescription())
	}
	chunk := create.GetChunkConfiguration()
	if chunk == nil || chunk.GetTokensConfiguration().GetMaxChunkSizeTokens() != 512 || chunk.GetTokensConfiguration().GetChunkOverlapTokens() != 64 {
		t.Fatalf("chunk config = %#v, want token chunking", chunk)
	}
	if !chunk.GetStripWhitespace() || !chunk.GetInjectNameIntoChunks() {
		t.Fatalf("chunk flags strip/inject = %v/%v, want true/true", chunk.GetStripWhitespace(), chunk.GetInjectNameIntoChunks())
	}
	if len(create.GetFieldDefinitions()) != 1 {
		t.Fatalf("field definitions len = %d, want 1", len(create.GetFieldDefinitions()))
	}
	field := create.GetFieldDefinitions()[0]
	if field.GetKey() != "title" || !field.GetRequired() || !field.GetInjectIntoChunk() || field.GetUnique() || field.GetDescription() != "Document title" {
		t.Fatalf("field definition = %#v, want configured title field", field)
	}

	list, err := client.Collections.List(
		context.Background(),
		WithCollectionLimit(20),
		WithCollectionOrder(OrderAscending),
		WithCollectionSortBy(CollectionSortByAge),
		WithCollectionFilter(`collection_name:"docs"`),
		WithCollectionPaginationToken("next-page"),
	)
	if err != nil {
		t.Fatalf("List() err = %v", err)
	}
	if len(list.GetCollections()) != 1 || list.GetPaginationToken() != "after-collections" {
		t.Fatalf("list response = %#v, want one collection with token", list)
	}
	if server.listRequest.GetLimit() != 20 ||
		server.listRequest.GetOrder() != sharedpb.Ordering_ORDERING_ASCENDING ||
		server.listRequest.GetSortBy() != collpb.CollectionsSortBy_COLLECTIONS_SORT_BY_AGE ||
		server.listRequest.GetFilter() != `collection_name:"docs"` ||
		server.listRequest.GetPaginationToken() != "next-page" {
		t.Fatalf("list request = %#v, want mapped options", server.listRequest)
	}

	got, err := client.Collections.Get(context.Background(), "collection-1")
	if err != nil {
		t.Fatalf("Get() err = %v", err)
	}
	if got.GetCollectionId() != "collection-1" || server.getRequest.GetCollectionId() != "collection-1" {
		t.Fatalf("get response/request = %q/%q, want collection-1", got.GetCollectionId(), server.getRequest.GetCollectionId())
	}

	updated, err := client.Collections.Update(
		context.Background(),
		"collection-1",
		WithCollectionName("docs-v2"),
		WithCollectionDescription("Updated"),
		WithCollectionFieldDefinitionUpdates(DeleteCollectionField("title")),
	)
	if err != nil {
		t.Fatalf("Update() err = %v", err)
	}
	if updated.GetCollectionName() != "docs-v2" {
		t.Fatalf("updated name = %q, want docs-v2", updated.GetCollectionName())
	}
	if server.updateRequest.GetCollectionId() != "collection-1" || server.updateRequest.GetCollectionName() != "docs-v2" {
		t.Fatalf("update request = %#v, want id/name", server.updateRequest)
	}
	if len(server.updateRequest.GetFieldDefinitionUpdates()) != 1 ||
		server.updateRequest.GetFieldDefinitionUpdates()[0].GetOperation() != collpb.FieldDefinitionOperation_FIELD_DEFINITION_DELETE ||
		server.updateRequest.GetFieldDefinitionUpdates()[0].GetFieldDefinition().GetKey() != "title" {
		t.Fatalf("field updates = %#v, want delete title", server.updateRequest.GetFieldDefinitionUpdates())
	}

	if err := client.Collections.Delete(context.Background(), "collection-1"); err != nil {
		t.Fatalf("Delete() err = %v", err)
	}
	if server.deleteRequest.GetCollectionId() != "collection-1" {
		t.Fatalf("delete collection id = %q, want collection-1", server.deleteRequest.GetCollectionId())
	}
}

func TestCollectionsUpdateRequiresAtLeastOneChange(t *testing.T) {
	service := &CollectionsService{managementConn: &grpc.ClientConn{}}

	_, err := service.Update(context.Background(), "collection-1")
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("Update() err = %v, want ErrInvalidOption", err)
	}
}

func TestCollectionsResourceMethodsRecordPythonSpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newCollectionsBufconnServer(t)
	defer server.close()

	client := newCollectionsTestClient(t, server)
	defer client.Close()

	if _, err := client.Collections.Create(context.Background(), "docs"); err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if _, err := client.Collections.Update(context.Background(), "collection-1", WithCollectionName("docs-v2")); err != nil {
		t.Fatalf("Update() err = %v", err)
	}
	if err := client.Collections.Delete(context.Background(), "collection-1"); err != nil {
		t.Fatalf("Delete() err = %v", err)
	}

	for _, tt := range []struct {
		spanName string
		attrs    map[string]any
	}{
		{
			spanName: "collections.create_collection",
			attrs: map[string]any{
				"operation.name":  "create_collection",
				"provider.name":   "xai",
				"collection.id":   "collection-created",
				"collection.name": "docs",
			},
		},
		{
			spanName: "collections.update_collection",
			attrs: map[string]any{
				"operation.name":  "update_collection",
				"provider.name":   "xai",
				"collection.id":   "collection-1",
				"collection.name": "docs-v2",
			},
		},
		{
			spanName: "collections.delete_collection",
			attrs: map[string]any{
				"operation.name": "delete_collection",
				"provider.name":  "xai",
				"collection.id":  "collection-1",
			},
		},
	} {
		span := findSpanByName(t, exporter.GetSpans(), tt.spanName)
		attrs := spanAttributes(span)
		for key, want := range tt.attrs {
			if got := attrs[key]; got != want {
				t.Fatalf("%s attribute %s = %#v, want %#v", tt.spanName, key, got, want)
			}
		}
	}
}

func TestCollectionsSearchUsesDocumentsService(t *testing.T) {
	server := newCollectionsBufconnServer(t)
	defer server.close()

	client := newCollectionsTestClient(t, server)
	defer client.Close()

	response, err := client.Collections.Search(
		context.Background(),
		"quarterly revenue",
		[]string{"collection-1", "collection-2"},
		WithCollectionSearchLimit(5),
		WithCollectionSearchInstructions("prefer recent docs"),
		WithCollectionSearchRetrievalMode(SemanticRetrieval()),
	)
	if err != nil {
		t.Fatalf("Search() err = %v", err)
	}
	if len(response.GetMatches()) != 1 || response.GetMatches()[0].GetFileId() != "file-1" {
		t.Fatalf("search response = %#v, want fake match", response)
	}
	req := server.searchRequest
	if req.GetQuery() != "quarterly revenue" {
		t.Fatalf("query = %q, want quarterly revenue", req.GetQuery())
	}
	if got := req.GetSource().GetCollectionIds(); len(got) != 2 || got[0] != "collection-1" || got[1] != "collection-2" {
		t.Fatalf("collection ids = %v, want two ids", got)
	}
	if req.GetLimit() != 5 || req.GetInstructions() != "prefer recent docs" {
		t.Fatalf("search limit/instructions = %d/%q, want mapped values", req.GetLimit(), req.GetInstructions())
	}
	if req.GetSemanticRetrieval() == nil {
		t.Fatalf("semantic retrieval = nil, want semantic mode")
	}
}

func TestCollectionChunkConfigurationRequiresOneStrategy(t *testing.T) {
	service := &CollectionsService{}

	_, err := service.Create(
		context.Background(),
		"docs",
		WithCollectionChunkConfiguration(&ragpb.ChunkConfiguration{}),
	)
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("Create() err = %v, want ErrInvalidOption", err)
	}
}

type collectionsBufconnServer struct {
	collpb.UnimplementedCollectionsServer
	xaipb.UnimplementedDocumentsServer
	xaipb.UnimplementedFilesServer

	listener *bufconn.Listener
	server   *grpc.Server
	target   string

	createRequest *collpb.CreateCollectionRequest
	listRequest   *collpb.ListCollectionsRequest
	getRequest    *collpb.GetCollectionMetadataRequest
	updateRequest *collpb.UpdateCollectionRequest
	deleteRequest *collpb.DeleteCollectionRequest
	searchRequest *xaipb.SearchRequest

	uploadChunks           []*xaipb.UploadFileChunk
	addDocumentRequest     *collpb.AddDocumentToCollectionRequest
	listDocumentsRequest   *collpb.ListDocumentsRequest
	getDocumentRequests    []*collpb.GetDocumentMetadataRequest
	batchGetDocumentsReq   *collpb.BatchGetDocumentsRequest
	removeDocumentRequest  *collpb.RemoveDocumentFromCollectionRequest
	updateDocumentRequest  *collpb.UpdateDocumentRequest
	reindexDocumentRequest *collpb.ReIndexDocumentRequest
	descriptionRequest     *collpb.GenerateCollectionDescriptionRequest
	documentStatuses       []collpb.DocumentStatus
}

func newCollectionsBufconnServer(t *testing.T) *collectionsBufconnServer {
	t.Helper()

	s := &collectionsBufconnServer{
		listener: bufconn.Listen(1024 * 1024),
		target:   "passthrough:///xai-collections-test-bufconn",
	}
	s.server = grpc.NewServer()
	collpb.RegisterCollectionsServer(s.server, s)
	xaipb.RegisterDocumentsServer(s.server, s)
	xaipb.RegisterFilesServer(s.server, s)
	go func() {
		if err := s.server.Serve(s.listener); err != nil {
			t.Errorf("bufconn collections server exited: %v", err)
		}
	}()
	return s
}

func (s *collectionsBufconnServer) close() {
	s.server.Stop()
	_ = s.listener.Close()
}

func (s *collectionsBufconnServer) dialer(ctx context.Context, _ string) (net.Conn, error) {
	return s.listener.DialContext(ctx)
}

func newCollectionsTestClient(t *testing.T, server *collectionsBufconnServer) *Client {
	t.Helper()

	client, err := NewClient(
		WithAPIKey("test-key"),
		WithManagementAPIKey("management-key"),
		WithHost(server.target),
		WithManagementHost(server.target),
		WithInsecure(),
		WithDialOption(grpc.WithContextDialer(server.dialer)),
	)
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	return client
}

func (s *collectionsBufconnServer) CreateCollection(_ context.Context, req *collpb.CreateCollectionRequest) (*collpb.CollectionMetadata, error) {
	s.createRequest = req
	return &collpb.CollectionMetadata{CollectionId: "collection-created", CollectionName: req.GetCollectionName()}, nil
}

func (s *collectionsBufconnServer) ListCollections(_ context.Context, req *collpb.ListCollectionsRequest) (*collpb.ListCollectionsResponse, error) {
	s.listRequest = req
	return &collpb.ListCollectionsResponse{
		Collections:     []*collpb.CollectionMetadata{{CollectionId: "collection-1", CollectionName: "docs"}},
		PaginationToken: stringPtr("after-collections"),
	}, nil
}

func (s *collectionsBufconnServer) GetCollectionMetadata(_ context.Context, req *collpb.GetCollectionMetadataRequest) (*collpb.CollectionMetadata, error) {
	s.getRequest = req
	return &collpb.CollectionMetadata{CollectionId: req.GetCollectionId(), CollectionName: "docs"}, nil
}

func (s *collectionsBufconnServer) UpdateCollection(_ context.Context, req *collpb.UpdateCollectionRequest) (*collpb.CollectionMetadata, error) {
	s.updateRequest = req
	return &collpb.CollectionMetadata{CollectionId: req.GetCollectionId(), CollectionName: req.GetCollectionName()}, nil
}

func (s *collectionsBufconnServer) DeleteCollection(_ context.Context, req *collpb.DeleteCollectionRequest) (*emptypb.Empty, error) {
	s.deleteRequest = req
	return &emptypb.Empty{}, nil
}

func (s *collectionsBufconnServer) Search(_ context.Context, req *xaipb.SearchRequest) (*xaipb.SearchResponse, error) {
	s.searchRequest = req
	return &xaipb.SearchResponse{
		Matches: []*xaipb.SearchMatch{{
			FileId:        "file-1",
			ChunkId:       "chunk-1",
			ChunkContent:  "matching content",
			CollectionIds: []string{"collection-1"},
		}},
	}, nil
}

func TestCollectionsDocumentMethodsMapRequests(t *testing.T) {
	server := newCollectionsBufconnServer(t)
	defer server.close()

	client := newCollectionsTestClient(t, server)
	defer client.Close()

	if err := client.Collections.AddExistingDocument(context.Background(), "collection-1", "file-1", WithDocumentFields(map[string]string{"title": "Spec"})); err != nil {
		t.Fatalf("AddExistingDocument() err = %v", err)
	}
	if server.addDocumentRequest.GetCollectionId() != "collection-1" ||
		server.addDocumentRequest.GetFileId() != "file-1" ||
		server.addDocumentRequest.GetFields()["title"] != "Spec" {
		t.Fatalf("add document request = %#v, want collection/file/fields", server.addDocumentRequest)
	}

	list, err := client.Collections.ListDocuments(
		context.Background(),
		"collection-1",
		WithDocumentLimit(10),
		WithDocumentOrder(OrderDescending),
		WithDocumentSortBy(DocumentSortBySize),
		WithDocumentPaginationToken("doc-page"),
		WithDocumentFilter(`status:DOCUMENT_STATUS_PROCESSED`),
	)
	if err != nil {
		t.Fatalf("ListDocuments() err = %v", err)
	}
	if len(list.GetDocuments()) != 1 || list.GetPaginationToken() != "after-docs" {
		t.Fatalf("list documents response = %#v, want one document page", list)
	}
	if server.listDocumentsRequest.GetCollectionId() != "collection-1" ||
		server.listDocumentsRequest.GetLimit() != 10 ||
		server.listDocumentsRequest.GetOrder() != sharedpb.Ordering_ORDERING_DESCENDING ||
		server.listDocumentsRequest.GetSortBy() != collpb.DocumentsSortBy_DOCUMENTS_SORT_BY_SIZE ||
		server.listDocumentsRequest.GetPaginationToken() != "doc-page" ||
		server.listDocumentsRequest.GetFilter() != `status:DOCUMENT_STATUS_PROCESSED` {
		t.Fatalf("list documents request = %#v, want mapped options", server.listDocumentsRequest)
	}

	got, err := client.Collections.GetDocument(context.Background(), "collection-1", "file-1")
	if err != nil {
		t.Fatalf("GetDocument() err = %v", err)
	}
	if got.GetFileMetadata().GetFileId() != "file-1" {
		t.Fatalf("get document file id = %q, want file-1", got.GetFileMetadata().GetFileId())
	}

	batch, err := client.Collections.BatchGetDocuments(context.Background(), "collection-1", []string{"file-1", "file-2"})
	if err != nil {
		t.Fatalf("BatchGetDocuments() err = %v", err)
	}
	if len(batch.GetDocuments()) != 2 || len(server.batchGetDocumentsReq.GetFileIds()) != 2 {
		t.Fatalf("batch documents response/request = %#v/%#v, want two documents", batch, server.batchGetDocumentsReq)
	}

	if err := client.Collections.RemoveDocument(context.Background(), "collection-1", "file-1"); err != nil {
		t.Fatalf("RemoveDocument() err = %v", err)
	}
	if server.removeDocumentRequest.GetCollectionId() != "collection-1" || server.removeDocumentRequest.GetFileId() != "file-1" {
		t.Fatalf("remove request = %#v, want collection/file", server.removeDocumentRequest)
	}

	updated, err := client.Collections.UpdateDocument(
		context.Background(),
		"collection-1",
		"file-1",
		WithDocumentName("renamed.txt"),
		WithDocumentData([]byte("new body")),
		WithDocumentContentType("text/plain"),
		WithDocumentFields(map[string]string{"title": "Updated"}),
	)
	if err != nil {
		t.Fatalf("UpdateDocument() err = %v", err)
	}
	if updated.GetFileMetadata().GetName() != "renamed.txt" {
		t.Fatalf("updated document name = %q, want renamed.txt", updated.GetFileMetadata().GetName())
	}
	if server.updateDocumentRequest.GetName() != "renamed.txt" ||
		string(server.updateDocumentRequest.GetData()) != "new body" ||
		server.updateDocumentRequest.GetContentType() != "text/plain" ||
		server.updateDocumentRequest.GetFields()["title"] != "Updated" {
		t.Fatalf("update document request = %#v, want mapped values", server.updateDocumentRequest)
	}

	if err := client.Collections.ReindexDocument(context.Background(), "collection-1", "file-1"); err != nil {
		t.Fatalf("ReindexDocument() err = %v", err)
	}
	if server.reindexDocumentRequest.GetCollectionId() != "collection-1" || server.reindexDocumentRequest.GetFileId() != "file-1" {
		t.Fatalf("reindex request = %#v, want collection/file", server.reindexDocumentRequest)
	}

	description, err := client.Collections.GenerateDescription(context.Background(), "collection-1")
	if err != nil {
		t.Fatalf("GenerateDescription() err = %v", err)
	}
	if description != "Generated collection summary" || server.descriptionRequest.GetCollectionId() != "collection-1" {
		t.Fatalf("description/request = %q/%#v, want generated summary", description, server.descriptionRequest)
	}
}

func TestCollectionsDocumentMethodsRecordPythonSpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newCollectionsBufconnServer(t)
	defer server.close()

	client := newCollectionsTestClient(t, server)
	defer client.Close()

	if _, err := client.Collections.UploadDocument(context.Background(), "collection-1", FileBytes("doc.txt", []byte("hello"))); err != nil {
		t.Fatalf("UploadDocument() err = %v", err)
	}
	if err := client.Collections.AddExistingDocument(context.Background(), "collection-1", "file-1"); err != nil {
		t.Fatalf("AddExistingDocument() err = %v", err)
	}
	if err := client.Collections.RemoveDocument(context.Background(), "collection-1", "file-1"); err != nil {
		t.Fatalf("RemoveDocument() err = %v", err)
	}
	if _, err := client.Collections.UpdateDocument(context.Background(), "collection-1", "file-1", WithDocumentName("renamed.txt")); err != nil {
		t.Fatalf("UpdateDocument() err = %v", err)
	}
	if err := client.Collections.ReindexDocument(context.Background(), "collection-1", "file-1"); err != nil {
		t.Fatalf("ReindexDocument() err = %v", err)
	}
	if _, err := client.Collections.GenerateDescription(context.Background(), "collection-1"); err != nil {
		t.Fatalf("GenerateDescription() err = %v", err)
	}
	for _, span := range exporter.GetSpans() {
		if span.Name == "file.upload" {
			t.Fatalf("UploadDocument() emitted file.upload span; want only collections.upload_document resource span")
		}
	}

	for _, tt := range []struct {
		spanName string
		attrs    map[string]any
	}{
		{
			spanName: "collections.upload_document",
			attrs: map[string]any{
				"operation.name": "upload_document",
				"provider.name":  "xai",
				"file.id":        "uploaded-file",
				"file.name":      "doc.txt",
			},
		},
		{
			spanName: "collections.add_existing_document",
			attrs: map[string]any{
				"operation.name": "add_existing_document",
				"provider.name":  "xai",
				"collection.id":  "collection-1",
				"file.id":        "file-1",
			},
		},
		{
			spanName: "collections.remove_document",
			attrs: map[string]any{
				"operation.name": "remove_document",
				"provider.name":  "xai",
				"collection.id":  "collection-1",
				"file.id":        "file-1",
			},
		},
		{
			spanName: "collections.update_document",
			attrs: map[string]any{
				"operation.name": "update_document",
				"provider.name":  "xai",
				"document.id":    "file-1",
				"document.name":  "renamed.txt",
			},
		},
		{
			spanName: "collections.reindex_document",
			attrs: map[string]any{
				"operation.name": "reindex_document",
				"provider.name":  "xai",
				"collection.id":  "collection-1",
				"file.id":        "file-1",
			},
		},
		{
			spanName: "collections.generate_collection_description",
			attrs: map[string]any{
				"operation.name": "generate_collection_description",
				"provider.name":  "xai",
				"collection.id":  "collection-1",
			},
		},
	} {
		span := findSpanByName(t, exporter.GetSpans(), tt.spanName)
		attrs := spanAttributes(span)
		for key, want := range tt.attrs {
			if got := attrs[key]; got != want {
				t.Fatalf("%s attribute %s = %#v, want %#v", tt.spanName, key, got, want)
			}
		}
	}
}

func TestCollectionsUploadDocumentUploadsAttachesAndReturnsMetadata(t *testing.T) {
	server := newCollectionsBufconnServer(t)
	defer server.close()

	client := newCollectionsTestClient(t, server)
	defer client.Close()

	doc, err := client.Collections.UploadDocument(
		context.Background(),
		"collection-1",
		FileBytes("doc.txt", []byte("hello")),
		WithDocumentFields(map[string]string{"title": "Doc"}),
	)
	if err != nil {
		t.Fatalf("UploadDocument() err = %v", err)
	}
	if doc.GetFileMetadata().GetFileId() != "uploaded-file" {
		t.Fatalf("uploaded document file id = %q, want uploaded-file", doc.GetFileMetadata().GetFileId())
	}
	if len(server.uploadChunks) != 2 ||
		server.uploadChunks[0].GetInit().GetName() != "doc.txt" ||
		string(server.uploadChunks[1].GetData()) != "hello" {
		t.Fatalf("upload chunks = %#v, want init and data", server.uploadChunks)
	}
	if server.addDocumentRequest.GetCollectionId() != "collection-1" ||
		server.addDocumentRequest.GetFileId() != "uploaded-file" ||
		server.addDocumentRequest.GetFields()["title"] != "Doc" {
		t.Fatalf("add document request = %#v, want uploaded file attached", server.addDocumentRequest)
	}
	if len(server.getDocumentRequests) != 1 || server.getDocumentRequests[0].GetFileId() != "uploaded-file" {
		t.Fatalf("get document requests = %#v, want uploaded file metadata lookup", server.getDocumentRequests)
	}
}

func TestCollectionsUploadDocumentWaitsForIndexing(t *testing.T) {
	server := newCollectionsBufconnServer(t)
	server.documentStatuses = []collpb.DocumentStatus{
		collpb.DocumentStatus_DOCUMENT_STATUS_PROCESSING,
		collpb.DocumentStatus_DOCUMENT_STATUS_EMBEDDING,
		collpb.DocumentStatus_DOCUMENT_STATUS_PROCESSED,
	}
	defer server.close()

	client := newCollectionsTestClient(t, server)
	defer client.Close()

	doc, err := client.Collections.UploadDocument(
		context.Background(),
		"collection-1",
		FileBytes("doc.txt", []byte("hello")),
		WithDocumentWaitForIndexing(WithPollInterval(time.Millisecond), WithPollTimeout(time.Second)),
	)
	if err != nil {
		t.Fatalf("UploadDocument(wait) err = %v", err)
	}
	if doc.GetStatus() != collpb.DocumentStatus_DOCUMENT_STATUS_PROCESSED {
		t.Fatalf("document status = %v, want processed", doc.GetStatus())
	}
	if len(server.getDocumentRequests) != 3 {
		t.Fatalf("get document requests len = %d, want 3 polling attempts", len(server.getDocumentRequests))
	}
}

func TestCollectionsUploadDocumentWaitReturnsFailedStatus(t *testing.T) {
	server := newCollectionsBufconnServer(t)
	server.documentStatuses = []collpb.DocumentStatus{collpb.DocumentStatus_DOCUMENT_STATUS_FAILED}
	defer server.close()

	client := newCollectionsTestClient(t, server)
	defer client.Close()

	_, err := client.Collections.UploadDocument(
		context.Background(),
		"collection-1",
		FileBytes("doc.txt", []byte("hello")),
		WithDocumentWaitForIndexing(WithPollInterval(time.Millisecond), WithPollTimeout(time.Second)),
	)
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("UploadDocument(wait failed) err = %v, want ErrInvalidOption", err)
	}
}

func TestCollectionsWaitForIndexingRespectsContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		time.Sleep(time.Millisecond)
		cancel()
	}()

	_, err := (&CollectionsService{}).waitForIndexing(
		ctx,
		processingDocumentGetter{},
		"collection-1",
		"file-1",
		pollConfig{timeout: time.Second, interval: 10 * time.Millisecond},
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("waitForIndexing() err = %v, want context canceled", err)
	}
}

type processingDocumentGetter struct{}

func (processingDocumentGetter) GetDocumentMetadata(context.Context, *collpb.GetDocumentMetadataRequest, ...grpc.CallOption) (*collpb.DocumentMetadata, error) {
	return newTestDocument("file-1", "doc.txt", collpb.DocumentStatus_DOCUMENT_STATUS_PROCESSING), nil
}

func (s *collectionsBufconnServer) UploadFile(stream grpc.ClientStreamingServer[xaipb.UploadFileChunk, xaipb.File]) error {
	for {
		chunk, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return stream.SendAndClose(&xaipb.File{Id: "uploaded-file", Filename: "doc.txt"})
		}
		if err != nil {
			return err
		}
		s.uploadChunks = append(s.uploadChunks, chunk)
	}
}

func (s *collectionsBufconnServer) AddDocumentToCollection(_ context.Context, req *collpb.AddDocumentToCollectionRequest) (*emptypb.Empty, error) {
	s.addDocumentRequest = req
	return &emptypb.Empty{}, nil
}

func (s *collectionsBufconnServer) ListDocuments(_ context.Context, req *collpb.ListDocumentsRequest) (*collpb.ListDocumentsResponse, error) {
	s.listDocumentsRequest = req
	return &collpb.ListDocumentsResponse{
		Documents:       []*collpb.DocumentMetadata{newTestDocument("file-1", "doc.txt", collpb.DocumentStatus_DOCUMENT_STATUS_PROCESSED)},
		PaginationToken: stringPtr("after-docs"),
	}, nil
}

func (s *collectionsBufconnServer) GetDocumentMetadata(_ context.Context, req *collpb.GetDocumentMetadataRequest) (*collpb.DocumentMetadata, error) {
	s.getDocumentRequests = append(s.getDocumentRequests, req)
	status := collpb.DocumentStatus_DOCUMENT_STATUS_PROCESSED
	if len(s.documentStatuses) > 0 {
		status = s.documentStatuses[0]
		if len(s.documentStatuses) > 1 {
			s.documentStatuses = s.documentStatuses[1:]
		}
	}
	doc := newTestDocument(req.GetFileId(), "doc.txt", status)
	if status == collpb.DocumentStatus_DOCUMENT_STATUS_FAILED {
		doc.ErrorMessage = stringPtr("indexing failed")
	}
	return doc, nil
}

func (s *collectionsBufconnServer) BatchGetDocuments(_ context.Context, req *collpb.BatchGetDocumentsRequest) (*collpb.BatchGetDocumentsResponse, error) {
	s.batchGetDocumentsReq = req
	docs := make([]*collpb.DocumentMetadata, 0, len(req.GetFileIds()))
	for _, fileID := range req.GetFileIds() {
		docs = append(docs, newTestDocument(fileID, fileID+".txt", collpb.DocumentStatus_DOCUMENT_STATUS_PROCESSED))
	}
	return &collpb.BatchGetDocumentsResponse{Documents: docs}, nil
}

func (s *collectionsBufconnServer) RemoveDocumentFromCollection(_ context.Context, req *collpb.RemoveDocumentFromCollectionRequest) (*emptypb.Empty, error) {
	s.removeDocumentRequest = req
	return &emptypb.Empty{}, nil
}

func (s *collectionsBufconnServer) UpdateDocument(_ context.Context, req *collpb.UpdateDocumentRequest) (*collpb.DocumentMetadata, error) {
	s.updateDocumentRequest = req
	return &collpb.DocumentMetadata{
		FileMetadata: &collpb.FileMetadata{FileId: req.GetFileId(), Name: req.GetName()},
		Fields:       req.GetFields(),
		Status:       collpb.DocumentStatus_DOCUMENT_STATUS_PROCESSING,
	}, nil
}

func (s *collectionsBufconnServer) ReIndexDocument(_ context.Context, req *collpb.ReIndexDocumentRequest) (*emptypb.Empty, error) {
	s.reindexDocumentRequest = req
	return &emptypb.Empty{}, nil
}

func (s *collectionsBufconnServer) GenerateCollectionDescription(_ context.Context, req *collpb.GenerateCollectionDescriptionRequest) (*collpb.GenerateCollectionDescriptionResponse, error) {
	s.descriptionRequest = req
	return &collpb.GenerateCollectionDescriptionResponse{CollectionDescription: "Generated collection summary"}, nil
}

func newTestDocument(fileID, name string, status collpb.DocumentStatus) *collpb.DocumentMetadata {
	return &collpb.DocumentMetadata{
		FileMetadata: &collpb.FileMetadata{FileId: fileID, Name: name},
		Status:       status,
	}
}
