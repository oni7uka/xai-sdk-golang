# Change: Port Official xAI Python SDK Feature Surface to Go

## Why

The official xAI Python SDK exposes a gRPC-based, resource-oriented client for chat, images, videos, models, tokenization, files, batches, collections, search/tool helpers, auth, and telemetry. This repository should provide a Go SDK with equivalent capability coverage while matching Go developer expectations around contexts, options, errors, streaming, and package structure.

## What Changes

- Create an idiomatic Go module for the xAI SDK.
- Add a source-first implementation workflow: every Go feature must be designed from the official Python SDK implementation before code is written.
- Generate or reconstruct Go protobuf bindings for the same proto services shipped in the Python SDK.
- Build a `Client` that owns gRPC channels and exposes resource clients analogous to Python's `client.chat`, `client.image`, `client.video`, `client.models`, `client.tokenize`, `client.files`, `client.batch`, `client.collections`, and `client.auth`.
- Implement high-level Go wrappers for all public Python SDK resource methods.
- Implement helper packages/functions for chat messages, content, tools, search parameters, service tiers, image/video option conversion, file upload/download helpers, and telemetry setup.
- Add examples that correspond to the official Python examples.
- Add tests around request mapping, validation, streaming accumulation, polling, file chunking, option behavior, and gRPC error handling.

## Impact

- The first production implementation will be gRPC-first, not REST-first.
- The design requires a proto acquisition step before high-level implementation can be complete.
- Implementation tasks must include a Python-source review step before writing Go code.
- The SDK will have several packages, but the top-level package remains the primary entry point for common usage.
- Some Python constructs will be adapted:
  - Python sync and async clients become one Go client, because Go's `context.Context` and goroutines cover cancellation/concurrency.
  - Python generator streams become Go stream iterators.
  - Python Pydantic structured output becomes Go JSON schema or generic decode helpers.
  - Python dict/TypedDict helpers become typed structs and option builders.

## Out of Scope

- Building a separate REST/OpenAI-compatible SDK.
- Re-implementing server behavior locally.
- Adding high-level wrappers for proto services that exist only as generated Python proto files and are not exposed through Python SDK public resources.
