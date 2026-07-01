package xai

import (
	"context"
	"errors"
	"testing"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestChatDeferPollsUntilDone(t *testing.T) {
	server := newChatBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredCompletionResponse{
		{Status: xaipb.DeferredStatus_PENDING},
		{
			Status: xaipb.DeferredStatus_DONE,
			Response: &xaipb.GetChatCompletionResponse{
				Id:    "deferred-response",
				Model: "grok-4.20-non-reasoning",
				Usage: &xaipb.SamplingUsage{
					TotalTokens: 9,
				},
				Outputs: []*xaipb.CompletionOutput{
					{
						Index:        0,
						FinishReason: xaipb.FinishReason_REASON_STOP,
						Message: &xaipb.CompletionMessage{
							Role:    xaipb.MessageRole_ROLE_ASSISTANT,
							Content: "deferred content",
						},
					},
				},
			},
		},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		WithMessages(User("hello")),
		WithN(7),
	)
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	response, err := chat.Defer(
		context.Background(),
		WithPollInterval(time.Millisecond),
		WithPollTimeout(time.Second),
	)
	if err != nil {
		t.Fatalf("Defer() err = %v", err)
	}

	if server.deferRequest == nil {
		t.Fatal("server did not receive StartDeferredCompletion request")
	}
	if server.deferRequest == chat.Raw() {
		t.Fatal("Defer() sent the mutable chat request directly; want copied request")
	}
	if server.deferRequest.N == nil || server.deferRequest.GetN() != 1 {
		t.Fatalf("defer request n = %v, want 1", server.deferRequest.N)
	}
	if chat.Raw().N == nil || chat.Raw().GetN() != 7 {
		t.Fatalf("mutable chat n = %v, want original 7", chat.Raw().N)
	}
	if len(server.pollRequests) != 2 {
		t.Fatalf("poll requests length = %d, want 2", len(server.pollRequests))
	}
	for _, req := range server.pollRequests {
		if got := req.GetRequestId(); got != "deferred-1" {
			t.Fatalf("poll request id = %q, want deferred-1", got)
		}
	}
	if got := response.Content(); got != "deferred content" {
		t.Fatalf("response content = %q, want deferred content", got)
	}
	if got := response.Usage().GetTotalTokens(); got != 9 {
		t.Fatalf("response usage total tokens = %d, want 9", got)
	}
}

func TestChatDeferRecordsPythonGenAISpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newChatBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredCompletionResponse{
		{
			Status: xaipb.DeferredStatus_DONE,
			Response: &xaipb.GetChatCompletionResponse{
				Id:    "deferred-response",
				Model: "grok-4.20-non-reasoning",
				Outputs: []*xaipb.CompletionOutput{
					{
						Index:        0,
						FinishReason: xaipb.FinishReason_REASON_STOP,
						Message: &xaipb.CompletionMessage{
							Role:    xaipb.MessageRole_ROLE_ASSISTANT,
							Content: "deferred content",
						},
					},
				},
			},
		},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("defer please")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if _, err := chat.Defer(context.Background(), WithPollInterval(time.Millisecond)); err != nil {
		t.Fatalf("Defer() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "chat.defer grok-4.20-non-reasoning")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":       "chat",
		"gen_ai.request.choice.count": int64(1),
		"gen_ai.prompt.0.content":     "defer please",
		"gen_ai.response.id":          "deferred-response",
		"gen_ai.completion.0.content": "deferred content",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func TestChatDeferBatchReturnsIndexedResponses(t *testing.T) {
	server := newChatBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredCompletionResponse{
		{
			Status: xaipb.DeferredStatus_DONE,
			Response: &xaipb.GetChatCompletionResponse{
				Id: "deferred-batch",
				Outputs: []*xaipb.CompletionOutput{
					{
						Index: 0,
						Message: &xaipb.CompletionMessage{
							Role:    xaipb.MessageRole_ROLE_ASSISTANT,
							Content: "first",
						},
					},
					{
						Index: 1,
						Message: &xaipb.CompletionMessage{
							Role:    xaipb.MessageRole_ROLE_ASSISTANT,
							Content: "second",
						},
					},
				},
			},
		},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("hello")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	responses, err := chat.DeferBatch(context.Background(), 2, WithPollInterval(time.Millisecond))
	if err != nil {
		t.Fatalf("DeferBatch() err = %v", err)
	}

	if server.deferRequest == nil {
		t.Fatal("server did not receive StartDeferredCompletion request")
	}
	if server.deferRequest.N == nil || server.deferRequest.GetN() != 2 {
		t.Fatalf("defer request n = %v, want 2", server.deferRequest.N)
	}
	if len(responses) != 2 {
		t.Fatalf("responses length = %d, want 2", len(responses))
	}
	if responses[0].Raw() != responses[1].Raw() {
		t.Fatal("deferred batch responses do not share the raw response")
	}
	if got := responses[0].Content(); got != "first" {
		t.Fatalf("response[0] content = %q, want first", got)
	}
	if got := responses[1].Content(); got != "second" {
		t.Fatalf("response[1] content = %q, want second", got)
	}
}

func TestChatDeferBatchRecordsPythonGenAISpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newChatBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredCompletionResponse{
		{
			Status: xaipb.DeferredStatus_DONE,
			Response: &xaipb.GetChatCompletionResponse{
				Id:    "deferred-batch",
				Model: "grok-4.20-non-reasoning",
				Outputs: []*xaipb.CompletionOutput{
					{
						Index: 0,
						Message: &xaipb.CompletionMessage{
							Role:    xaipb.MessageRole_ROLE_ASSISTANT,
							Content: "first",
						},
					},
					{
						Index: 1,
						Message: &xaipb.CompletionMessage{
							Role:    xaipb.MessageRole_ROLE_ASSISTANT,
							Content: "second",
						},
					},
				},
			},
		},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("defer two")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if _, err := chat.DeferBatch(context.Background(), 2, WithPollInterval(time.Millisecond)); err != nil {
		t.Fatalf("DeferBatch() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "chat.defer_batch grok-4.20-non-reasoning")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":       "chat",
		"gen_ai.request.choice.count": int64(2),
		"gen_ai.completion.0.content": "first",
		"gen_ai.completion.1.content": "second",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func TestChatDeferExpiredReturnsPollingExpired(t *testing.T) {
	server := newChatBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredCompletionResponse{
		{Status: xaipb.DeferredStatus_EXPIRED},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("hello")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	_, err = chat.Defer(context.Background(), WithPollInterval(time.Millisecond))
	if !errors.Is(err, ErrPollingExpired) {
		t.Fatalf("Defer() err = %v, want ErrPollingExpired", err)
	}
}
