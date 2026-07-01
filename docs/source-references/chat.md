# Chat Source References

This file records the official Python SDK sources used before implementing the Go SDK chat request construction helpers.

## Python Source

- `.tmp/xai-sdk-python/src/xai_sdk/chat.py`
- `.tmp/xai-sdk-python/src/xai_sdk/cost.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/chat.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/chat_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/chat_pb2_grpc.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/image_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/types/chat.py`
- `.tmp/xai-sdk-python/src/xai_sdk/service_tier.py`
- `.tmp/xai-sdk-python/examples/sync/chat.py`
- `.tmp/xai-sdk-python/examples/sync/function_calling.py`
- `.tmp/xai-sdk-python/examples/sync/structured_outputs.py`
- `.tmp/xai-sdk-python/examples/sync/reasoning.py`
- `.tmp/xai-sdk-python/examples/sync/deferred_chat.py`
- `.tmp/xai-sdk-python/examples/sync/image_understanding.py`
- `.tmp/xai-sdk-python/examples/sync/stored_chat.py`
- `.tmp/xai-sdk-python/examples/sync/compaction.py`

## Observed Python Behavior

- `chat.BaseClient.create(...)` does not perform an RPC. It normalizes selected arguments and delegates to `_make_chat(...)`.
- `chat.BaseClient.create(...)` passes every public setting into `chat_pb2.GetCompletionsRequest` except `conversation_id` and `batch_request_id`, which are stored on the chat wrapper.
- `tool_choice` accepts either a `ToolMode` literal or a raw `chat_pb2.ToolChoice`.
- `response_format` accepts `"text"`, `"json_object"`, a raw `chat_pb2.ResponseFormat`, or a Pydantic model class. Pydantic schema handling belongs to the later structured parse path.
- `reasoning_effort` accepts `"none"`, `"low"`, `"medium"`, `"high"`, or a raw `chat_pb2.ReasoningEffort`.
- `include` accepts the literals listed in `types/chat.py` and maps them through `IncludeOptionMap`.
- `agent_count` accepts integer values `4` or `16` and maps them through `AgentCountMap`.
- `service_tier` accepts `"default"` or `"priority"` and maps through `service_tier_to_proto(...)`.
- `chat.BaseChat.__init__(...)` wraps a mutable `chat_pb2.GetCompletionsRequest`.
- `chat.BaseChat.append(...)` accepts a `chat_pb2.Message`, a `Response`, or a `CompactContextResponse`.
- Appending a `chat_pb2.Message` directly appends that message to the mutable request.
- Appending a `Response` with `index=None` converts every response output into a message, preserving role, text content, reasoning content, encrypted content, and tool calls.
- Appending an indexed `Response` uses the last assistant output whose `output.index` matches that response index.
- Appending a `CompactContextResponse` clears all existing messages and replaces them with one `ROLE_USER` message carrying the compaction `encrypted_content`.
- Unknown append input types raise `ValueError`.
- `chat.BaseChat._make_request(n)` creates a copy of the mutable request, rejects empty message lists with `ValueError`, and sets `request.n = n` on the copy.
- `sync.chat.Chat.sample()` calls `GetCompletion(self._make_request(1))` and wraps the response as `Response(response_pb, index)`.
- For regular non-server-side-tool sampling, Python starts with response index `0`.
- `sync.chat.Chat.sample()` starts with `index=None` when `_uses_server_side_tools()` is true, otherwise `index=0`, then calls `_auto_detect_multi_output_mode(...)` so implicit multi-output responses switch to unindexed mode.
- `sync.chat.Chat.sample()` is the first single-response RPC boundary; it calls `GetCompletion(...)`.
- `sync.chat.Chat.sample_batch(n)` is present but emits a `PendingDeprecationWarning`; it calls `GetCompletion(self._make_request(n))` once and returns `[Response(response_pb, i) for i in range(n)]`.
- `sync.chat.Chat.parse(shape)` mutates `self.proto.response_format` to `FORMAT_TYPE_JSON_SCHEMA` with `schema=json.dumps(shape.model_json_schema())`, sends one `GetCompletion(self._make_request(1))`, wraps the response, and calls `shape.model_validate_json(r.content)`.
- `sync.chat.Chat.parse(shape)` starts with `index=None` when `_uses_server_side_tools()` is true, otherwise `index=0`, then calls `_auto_detect_multi_output_mode(...)` before reading `r.content`.
- `chat.BaseChat._uses_server_side_tools()` returns true when any configured tool oneof is not `function`.
- `chat.BaseClient.create(..., response_format=BaseModelSubclass)` also maps Pydantic models to `FORMAT_TYPE_JSON_SCHEMA` plus `model_json_schema()`.
- `sync.chat.Chat.stream()` calls `GetCompletionChunk(self._make_request(1))`, creates an initially empty accumulated `Response`, processes each streamed chunk into that response, and yields both the accumulated response and a `Chunk` wrapper for the current chunk.
- `sync.chat.Chat.stream()` starts with response index `0` unless server-side tools are in use. If a streamed chunk contains more than one output index, `_auto_detect_multi_output_mode(...)` switches to `index=None`.
- `Chunk.choices` exposes assistant-role output chunks matching the selected index, or all assistant chunks when the stream is in multi-output mode.
- `CompletionOutputChunk` exposes current delta content, reasoning content, role, tool calls, finish reason, and logprobs from a streamed assistant output chunk.
- `Chunk.output` concatenates each matching assistant output chunk's content and reasoning content.
- `Chunk.content`, `Chunk.reasoning_content`, `Chunk.tool_calls`, `Chunk.inline_citations`, `Chunk.tool_outputs`, `Chunk.citations`, and `Chunk.debug_output` are derived directly from the current streamed proto chunk.
- `Chunk.server_side_tool_usage` counts `usage_pb2.ServerSideTool.Name(tool)` values from `chunk.proto.usage.server_side_tools_used`.
- `_ResponseProtoDecorator.process_chunk(...)` copies chunk-level id, created timestamp, model, usage, system fingerprint, citations, debug output, and service tier into the accumulated response, then merges each output chunk delta into the matching `CompletionOutput`.
- Stream accumulation appends delta content, reasoning content, encrypted content, tool calls, and inline citations by output index while keeping the latest finish reason and logprobs.
- `sync.chat.Chat.stream_batch(n)` is present but emits a `PendingDeprecationWarning`; it creates one shared response proto pre-populated with `CompletionOutput(index=i)` for each response index.
- `sync.chat.Chat.stream_batch(n)` calls `GetCompletionChunk(self._make_request(n))` once, processes each incoming chunk through `responses[0].process_chunk(chunk)`, and yields the indexed `responses` sequence plus `[Chunk(chunk, i) for i in range(n)]`.
- `sync.chat.Chat._defer(n, timeout, interval)` starts a deferred completion with `StartDeferredCompletion(self._make_request(n))`, then repeatedly calls `GetDeferredCompletion(GetDeferredRequest(request_id=...))`.
- Python deferred status handling is: `DONE` returns the raw response, `EXPIRED` raises `RuntimeError`, `PENDING` sleeps using `PollTimer.sleep_interval_or_raise()`, and any other status raises `ValueError`.
- `PollTimer` source defaults to a 10 minute timeout and 1 second interval when arguments are omitted.
- `sync.chat.Chat.defer(...)` wraps `_defer(1, ...)` as `Response(response, 0)`.
- `sync.chat.Chat.defer_batch(n, ...)` is present but emits a `PendingDeprecationWarning`; it wraps `_defer(n, ...)` as `[Response(response, i) for i in range(n)]`.
- `sync.chat.Client.get_stored_completion(response_id)` calls `GetStoredCompletion(GetStoredCompletionRequest(response_id=response_id))` and returns `[Response(response, i) for i in range(len(response.outputs))]`.
- `sync.chat.Client.delete_stored_completion(response_id)` calls `DeleteStoredCompletion(DeleteStoredCompletionRequest(response_id=response_id))` and returns the deleted `response.response_id` string.
- `sync.chat.Client.compact_context(model, messages)` calls `CompactContext(CompactContextRequest(model=model, input=messages))` and wraps the result as `CompactContextResponse`.
- `sync.chat.Chat.compact()` calls `CompactContext(self._make_compact_request())`, wraps the proto as `CompactContextResponse`, applies compaction locally, and returns that wrapper.
- `chat.BaseChat._make_compact_request()` uses the mutable chat request's current `model` and `messages`.
- `chat.BaseChat._apply_compaction(...)` delegates to `append(CompactContextResponse)`.
- Appending a `CompactContextResponse` clears all prior messages and appends one `ROLE_USER` message with `encrypted_content` set to the compaction payload.
- `CompactContextResponse` exposes `id`, `encrypted_content`, `dropped_message_count`, and `usage`.
- `Response.id` returns `response.proto.id`.
- `Response.cost_usd` delegates to `cost_usd_from_usage(response.proto.usage)`.
- `Response.server_side_tool_usage` counts `usage_pb2.ServerSideTool.Name(tool)` values from `response.proto.usage.server_side_tools_used`.
- `cost.cost_usd_from_usage(usage)` returns `None` when `usage.cost_in_usd_ticks` is absent; otherwise it multiplies ticks by `USD_PER_TICK = 1e-10`.
- `user`, `assistant`, `system`, and `developer` create `chat_pb2.Message` values with the matching `MessageRole`.
- Message helpers accept either strings or `chat_pb2.Content`; strings are converted through `text(...)`.
- `_process_content` converts strings through `text(...)` and otherwise leaves content objects to protobuf construction; invalid content surfaces as a Python user-input exception rather than SDK control-flow panic.
- `tool_result(result, tool_call_id=None)` creates a `ROLE_TOOL` message with a single text content and optional `tool_call_id`.
- `text(content)` creates `chat_pb2.Content(text=content)`.
- `image(image_url, detail="auto")` creates image content with `ImageUrlContent.image_url` and maps detail to `DETAIL_AUTO`, `DETAIL_LOW`, or `DETAIL_HIGH`.
- `file(...)` requires exactly one of `file_id`, `data`, or `url`. `filename` and `mime_type` are only valid with inline `data` or `url`.
- `tool(name, description, parameters)` JSON-serializes `parameters` into `Function.parameters`.
- `required_tool(name)` creates a `ToolChoice` with `function_name=name`.
- The official chat examples cover multi-turn chat, streaming, deprecated batch sampling/streaming, function calling, structured parsing, reasoning traces, deferred polling, image understanding, stored chat, and context compaction.

## Go Adaptation

- `client.Chat.Create(model, options...)` mirrors Python by constructing a mutable `GetCompletionsRequest` and returning a `*Chat` without issuing an RPC.
- `Chat.Raw()` exposes the underlying request proto as the escape hatch required by the project design.
- `Chat.ConversationID()` and `Chat.BatchRequestID()` expose the wrapper-only fields corresponding to Python's wrapper storage.
- `Chat.Append(items...)` supports generated message protos, `Response`, and `CompactContextResponse`, and returns `(chat, error)` for Go-style invalid input handling.
- `Response` and `CompactContextResponse` wrappers expose append parity, raw proto access, and Python-style response convenience accessors.
- `Chat.Sample(ctx)` mirrors Python non-streaming sampling by cloning the mutable request, requiring at least one message, forcing `n=1` on the request copy, calling the generated `GetCompletion` RPC, and applying Python's server-side-tool and implicit multi-output index detection before wrapping the result.
- `Chat.SampleBatch(ctx, n)` is kept for deprecated parity. It sends one `GetCompletion` request with `n`, then returns one indexed `Response` per requested output.
- `Chat.Parse(ctx, target)` mirrors Python structured parsing by mutating the chat request's `response_format`, sending one completion request, wrapping the response, and JSON-decoding the selected response content into a non-nil Go pointer.
- `Chat.Parse(ctx, target)` derives a lightweight JSON schema for struct targets and falls back to `FORMAT_TYPE_JSON_OBJECT` for targets such as maps where the SDK cannot derive a stable schema without external configuration.
- `Chat.Parse(ctx, target)` preserves Python's server-side-tool and multi-output index behavior for parsing: server-side tools start unindexed, and index `0` auto-switches to unindexed when the response contains output indexes greater than zero.
- `Chat.Stream(ctx)` mirrors Python streaming by cloning the mutable request, requiring at least one message, forcing `n=1` on the copy, calling `GetCompletionChunk`, and returning a Go iterator with `Next`, `Chunk`, `Response`, `Err`, and `Close`.
- `ChatStream.Next()` receives one proto chunk, applies Python's multi-output auto-detection rule, merges the chunk into the accumulated `Response`, and exposes the current `Chunk`.
- `Chunk` exposes raw proto access plus current-chunk assistant choices, output, content, reasoning content, usage, service tier, citations, inline citations, tool calls, tool output chunks, server-side tool usage, and debug output.
- `CompletionOutputChunk` wraps streamed assistant output chunks with Go accessors for raw proto, content, reasoning content, role, tool calls, finish reason, and logprobs.
- Stream response accumulation uses generated protobuf messages directly so `stream.Response().Raw()` remains the same escape hatch as non-streaming responses.
- `Chat.StreamBatch(ctx, n)` is kept for deprecated parity. It sends one streaming request with `n`, returns a Go iterator exposing indexed `Responses()` and `Chunks()`, and keeps all batch responses backed by one accumulated raw response proto like Python.
- `Chat.Defer(ctx, options...)` mirrors Python deferred sampling by cloning the request, forcing `n=1`, starting a deferred completion, polling by request ID, and returning a `Response` with index `0`.
- `Chat.DeferBatch(ctx, n, options...)` is kept for deprecated parity. It sends one deferred request with `n` and returns one indexed `Response` per output, all backed by the same raw response proto.
- `WithPollTimeout` and `WithPollInterval` translate Python's optional `timeout` and `interval` arguments to Go functional options. Defaults follow the actual `PollTimer` source: 10 minutes and 1 second.
- Deferred `EXPIRED` and poll timeout map to `ErrPollingExpired`; unknown statuses map to `ErrInvalidOption`, preserving Python's distinction between expiration and invalid/unknown state in Go error form.
- `ChatService.GetStoredCompletion(ctx, responseID)` mirrors Python's resource-level stored response retrieval by returning one indexed `Response` per raw output.
- `ChatService.DeleteStoredCompletion(ctx, responseID)` mirrors Python deletion by returning the response ID confirmed by the API.
- `ChatService.CompactContext(ctx, model, messages...)` mirrors Python's resource-level context compaction by sending the supplied model and messages to `CompactContext`.
- `Chat.Compact(ctx)` mirrors Python chat-local compaction by sending the mutable chat's current model and messages, then reusing `Append(CompactContextResponse)` so prior local messages are replaced with a single `ROLE_USER` encrypted-content message.
- `CompactContextResponse.ID()` exposes the response id accessor present in Python.
- `Response` exposes the base accessors needed by non-streaming sampling: raw proto, id, content, reasoning content, encrypted content, role, usage, cost, finish reason, logprobs, system fingerprint, service tier, citations, inline citations, tool calls, tool outputs, server-side tool usage, request settings, and debug output.
- `CostUSDFromUsage` returns `*float64` so Go callers can distinguish Python's `None` cost from a reported zero-cost value.
- Chat creation settings are exposed as typed functional options. Pointer/optional proto fields are only set when the option is provided, matching Python's `None` behavior.
- Raw proto escape hatches are available for settings Python also accepts as raw protos: `WithToolChoice`, `WithResponseFormat`, and `WithSearchParameters`.
- Python literal conversions are represented by Go enum aliases and constants for `ReasoningEffort`, `ToolMode`, `FormatType`, `IncludeOption`, `AgentCount`, and `ServiceTier`.
- `WithAgentCountValue(4|16)` mirrors Python's integer conversion and returns `ErrInvalidOption` for any other value.
- Message helpers are exported as `User`, `Assistant`, `System`, `Developer`, and `ToolResult`.
- Go message helpers accept `string`, `*xai_api.Content`, and `xai_api.Content` values so string-to-text conversion matches Python ergonomics.
- Dynamic message-helper inputs should use `UserE`, `AssistantE`, `SystemE`, and `DeveloperE`, which return `ErrInvalidOption` for unsupported or nil content. `MustUser`, `MustAssistant`, `MustSystem`, and `MustDeveloper` provide an explicit panic layer; the existing short names remain compatibility must-style wrappers for source stability in examples and existing code.
- `File(...)` uses Go functional options (`FileID`, `FileData`, `FileURL`, `WithFilename`, `WithMIMEType`) and returns `(*xai_api.Content, error)` instead of raising `ValueError`.
- `Tool(...)` returns `(*xai_api.Tool, error)` so JSON serialization failures are returned as ordinary Go errors.
- Reasoning effort and image detail expose Go aliases for the generated proto enums, with SDK-level constants for common values.
- Go examples are grouped by Python example category: `examples/chat`, `examples/chat_function_calling`, `examples/chat_structured_outputs`, `examples/chat_reasoning`, `examples/chat_deferred`, `examples/chat_image_understanding`, `examples/chat_stored`, and `examples/compaction`.
- Go examples use `context.Context`, explicit `(value, error)` handling, and iterator-style streams instead of Python sync generators and exception flow.

## Verification

```powershell
$root=(Resolve-Path .).Path; $env:GOMODCACHE=Join-Path $root '.tools\gomodcache'; $env:GOCACHE=Join-Path $root '.tools\gocache'; $env:PATH=(Join-Path $root '.tools\go\go\bin') + ';' + $env:PATH; & '.\.tools\go\go\bin\go.exe' test -count=1 ./...
```

The Go tests cover request construction, every Python `client.chat.create` setting, wrapper-only conversation and batch request IDs, role/content mapping, image default detail, file source validation, function tool JSON serialization, required tool choice, invalid agent count conversion, mutable append for messages, append conversion from indexed and unindexed responses, compact-context append replacement, invalid append input errors, non-streaming sample RPC mapping, local empty-message validation, structured parse schema mapping, structured parse JSON object fallback, structured parse server-side-tool indexing, structured parse decode errors, base response accessors, cost conversion, server-side tool usage counts, deprecated sample-batch request/index behavior, streaming request mapping, chunk accessors, streamed assistant choice accessors, response accumulation, tool-call chunk accumulation, multi-output stream auto-detection, deprecated stream-batch request/index/shared-response behavior, deferred start/poll request mapping, deferred response wrapping, deprecated defer-batch indexing, deferred expiration errors, stored completion get/delete request and response behavior, service-level compact context RPC mapping, compact response accessors, chat-local compaction message replacement, and example coverage for the official Python chat example categories.
