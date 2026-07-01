# xAI Go SDK

An idiomatic Go SDK for xAI APIs, built from the official Python SDK behavior and gRPC protobuf surface.

This project follows a source-first rule: public methods, helpers, defaults, validation, polling, streaming, telemetry, examples, and docs are traced to the official Python SDK under `.tmp/xai-sdk-python` before being adapted to Go.

## Installation

Use Go modules:

```bash
go get github.com/xai-org/xai-sdk-golang
```

The SDK targets the module path:

```go
import xai "github.com/xai-org/xai-sdk-golang"
```

## Authentication

`NewClient` reads `XAI_API_KEY` by default. Management APIs, including collection management, use `XAI_MANAGEMENT_KEY` or `WithManagementAPIKey`.

```go
client, err := xai.NewClient()
if err != nil {
    log.Fatal(err)
}
defer client.Close()
```

Explicit configuration uses functional options:

```go
client, err := xai.NewClient(
    xai.WithAPIKey(os.Getenv("XAI_API_KEY")),
    xai.WithManagementAPIKey(os.Getenv("XAI_MANAGEMENT_KEY")),
    xai.WithTimeout(27*time.Minute),
)
```

## Chat

The Go SDK mirrors Python's mutable chat object with Go-style context and error handling.

```go
ctx := context.Background()
chat, err := client.Chat.Create(
    "grok-4.20-non-reasoning",
    xai.WithMessages(
        xai.System("You are helpful."),
        xai.User("Hello"),
    ),
)
if err != nil {
    log.Fatal(err)
}

response, err := chat.Sample(ctx)
if err != nil {
    log.Fatal(err)
}
fmt.Println(response.Content())
_, _ = chat.Append(response)
```

Helpers include `User`, `Assistant`, `System`, `Developer`, `ToolResult`, `Text`, `Image`, `File`, `Tool`, and `RequiredTool`.

## Streaming

Python generator streams are adapted to iterator objects with `Next`, `Chunk`, `Response`, `Err`, and `Close`.

```go
stream, err := chat.Stream(ctx)
if err != nil {
    log.Fatal(err)
}
defer stream.Close()

for stream.Next() {
    fmt.Print(stream.Chunk().Content())
}
if err := stream.Err(); err != nil {
    log.Fatal(err)
}
final := stream.Response()
```

Deprecated Python parity methods are still exposed with Go deprecation comments, including `SampleBatch`, `StreamBatch`, and `DeferBatch`.

## Image

Image generation mirrors Python `client.image.prepare`, `sample`, `sample_batch`, and image retrieval behavior.

```go
response, err := client.Image.Sample(
    ctx,
    "A cinematic sunset over a glass city",
    "grok-imagine-image",
    xai.WithImageAspectRatio(xai.ImageAspectRatio16x9),
    xai.WithImageResolution(xai.ImageResolution2K),
    xai.WithImageFormat(xai.ImageFormatURL),
)
if err != nil {
    log.Fatal(err)
}
url, err := response.URL()
```

`Image(ctx)` returns bytes for URL or base64 responses. `Prepare` returns a batch-compatible request.

## Video

Video generation and extension follow the Python deferred polling workflow, while respecting `context.Context`.

```go
response, err := client.Video.Generate(
    ctx,
    "A serene lake at sunrise",
    "grok-imagine-video",
    xai.WithVideoDuration(5),
    xai.WithVideoAspectRatio(xai.VideoAspectRatio16x9),
    xai.WithVideoResolution(xai.VideoResolution720P),
)
if err != nil {
    log.Fatal(err)
}
url, err := response.URL()
```

Use `Start`/`Get` for manual polling, `Generate` for convenience polling, `ExtendStart`/`Extend` for video extension, and `Prepare`/`PrepareExtension` for batch workflows.

## Files

Files support path, bytes, and reader uploads; batch upload; list/get/delete; content retrieval; and public URL management.

```go
file, err := client.Files.Upload(
    ctx,
    xai.FilePath("report.pdf"),
    xai.WithFileProgress(func(uploaded, total int64) {
        fmt.Printf("%d/%d\n", uploaded, total)
    }),
)
```

Other helpers include `FileBytes`, `FileReader`, `BatchUpload`, `List`, `Get`, `Delete`, `Content`, `CreatePublicURL`, and `RevokePublicURL`.

## Batch

Batch management supports create, add, get, cancel, list, request listing, and result listing.

```go
batch, err := client.Batch.Create(ctx, "nightly")
if err != nil {
    log.Fatal(err)
}
request, err := client.Image.Prepare(ctx, "A product photo", "grok-imagine-image")
_ = request
err = client.Batch.Add(ctx, batch.GetBatchId(), request)
```

Chat and image prepared requests are accepted directly by `Batch.Add`.

## Collections

Collection management uses the management channel and requires `XAI_MANAGEMENT_KEY` or `WithManagementAPIKey`.

```go
collection, err := client.Collections.Create(
    ctx,
    "docs",
    xai.WithCollectionModelName("text-embedding-model"),
    xai.WithCollectionChunkConfiguration(xai.ChunkByTokens(512, 64, "cl100k_base")),
)
```

Document APIs include `UploadDocument`, `AddExistingDocument`, `ListDocuments`, `GetDocument`, `BatchGetDocuments`, `RemoveDocument`, `UpdateDocument`, `ReindexDocument`, and `GenerateDescription`.

## Telemetry

Telemetry is optional. `SetupTelemetry` supports default/custom providers, console export, OTLP export, SDK tracing disablement, and sensitive-attribute disablement.

```go
shutdown, err := xai.SetupTelemetry(ctx, xai.WithConsoleExporter(os.Stdout))
if err != nil {
    log.Fatal(err)
}
defer shutdown(ctx)
```

Environment switches mirror Python:

- `XAI_SDK_DISABLE_TRACING=1` or `true`
- `XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES=1` or `true`

OTLP export mirrors Python's supported protocols. `OTEL_EXPORTER_OTLP_PROTOCOL` defaults to `http/protobuf` and may be set to `grpc`; `WithOTLPProtocol` can override it explicitly.

```go
shutdown, err := xai.SetupTelemetry(
    ctx,
    xai.WithOTLPEndpoint("https://observability.example.com/v1/traces"),
    xai.WithOTLPHeaders(map[string]string{"Authorization": "Bearer token"}),
    xai.WithOTLPTimeout(10*time.Second),
)
```

## Models And Tokenization

Model APIs:

```go
languages, err := client.Models.ListLanguageModels(ctx)
model, err := client.Models.GetLanguageModel(ctx, "grok-4.20")
embeddings, err := client.Models.ListEmbeddingModels(ctx)
images, err := client.Models.ListImageGenerationModels(ctx)
```

Tokenization:

```go
tokens, err := client.Tokenize.Text(ctx, "hello", "grok-4.20")
```

## Search And Tools

Search parameters and server-side tools mirror Python helpers:

```go
chat, err := client.Chat.Create(
    "grok-4.20",
    xai.WithMessages(xai.User("Summarize recent xAI news.")),
    xai.WithSearch(xai.SearchParameters{
        Mode: xai.SearchModeAuto,
        Sources: []*xai_api.Source{
            xai.WebSource(xai.WithAllowedWebsites("x.ai")),
        },
        ReturnCitations: true,
    }),
    xai.WithTools(xai.WebSearch(), xai.CodeExecution()),
)
```

Tool helpers include web search, X search, code execution, collections search, MCP, attachment search, and `GetToolCallType`.

## Timeouts

The default RPC timeout mirrors Python: 27 minutes. Existing caller deadlines are respected.

```go
client, err := xai.NewClient(xai.WithTimeout(5 * time.Minute))
```

Long-running helpers such as deferred chat, video generation, video extension, and document indexing also respect caller context cancellation and their polling options.

## Retries

The default gRPC service config mirrors Python:

- max attempts: 5
- initial backoff: 100 ms
- max backoff: 1 s
- multiplier: 2
- retryable status: `UNAVAILABLE`

Advanced callers can provide extra gRPC dial options with `WithDialOption`.

## Errors

Local validation and configuration errors use sentinel errors:

- `ErrAPIKeyRequired`
- `ErrManagementKeyRequired`
- `ErrInvalidOption`
- `ErrPollingExpired`
- `ErrVideoGenerationFailed`

RPC errors are returned without losing gRPC status compatibility, so callers can use `status.Code(err)`.

## Raw Proto Access

High-level wrappers expose raw protobuf values for advanced use:

```go
rawChat := response.Raw()
rawImage := imageResponse.Raw()
rawVideo := videoResponse.Raw()
rawBatchResults := batchResults.Raw()
```

Generated protobuf packages remain importable under `github.com/xai-org/xai-sdk-golang/proto/...`.

## Examples

See `examples/` for Go examples corresponding to the official Python example categories, including auth, models, tokenizer, chat, streaming, function calling, structured outputs, reasoning, deferred chat, image understanding, stored chat, compaction, files, batch, collections, server-side tools, image, video, and telemetry.

## Development

Normal credential-free verification:

```powershell
$root=(Resolve-Path .).Path
$env:GOMODCACHE=Join-Path $root '.tools\gomodcache'
$env:GOCACHE=Join-Path $root '.tools\gocache'
& '.\.tools\go\go\bin\go.exe' test -count=1 ./...
py -m unittest discover -v
npx.cmd openspec validate port-xai-python-sdk-to-go --strict
```

Optional live integration smoke tests are skipped by default. To run them against xAI, configure credentials explicitly:

```powershell
$env:XAI_RUN_INTEGRATION_TESTS='1'
$env:XAI_API_KEY='...'
& '.\.tools\go\go\bin\go.exe' test -count=1 -run TestLive ./...
```

Proto regeneration is documented in `docs/proto-regeneration.md`. The parity matrix is in `docs/parity-matrix.md`.
