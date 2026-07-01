"""Generate Go protobuf and gRPC bindings from reconstructed xAI protos.

Python source reference:
- .tmp/xai-sdk-python/src/xai_sdk/proto/v6/*_pb2.py defines the official
  descriptor package names and services.
- proto/src is reconstructed from those descriptors by write_proto_sources.py.

This script keeps Go package mapping deterministic. Do not hand-edit generated
protobuf files; update the descriptor/source generation path instead.
"""

from __future__ import annotations

import argparse
import os
import re
import subprocess
from dataclasses import dataclass
from pathlib import Path


DEFAULT_MODULE = "github.com/xai-org/xai-sdk-golang"
_PACKAGE_RE = re.compile(r"^package\s+([^;]+);", re.MULTILINE)


@dataclass(frozen=True)
class GenerationPlan:
    package_imports: dict[str, str]
    file_imports: dict[str, str]
    go_options: list[str]
    go_grpc_options: list[str]
    proto_files: list[str]


def _proto_package(path: Path) -> str:
    match = _PACKAGE_RE.search(path.read_text(encoding="utf-8"))
    if match is None:
        raise ValueError(f"missing proto package in {path}")
    return match.group(1)


def _go_import_path(module_path: str, proto_package: str) -> str:
    return f"{module_path}/proto/{proto_package}"


def build_generation_plan(proto_src: Path, module_path: str = DEFAULT_MODULE) -> GenerationPlan:
    proto_src = Path(proto_src)
    proto_paths = sorted(proto_src.glob("xai/api/v1/*.proto"))
    if not proto_paths:
        raise ValueError(f"no xAI proto sources found under {proto_src}")

    package_imports: dict[str, str] = {}
    file_imports: dict[str, str] = {}
    proto_files: list[str] = []

    for path in proto_paths:
        relative_name = path.relative_to(proto_src).as_posix()
        proto_files.append(relative_name)
        package = _proto_package(path)
        package_imports.setdefault(package, _go_import_path(module_path, package))
        file_imports[relative_name] = package_imports[package]

    mappings = [f"M{name}={import_path}" for name, import_path in sorted(file_imports.items())]
    options = [f"module={module_path}", *mappings]
    return GenerationPlan(
        package_imports=dict(sorted(package_imports.items())),
        file_imports=dict(sorted(file_imports.items())),
        go_options=options,
        go_grpc_options=list(options),
        proto_files=proto_files,
    )


def build_protoc_command(
    protoc: Path,
    proto_src: Path,
    plan: GenerationPlan,
    output_dir: Path,
    extra_proto_paths: list[Path] | None = None,
) -> list[str]:
    proto_path_options = [f"--proto_path={proto_src}"]
    for path in extra_proto_paths or []:
        proto_path_options.append(f"--proto_path={path}")

    command = [
        str(protoc),
        *proto_path_options,
        f"--go_out={output_dir}",
        *[f"--go_opt={option}" for option in plan.go_options],
        f"--go-grpc_out={output_dir}",
        *[f"--go-grpc_opt={option}" for option in plan.go_grpc_options],
        *plan.proto_files,
    ]
    return command


def _default_protoc() -> Path:
    suffix = ".exe" if os.name == "nt" else ""
    local = Path(".tools") / "protoc" / "bin" / f"protoc{suffix}"
    return local if local.exists() else Path(f"protoc{suffix}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--proto-src", type=Path, default=Path("proto") / "src")
    parser.add_argument("--module", default=DEFAULT_MODULE)
    parser.add_argument("--out", type=Path, default=Path("."))
    parser.add_argument("--protoc", type=Path, default=_default_protoc())
    parser.add_argument("--plugin-bin", type=Path, default=Path(".tools") / "bin")
    parser.add_argument("--extra-proto-path", action="append", type=Path, default=[])
    args = parser.parse_args()

    plan = build_generation_plan(args.proto_src, args.module)
    extra_proto_paths = list(args.extra_proto_path)
    default_third_party = Path("proto") / "third_party"
    if default_third_party.exists() and default_third_party not in extra_proto_paths:
        extra_proto_paths.append(default_third_party)
    command = build_protoc_command(args.protoc, args.proto_src, plan, args.out, extra_proto_paths)

    env = os.environ.copy()
    plugin_bin = str(args.plugin_bin.resolve())
    env["PATH"] = plugin_bin + os.pathsep + env.get("PATH", "")

    subprocess.run(command, check=True, env=env)
    print(f"generated Go protobuf bindings for {len(plan.proto_files)} proto files")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
