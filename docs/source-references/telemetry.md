# Telemetry Source References

This file records the official Python SDK sources used before implementing Go SDK telemetry support.

## Python Source

- `.tmp/xai-sdk-python/src/xai_sdk/telemetry/config.py`
- `.tmp/xai-sdk-python/src/xai_sdk/telemetry/__init__.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/auth.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/models.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/tokenizer.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/batch.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/chat.py`
- `.tmp/xai-sdk-python/src/xai_sdk/chat.py`
- `.tmp/xai-sdk-python/src/xai_sdk/image.py`
- `.tmp/xai-sdk-python/src/xai_sdk/video.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/files.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/collections.py`

## Observed Python Behavior

- `Telemetry(provider=None)` creates an OpenTelemetry `TracerProvider` with `service.name = "xai-sdk"` and `service.version = xai_sdk_version` when no provider is supplied.
- The default Python provider is installed globally through `otel_trace.set_tracer_provider`.
- A caller-supplied provider is used directly and does not replace the global OpenTelemetry provider.
- `setup_console_exporter(...)` registers a simple console span processor.
- `setup_otlp_exporter(...)` selects gRPC or HTTP/protobuf OTLP exporter based on `OTEL_EXPORTER_OTLP_PROTOCOL`, defaulting to `http/protobuf`; unsupported protocols raise `ValueError`.
- `get_tracer(name)` returns a no-op tracer when `XAI_SDK_DISABLE_TRACING` is set to `"1"` or `"true"`.
- `should_disable_sensitive_attributes()` returns true when `XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES` is set to `"1"` or `"true"`.
- Resource methods start client spans. For example, sync auth uses span name `get_api_key_info` with `SpanKind.CLIENT`.
- Models resource spans are named `list_language_models`, `get_language_model {name}`, `list_embedding_models`, `get_embedding_model {name}`, `list_image_generation_models`, and `get_image_generation_model {name}`; get methods set `gen_ai.request.model`.
- Tokenize resource spans are named `tokenize_text {model}` and set `gen_ai.request.model`.
- The official Python batch sync client does not create resource-level telemetry spans; it only calls the batch gRPC stub methods.
- Chat, image, video, files, and collections add richer request/response attributes. Sensitive prompt, completion, file, and media attributes are omitted when the sensitive-attribute environment variable is enabled.

## Go Adaptation

- `SetupTelemetry(ctx, options...)` creates an OpenTelemetry tracer provider and returns a Go-style shutdown function.
- `WithTelemetryProvider(provider)` lets callers provide a custom SDK provider. The provider is used by this SDK without replacing the global OpenTelemetry provider.
- `WithConsoleExporter(writer)` registers a simple synchronous JSON console exporter for local debugging.
- `WithOTLPEndpoint`, `WithOTLPHeaders`, `WithOTLPTimeout`, and `WithOTLPProtocol` register official OpenTelemetry OTLP span processors. Protocol selection mirrors Python: explicit option first, then `OTEL_EXPORTER_OTLP_PROTOCOL`, defaulting to `http/protobuf`; supported values are `grpc` and `http/protobuf`.
- Client gRPC unary and stream interceptors create client spans named after the generated gRPC method path and annotate only RPC metadata such as `rpc.system`, `rpc.service`, and `rpc.method`.
- Auth, Models, and Tokenize create Python-style resource spans with the same names and model attributes as the official Python SDK.
- Chat methods create Python-style resource spans named `chat.sample {model}`, `chat.sample_batch {model}`, `chat.stream {model}`, `chat.stream_batch {model}`, `chat.parse {model}`, `chat.defer {model}`, and `chat.defer_batch {model}` and record GenAI request/response attributes such as operation, provider, model, conversation ID, prompt roles/content, response ID/model, usage, finish reasons, and completion content.
- Chat stream methods set `gen_ai.completion.start_time` when the first streamed chunk is received, then set response attributes after the stream is consumed.
- Image methods create Python-style resource spans named `image.sample {model}` and `image.sample_batch {model}` and record GenAI request/response attributes such as operation, provider, model, prompt, output format, image count, aspect ratio, resolution, storage options, usage, per-image moderation, URL/base64/file output, public URL, and storage errors.
- Video methods create Python-style resource spans named `video.start {model}`, `video.generate {model}`, `video.extend_start {model}`, and `video.extend {model}` and record GenAI request/response attributes such as operation, provider, model, prompt, duration, aspect ratio, resolution, storage options, usage, video moderation, URL, duration, file output, public URL, and storage errors.
- Files methods create Python-style resource spans named `file.upload` and `file.delete` and record `operation.name`, `provider.name`, and response file attributes behind the sensitive-attribute guard. Python does not create separate resource spans for `batch_upload`, `list`, `get`, `content`, `create_public_url`, or `revoke_public_url`.
- Collections methods create Python-style resource spans named `collections.create_collection`, `collections.update_collection`, `collections.delete_collection`, `collections.upload_document`, `collections.add_existing_document`, `collections.remove_document`, `collections.update_document`, `collections.reindex_document`, and `collections.generate_collection_description`. Python does not create separate resource spans for read/search/batch-get helpers.
- Generic RPC spans intentionally do not serialize request or response protobuf bodies. Resource-specific spans own prompt/response attributes so sensitive content can be guarded consistently.
- `XAI_SDK_DISABLE_TRACING` mirrors Python by returning no-op tracers for SDK spans.
- `ShouldDisableSensitiveTelemetryAttributes()` mirrors Python's sensitive-attribute environment switch.

## Implemented In This Pass

- `SetupTelemetry` with default provider creation and custom provider support.
- `WithConsoleExporter` for console/debug span output.
- SDK-wide client RPC spans through gRPC interceptors.
- `XAI_SDK_DISABLE_TRACING` handling.
- `ShouldDisableSensitiveTelemetryAttributes`.
- OTLP protocol validation and official HTTP/protobuf plus gRPC exporter setup.
- Credential-free tests for custom provider spans, custom-provider exporter registration, disabled tracing, sensitive-attribute switch behavior, unsupported OTLP protocol errors, and HTTP/protobuf OTLP export to a local test server.
- Python-style `Auth.GetAPIKeyInfo`, Models list/get, and `Tokenize.Text` resource span attributes.
- Python-style `Chat.Sample`, `Chat.SampleBatch`, `Chat.Stream`, `Chat.StreamBatch`, `Chat.Parse`, `Chat.Defer`, and `Chat.DeferBatch` GenAI span attributes with sensitive prompt/completion filtering.
- Python-style `Image.Sample` and `Image.SampleBatch` GenAI span attributes with sensitive prompt/media filtering.
- Python-style `Video.Start`, `Video.Generate`, `Video.ExtendStart`, and `Video.Extend` GenAI span attributes with sensitive prompt/media filtering.
- Python-style `Files.Upload` and `Files.Delete` resource span attributes with sensitive file identifier/name filtering.
- Python-style Collections resource span attributes for create/update/delete, upload/add/remove/update/reindex document, and generate description.

## Still Pending

- No credential-free telemetry parity items are currently pending. Optional live telemetry verification still requires configured credentials.

## Verification

```powershell
$root=(Resolve-Path .).Path; $env:GOMODCACHE=Join-Path $root '.tools\gomodcache'; $env:GOCACHE=Join-Path $root '.tools\gocache'; & '.\.tools\go\go\bin\go.exe' test -count=1 -run Telemetry ./...
```

The Go tests cover custom telemetry provider integration, SDK tracing disablement, sensitive-attribute environment handling, and unsupported OTLP protocol validation.
