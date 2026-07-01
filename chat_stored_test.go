package xai

import (
	"context"
	"testing"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
)

func TestChatGetStoredCompletionReturnsIndexedResponses(t *testing.T) {
	server := newChatBufconnServer(t)
	server.response = &xaipb.GetChatCompletionResponse{
		Id: "stored-response",
		Outputs: []*xaipb.CompletionOutput{
			{
				Index: 0,
				Message: &xaipb.CompletionMessage{
					Role:    xaipb.MessageRole_ROLE_ASSISTANT,
					Content: "first stored",
				},
			},
			{
				Index: 1,
				Message: &xaipb.CompletionMessage{
					Role:    xaipb.MessageRole_ROLE_ASSISTANT,
					Content: "second stored",
				},
			},
		},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	responses, err := client.Chat.GetStoredCompletion(context.Background(), "response_abc123")
	if err != nil {
		t.Fatalf("GetStoredCompletion() err = %v", err)
	}

	if server.getStored == nil {
		t.Fatal("server did not receive GetStoredCompletion request")
	}
	if got := server.getStored.GetResponseId(); got != "response_abc123" {
		t.Fatalf("stored response id = %q, want response_abc123", got)
	}
	if len(responses) != 2 {
		t.Fatalf("responses length = %d, want 2", len(responses))
	}
	if responses[0].Raw() != responses[1].Raw() {
		t.Fatal("stored responses do not share the raw response")
	}
	if got := responses[0].Content(); got != "first stored" {
		t.Fatalf("response[0] content = %q, want first stored", got)
	}
	if got := responses[1].Content(); got != "second stored" {
		t.Fatalf("response[1] content = %q, want second stored", got)
	}
}

func TestChatDeleteStoredCompletionReturnsDeletedID(t *testing.T) {
	server := newChatBufconnServer(t)
	server.deleteID = "response_deleted"
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	deletedID, err := client.Chat.DeleteStoredCompletion(context.Background(), "response_abc123")
	if err != nil {
		t.Fatalf("DeleteStoredCompletion() err = %v", err)
	}

	if server.deleteStored == nil {
		t.Fatal("server did not receive DeleteStoredCompletion request")
	}
	if got := server.deleteStored.GetResponseId(); got != "response_abc123" {
		t.Fatalf("delete response id = %q, want response_abc123", got)
	}
	if deletedID != "response_deleted" {
		t.Fatalf("deleted id = %q, want response_deleted", deletedID)
	}
}
