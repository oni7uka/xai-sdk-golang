"""Write reconstructed .proto sources from the official Python SDK descriptors.

Python source reference:
- .tmp/xai-sdk-python/src/xai_sdk/proto/v6/*_pb2.py stores FileDescriptorProto bytes.
- proto/xai_python_v6.protoset is generated from those descriptors.

The output is a readable source artifact for review and future code generation.
It is intentionally descriptor-driven; do not hand-edit generated proto sources.
"""

from __future__ import annotations

import argparse
from pathlib import Path

from google.protobuf import descriptor_pb2


_SCALAR_TYPES = {
    descriptor_pb2.FieldDescriptorProto.TYPE_DOUBLE: "double",
    descriptor_pb2.FieldDescriptorProto.TYPE_FLOAT: "float",
    descriptor_pb2.FieldDescriptorProto.TYPE_INT64: "int64",
    descriptor_pb2.FieldDescriptorProto.TYPE_UINT64: "uint64",
    descriptor_pb2.FieldDescriptorProto.TYPE_INT32: "int32",
    descriptor_pb2.FieldDescriptorProto.TYPE_FIXED64: "fixed64",
    descriptor_pb2.FieldDescriptorProto.TYPE_FIXED32: "fixed32",
    descriptor_pb2.FieldDescriptorProto.TYPE_BOOL: "bool",
    descriptor_pb2.FieldDescriptorProto.TYPE_STRING: "string",
    descriptor_pb2.FieldDescriptorProto.TYPE_BYTES: "bytes",
    descriptor_pb2.FieldDescriptorProto.TYPE_UINT32: "uint32",
    descriptor_pb2.FieldDescriptorProto.TYPE_SFIXED32: "sfixed32",
    descriptor_pb2.FieldDescriptorProto.TYPE_SFIXED64: "sfixed64",
    descriptor_pb2.FieldDescriptorProto.TYPE_SINT32: "sint32",
    descriptor_pb2.FieldDescriptorProto.TYPE_SINT64: "sint64",
}


def _relative_type_name(type_name: str, package: str) -> str:
    type_name = type_name.lstrip(".")
    if package and type_name.startswith(package + "."):
        return type_name[len(package) + 1 :]
    return type_name


def _type_name(field: descriptor_pb2.FieldDescriptorProto, package: str) -> str:
    if field.type in (
        descriptor_pb2.FieldDescriptorProto.TYPE_MESSAGE,
        descriptor_pb2.FieldDescriptorProto.TYPE_ENUM,
        descriptor_pb2.FieldDescriptorProto.TYPE_GROUP,
    ):
        return _relative_type_name(field.type_name, package)
    return _SCALAR_TYPES[field.type]


def _collect_map_entries(
    message: descriptor_pb2.DescriptorProto,
    package: str,
    parents: tuple[str, ...],
    entries: dict[str, descriptor_pb2.DescriptorProto],
) -> None:
    current = (*parents, message.name)
    full_name = ".".join((package, *current)) if package else ".".join(current)
    if message.options.map_entry:
        entries[full_name] = message
        return
    for nested in message.nested_type:
        _collect_map_entries(nested, package, current, entries)


def _map_field_type(
    field: descriptor_pb2.FieldDescriptorProto,
    package: str,
    map_entries: dict[str, descriptor_pb2.DescriptorProto],
) -> str | None:
    if field.label != descriptor_pb2.FieldDescriptorProto.LABEL_REPEATED:
        return None
    if field.type != descriptor_pb2.FieldDescriptorProto.TYPE_MESSAGE:
        return None
    entry = map_entries.get(field.type_name.lstrip("."))
    if entry is None:
        return None
    key = next(item for item in entry.field if item.name == "key")
    value = next(item for item in entry.field if item.name == "value")
    return f"map<{_type_name(key, package)}, {_type_name(value, package)}>"


def _field_label(field: descriptor_pb2.FieldDescriptorProto) -> str:
    if field.label == descriptor_pb2.FieldDescriptorProto.LABEL_REPEATED:
        return "repeated "
    if field.proto3_optional:
        return "optional "
    return ""


def _format_field(
    field: descriptor_pb2.FieldDescriptorProto,
    indent: str,
    package: str,
    map_entries: dict[str, descriptor_pb2.DescriptorProto],
) -> str:
    map_type = _map_field_type(field, package, map_entries)
    if map_type is not None:
        return f"{indent}{map_type} {field.name} = {field.number};"
    return f"{indent}{_field_label(field)}{_type_name(field, package)} {field.name} = {field.number};"


def _format_enum(enum: descriptor_pb2.EnumDescriptorProto, indent: str = "") -> list[str]:
    lines = [f"{indent}enum {enum.name} {{"]
    child_indent = indent + "  "
    for value in enum.value:
        lines.append(f"{child_indent}{value.name} = {value.number};")
    lines.append(f"{indent}}}")
    return lines


def _format_message(
    message: descriptor_pb2.DescriptorProto,
    package: str,
    map_entries: dict[str, descriptor_pb2.DescriptorProto],
    indent: str = "",
) -> list[str]:
    lines = [f"{indent}message {message.name} {{"]
    child_indent = indent + "  "

    for nested in message.nested_type:
        if nested.options.map_entry:
            continue
        lines.extend(_format_message(nested, package, map_entries, child_indent))
        lines.append("")

    for enum in message.enum_type:
        lines.extend(_format_enum(enum, child_indent))
        lines.append("")

    real_oneofs = [
        (index, oneof.name)
        for index, oneof in enumerate(message.oneof_decl)
        if not oneof.name.startswith("_")
    ]

    oneof_field_indexes = {index for index, _ in real_oneofs}
    fields_by_oneof: dict[int, list[descriptor_pb2.FieldDescriptorProto]] = {
        index: [] for index, _ in real_oneofs
    }
    normal_fields: list[descriptor_pb2.FieldDescriptorProto] = []

    for field in message.field:
        if field.HasField("oneof_index") and field.oneof_index in oneof_field_indexes:
            fields_by_oneof[field.oneof_index].append(field)
        else:
            normal_fields.append(field)

    for field in normal_fields:
        lines.append(_format_field(field, child_indent, package, map_entries))

    for index, name in real_oneofs:
        lines.append(f"{child_indent}oneof {name} {{")
        for field in fields_by_oneof[index]:
            lines.append(_format_field(field, child_indent + "  ", package, map_entries))
        lines.append(f"{child_indent}}}")

    lines.append(f"{indent}}}")
    return lines


def _format_service(service: descriptor_pb2.ServiceDescriptorProto, package: str) -> list[str]:
    lines = [f"service {service.name} {{"]
    for method in service.method:
        client_stream = "stream " if method.client_streaming else ""
        server_stream = "stream " if method.server_streaming else ""
        input_type = _relative_type_name(method.input_type, package)
        output_type = _relative_type_name(method.output_type, package)
        lines.append(f"  rpc {method.name}({client_stream}{input_type}) returns ({server_stream}{output_type});")
    lines.append("}")
    return lines


def _format_file(file_proto: descriptor_pb2.FileDescriptorProto) -> str:
    lines = ['syntax = "proto3";', ""]
    map_entries: dict[str, descriptor_pb2.DescriptorProto] = {}
    for message in file_proto.message_type:
        _collect_map_entries(message, file_proto.package, (), map_entries)

    if file_proto.package:
        lines.extend([f"package {file_proto.package};", ""])

    for dependency in file_proto.dependency:
        lines.append(f'import "{dependency}";')
    if file_proto.dependency:
        lines.append("")

    for enum in file_proto.enum_type:
        lines.extend(_format_enum(enum))
        lines.append("")

    for message in file_proto.message_type:
        lines.extend(_format_message(message, file_proto.package, map_entries))
        lines.append("")

    for service in file_proto.service:
        lines.extend(_format_service(service, file_proto.package))
        lines.append("")

    while lines and lines[-1] == "":
        lines.pop()
    return "\n".join(lines) + "\n"


def write_proto_sources(protoset_path: Path, output_dir: Path) -> list[Path]:
    protoset_path = Path(protoset_path)
    output_dir = Path(output_dir)

    descriptor_set = descriptor_pb2.FileDescriptorSet()
    descriptor_set.ParseFromString(protoset_path.read_bytes())

    written: list[Path] = []
    for file_proto in descriptor_set.file:
        output_path = output_dir / file_proto.name
        output_path.parent.mkdir(parents=True, exist_ok=True)
        output_path.write_text(_format_file(file_proto), encoding="utf-8", newline="\n")
        written.append(output_path)
    return written


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("protoset", type=Path, help="FileDescriptorSet produced by extract_proto_descriptors.py.")
    parser.add_argument("output_dir", type=Path, help="Directory to write reconstructed .proto files.")
    args = parser.parse_args()

    written = write_proto_sources(args.protoset, args.output_dir)
    print(f"wrote {len(written)} proto sources to {args.output_dir}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
