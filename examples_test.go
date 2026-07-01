package xai

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFoundationExamplesExist(t *testing.T) {
	for _, path := range []string{
		filepath.Join("examples", "auth", "main.go"),
		filepath.Join("examples", "chat", "main.go"),
		filepath.Join("examples", "chat_deferred", "main.go"),
		filepath.Join("examples", "chat_function_calling", "main.go"),
		filepath.Join("examples", "chat_image_understanding", "main.go"),
		filepath.Join("examples", "chat_reasoning", "main.go"),
		filepath.Join("examples", "chat_stored", "main.go"),
		filepath.Join("examples", "chat_structured_outputs", "main.go"),
		filepath.Join("examples", "compaction", "main.go"),
		filepath.Join("examples", "models", "main.go"),
		filepath.Join("examples", "tokenizer", "main.go"),
		filepath.Join("examples", "server_side_tools", "main.go"),
		filepath.Join("examples", "image", "main.go"),
		filepath.Join("examples", "video", "main.go"),
		filepath.Join("examples", "files", "main.go"),
		filepath.Join("examples", "files_chat", "main.go"),
		filepath.Join("examples", "inline_files_chat", "main.go"),
		filepath.Join("examples", "batch", "main.go"),
		filepath.Join("examples", "collections", "main.go"),
		filepath.Join("examples", "telemetry", "main.go"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected example %s to exist: %v", path, err)
		}
	}
}
