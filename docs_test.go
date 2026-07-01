package xai

import (
	"os"
	"strings"
	"testing"
)

func TestDocumentationAuditFilesExistAndCoverRequiredSections(t *testing.T) {
	required := map[string][]string{
		"README.md": {
			"## Installation",
			"## Authentication",
			"## Chat",
			"## Streaming",
			"## Image",
			"## Video",
			"## Files",
			"## Batch",
			"## Collections",
			"## Telemetry",
			"## Timeouts",
			"## Retries",
			"## Errors",
			"## Raw Proto Access",
		},
		"docs/parity-matrix.md": {
			"| Python SDK | Go SDK | Status |",
			"client.chat.create",
			"client.image.sample",
			"client.video.generate",
			"client.files.upload",
			"client.collections.create",
			"xai_sdk.telemetry.Telemetry",
		},
		"docs/proto-regeneration.md": {
			"## Source",
			"## Regeneration",
			"scripts/extract_proto_descriptors.py",
			"scripts/write_proto_sources.py",
			"scripts/generate_go_proto.py",
			"proto/xai_python_v6.protoset",
		},
	}

	for path, sections := range required {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("expected documentation file %s to exist: %v", path, err)
		}
		content := string(data)
		for _, section := range sections {
			if !strings.Contains(content, section) {
				t.Fatalf("%s missing required content %q", path, section)
			}
		}
	}
}

func TestOptionalIntegrationTestEntryPointIsCredentialGated(t *testing.T) {
	data, err := os.ReadFile("integration_live_test.go")
	if err != nil {
		t.Fatalf("expected optional live integration test entry point to exist: %v", err)
	}
	content := string(data)
	for _, required := range []string{
		"XAI_RUN_INTEGRATION_TESTS",
		"XAI_API_KEY",
		"t.Skip",
		"GetAPIKeyInfo",
	} {
		if !strings.Contains(content, required) {
			t.Fatalf("integration_live_test.go missing required guard or smoke call %q", required)
		}
	}
}
