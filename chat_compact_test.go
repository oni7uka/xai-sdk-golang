package xai

import (
	"context"
	"testing"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
)

func TestChatCompactContextCallsRPCAndWrapsResponse(t *testing.T) {
	server := newChatBufconnServer(t)
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	response, err := client.Chat.CompactContext(
		context.Background(),
		"grok-4.3",
		System("system seed"),
		User("hello"),
	)
	if err != nil {
		t.Fatalf("CompactContext() err = %v", err)
	}

	if server.compact == nil {
		t.Fatal("server did not receive CompactContext request")
	}
	if got := server.compact.GetModel(); got != "grok-4.3" {
		t.Fatalf("compact model = %q, want grok-4.3", got)
	}
	if len(server.compact.GetInput()) != 2 {
		t.Fatalf("compact input length = %d, want 2", len(server.compact.GetInput()))
	}
	if got := server.compact.GetInput()[0].GetRole(); got != xaipb.MessageRole_ROLE_SYSTEM {
		t.Fatalf("input[0] role = %v, want system", got)
	}
	if got := response.ID(); got != "compact-1" {
		t.Fatalf("compact id = %q, want compact-1", got)
	}
	if got := response.EncryptedContent(); got != "compact-encrypted" {
		t.Fatalf("compact encrypted content = %q, want compact-encrypted", got)
	}
	if got := response.DroppedMessageCount(); got != 2 {
		t.Fatalf("dropped message count = %d, want 2", got)
	}
	if got := response.Usage().GetTotalTokens(); got != 7 {
		t.Fatalf("usage total tokens = %d, want 7", got)
	}
}

func TestChatCompactUsesCurrentRequestAndAppliesCompaction(t *testing.T) {
	server := newChatBufconnServer(t)
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create(
		"grok-4.3",
		WithMessages(System("system seed"), User("hello")),
	)
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	response, err := chat.Compact(context.Background())
	if err != nil {
		t.Fatalf("Compact() err = %v", err)
	}

	if server.compact == nil {
		t.Fatal("server did not receive CompactContext request")
	}
	if got := server.compact.GetModel(); got != "grok-4.3" {
		t.Fatalf("compact model = %q, want grok-4.3", got)
	}
	if len(server.compact.GetInput()) != 2 {
		t.Fatalf("compact input length = %d, want original messages", len(server.compact.GetInput()))
	}
	if got := response.EncryptedContent(); got != "compact-encrypted" {
		t.Fatalf("compact encrypted content = %q, want compact-encrypted", got)
	}

	raw := chat.Raw()
	if len(raw.GetMessages()) != 1 {
		t.Fatalf("chat messages length = %d, want 1", len(raw.GetMessages()))
	}
	message := raw.GetMessages()[0]
	if got := message.GetRole(); got != xaipb.MessageRole_ROLE_USER {
		t.Fatalf("compaction message role = %v, want user", got)
	}
	if got := message.GetEncryptedContent(); got != "compact-encrypted" {
		t.Fatalf("compaction encrypted content = %q, want compact-encrypted", got)
	}
}
