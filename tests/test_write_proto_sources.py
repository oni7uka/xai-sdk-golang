import tempfile
import unittest
from pathlib import Path

from scripts.write_proto_sources import write_proto_sources


ROOT = Path(__file__).resolve().parents[1]
PROTOSET = ROOT / "proto" / "xai_python_v6.protoset"


class WriteProtoSourcesTest(unittest.TestCase):
    def test_writes_reconstructed_proto_sources_from_descriptor_set(self):
        with tempfile.TemporaryDirectory() as tmpdir:
            output_dir = Path(tmpdir)

            written = write_proto_sources(PROTOSET, output_dir)

            self.assertEqual(16, len(written))

            chat_proto = output_dir / "xai" / "api" / "v1" / "chat.proto"
            models_proto = output_dir / "xai" / "api" / "v1" / "models.proto"
            self.assertTrue(chat_proto.exists())
            self.assertTrue(models_proto.exists())

            chat = chat_proto.read_text(encoding="utf-8")
            self.assertIn('syntax = "proto3";', chat)
            self.assertIn("package xai_api;", chat)
            self.assertIn('import "google/protobuf/timestamp.proto";', chat)
            self.assertIn('import "xai/api/v1/usage.proto";', chat)
            self.assertIn("message GetCompletionsRequest", chat)
            self.assertIn("optional int32 n = 8;", chat)
            self.assertIn("repeated Message messages = 1;", chat)
            self.assertIn("map<string, string> extra_headers = 6;", chat)
            self.assertIn("service Chat", chat)
            self.assertIn("rpc GetCompletion(GetCompletionsRequest) returns (GetChatCompletionResponse);", chat)
            self.assertIn(
                "rpc GetCompletionChunk(GetCompletionsRequest) returns (stream GetChatCompletionChunk);",
                chat,
            )

            batch = (output_dir / "xai" / "api" / "v1" / "batch.proto").read_text(encoding="utf-8")
            self.assertIn("repeated BatchRequestMetadata.State status = 4;", batch)

            models = models_proto.read_text(encoding="utf-8")
            self.assertIn("service Models", models)
            self.assertIn("rpc ListLanguageModels(google.protobuf.Empty) returns (ListLanguageModelsResponse);", models)


if __name__ == "__main__":
    unittest.main()
