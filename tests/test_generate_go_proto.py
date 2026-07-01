import unittest
from pathlib import Path

from scripts.generate_go_proto import build_generation_plan, build_protoc_command


ROOT = Path(__file__).resolve().parents[1]
PROTO_SRC = ROOT / "proto" / "src"


class GenerateGoProtoTest(unittest.TestCase):
    def test_builds_go_package_mappings_from_reconstructed_proto_packages(self):
        plan = build_generation_plan(PROTO_SRC, "github.com/xai-org/xai-sdk-golang")

        self.assertEqual(
            {
                "collections": "github.com/xai-org/xai-sdk-golang/proto/collections",
                "rag": "github.com/xai-org/xai-sdk-golang/proto/rag",
                "shared": "github.com/xai-org/xai-sdk-golang/proto/shared",
                "xai_api": "github.com/xai-org/xai-sdk-golang/proto/xai_api",
            },
            plan.package_imports,
        )
        self.assertIn(
            "Mxai/api/v1/chat.proto=github.com/xai-org/xai-sdk-golang/proto/xai_api",
            plan.go_options,
        )
        self.assertIn(
            "Mxai/api/v1/collections.proto=github.com/xai-org/xai-sdk-golang/proto/collections",
            plan.go_grpc_options,
        )
        self.assertIn("module=github.com/xai-org/xai-sdk-golang", plan.go_options)
        self.assertIn("xai/api/v1/video.proto", plan.proto_files)
        self.assertEqual(16, len(plan.proto_files))

    def test_builds_protoc_command_with_third_party_include_path(self):
        plan = build_generation_plan(PROTO_SRC, "github.com/xai-org/xai-sdk-golang")

        command = build_protoc_command(
            Path(".tools/protoc/bin/protoc.exe"),
            PROTO_SRC,
            plan,
            Path("."),
            extra_proto_paths=[Path("proto/third_party")],
        )

        self.assertIn(f"--proto_path={PROTO_SRC}", command)
        self.assertIn(f"--proto_path={Path('proto/third_party')}", command)
        self.assertIn("--go_out=.", command)


if __name__ == "__main__":
    unittest.main()
