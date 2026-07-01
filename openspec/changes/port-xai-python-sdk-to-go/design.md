# Design: xAI Go SDK Parity with Official Python SDK

## Source Analysis

The official Python SDK is a gRPC SDK. `xai_sdk.client.BaseClient` defines shared channel options, metadata, timeout, API host, management API host, and retry policy. The sync and async clients both build an API channel and optionally a management channel, then attach sub-clients for:

- `auth`
- `batch`
- `chat`
- `collections`
- `files`
- `image`
- `models`
- `tokenize`
- `video`

The default Python channel options include 20 MiB send/receive limits, enabled retries, service config retrying `UNAVAILABLE` up to five attempts with exponential backoff, keepalive settings, and a default 27 minute RPC timeout. Metadata includes SDK version and language.

The Python repo ships generated protobuf files under `src/xai_sdk/proto/v5` and `src/xai_sdk/proto/v6`, but does not include original `.proto` files. Generated v6 files reference source paths such as `xai/api/v1/chat.proto`. This creates a Go implementation dependency: the SDK must either obtain official proto files or reconstruct descriptors before generating Go bindings.

## Source-First Implementation Rule

Implementation must not begin from guessed Go interfaces. For every feature, the first step is to inspect the official Python SDK implementation and identify:

- the public Python method or helper name
- the Python source file and function/class
- the protobuf request and response types used
- default values and environment variables
- validation rules and mutually exclusive inputs
- polling, streaming, batching, or accumulation behavior
- response convenience fields and raw proto access
- telemetry attributes and sensitive attribute guards
- error behavior and deprecation status

Only after that source pass should the Go API be implemented. The Go API should preserve the Python SDK semantics while translating the shape into Go conventions such as `context.Context`, functional options, typed structs, iterators, `(value, error)` returns, and `Close` methods.

Each implementation task must include a short "Python source reference" note in its commit, PR description, or task checklist. If the Python SDK implementation and README conflict, source code wins unless the user explicitly asks to follow documentation instead.

## Public Feature Inventory

### Client and Transport

Python exposes `Client` and `AsyncClient`. Both accept:

- `api_key`, defaulting from `XAI_API_KEY`
- `management_api_key`, defaulting from `XAI_MANAGEMENT_KEY`
- `api_host`, defaulting to `api.x.ai`
- `management_api_host`, defaulting to `management-api.x.ai`
- `metadata`
- `channel_options`
- `timeout`
- `use_insecure_channel`

Go should expose one `Client` type:

```go
client, err := xai.NewClient(
    xai.WithAPIKey(os.Getenv("XAI_API_KEY")),
    xai.WithManagementAPIKey(os.Getenv("XAI_MANAGEMENT_KEY")),
    xai.WithHost("api.x.ai"),
    xai.WithManagementHost("management-api.x.ai"),
    xai.WithTimeout(27*time.Minute),
    xai.WithMetadata("x-custom-key", "value"),
)
defer client.Close()
```

`NewClient` reads `XAI_API_KEY` by default and fails if no API key is available. Management features that require the management channel fail at call time with a typed configuration error if no management key is configured.

### Auth

Python exposes:

- `client.auth.get_api_key_info()`

Go should expose:

```go
info, err := client.Auth.GetAPIKeyInfo(ctx)
```

### Chat

Python exposes a mutable chat request created by `client.chat.create(...)`. It supports many settings:

- model
- conversation ID
- messages
- user
- max tokens
- seed
- stop sequences
- temperature
- top-p
- logprobs
- top logprobs
- client-side function tools
- server-side tools
- tool choice
- parallel tool calls
- response format
- frequency penalty
- presence penalty
- reasoning effort
- search parameters
- store messages
- previous response ID
- encrypted content
- max turns
- include options
- agent count
- batch request ID
- service tier

Python helper constructors include:

- `user`
- `assistant`
- `system`
- `developer`
- `tool_result`
- `text`
- `image`
- `file`
- `tool`
- `required_tool`

Python chat methods include:

- `sample`
- `sample_batch` deprecated but present
- `stream`
- `stream_batch` deprecated but present
- `parse`
- `defer`
- `defer_batch` deprecated but present
- `compact`
- `client.chat.compact_context`
- `client.chat.get_stored_completion`
- `client.chat.delete_stored_completion`

Go should expose:

```go
chat := client.Chat.Create(
    "grok-3",
    xai.WithMessages(
        xai.System("You are helpful."),
        xai.User("Hello", xai.Image("https://example.com/a.png")),
    ),
    xai.WithTemperature(0.7),
    xai.WithReasoningEffort(xai.ReasoningEffortMedium),
)

resp, err := chat.Sample(ctx)
chat.Append(resp)

stream, err := chat.Stream(ctx)
for stream.Next() {
    chunk := stream.Chunk()
    fmt.Print(chunk.Content())
}
resp, err = stream.Response()
err = errors.Join(err, stream.Err())
```

Deprecated parity methods should be present with Go doc deprecation markers:

```go
// Deprecated: use Sample.
func (c *Chat) SampleBatch(ctx context.Context, n int) ([]*Response, error)
```

Structured output should support JSON schema and typed decoding:

```go
resp, err := chat.Parse(ctx, &target)
```

The method sets response format to JSON schema when the schema can be derived, or to JSON object when schema derivation is not configured.

### Search and Tools

Python exposes search parameter helpers:

- `SearchParameters`
- `web_source`
- `news_source`
- `x_source`
- `rss_source`

Python exposes server-side tool helpers:

- `web_search`
- `x_search`
- `code_execution`
- `collections_search`
- `mcp`
- `get_tool_call_type`

Go should provide typed equivalents:

```go
params := xai.SearchParameters{
    Mode: xai.SearchModeAuto,
    Sources: []xai.SearchSource{
        xai.WebSource(xai.WithAllowedWebsites("example.com")),
        xai.XSource(xai.WithIncludedXHandles("xai")),
    },
    ReturnCitations: true,
}

tools := []xai.Tool{
    xai.WebSearch(xai.WithAllowedDomains("x.ai")),
    xai.CodeExecution(),
    xai.CollectionsSearch([]string{"collection-id"}),
}
```

### Image

Python image methods include:

- `client.image.prepare`
- `client.image.sample`
- `client.image.sample_batch`
- `ImageResponse.image`

Supported inputs include prompt, model, batch request ID, single image URL/file ID, multiple image URLs/file IDs, user, output format, aspect ratio, resolution, and storage options.

Go should expose:

```go
resp, err := client.Image.Sample(ctx, "prompt", "grok-imagine-image",
    xai.WithImageAspectRatio(xai.ImageAspectRatio16x9),
    xai.WithImageResolution(xai.ImageResolution2K),
    xai.WithImageFormat(xai.ImageFormatURL),
)

data, err := resp.Image(ctx)
```

`Prepare` returns a batch request wrapper compatible with `client.Batch.Add`.

### Video

Python video methods include:

- `client.video.prepare`
- `client.video.prepare_extension`
- `client.video.start`
- `client.video.get`
- `client.video.generate`
- `client.video.extend_start`
- `client.video.extend`

The SDK handles deferred polling for `generate` and `extend`. Supported inputs include prompt, model, duration, aspect ratio, resolution, image URL, video URL, reference image URLs, and batch request ID.

Go should expose start/get and convenience polling:

```go
job, err := client.Video.Start(ctx, "prompt", "grok-imagine-video", xai.WithVideoDuration(5))
state, err := client.Video.Get(ctx, job.RequestID)
resp, err := client.Video.Generate(ctx, "prompt", "grok-imagine-video", xai.WithVideoDuration(5))
extended, err := client.Video.Extend(ctx, "prompt", "grok-imagine-video", xai.WithVideoURL(resp.URL()))
```

Polling uses a `PollOptions` struct and always respects context cancellation.

### Models

Python model methods include:

- `list_language_models`
- `get_language_model`
- `list_embedding_models`
- `get_embedding_model`
- `list_image_generation_models`
- `get_image_generation_model`

Go should expose the same calls:

```go
models, err := client.Models.ListLanguageModels(ctx)
model, err := client.Models.GetLanguageModel(ctx, "grok-3")
```

### Tokenizer

Python exposes:

- `client.tokenize.tokenize_text(text, model)`

Go should expose:

```go
tokens, err := client.Tokenize.Text(ctx, "hello", "grok-3")
```

The resource name should be `Tokenize` to match Python. A `Tokenizer` alias can be added only if it does not dilute parity.

### Files

Python file methods include:

- `upload`
- `batch_upload`
- `list`
- `get`
- `delete`
- `content`
- `create_public_url`
- `revoke_public_url`

Python file upload supports chunking from path or file object and progress callback. Go should support:

```go
file, err := client.Files.Upload(ctx, "local.pdf",
    xai.WithFilePurpose("user_data"),
    xai.WithProgress(func(sent, total int64) {}),
)
files, err := client.Files.List(ctx, xai.WithLimit(100))
content, err := client.Files.Content(ctx, file.ID)
url, err := client.Files.CreatePublicURL(ctx, file.ID, xai.WithExpiresAfter(time.Hour))
```

Upload should accept `io.Reader`, `[]byte`, and file paths through separate constructors to avoid ambiguous APIs.

### Batch

Python batch methods include:

- `create`
- `add`
- `get`
- `cancel`
- `list`
- `list_batch_requests`
- `list_batch_results`

Go should expose:

```go
batch, err := client.Batch.Create(ctx, "name")
err = client.Batch.Add(ctx, batch.ID, []xai.BatchRequest{request})
results, err := client.Batch.ListResults(ctx, batch.ID)
```

Chat and image `Prepare` methods return batch-compatible requests.

### Collections

Python collection methods include:

- `create`
- `list`
- `get`
- `update`
- `delete`
- `search`
- `upload_document`
- `add_existing_document`
- `list_documents`
- `get_document`
- `batch_get_documents`
- `remove_document`
- `update_document`
- `reindex_document`
- `generate_description`

Collections use the management API channel and support field definitions, indexing configuration, chunk configuration, sorting, ordering, and document metadata updates.

Go should expose:

```go
collection, err := client.Collections.Create(ctx, "docs",
    xai.WithField("title", xai.FieldTypeString),
    xai.WithChunking(xai.ChunkByTokens(512, 64)),
)
results, err := client.Collections.Search(ctx, collection.ID, "query")
doc, err := client.Collections.UploadDocument(ctx, collection.ID, xai.FilePath("doc.pdf"))
```

If the client lacks a management API key, collection methods that need management access return `ErrManagementKeyRequired`.

### Telemetry

Python telemetry supports console and OTLP exporters, standard OpenTelemetry environment variables, custom tracer providers, disabling tracing, and disabling sensitive attributes.

Go should support OpenTelemetry without forcing it on users:

```go
shutdown, err := xai.SetupTelemetry(ctx, xai.WithOTLPEndpoint(endpoint))
defer shutdown(ctx)
```

Client methods should create spans when telemetry is configured. Sensitive message/request/response attributes are disabled when `XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES` is `1` or `true`. All SDK tracing is disabled when `XAI_SDK_DISABLE_TRACING` is `1` or `true`.

### Cost and Usage

Python exposes `cost_usd_from_usage` and response `cost_usd`. Go should expose:

```go
cost := xai.CostUSDFromUsage(resp.Usage())
cost := resp.CostUSD()
```

### Raw Proto Access

Python wrappers expose `.proto`. Go wrappers should expose:

```go
raw := resp.Raw()
```

Generated protobuf packages should remain importable for advanced consumers.

## Architecture

### Proposed Packages

```text
xai/
  client.go
  options.go
  errors.go
  metadata.go
  retry.go
  cost.go
  chat.go
  chat_options.go
  chat_messages.go
  chat_stream.go
  tools.go
  search.go
  image.go
  video.go
  poll.go
  models.go
  tokenizer.go
  files.go
  batch.go
  collections.go
  telemetry.go
  internal/grpcx/
  internal/protomap/
  internal/filechunk/
  internal/poll/
  proto/xai_api/
  proto/collections/
examples/
```

The top-level `xai` package should contain common API surface. Internal packages isolate mapping, gRPC setup, file chunking, and polling. Generated protobuf packages live under `proto/...`.

### Client Layout

```go
type Client struct {
    conn           *grpc.ClientConn
    managementConn *grpc.ClientConn

    Auth        *AuthService
    Batch       *BatchService
    Chat        *ChatService
    Collections *CollectionsService
    Files       *FilesService
    Image       *ImageService
    Models      *ModelsService
    Tokenize    *TokenizeService
    Video       *VideoService
}
```

All services share the same API connection except Collections, which uses the management connection where the Python SDK does.

### Proto Strategy

Implementation must start by establishing reproducible Go protobuf generation. There are three acceptable routes, in priority order:

1. Use official `.proto` files if xAI publishes or provides them.
2. Reconstruct `.proto` descriptors from Python generated `DESCRIPTOR` blobs and generate Go code from a `FileDescriptorSet`.
3. Vendor generated Go bindings only if they can be produced deterministically and checked into the repository with a documented regeneration command.

The generated bindings must include every proto module shipped by Python v6, including `auth`, `batch`, `chat`, `collections`, `deferred`, `documents`, `embed`, `files`, `image`, `models`, `sample`, `shared`, `tokenize`, `types`, `usage`, and `video`. High-level wrappers are required only for public Python SDK resources.

### Error Handling

The SDK should expose sentinel errors for local configuration and validation:

- `ErrAPIKeyRequired`
- `ErrManagementKeyRequired`
- `ErrInvalidOption`
- `ErrPollingExpired`
- `ErrVideoGenerationFailed`

RPC errors must remain compatible with:

```go
code := status.Code(err)
```

Local validation errors use `errors.Is` and `errors.As` with structured error types.

### Testing Strategy

Testing should not require live xAI credentials for normal CI.

- Unit tests validate option mapping into protobuf requests.
- Unit tests validate response wrappers and stream accumulation.
- Unit tests validate file chunking boundaries and progress callbacks.
- Unit tests validate polling behavior with fake clocks or short intervals.
- Unit tests validate local validation errors.
- gRPC tests use in-process fake servers for each service.
- Optional integration tests use `XAI_API_KEY` and are skipped by default.

### Release Strategy

Implementation should be split into phases even though the final target is full parity:

1. Foundation and proto generation.
2. Client, auth, models, tokenizer.
3. Chat core, helpers, streaming, deferred, stored responses, compaction, structured outputs.
4. Image and video including polling.
5. Files and batch.
6. Collections and management API.
7. Search/tool helpers and server-side tool examples.
8. Telemetry, examples, docs, and parity audit.

Each phase must leave the repository buildable and tested.
