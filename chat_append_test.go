package xai

import (
	"errors"
	"testing"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
)

func TestChatAppendMessageResponseAndCompactContextResponse(t *testing.T) {
	chat, err := newChatService(nil).Create("grok-4.20-non-reasoning", WithMessages(System("seed")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	if returned, err := chat.Append(User("hello")); err != nil {
		t.Fatalf("Append(message) err = %v", err)
	} else if returned != chat {
		t.Fatal("Append(message) did not return the same chat")
	}
	if got := chat.Raw().GetMessages()[1].GetContent()[0].GetText(); got != "hello" {
		t.Fatalf("appended message text = %q, want hello", got)
	}

	response := newResponse(&xaipb.GetChatCompletionResponse{
		Outputs: []*xaipb.CompletionOutput{
			{
				Index: 0,
				Message: &xaipb.CompletionMessage{
					Role:             xaipb.MessageRole_ROLE_ASSISTANT,
					Content:          "assistant one",
					ReasoningContent: "reasoning one",
					EncryptedContent: "encrypted one",
					ToolCalls:        []*xaipb.ToolCall{{Id: "call-1"}},
				},
			},
			{
				Index: 1,
				Message: &xaipb.CompletionMessage{
					Role:    xaipb.MessageRole_ROLE_TOOL,
					Content: "tool output",
				},
			},
		},
	}, nil)
	if _, err := chat.Append(response); err != nil {
		t.Fatalf("Append(response all outputs) err = %v", err)
	}
	messages := chat.Raw().GetMessages()
	if len(messages) != 4 {
		t.Fatalf("messages length = %d, want 4", len(messages))
	}
	assertAppendedCompletionMessage(t, messages[2], xaipb.MessageRole_ROLE_ASSISTANT, "assistant one", "reasoning one", "encrypted one", 1)
	assertAppendedCompletionMessage(t, messages[3], xaipb.MessageRole_ROLE_TOOL, "tool output", "", "", 0)

	index := int32(1)
	indexedResponse := newResponse(&xaipb.GetChatCompletionResponse{
		Outputs: []*xaipb.CompletionOutput{
			{
				Index: 0,
				Message: &xaipb.CompletionMessage{
					Role:    xaipb.MessageRole_ROLE_ASSISTANT,
					Content: "assistant zero",
				},
			},
			{
				Index: 1,
				Message: &xaipb.CompletionMessage{
					Role:             xaipb.MessageRole_ROLE_ASSISTANT,
					Content:          "assistant one selected",
					ReasoningContent: "reasoning selected",
					EncryptedContent: "encrypted selected",
				},
			},
		},
	}, &index)
	if _, err := chat.Append(indexedResponse); err != nil {
		t.Fatalf("Append(response index) err = %v", err)
	}
	messages = chat.Raw().GetMessages()
	if len(messages) != 5 {
		t.Fatalf("messages length = %d, want 5", len(messages))
	}
	assertAppendedCompletionMessage(t, messages[4], xaipb.MessageRole_ROLE_ASSISTANT, "assistant one selected", "reasoning selected", "encrypted selected", 0)

	compact := newCompactContextResponse(&xaipb.CompactContextResponse{EncryptedContent: "compact encrypted"})
	if _, err := chat.Append(compact); err != nil {
		t.Fatalf("Append(compact) err = %v", err)
	}
	messages = chat.Raw().GetMessages()
	if len(messages) != 1 {
		t.Fatalf("messages length after compact = %d, want 1", len(messages))
	}
	if messages[0].GetRole() != xaipb.MessageRole_ROLE_USER {
		t.Fatalf("compact role = %v, want ROLE_USER", messages[0].GetRole())
	}
	if got := messages[0].GetEncryptedContent(); got != "compact encrypted" {
		t.Fatalf("compact encrypted content = %q, want compact encrypted", got)
	}
}

func TestChatAppendRejectsUnknownMessageType(t *testing.T) {
	chat, err := newChatService(nil).Create("grok-4.20-non-reasoning")
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	_, err = chat.Append("not appendable")
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("Append() err = %v, want ErrInvalidOption", err)
	}
}

func assertAppendedCompletionMessage(
	t *testing.T,
	message *xaipb.Message,
	role xaipb.MessageRole,
	content string,
	reasoningContent string,
	encryptedContent string,
	toolCalls int,
) {
	t.Helper()
	if message.GetRole() != role {
		t.Fatalf("role = %v, want %v", message.GetRole(), role)
	}
	if got := message.GetContent()[0].GetText(); got != content {
		t.Fatalf("content = %q, want %q", got, content)
	}
	if got := message.GetReasoningContent(); got != reasoningContent {
		t.Fatalf("reasoning content = %q, want %q", got, reasoningContent)
	}
	if got := message.GetEncryptedContent(); got != encryptedContent {
		t.Fatalf("encrypted content = %q, want %q", got, encryptedContent)
	}
	if got := len(message.GetToolCalls()); got != toolCalls {
		t.Fatalf("tool calls = %d, want %d", got, toolCalls)
	}
}
