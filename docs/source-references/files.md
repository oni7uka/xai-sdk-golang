# Files Source References

This file records the official Python SDK sources used before implementing Go SDK file upload and retrieval.

## Python Source

- `.tmp/xai-sdk-python/src/xai_sdk/files.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/files.py`
- `.tmp/xai-sdk-python/src/xai_sdk/aio/files.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/files_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/files_pb2_grpc.py`

## Observed Python Behavior

- `BaseClient` constructs a `files_pb2_grpc.FilesStub`.
- Upload chunks use `_CHUNK_SIZE = 3 << 20` bytes.
- Upload sends an initial `UploadFileChunk(init=UploadFileInit(name=..., expires_after=...))`, followed by zero or more `data` chunks.
- Upload accepts path strings, bytes/bytearray with a required filename, or file-like binary objects with a filename argument or `.name` attribute.
- Path uploads stream from disk and use `os.path.basename(file_path)` as the filename.
- File-like uploads try `tell/seek` to determine total size, but still support non-seekable readers.
- Progress is invoked after each data chunk is yielded/sent, with cumulative bytes and total bytes when possible.
- `batch_upload(...)` uploads path/file-object inputs concurrently, defaults to batch size 50, returns per-index success or exception, and calls a per-file completion callback.
- `list(...)` maps optional `limit`, `order`, `sort_by`, `pagination_token`, and non-empty `filter`.
- `order` maps `"asc"` to ascending and `"desc"` to descending, defaulting to ascending.
- `sort_by` maps `"created_at"`, `"filename"`, and `"size"`, defaulting to created_at.
- `get`, `delete`, `content`, `create_public_url`, and `revoke_public_url` directly map to their corresponding protobuf requests.
- `content(file_id)` collects all streamed content chunks into a single byte buffer.
- Public URL expiry accepts seconds or `datetime.timedelta`.
- `upload(...)` creates a client span named `file.upload` with `operation.name = upload_file` and `provider.name = xai`; when sensitive telemetry attributes are enabled, it records `file.id` and `file.name` from the response.
- `batch_upload(...)` does not create its own batch span; it calls `upload(...)` for each file, so each successful or failed upload is represented by an individual `file.upload` span.
- `delete(...)` creates a client span named `file.delete` with `operation.name = delete` and `provider.name = xai`; when sensitive telemetry attributes are enabled, it records `file.id` from the response.
- `list`, `get`, `content`, `create_public_url`, and `revoke_public_url` do not create Python resource spans beyond the generic RPC instrumentation layer.

## Go Adaptation

- `FilesService.Upload(ctx, source, options...)` uses explicit `FilePath`, `FileBytes`, and `FileReader` sources instead of Python's runtime union.
- `FileBytes` copies input bytes so callers can mutate their slice after constructing the source.
- `WithFileExpiresAfter` and `WithFileExpiresAfterSeconds` mirror Python's `expires_after` argument.
- `WithFileProgress(func(uploaded, total int64))` preserves the cumulative progress form; unknown totals are reported as `0`.
- `BatchUpload(ctx, []FileSource, options...)` preserves Python's partial failure behavior via `[]BatchUploadResult`.
- `WithBatchUploadSize` and `WithBatchUploadComplete` mirror Python's `batch_size` and `on_file_complete` concepts.
- List options use protobuf enum aliases rather than string literals, following existing Go SDK enum style.
- `Content(ctx, fileID)` consumes the server stream and returns the full byte slice, matching Python convenience behavior.
- `CreatePublicURL` and `RevokePublicURL` use the same protobuf request/response types as Python.
- `Upload` and `Delete` create Python-style `file.upload` and `file.delete` resource spans, preserving Python's sensitive-attribute guard for file identifiers and names.

## Verification

```powershell
$root=(Resolve-Path .).Path; $env:GOMODCACHE=Join-Path $root '.tools\gomodcache'; $env:GOCACHE=Join-Path $root '.tools\gocache'; & '.\.tools\go\go\bin\go.exe' test -count=1 ./...
```

The Go tests cover upload from bytes, path, and reader sources; empty files; exact-boundary and multi-chunk splitting; progress callbacks; batch partial failures; list/get/delete/content/public URL request mapping; streamed content assembly; and Python-style Files telemetry spans with sensitive attribute filtering.
