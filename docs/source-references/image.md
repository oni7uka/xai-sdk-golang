# Image Source References

This file records the official Python SDK sources used before implementing Go SDK image generation.

## Python Source

- `.tmp/xai-sdk-python/src/xai_sdk/image.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/image.py`
- `.tmp/xai-sdk-python/src/xai_sdk/aio/image.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/image_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/image_pb2_grpc.py`

## Observed Python Behavior

- `BaseClient` constructs an `image_pb2_grpc.ImageStub`.
- `_make_generate_request(...)` defaults `image_format` to `"url"` and `n` to `1`.
- `image_url` and `image_file_id` are mutually exclusive.
- Any single image input is mutually exclusive with `image_urls` or `image_file_ids`.
- `image_urls` and `image_file_ids` may be supplied together; file IDs are appended before URLs.
- All reference images use `ImageDetail.DETAIL_AUTO`.
- `prepare(...)` returns `batch_pb2.BatchRequest(image_request=request, batch_request_id=batch_request_id or "")`.
- `sample(...)` calls `GenerateImage(request)` and wraps index `0`.
- `sample_batch(..., n)` calls `GenerateImage(request)` with `n` and wraps the same response proto at each requested index.
- `sample(...)` and `sample_batch(...)` create `image.sample {model}` and `image.sample_batch {model}` client spans with attributes from `_make_span_request_attributes` and `_make_span_response_attributes`.
- `BaseImageResponse` exposes `model`, `usage`, `cost_usd`, deprecated empty `prompt`, `respect_moderation`, `url`, `base64`, `file_output`, `storage_error`, `public_url`, and `public_url_error`.
- `ImageResponse.image` decodes `base64,` data directly, otherwise downloads URL responses with `User-Agent: XaiSdk/<version>` and a 5 second timeout.
- Missing URL or base64 values raise different errors when moderation failed versus when the response format did not include that representation.

## Go Adaptation

- `ImageService.Prepare`, `Sample`, and deprecated `SampleBatch` mirror Python resource methods while using `context.Context` for RPC and URL fetches.
- Image options are functional options named `ImageRequestOption` to avoid colliding with the existing chat content helper `Image(...)`.
- Public image format, aspect ratio, and resolution constants are aliases of generated protobuf enums.
- `WithImageURL`, `WithImageFileID`, `WithImageURLs`, and `WithImageFileIDs` preserve Python mutual exclusion rules and multi-reference ordering.
- `WithImageStorageOptions` accepts raw generated storage options, and `ImageStorage`, `WithStorageExpiresAfter`, and `WithPublicURL` provide typed helpers for the Python storage options shape.
- `ImageResponse` exposes Go-style accessors with `(value, error)` for URL and base64 values and `Raw()` for protobuf access.
- `Image(ctx)` decodes base64 responses or fetches URL responses using the Python SDK user-agent format and timeout.
- `Image.Sample` and `Image.SampleBatch` create Python-style GenAI spans while preserving the shared sensitive-attribute environment switch.

## Verification

```powershell
$root=(Resolve-Path .).Path; $env:GOMODCACHE=Join-Path $root '.tools\gomodcache'; $env:GOCACHE=Join-Path $root '.tools\gocache'; & '.\.tools\go\go\bin\go.exe' test -count=1 ./...
```

The Go tests cover image request mapping, input exclusivity, batch request mapping, fake gRPC sampling, Python-style telemetry span attributes, sensitive telemetry filtering, sample batch index wrapping, base64 decoding, and URL retrieval.
