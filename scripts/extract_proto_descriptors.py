"""Extract protobuf descriptors from the official Python SDK generated pb2 files.

Python source reference:
- .tmp/xai-sdk-python/src/xai_sdk/proto/__init__.py selects v6 modules for protobuf 6.
- .tmp/xai-sdk-python/src/xai_sdk/proto/v6/*_pb2.py stores descriptors via AddSerializedFile(...).

This script intentionally parses generated files instead of importing them so it
does not require grpcio or the Python SDK package to be importable.
"""

from __future__ import annotations

import argparse
import ast
from pathlib import Path

from google.protobuf import descriptor_pb2


def _serialized_descriptor_from_pb2(path: Path) -> bytes:
    module = ast.parse(path.read_text(encoding="utf-8"), filename=str(path))
    for node in ast.walk(module):
        if not isinstance(node, ast.Call):
            continue
        if not isinstance(node.func, ast.Attribute):
            continue
        if node.func.attr != "AddSerializedFile":
            continue
        if not node.args:
            break
        value = ast.literal_eval(node.args[0])
        if isinstance(value, bytes):
            return value
        break
    raise ValueError(f"could not find AddSerializedFile bytes in {path}")


def extract_file_descriptor_set(proto_dir: Path, output_path: Path | None = None) -> descriptor_pb2.FileDescriptorSet:
    proto_dir = Path(proto_dir)
    descriptor_set = descriptor_pb2.FileDescriptorSet()

    for path in sorted(proto_dir.glob("*_pb2.py")):
        serialized = _serialized_descriptor_from_pb2(path)
        descriptor = descriptor_pb2.FileDescriptorProto()
        descriptor.ParseFromString(serialized)
        descriptor_set.file.append(descriptor)

    if output_path is not None:
        output_path = Path(output_path)
        output_path.parent.mkdir(parents=True, exist_ok=True)
        output_path.write_bytes(descriptor_set.SerializeToString())

    return descriptor_set


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("proto_dir", type=Path, help="Directory containing generated *_pb2.py files.")
    parser.add_argument("output", type=Path, help="Path to write FileDescriptorSet bytes.")
    args = parser.parse_args()

    descriptor_set = extract_file_descriptor_set(args.proto_dir, args.output)
    print(f"wrote {len(descriptor_set.file)} descriptors to {args.output}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
