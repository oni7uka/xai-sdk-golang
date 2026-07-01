# Project Overview

This repository will contain a Go SDK for xAI APIs that mirrors the public feature surface of the official Python SDK while following Go best practices.

## Goals

- Provide an idiomatic Go client for the same xAI API families exposed by the official Python SDK.
- Keep resource names, concepts, and examples recognizable to Python SDK users.
- Use Go-native conventions for construction, cancellation, streaming, errors, testing, and package layout.
- Preserve access to generated protobuf types for advanced users without making raw protobuf objects the primary API.
- Require every public API, helper, validation rule, default, error behavior, stream behavior, and polling workflow to be traced to the official Python SDK implementation before implementing its Go counterpart.

## Non-Goals

- Do not implement an OpenAI-compatible REST-only SDK as the primary transport.
- Do not hide `context.Context` or replace Go error handling with panic-based APIs.
- Do not expose generated protobuf messages as the only ergonomic interface.
- Do not treat generated but undocumented proto services as public high-level APIs unless the Python SDK exposes them through its public modules.

## Reference Source

The official Python SDK is checked out locally for analysis at:

`D:\workpace\xai-sdk-golang\.tmp\xai-sdk-python`

Key source areas:

- `src/xai_sdk/client.py`
- `src/xai_sdk/sync/client.py`
- `src/xai_sdk/aio/client.py`
- `src/xai_sdk/chat.py`
- `src/xai_sdk/sync/chat.py`
- `src/xai_sdk/image.py`
- `src/xai_sdk/sync/image.py`
- `src/xai_sdk/video.py`
- `src/xai_sdk/sync/video.py`
- `src/xai_sdk/files.py`
- `src/xai_sdk/sync/files.py`
- `src/xai_sdk/collections.py`
- `src/xai_sdk/sync/collections.py`
- `src/xai_sdk/sync/batch.py`
- `src/xai_sdk/sync/models.py`
- `src/xai_sdk/sync/tokenizer.py`
- `src/xai_sdk/search.py`
- `src/xai_sdk/tools.py`
- `src/xai_sdk/telemetry/config.py`
- `src/xai_sdk/proto/v6/*`

## Implementation Rule

Before implementing any SDK feature, the implementer must inspect the official Python SDK source for the corresponding behavior and record the source file/function in the task notes or PR description. Go code should then replicate the Python SDK semantics using Go best practices.

This rule applies to:

- public client/resource methods
- helper constructors
- request option mapping
- input validation
- default values
- timeout and retry behavior
- auth and metadata behavior
- streaming accumulation
- polling loops
- response convenience accessors
- telemetry attributes
- error classification
- examples and documentation

If the Python SDK does not expose a high-level feature but only ships a generated proto stub, the Go SDK may generate the proto binding but must not add a high-level wrapper unless the design is explicitly amended.

## Go Conventions

- Every RPC-facing method accepts `context.Context`.
- Client configuration uses functional options.
- The SDK returns `(value, error)` and wraps gRPC errors without losing `status.Code`.
- Streaming uses iterator-style objects with `Next`, `Chunk`, `Response`, `Err`, and `Close` where applicable.
- Long-running polling respects context cancellation and configurable poll intervals.
- Public request/response wrappers expose typed convenience accessors and `Raw()` escape hatches.
- Package internals are split by resource and mapping responsibility.
