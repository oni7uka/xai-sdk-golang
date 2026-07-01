# Collections Source References

This file records the official Python SDK sources used before implementing Go SDK collection management and search support.

## Python Source

- `.tmp/xai-sdk-python/src/xai_sdk/collections.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/collections.py`
- `.tmp/xai-sdk-python/src/xai_sdk/aio/collections.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/collections_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/collections_pb2_grpc.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/documents_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/documents_pb2_grpc.py`

## Observed Python Behavior

- `BaseClient` stores `DocumentsStub` and `FilesStub` from the API channel and lazily creates `CollectionsStub` from the management API channel.
- Accessing `_collections_stub` without a management API channel raises `ValueError("Please provide a management API key.")`.
- `create(...)` converts local field, chunk, model, metric, and description inputs before calling `CreateCollection`.
- `update(...)` raises `ValueError` when none of `name`, `chunk_configuration`, `field_definitions`, or `description` is provided.
- Chunk configuration must specify exactly one of chars, tokens, or bytes configuration.
- Collection field definition updates support add and delete operations.
- `list(...)` maps optional `limit`, `order`, `sort_by`, `pagination_token`, and `filter`.
- Ordering strings map `"asc"` to ascending and `"desc"` to descending.
- Collection sorting strings map `"name"` and `"age"`.
- `get`, `delete`, and `update` directly map to the corresponding collection protobuf requests.
- `search(query, collection_ids, ...)` uses `DocumentsStub.Search` on the API channel, not the management channel.
- Search retrieval mode supports hybrid, semantic, and keyword variants as protobuf oneof values.
- `upload_document(...)` uploads raw bytes through `FilesStub.UploadFile`, then calls `AddDocumentToCollection`.
- `upload_document(..., wait_for_indexing=True)` polls `get_document` until the document is processed, failed, unknown, or timed out.
- Indexing wait treats `PROCESSING`, `CHUNKED`, `EMBEDDING`, and `WRITING` as in-progress statuses.
- `add_existing_document`, `list_documents`, `get_document`, `batch_get_documents`, `remove_document`, `update_document`, `reindex_document`, and `generate_description` directly map to collection protobuf requests.
- Python creates resource spans for `create`, `update`, `delete`, `upload_document`, `add_existing_document`, `remove_document`, `update_document`, `reindex_document`, and `generate_description`.
- Python does not create separate collection resource spans for `list`, `get`, `search`, `list_documents`, `get_document`, or `batch_get_documents`.
- Collection telemetry spans use names such as `collections.create_collection`, `collections.upload_document`, and `collections.generate_collection_description`, with `operation.name` and `provider.name = xai`.
- Collection telemetry records collection, file, and document IDs/names directly; the official Python collections implementation does not call the sensitive telemetry attribute guard in these methods.

## Go Adaptation

- `CollectionsService` checks `managementConn` before collection-management RPCs and returns `ErrManagementKeyRequired`.
- Local create/update option validation runs before the management-channel check where Python performs conversion before touching `_collections_stub`.
- Collection methods use Go-style names: `Create`, `List`, `Get`, `Update`, `Delete`, and `Search`.
- Optional Python arguments are represented by functional options such as `WithCollectionModelName`, `WithCollectionDescription`, `WithCollectionLimit`, and `WithCollectionSearchLimit`.
- String literal enums from Python are exposed as typed aliases: `OrderAscending`, `OrderDescending`, `CollectionSortByName`, `CollectionSortByAge`, and HNSW metric constants.
- Python dictionaries for field definitions and chunk configuration are represented by typed helpers such as `CollectionField`, `AddCollectionField`, `DeleteCollectionField`, `ChunkByTokens`, `ChunkByChars`, and `ChunkByBytes`.
- `Search` uses `xaipb.DocumentsClient` and returns the raw generated `SearchResponse`, matching Python's raw protobuf return.
- `UploadDocument(ctx, collectionID, source, ...)` accepts the existing Go `FileSource` helpers instead of Python's `(name, data)` pair.
- `WithDocumentWaitForIndexing` uses Go `context.Context` plus `PollOption`; defaults mirror Python's 10 second poll interval and 2 minute timeout.
- Document indexing failure returns an error matching `ErrInvalidOption`; polling timeout returns `ErrPollingExpired`; context cancellation returns the context error.
- Collection and document mutating methods create Python-style resource spans for the same methods as Python. `UploadDocument` uses `collections.upload_document` for the file upload phase instead of routing through the public `Files.Upload` `file.upload` span.

## Implemented In This Pass

- Management channel enforcement.
- Collection create, list, get, update, delete.
- Collection search request mapping.
- Document upload, add existing document, list/get/batch-get/remove/update/reindex document, and generate description.
- Indexing wait/polling with context cancellation.
- Field definition helpers.
- Chunk configuration helpers.
- Collection and document sorting and ordering helpers.
- Python-style Collections telemetry resource spans.

## Verification

```powershell
$root=(Resolve-Path .).Path; $env:GOMODCACHE=Join-Path $root '.tools\gomodcache'; $env:GOCACHE=Join-Path $root '.tools\gocache'; & '.\.tools\go\go\bin\go.exe' test -count=1 ./...
```

The Go tests cover missing management key behavior, create/list/get/update/delete request mapping, chunk validation, field definition helpers, documents-service search mapping, document method request mapping, upload-and-attach behavior, indexing wait success/failure, context cancellation, and Python-style Collections telemetry span attributes.
