# Client and Transport Source References

This file records the official Python SDK sources used before implementing the Go SDK client and transport foundation.

## Python Source

- `.tmp/xai-sdk-python/src/xai_sdk/client.py`
- `.tmp/xai-sdk-python/src/xai_sdk/interceptors.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/client.py`
- `.tmp/xai-sdk-python/src/xai_sdk/aio/client.py`
- `.tmp/xai-sdk-python/src/xai_sdk/__about__.py`

## Observed Python Behavior

- `BaseClient` accepts `api_key`, `management_api_key`, `api_host`, `management_api_host`, `metadata`, `channel_options`, `timeout`, and `use_insecure_channel`.
- The sync and async clients read `XAI_API_KEY` when no API key is passed and fail early when no API key is available.
- The management key is optional and defaults from `XAI_MANAGEMENT_KEY`; collections performs later management-channel checks.
- Default API host is `api.x.ai`.
- Default management API host is `management-api.x.ai`.
- Default RPC timeout is `27 * 60` seconds.
- Default send and receive message limits are `20 * (1 << 20)` bytes.
- Default retry service config retries `UNAVAILABLE` with max attempts `5`, initial backoff `0.1s`, max backoff `1s`, and multiplier `2`.
- Default keepalive settings are time `30000ms`, timeout `10000ms`, permit without calls, and no HTTP/2 max-pings-without-data limit.
- Metadata includes `xai-sdk-version` and `xai-sdk-language` on every call, plus caller metadata and `authorization: Bearer <key>`.
- The sync client creates resource clients for `auth`, `batch`, `chat`, `collections`, `files`, `image`, `models`, `tokenize`, and `video`.
- The sync client close method closes the optional management channel and then the API channel.

## Go Adaptation

- `NewClient(options ...Option)` builds one Go client with context-aware RPC methods instead of separate sync and async clients.
- `WithAPIKey` and `XAI_API_KEY` mirror Python API key resolution.
- `WithManagementAPIKey` and `XAI_MANAGEMENT_KEY` mirror Python management key resolution.
- `WithHost`, `WithManagementHost`, `WithTimeout`, `WithMetadata`, `WithInsecure`, and `WithDialOption` cover Python constructor settings using Go functional options.
- The internal gRPC client uses `grpc.NewClient` with default service config, message-size call options, keepalive parameters, and unary/stream interceptors for metadata and default timeout.
- Secure channels use TLS credentials by default; `WithInsecure` uses insecure credentials for local/fake servers and development.
- The metadata interceptor sends Go SDK metadata as `go/<version>` and `go/<runtime.Version()>`.
- The timeout interceptor applies the Python default timeout when the caller context does not already have a deadline, preserving Go caller cancellation semantics.
- `Client.Close()` closes the optional management connection and API connection.
- The Auth resource currently exposes `GetAPIKeyInfo(ctx)` as the first high-level resource method, mapped from Python `client.auth.get_api_key_info()`.

## Verification

```powershell
$root=(Resolve-Path .).Path; $env:GOMODCACHE=Join-Path $root '.tools\gomodcache'; $env:GOCACHE=Join-Path $root '.tools\gocache'; $env:PATH=(Join-Path $root '.tools\go\go\bin') + ';' + $env:PATH; & '.\.tools\go\go\bin\go.exe' test ./...
```

The Go tests use a credential-free in-process fake Auth gRPC server to verify authorization metadata, custom metadata, SDK metadata, default timeout, resource initialization, management key resolution, and close behavior.

## Example Parity

Python source:

- `.tmp/xai-sdk-python/examples/sync/auth.py`

Go adaptation:

- `examples/auth/main.go` mirrors `client.auth.get_api_key_info()` with Go `context.Context`, explicit error handling, and `defer client.Close()`.
