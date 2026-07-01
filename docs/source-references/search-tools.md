# Search and Tools Source References

This file records the official Python SDK sources used before implementing Go SDK search parameters and server-side tool helpers.

## Python Source

- `.tmp/xai-sdk-python/src/xai_sdk/search.py`
- `.tmp/xai-sdk-python/src/xai_sdk/tools.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/chat_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/documents_pb2.py`
- `.tmp/xai-sdk-python/examples/sync/server_side_tools.py`
- `.tmp/xai-sdk-python/examples/sync/collections_tool.py`

## Observed Python Behavior

- `SearchParameters` is a dataclass with `sources`, `mode`, `from_date`, `to_date`, `return_citations`, and `max_search_results`.
- `SearchParameters._to_proto()` maps `mode` string values `"auto"`, `"on"`, and `"off"` to `AUTO_SEARCH_MODE`, `ON_SEARCH_MODE`, and `OFF_SEARCH_MODE`.
- `SearchParameters._to_proto()` converts non-`None` datetimes to protobuf timestamps, omits absent dates, copies sources, sets `return_citations`, and sets `max_search_results` only when provided.
- `web_source(...)` returns `chat_pb2.Source(web=chat_pb2.WebSource(...))` with optional `country`, `excluded_websites`, `allowed_websites`, and `safe_search`; `safe_search` defaults to `True`.
- `news_source(...)` returns `chat_pb2.Source(news=chat_pb2.NewsSource(...))` with optional `country`, `excluded_websites`, and `safe_search`; `safe_search` defaults to `True`.
- `x_source(...)` returns `chat_pb2.Source(x=chat_pb2.XSource(...))` with included/excluded handles and optional post favorite/view thresholds.
- `rss_source(links)` returns `chat_pb2.Source(rss=chat_pb2.RssSource(links=links))`.
- `web_search(...)` returns `chat_pb2.Tool(web_search=chat_pb2.WebSearch(...))`, optionally creating `WebSearchUserLocation` when any user-location field is provided.
- `x_search(...)` converts optional date arguments to timestamps and returns `chat_pb2.Tool(x_search=chat_pb2.XSearch(...))`.
- `code_execution()` returns `chat_pb2.Tool(code_execution=chat_pb2.CodeExecution())`.
- `collections_search(...)` returns `chat_pb2.Tool(collections_search=chat_pb2.CollectionsSearch(...))`, setting optional `limit`, `instructions`, and one retrieval-mode oneof.
- `collections_search(...)` accepts `"hybrid"`, `"semantic"`, or `"keyword"` retrieval-mode literals, or raw retrieval proto values.
- `mcp(...)` returns `chat_pb2.Tool(mcp=chat_pb2.MCP(...))`.
- `get_tool_call_type(tool_call)` returns `chat_pb2.ToolCallType.Name(tool_call.type).removeprefix("TOOL_CALL_TYPE_").lower()`.
- The official `server_side_tools.py` example combines `web_search`, `x_search`, `code_execution`, verbose streaming includes, streamed tool-call inspection, citations, usage, server-side tool usage, and cost.
- The official `collections_tool.py` example uses `collections_search(...)` as a server-side chat tool.

## Go Adaptation

- `SearchParameters` is a Go struct with a `Proto()` method returning `*xai_api.SearchParameters`.
- `SearchMode` is a Go alias for the generated protobuf enum, with `SearchModeAuto`, `SearchModeOn`, and `SearchModeOff` constants.
- `WithSearch(params)` adds typed search parameters to a chat request while preserving the existing raw `WithSearchParameters(*xai_api.SearchParameters)` escape hatch.
- `WebSource`, `NewsSource`, `XSource`, and `RSSSource` return generated source protos directly, matching Python helper return values.
- Source options map directly to Python helper arguments and do not add local exclusivity or count validation beyond the official Python implementation.
- `WebSearch`, `XSearchTool`, `CodeExecution`, `CollectionsSearch`, `MCPTool`, and `AttachmentSearch` return generated `*xai_api.Tool` values.
- `AttachmentSearch` is implemented because the active OpenSpec asks for it when represented by the shipped proto.
- `CollectionsSearch` uses a small Go `RetrievalMode` enum for the Python string literals and writes the corresponding oneof value.
- `GetToolCallType` lowercases the generated enum name after removing the `TOOL_CALL_TYPE_` prefix, matching Python behavior.
- `examples/server_side_tools/main.go` mirrors the Python server-side-tools example category with web search, X search, code execution, collections search, streamed tool-call inspection, citations, server-side tool usage, and cost display.

## Verification

```powershell
$root=(Resolve-Path .).Path; $env:GOMODCACHE=Join-Path $root '.tools\gomodcache'; $env:GOCACHE=Join-Path $root '.tools\gocache'; & '.\.tools\go\go\bin\go.exe' test -count=1 ./...
```

The Go tests cover typed search parameter conversion, source helper proto mapping, typed search chat option mapping, server-side web/X/code/collections/MCP/attachment tool helper mapping, tool-call type formatting, and server-side-tools example presence/compilation.
