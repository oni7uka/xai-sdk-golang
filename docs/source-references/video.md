# Video Source References

This file records the official Python SDK sources used before implementing Go SDK video generation and extension.

## Python Source

- `.tmp/xai-sdk-python/src/xai_sdk/video.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/video.py`
- `.tmp/xai-sdk-python/src/xai_sdk/aio/video.py`
- `.tmp/xai-sdk-python/src/xai_sdk/poll_timer.py`
- `.tmp/xai-sdk-python/src/xai_sdk/types/video.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/video_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/video_pb2_grpc.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/deferred_pb2.py`

## Observed Python Behavior

- `BaseClient` constructs a `video_pb2_grpc.VideoStub`.
- `_make_generate_request(...)` maps prompt, model, optional image URL/file ID, optional video URL/file ID, duration, aspect ratio, resolution, reference images, and storage options.
- `image_url` and `image_file_id` are mutually exclusive.
- `video_url` and `video_file_id` are mutually exclusive.
- Reference image URL and file-ID lists may be supplied together; file IDs are appended before URLs.
- All image references use `ImageDetail.DETAIL_AUTO`.
- `_make_extend_request(...)` requires exactly one video input source family: `video_url` or `video_file_id`.
- `prepare(...)` returns `batch_pb2.BatchRequest(video_request=request, batch_request_id=batch_request_id or "")`.
- `prepare_extension(...)` returns `batch_pb2.BatchRequest(video_extension_request=request, batch_request_id=batch_request_id or "")`.
- `start(...)` calls `GenerateVideo(request)` and returns `StartDeferredResponse`.
- `get(request_id)` calls `GetDeferredVideo(GetDeferredVideoRequest(request_id=...))`.
- `generate(...)` starts generation, polls `GetDeferredVideo`, returns on `DONE` with a response, errors on `EXPIRED`, sleeps on `PENDING`, raises `VideoGenerationError` on `FAILED`, and continues polling unknown statuses after warning.
- `start(...)` and `generate(...)` create `video.start {model}` and `video.generate {model}` client spans with attributes from `_make_span_request_attributes`; `generate(...)` sets response attributes from `_make_span_response_attributes` when polling completes.
- `extend(...)` mirrors `generate(...)` but starts with `ExtendVideo(request)`.
- `extend_start(...)` and `extend(...)` create `video.extend_start {model}` and `video.extend {model}` client spans with attributes from `_make_extend_span_request_attributes`; `extend(...)` sets response attributes from `_make_extend_span_response_attributes` when polling completes.
- Polling defaults to a 10 minute timeout and 1 second interval.
- `VideoResponse` exposes model, usage, cost, moderation, URL, duration, file output, storage error, public URL, and public URL error.

## Go Adaptation

- `VideoService.Prepare`, `PrepareExtension`, `Start`, `Get`, `Generate`, `ExtendStart`, and `Extend` mirror Python resource methods while accepting `context.Context` for RPC and polling cancellation.
- `VideoOption` functional options map to the Python keyword parameters and keep request construction explicit.
- Public video aspect ratio and resolution constants are aliases of generated protobuf enums.
- `WithVideoURL` and `WithVideoFileID` are shared by generation/editing and extension flows; extension rejects generation-only options.
- `WithVideoPollTimeout` and `WithVideoPollInterval` model Python's `timeout` and `interval` keyword arguments inside the Go variadic option shape.
- `VideoGenerationError` carries the API error code and message and matches `ErrVideoGenerationFailed` via `errors.Is`.
- `Generate` and `Extend` return `ErrPollingExpired` for expired or timed-out deferred requests and respect `context.Context` while waiting between polls.
- Unknown deferred statuses are treated like Python: continue polling until a later terminal state or timeout.
- `Start`, `Generate`, `ExtendStart`, and `Extend` create Python-style GenAI spans while preserving the shared sensitive-attribute environment switch.
- `VideoResponse` exposes Go-style accessors and `Raw()` for protobuf access.

## Verification

```powershell
$root=(Resolve-Path .).Path; $env:GOMODCACHE=Join-Path $root '.tools\gomodcache'; $env:GOCACHE=Join-Path $root '.tools\gocache'; & '.\.tools\go\go\bin\go.exe' test -count=1 ./...
```

The Go tests cover generation request mapping, extension request mapping, input exclusivity, start/get RPC behavior, Python-style telemetry span attributes, sensitive telemetry filtering, polling success, pending, expired, failed, unknown status, context cancellation, response accessors, and extension polling.
