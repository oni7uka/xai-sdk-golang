# xAI Go SDK Specification

## ADDED Requirements

### Requirement: source-first implementation

The SDK implementation SHALL inspect and follow the official Python SDK source before implementing any corresponding Go feature.

#### Scenario: implementing a public method

- **WHEN** a developer implements a Go public method corresponding to Python SDK behavior
- **THEN** the developer SHALL first identify the Python source file, class or function, and protobuf types that define the behavior.

#### Scenario: translating to Go

- **WHEN** Python behavior has been identified
- **THEN** the Go implementation SHALL preserve the same semantics while using Go-native API shape.

#### Scenario: proto-only generated service

- **WHEN** a generated proto service exists in the Python package
- **AND** the Python SDK does not expose a high-level public wrapper for it
- **THEN** the Go SDK SHALL generate bindings but SHALL NOT add a high-level wrapper unless this OpenSpec change is amended.

### Requirement: gRPC-first client

The SDK SHALL use gRPC as its primary transport for parity with the official Python SDK.

#### Scenario: default client uses environment API key

- **WHEN** `NewClient()` is called without `WithAPIKey`
- **AND** `XAI_API_KEY` is set
- **THEN** the client SHALL use that key for API authentication metadata.

#### Scenario: missing API key fails early

- **WHEN** `NewClient()` is called without an explicit API key
- **AND** `XAI_API_KEY` is not set
- **THEN** the constructor SHALL return an error matching `ErrAPIKeyRequired`.

#### Scenario: client owns resource services

- **WHEN** a client is constructed successfully
- **THEN** it SHALL expose Auth, Batch, Chat, Collections, Files, Image, Models, Tokenize, and Video services.

### Requirement: Go-native RPC conventions

Every method that can perform network I/O SHALL accept `context.Context` as its first argument.

#### Scenario: context cancellation

- **WHEN** a context is canceled before or during an RPC
- **THEN** the SDK SHALL return promptly with an error preserving the context or gRPC cancellation status.

### Requirement: Python SDK channel behavior parity

The client SHALL provide defaults equivalent to the Python SDK where Go gRPC supports them.

#### Scenario: default timeout

- **WHEN** no timeout is configured
- **THEN** API RPCs SHALL use a 27 minute default timeout.

#### Scenario: default retry policy

- **WHEN** retry configuration is not overridden
- **THEN** the client SHALL retry `UNAVAILABLE` errors using max attempts 5, initial backoff 100 milliseconds, max backoff 1 second, and multiplier 2.

#### Scenario: default message size

- **WHEN** no message size limit is configured
- **THEN** the client SHALL allow 20 MiB send and receive messages.

### Requirement: raw protobuf access

High-level response wrappers SHALL expose their underlying protobuf values.

#### Scenario: advanced user needs raw response

- **WHEN** a user calls `Raw()` on a response wrapper
- **THEN** the SDK SHALL return the corresponding generated protobuf message.

### Requirement: Auth resource parity

The SDK SHALL implement API key info lookup.

#### Scenario: get API key info

- **WHEN** `client.Auth.GetAPIKeyInfo(ctx)` succeeds
- **THEN** the SDK SHALL return the auth API key info message.

### Requirement: Models resource parity

The SDK SHALL implement language, embedding, and image generation model listing and retrieval.

#### Scenario: list language models

- **WHEN** `client.Models.ListLanguageModels(ctx)` succeeds
- **THEN** the SDK SHALL return the language models available to the API key.

#### Scenario: get image generation model

- **WHEN** `client.Models.GetImageGenerationModel(ctx, name)` succeeds
- **THEN** the SDK SHALL return that image generation model.

### Requirement: Tokenize resource parity

The SDK SHALL implement text tokenization.

#### Scenario: tokenize text

- **WHEN** `client.Tokenize.Text(ctx, text, model)` succeeds
- **THEN** the SDK SHALL return the token sequence for the provided model.

### Requirement: Chat request creation parity

The SDK SHALL support every public Python chat creation setting through typed Go options.

#### Scenario: create configured chat

- **WHEN** `client.Chat.Create(model, options...)` is called
- **THEN** the SDK SHALL create a mutable chat request without performing an RPC.

#### Scenario: option mapping

- **WHEN** a chat option is set
- **THEN** the generated protobuf request SHALL contain the corresponding field expected by the Python SDK.

### Requirement: Chat message helper parity

The SDK SHALL implement helpers for user, assistant, system, developer, tool result, text, image, file, function tool, and required tool choice.

#### Scenario: multimodal user message

- **WHEN** a user message is created with text and image content
- **THEN** the SDK SHALL map both content parts into the protobuf message.

### Requirement: Chat sampling parity

The SDK SHALL implement non-streaming chat completion.

#### Scenario: sample response

- **WHEN** `chat.Sample(ctx)` succeeds
- **THEN** the SDK SHALL return a response exposing content, reasoning content, usage, cost, finish reason, citations, tool calls, service tier, and raw proto access.

### Requirement: Chat streaming parity

The SDK SHALL implement streaming chat completion with accumulated response access.

#### Scenario: stream chunks

- **WHEN** `chat.Stream(ctx)` succeeds
- **THEN** the returned stream SHALL provide chunks as they arrive.

#### Scenario: accumulated response

- **WHEN** a stream finishes successfully
- **THEN** `stream.Response()` SHALL expose the complete accumulated response.

### Requirement: Chat deferred parity

The SDK SHALL implement deferred chat polling.

#### Scenario: deferred completion completes

- **WHEN** a deferred chat request reaches DONE
- **THEN** the SDK SHALL return the final chat response.

#### Scenario: deferred completion expires

- **WHEN** a deferred chat request reaches EXPIRED or polling exceeds configured limits
- **THEN** the SDK SHALL return an error matching `ErrPollingExpired`.

### Requirement: Chat stored response and compaction parity

The SDK SHALL implement stored completion retrieval/deletion and context compaction.

#### Scenario: compact chat

- **WHEN** `chat.Compact(ctx)` succeeds
- **THEN** the SDK SHALL append or apply compacted encrypted content consistently with the Python SDK behavior.

### Requirement: Search and server-side tool helper parity

The SDK SHALL implement typed helpers for search parameters, search sources, and server-side tools exposed by the Python SDK.

#### Scenario: web search tool

- **WHEN** a web search tool is added to a chat request
- **THEN** the protobuf request SHALL match the official Python helper behavior.

### Requirement: Image resource parity

The SDK SHALL implement image prepare, sample, sample batch, response accessors, and image byte retrieval.

#### Scenario: image input exclusivity

- **WHEN** mutually exclusive image inputs are configured together
- **THEN** the SDK SHALL return a local validation error before performing an RPC.

#### Scenario: image response bytes

- **WHEN** an image response contains base64 image data
- **THEN** `Image(ctx)` SHALL decode and return bytes.

### Requirement: Video resource parity

The SDK SHALL implement video prepare, prepare extension, start, get, generate, extend start, and extend.

#### Scenario: video generation polling

- **WHEN** `client.Video.Generate(ctx, ...)` is called
- **THEN** the SDK SHALL start generation and poll until completion, failure, expiration, or context cancellation.

#### Scenario: video generation failed

- **WHEN** the API reports a video error
- **THEN** the SDK SHALL return an error matching `ErrVideoGenerationFailed`.

### Requirement: Files resource parity

The SDK SHALL implement upload, batch upload, list, get, delete, content retrieval, public URL creation, and public URL revocation.

#### Scenario: upload progress

- **WHEN** a progress callback is configured
- **THEN** the SDK SHALL invoke it as upload chunks are sent.

### Requirement: Batch resource parity

The SDK SHALL implement create, add, get, cancel, list, list batch requests, and list batch results.

#### Scenario: prepared chat request

- **WHEN** a chat request is prepared for batch use
- **THEN** it SHALL be accepted by `client.Batch.Add(ctx, ...)`.

### Requirement: Collections resource parity

The SDK SHALL implement collection and document management methods exposed by the Python SDK.

#### Scenario: missing management key

- **WHEN** a collection method requiring the management channel is called without a management key
- **THEN** the SDK SHALL return an error matching `ErrManagementKeyRequired`.

#### Scenario: document upload wait

- **WHEN** document upload is configured to wait for indexing
- **THEN** polling SHALL respect context cancellation.

### Requirement: Telemetry parity

The SDK SHALL support optional OpenTelemetry tracing with console and OTLP setup helpers.

#### Scenario: tracing disabled

- **WHEN** `XAI_SDK_DISABLE_TRACING` is `1` or `true`
- **THEN** the SDK SHALL not create xAI SDK spans.

#### Scenario: sensitive attributes disabled

- **WHEN** `XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES` is `1` or `true`
- **THEN** spans SHALL omit message, prompt, and response content.

### Requirement: Documentation and examples parity

The SDK SHALL include Go examples corresponding to every official Python example category.

#### Scenario: parity matrix

- **WHEN** documentation is complete
- **THEN** it SHALL include a matrix mapping each public Python SDK method/helper to its Go equivalent.
