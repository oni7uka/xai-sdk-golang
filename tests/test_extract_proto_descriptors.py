import tempfile
import unittest
from pathlib import Path

from google.protobuf import descriptor_pb2

from scripts.extract_proto_descriptors import extract_file_descriptor_set


ROOT = Path(__file__).resolve().parents[1]
PYTHON_PROTO_V6 = ROOT / ".tmp" / "xai-sdk-python" / "src" / "xai_sdk" / "proto" / "v6"


class ExtractProtoDescriptorsTest(unittest.TestCase):
    def test_extracts_all_python_sdk_v6_descriptors_without_importing_grpc(self):
        with tempfile.TemporaryDirectory() as tmpdir:
            output_path = Path(tmpdir) / "xai_python_v6.protoset"

            descriptor_set = extract_file_descriptor_set(PYTHON_PROTO_V6, output_path)

            self.assertEqual(16, len(descriptor_set.file))
            names = {file.name for file in descriptor_set.file}
            self.assertIn("xai/api/v1/chat.proto", names)
            self.assertIn("xai/api/v1/collections.proto", names)
            self.assertIn("xai/api/v1/video.proto", names)
            self.assertTrue(output_path.exists())

            round_tripped = descriptor_pb2.FileDescriptorSet()
            round_tripped.ParseFromString(output_path.read_bytes())
            self.assertEqual(names, {file.name for file in round_tripped.file})


if __name__ == "__main__":
    unittest.main()
