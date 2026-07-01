# Implementation Plan

## 0. Mandatory Source-First Workflow

- [x] Before each feature task, inspect the official Python SDK implementation in `.tmp/xai-sdk-python`.
- [x] Record the Python source file, class/function, and relevant proto type before writing Go code.
- [ ] Preserve Python SDK semantics unless the OpenSpec design explicitly documents a Go-specific adaptation.
- [ ] Translate interface shape into Go best practices only after the Python behavior is understood.
- [x] Do not add high-level wrappers for proto-only services that Python does not expose as public SDK resources.

## 1. Foundation and Proto Generation

- [x] Initialize `go.mod` with the chosen module path.
- [x] Add `buf` or `protoc` generation tooling.
- [x] Establish the proto source strategy:
  - [x] Checked the official Python SDK checkout; original `.proto` files are not shipped.
  - [x] Otherwise create a deterministic descriptor extraction path from Python generated `*_pb2.py`.
  - [x] Document the regeneration command.
  - [x] Reconstruct readable `.proto` sources from the extracted descriptor set.
- [x] Generate Go protobuf and gRPC bindings for all proto modules shipped by Python v6.
- [x] Add tests for descriptor extraction from Python generated bindings.
- [x] Add tests for reconstructed `.proto` source generation.
- [x] Add compile tests for generated Go bindings.
- [x] Add CI-friendly `go test ./...` entry point.

## 2. Client and Transport

- [x] Implement `NewClient(options ...Option) (*Client, error)`.
- [x] Implement API key resolution from explicit option or `XAI_API_KEY`.
- [x] Implement management key resolution from explicit option or `XAI_MANAGEMENT_KEY`.
- [x] Implement API host and management host options.
- [x] Implement secure and insecure gRPC dial options.
- [x] Implement default timeout of 27 minutes.
- [x] Implement retry service config equivalent to the Python SDK.
- [x] Implement default 20 MiB send/receive limits.
- [x] Implement SDK metadata headers with Go SDK version and language.
- [x] Implement `Close() error`.
- [x] Add fake gRPC server tests for metadata, auth, timeout, retry config, and close behavior.

## 3. Auth, Models, and Tokenizer

- [x] Implement `Auth.GetAPIKeyInfo(ctx)`.
- [x] Implement model listing and get methods for language, embedding, and image generation models.
- [x] Implement `Tokenize.Text(ctx, text, model)`.
- [x] Add mapping and fake server tests.
- [x] Add examples for auth, models, and tokenizer.

## 4. Chat Resource

- [x] Implement chat request creation and mutable `Chat` object.
- [x] Implement message helpers: `User`, `Assistant`, `System`, `Developer`, `ToolResult`.
- [x] Implement content helpers: `Text`, `Image`, and `File`.
- [x] Implement tool helpers: function tool and required tool choice.
- [x] Implement chat create options for every Python `client.chat.create` setting.
- [x] Implement `Append` for messages, responses, and compact context responses.
- [x] Implement `Sample(ctx)`.
- [x] Implement deprecated `SampleBatch(ctx, n)`.
- [x] Implement stream iterator and response accumulation.
- [x] Implement deprecated stream batch parity.
- [x] Implement deferred chat polling and deprecated deferred batch parity.
- [x] Implement stored completion get/delete.
- [x] Implement compact context and chat-local compaction.
- [x] Implement structured output parsing for Go targets.
- [x] Implement response and chunk convenience accessors: content, reasoning content, encrypted content, role, usage, cost, finish reason, logprobs, system fingerprint, service tier, tool calls, citations, inline citations, tool outputs, server-side tool usage, request settings, debug output, raw proto.
- [x] Add tests for all request options and helper conversions.
- [x] Add tests for stream accumulation with multi-output and tool-call chunks.
- [x] Add examples matching Python chat, streaming, function calling, structured outputs, reasoning, deferred chat, image understanding, stored chat, compaction, files chat, inline files chat, and server-side tools.

## 5. Search and Tool Helpers

- [x] Implement `SearchParameters`.
- [x] Implement web, news, X, and RSS source helpers.
- [x] Implement server-side tool helpers: web search, X search, code execution, collections search, MCP, and attachment search if represented by the shipped proto.
- [x] Implement tool call type inspection.
- [x] Add tests for proto mapping.
- [x] Add example coverage for search and tool helpers.

## 6. Image Resource

- [x] Implement image request validation.
- [x] Implement `Image.Prepare`.
- [x] Implement `Image.Sample`.
- [x] Implement `Image.SampleBatch`.
- [x] Implement image response accessors and `Image(ctx)` bytes retrieval for URL/base64 responses.
- [x] Implement storage option helpers.
- [x] Add tests for input exclusivity, enum mapping, batch request mapping, and URL/base64 retrieval.
- [x] Add examples for image generation and multi-reference editing.

## 7. Video Resource

- [x] Implement video request validation.
- [x] Implement `Video.Prepare`.
- [x] Implement `Video.PrepareExtension`.
- [x] Implement `Video.Start`.
- [x] Implement `Video.Get`.
- [x] Implement `Video.Generate` with context-aware polling.
- [x] Implement `Video.ExtendStart`.
- [x] Implement `Video.Extend` with context-aware polling.
- [x] Implement video response accessors and generation failure errors.
- [x] Add tests for polling success, pending, expired, failed, unknown status, and context cancellation.
- [x] Add examples for video generation and video extension.

## 8. Files Resource

- [x] Implement upload from path.
- [x] Implement upload from `io.Reader`.
- [x] Implement batch upload.
- [x] Implement list, get, delete, content, create public URL, and revoke public URL.
- [x] Implement progress callback support.
- [x] Implement chunking tests for file path, reader, empty file, exact boundary, and multi-chunk input.
- [x] Add examples for files, files chat, and inline files chat.

## 9. Batch Resource

- [x] Implement create, add, get, cancel, list, list batch requests, and list batch results.
- [x] Implement batch result wrappers equivalent to Python convenience behavior.
- [x] Ensure chat and image prepare methods produce compatible batch requests.
- [x] Add fake server tests and examples.

## 10. Collections Resource

- [x] Implement management channel enforcement.
- [x] Implement collection create, list, get, update, delete, and search.
- [x] Implement document upload, add existing document, list documents, get document, batch get documents, remove document, update document, reindex document, and generate description.
- [x] Implement field definition helpers.
- [x] Implement index and chunk configuration helpers.
- [x] Implement sorting and ordering helpers.
- [x] Implement indexing wait/polling with context cancellation.
- [x] Add tests with fake management server.
- [x] Add collection and collections tool examples.

## 11. Telemetry and Cost

- [x] Implement `CostUSDFromUsage`.
- [x] Implement response `CostUSD` helpers.
- [x] Implement optional OpenTelemetry setup for console and OTLP exporters.
  - [x] Implement `SetupTelemetry` with default/custom provider support.
  - [x] Implement console exporter setup.
  - [x] Validate Python-compatible OTLP protocol values.
  - [x] Wire official OTLP gRPC and HTTP/protobuf exporters.
- [x] Respect `XAI_SDK_DISABLE_TRACING`.
- [x] Respect `XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES`.
- [x] Add tests for disabled tracing and sensitive attribute filtering.
- [x] Add telemetry example.

## 12. Documentation and Parity Audit

- [x] Add README with installation, authentication, chat, streaming, image, video, files, batch, collections, telemetry, timeouts, retries, errors, and raw proto access.
- [x] Add Go examples matching every Python example category.
- [x] Add a parity matrix mapping Python methods to Go methods.
- [x] Add generated proto regeneration documentation.
- [x] Run `go test ./...`.
- [ ] Run optional integration tests only when credentials are configured.
  - [x] Add optional live auth smoke test guarded by `XAI_RUN_INTEGRATION_TESTS=1` and `XAI_API_KEY`.
  - [ ] Run live integration tests against xAI when credentials are available.
