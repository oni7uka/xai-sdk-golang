# Proto Regeneration

This repository uses the official Python SDK generated protobuf descriptors as the source of truth for Go bindings.

## Source

The official Python SDK checkout is expected at:

```text
.tmp/xai-sdk-python
```

The Python package ships generated v6 protobuf modules but not original `.proto` files:

```text
.tmp/xai-sdk-python/src/xai_sdk/proto/v6/*_pb2.py
```

Each generated module stores a serialized `FileDescriptorProto` via `AddSerializedFile(...)`. The regeneration path extracts those descriptors without importing the SDK, reconstructs readable `.proto` sources, then runs Go protobuf generation.

Important artifacts:

- `proto/xai_python_v6.protoset`
- `proto/src/xai/api/v1/*.proto`
- `proto/xai_api/*.pb.go`
- `proto/collections/*.pb.go`
- `proto/rag/*.pb.go`
- `proto/shared/*.pb.go`

## Regeneration

Run from the repository root:

```powershell
py scripts/extract_proto_descriptors.py .tmp\xai-sdk-python\src\xai_sdk\proto\v6 proto\xai_python_v6.protoset
py scripts/write_proto_sources.py proto\xai_python_v6.protoset proto\src
py scripts/generate_go_proto.py
```

The scripts are:

- `scripts/extract_proto_descriptors.py`
- `scripts/write_proto_sources.py`
- `scripts/generate_go_proto.py`

`scripts/generate_go_proto.py` expects `protoc` and the Go protobuf plugins to be available. It first looks for local tooling under `.tools`, then falls back to executables on `PATH`.

The default module path used in generation is:

```text
github.com/xai-org/xai-sdk-golang
```

## Package Mapping

Go import paths are derived deterministically from proto package names:

| Proto package | Go package |
|---|---|
| `xai_api` | `github.com/xai-org/xai-sdk-golang/proto/xai_api` |
| `collections` | `github.com/xai-org/xai-sdk-golang/proto/collections` |
| `rag` | `github.com/xai-org/xai-sdk-golang/proto/rag` |
| `shared` | `github.com/xai-org/xai-sdk-golang/proto/shared` |

Do not hand-edit generated `.pb.go` or `_grpc.pb.go` files. Regenerate them from descriptors instead.

## Verification

After regeneration, run:

```powershell
py -m unittest discover -v
$root=(Resolve-Path .).Path
$env:GOMODCACHE=Join-Path $root '.tools\gomodcache'
$env:GOCACHE=Join-Path $root '.tools\gocache'
& '.\.tools\go\go\bin\go.exe' test -count=1 ./...
npx.cmd openspec validate port-xai-python-sdk-to-go --strict
```

The Python tests cover descriptor extraction, reconstructed `.proto` writing, and Go generation command planning.
