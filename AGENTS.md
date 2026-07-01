# AGENTS.md

## Read This First

Before analysis, design, documentation, or code changes, every agent must read
the active OpenSpec documents:

- `openspec/project.md`
- `openspec/changes/port-xai-python-sdk-to-go/proposal.md`
- `openspec/changes/port-xai-python-sdk-to-go/design.md`
- `openspec/changes/port-xai-python-sdk-to-go/tasks.md`
- `openspec/changes/port-xai-python-sdk-to-go/specs/xai-go-sdk/spec.md`

Do not rely on this file alone. The OpenSpec is the source of truth for scope,
sequencing, and acceptance criteria. If an implementation idea conflicts with
OpenSpec, stop and update or clarify the spec before coding.

After changing behavior, API shape, examples, or documentation, validate the
active change before claiming completion:

```powershell
npx.cmd openspec validate port-xai-python-sdk-to-go --strict
```

## Project Intent

This repository is for an idiomatic Go SDK that mirrors the official xAI Python SDK feature surface. The SDK must be Go-native in API shape, but Python-source-first in behavior.

Do not implement features from memory or from a guessed API shape. For every public method, helper, option, validation rule, default, stream behavior, polling loop, telemetry attribute, or response accessor:

1. Inspect the corresponding official Python SDK implementation under `.tmp/xai-sdk-python`.
2. Record the Python source file, class/function, and relevant proto type in task notes or the PR description.
3. Recreate the same semantics in Go using Go best practices.

If the Python SDK only ships a generated proto stub and does not expose a high-level wrapper, generate the binding if needed, but do not invent a high-level Go wrapper unless OpenSpec is amended.

## Karpathy Guidelines For This Repo

### Think Before Coding

State assumptions explicitly. If requirements are ambiguous, ask or propose the smallest concrete interpretation. Do not hide uncertainty behind implementation.

Before any multi-file change, summarize:

- what Python SDK source was checked
- what Go behavior will mirror it
- what is intentionally different because of Go conventions
- how success will be verified

### Simplicity First

Write the minimum code that satisfies the OpenSpec and the verified Python behavior.

Avoid:

- speculative abstractions
- extra compatibility modes
- unsupported REST fallbacks
- convenience APIs not present in Python or OpenSpec
- clever generic frameworks where simple typed code is clearer

Prefer small, explicit packages and functions with obvious responsibilities.

### Surgical Changes

Touch only files required for the current task. Do not reformat unrelated files, rename unrelated APIs, or clean up code outside the task boundary.

When editing generated protobuf code, only modify generation inputs or scripts. Do not hand-edit generated files except for documented emergency patches.

### Goal-Driven Execution

Convert every task into verifiable success criteria before coding.

Examples:

- "Implement chat sampling" means: map Python `client.chat.create` and `Chat.sample`, write request-mapping tests, fake gRPC server tests, response accessor tests, and an example.
- "Implement video generation" means: inspect Python video polling, reproduce success/failure/expired/context-canceled paths, and test them with a fake server.
- "Implement files upload" means: inspect Python chunking/progress behavior, reproduce it with Go `io.Reader` and path helpers, and test chunk boundaries.

Do not claim completion until the relevant tests or checks have run.

## Go SDK Conventions

- All RPC-facing methods accept `context.Context`.
- Constructors use functional options.
- Return `(value, error)`; do not panic for user or network errors.
- Preserve gRPC status codes so callers can use `status.Code(err)`.
- Streaming APIs use iterator-style objects such as `Next`, `Chunk`, `Response`, `Err`, and `Close`.
- Long-running operations must respect context cancellation.
- Public wrappers expose convenient typed accessors and a `Raw()` protobuf escape hatch.
- Keep generated proto packages importable for advanced users.

## Verification Expectations

Normal verification should be local and credential-free:

- unit tests for option-to-proto mapping
- fake gRPC server tests for RPC behavior
- stream accumulation tests
- polling tests with context cancellation
- file chunking tests
- validation/error tests

Live xAI integration tests must be optional and skipped unless credentials are explicitly configured.

## Documentation Expectations

Documentation and examples must follow the same source-first rule as code. Each example should correspond to a Python SDK example category or an OpenSpec requirement.

When adding or changing public API, update the parity matrix or relevant OpenSpec task notes so future agents can see which Python behavior has been covered.
