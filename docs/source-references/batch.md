# Batch Source References

This file records the official Python SDK sources used before implementing Go SDK batch support.

## Python Source

- `.tmp/xai-sdk-python/src/xai_sdk/batch.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/batch.py`
- `.tmp/xai-sdk-python/src/xai_sdk/aio/batch.py`
- `.tmp/xai-sdk-python/src/xai_sdk/chat.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/image.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/batch_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/batch_pb2_grpc.py`

## Observed Python Behavior

- `BaseClient` constructs a `batch_pb2_grpc.BatchMgmtStub`.
- `create(batch_name, input_file_id=None)` maps to `CreateBatchRequest(name=..., input_file_id=...)`.
- `add(batch_id, batch_requests)` accepts raw `batch_pb2.BatchRequest` objects or `BaseChat` instances.
- When adding a chat object, Python wraps `chat.proto` as `BatchRequest(completion_request=..., batch_request_id=chat._batch_request_id)`.
- Unsupported `add` input types raise `ValueError`.
- `get(batch_id)` maps to `GetBatchRequest`.
- `cancel(batch_id)` maps to `CancelBatchRequest`.
- `list(limit=None, pagination_token=None)` maps to `ListBatchesRequest`.
- `list_batch_requests(batch_id, limit=None, pagination_token=None)` maps to `ListBatchRequestMetadataRequest`.
- `list_batch_results(batch_id, limit=None, pagination_token=None)` maps to `ListBatchResultsRequest` and wraps the proto response.
- `ListBatchResultsResponse.results` wraps every raw result.
- `ListBatchResultsResponse.succeeded` returns results whose `error.code == 0`.
- `ListBatchResultsResponse.failed` returns results whose `error.code != 0`.
- `BatchResult.response`, `image_response`, and `video_response` wrap the corresponding result payload using the existing chat, image, and video response decorators.
- `BatchResult.has_error`, `is_success`, and `error_message` are computed from the embedded `google.rpc.Status`.
- `client.image.prepare(...)` returns `BatchRequest(image_request=..., batch_request_id=batch_request_id or "")`.

## Go Adaptation

- `BatchService` uses `xaipb.BatchMgmtClient`, mirroring Python's `BatchMgmtStub`.
- Methods accept `context.Context` and return `(value, error)` where Python raises gRPC exceptions.
- `Create(ctx, name, WithBatchInputFileID(...))` mirrors Python's optional `input_file_id`.
- `Add(ctx, batchID, requests ...any)` accepts `*xaipb.BatchRequest`, `xaipb.BatchRequest`, `*Chat`, and `Chat`, then returns an error for unsupported inputs.
- `AddRaw(ctx, batchID, requests...)` is a typed convenience for callers that already have raw prepared requests.
- Chat batch wrapping clones the chat proto and preserves the chat `BatchRequestID`.
- List options use `WithBatchLimit` and `WithBatchPaginationToken`; request metadata listing also accepts `WithBatchRequestStatus` for the generated proto filter.
- `ListResults` returns `*ListBatchResultsResponse` with `Results`, `Succeeded`, `Failed`, `PaginationToken`, and `Raw` methods.
- `BatchResult` exposes `Response`, `ImageResponse`, `VideoResponse`, `HasError`, `IsSuccess`, `ErrorMessage`, `BatchRequestID`, and `Raw`.

## Verification

```powershell
$root=(Resolve-Path .).Path; $env:GOMODCACHE=Join-Path $root '.tools\gomodcache'; $env:GOCACHE=Join-Path $root '.tools\gocache'; & '.\.tools\go\go\bin\go.exe' test -count=1 ./...
```

The Go tests cover create/get/cancel/list request mapping, adding raw and chat requests, request metadata pagination/status filtering, batch result success/failure wrappers, and nil request validation.
