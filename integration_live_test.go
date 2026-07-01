package xai

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestLiveAuthGetAPIKeyInfo(t *testing.T) {
	if os.Getenv("XAI_RUN_INTEGRATION_TESTS") != "1" {
		t.Skip("set XAI_RUN_INTEGRATION_TESTS=1 and XAI_API_KEY to run live xAI integration tests")
	}
	if os.Getenv("XAI_API_KEY") == "" {
		t.Skip("set XAI_API_KEY to run live xAI integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	defer client.Close()

	info, err := client.Auth.GetAPIKeyInfo(ctx)
	if err != nil {
		t.Fatalf("GetAPIKeyInfo() err = %v", err)
	}
	if info.GetApiKeyId() == "" && info.GetRedactedApiKey() == "" {
		t.Fatalf("GetAPIKeyInfo() returned no API key identity fields: %#v", info)
	}
}
