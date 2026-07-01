package xai

import (
	"context"
	"reflect"
	"testing"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestChatStreamYieldsChunksAndAccumulatesResponse(t *testing.T) {
	server := newChatBufconnServer(t)
	server.chunks = []*xaipb.GetChatCompletionChunk{
		{
			Id:                "chunk-1",
			Model:             "grok-4.20-non-reasoning",
			SystemFingerprint: "fingerprint-stream",
			Usage:             &xaipb.SamplingUsage{TotalTokens: 3},
			Citations:         []string{"https://example.com/one"},
			ServiceTier:       xaipb.ServiceTier_SERVICE_TIER_PRIORITY,
			Outputs: []*xaipb.CompletionOutputChunk{
				{
					Index: 0,
					Delta: &xaipb.Delta{
						Role:             xaipb.MessageRole_ROLE_ASSISTANT,
						Content:          "hel",
						ReasoningContent: "r1",
						ToolCalls:        []*xaipb.ToolCall{{Id: "call-1"}},
					},
				},
			},
		},
		{
			Id:                "chunk-2",
			Model:             "grok-4.20-non-reasoning",
			SystemFingerprint: "fingerprint-stream",
			Usage:             &xaipb.SamplingUsage{TotalTokens: 5},
			ServiceTier:       xaipb.ServiceTier_SERVICE_TIER_PRIORITY,
			Outputs: []*xaipb.CompletionOutputChunk{
				{
					Index:        0,
					FinishReason: xaipb.FinishReason_REASON_STOP,
					Delta: &xaipb.Delta{
						Role:             xaipb.MessageRole_ROLE_ASSISTANT,
						Content:          "lo",
						ReasoningContent: "r2",
						EncryptedContent: "enc",
						Citations:        []*xaipb.InlineCitation{{Id: "inline-1"}},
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

	stream, err := chat.Stream(context.Background())
	if err != nil {
		t.Fatalf("Stream() err = %v", err)
	}
	defer stream.Close()

	var contents []string
	for stream.Next() {
		chunk := stream.Chunk()
		contents = append(contents, chunk.Content())
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream Err() = %v", err)
	}
	if !reflect.DeepEqual(contents, []string{"hel", "lo"}) {
		t.Fatalf("chunk contents = %v, want [hel lo]", contents)
	}

	if server.streamRequest == nil {
		t.Fatal("server did not receive GetCompletionChunk request")
	}
	if server.streamRequest == chat.Raw() {
		t.Fatal("Stream() sent the mutable chat request directly; want copied request")
	}
	if server.streamRequest.N == nil || server.streamRequest.GetN() != 1 {
		t.Fatalf("stream request n = %v, want 1", server.streamRequest.N)
	}
	if chat.Raw().N == nil || chat.Raw().GetN() != 7 {
		t.Fatalf("mutable chat n = %v, want original 7", chat.Raw().N)
	}

	response := stream.Response()
	if got := response.Raw().GetId(); got != "chunk-2" {
		t.Fatalf("response id = %q, want last chunk id", got)
	}
	if got := response.Raw().GetModel(); got != "grok-4.20-non-reasoning" {
		t.Fatalf("response model = %q, want grok model", got)
	}
	if got := response.SystemFingerprint(); got != "fingerprint-stream" {
		t.Fatalf("system fingerprint = %q, want fingerprint-stream", got)
	}
	if got := response.Content(); got != "hello" {
		t.Fatalf("response content = %q, want hello", got)
	}
	if got := response.ReasoningContent(); got != "r1r2" {
		t.Fatalf("response reasoning = %q, want r1r2", got)
	}
	if got := response.EncryptedContent(); got != "enc" {
		t.Fatalf("response encrypted content = %q, want enc", got)
	}
	if got := response.Usage().GetTotalTokens(); got != 5 {
		t.Fatalf("response usage total tokens = %d, want 5", got)
	}
	if got := response.FinishReason(); got != xaipb.FinishReason_REASON_STOP {
		t.Fatalf("response finish reason = %v, want stop", got)
	}
	if got := response.ServiceTier(); got != xaipb.ServiceTier_SERVICE_TIER_PRIORITY {
		t.Fatalf("response service tier = %v, want priority", got)
	}
	if got := response.Citations(); len(got) != 1 || got[0] != "https://example.com/one" {
		t.Fatalf("response citations = %v, want first citation", got)
	}
	if got := response.ToolCalls(); len(got) != 1 || got[0].GetId() != "call-1" {
		t.Fatalf("response tool calls = %v, want call-1", got)
	}
	if got := response.InlineCitations(); len(got) != 1 || got[0].GetId() != "inline-1" {
		t.Fatalf("response inline citations = %v, want inline-1", got)
	}
}

func TestChatStreamRecordsPythonGenAISpanAttributes(t *testing.T) {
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
	server.chunks = []*xaipb.GetChatCompletionChunk{
		{
			Id:    "stream-response",
			Model: "grok-4.20-non-reasoning",
			Usage: &xaipb.SamplingUsage{
				PromptTokens:     3,
				CompletionTokens: 4,
				TotalTokens:      7,
			},
			Outputs: []*xaipb.CompletionOutputChunk{
				{
					Index: 0,
					Delta: &xaipb.Delta{
						Role:    xaipb.MessageRole_ROLE_ASSISTANT,
						Content: "hel",
					},
				},
			},
		},
		{
			Id:    "stream-response",
			Model: "grok-4.20-non-reasoning",
			Outputs: []*xaipb.CompletionOutputChunk{
				{
					Index:        0,
					FinishReason: xaipb.FinishReason_REASON_STOP,
					Delta: &xaipb.Delta{
						Role:    xaipb.MessageRole_ROLE_ASSISTANT,
						Content: "lo",
					},
				},
			},
		},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("stream please")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	stream, err := chat.Stream(context.Background())
	if err != nil {
		t.Fatalf("Stream() err = %v", err)
	}
	defer stream.Close()
	for stream.Next() {
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream Err() = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "chat.stream grok-4.20-non-reasoning")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":       "chat",
		"gen_ai.request.choice.count": int64(1),
		"gen_ai.prompt.0.content":     "stream please",
		"gen_ai.response.id":          "stream-response",
		"gen_ai.response.model":       "grok-4.20-non-reasoning",
		"gen_ai.completion.0.content": "hello",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
	if _, ok := attrs["gen_ai.completion.start_time"]; !ok {
		t.Fatal("missing gen_ai.completion.start_time attribute")
	}
}

func TestChatStreamAutoDetectsMultiOutputChunks(t *testing.T) {
	server := newChatBufconnServer(t)
	server.chunks = []*xaipb.GetChatCompletionChunk{
		{
			Id:          "chunk-1",
			Model:       "grok-4.20-non-reasoning",
			ServiceTier: xaipb.ServiceTier_SERVICE_TIER_PRIORITY,
			Outputs: []*xaipb.CompletionOutputChunk{
				{
					Index: 0,
					Delta: &xaipb.Delta{
						Role:    xaipb.MessageRole_ROLE_ASSISTANT,
						Content: "first",
					},
				},
				{
					Index: 1,
					Delta: &xaipb.Delta{
						Role:    xaipb.MessageRole_ROLE_ASSISTANT,
						Content: "second",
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

	stream, err := chat.Stream(context.Background())
	if err != nil {
		t.Fatalf("Stream() err = %v", err)
	}
	defer stream.Close()

	if !stream.Next() {
		t.Fatalf("stream Next() = false, err = %v", stream.Err())
	}
	if got := stream.Chunk().Content(); got != "firstsecond" {
		t.Fatalf("multi-output chunk content = %q, want firstsecond", got)
	}
	if stream.Next() {
		t.Fatal("stream produced an unexpected second chunk")
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream Err() = %v", err)
	}

	response := stream.Response()
	if len(response.Raw().GetOutputs()) != 2 {
		t.Fatalf("response output count = %d, want 2", len(response.Raw().GetOutputs()))
	}
	if got := response.Raw().GetOutputs()[0].GetMessage().GetContent(); got != "first" {
		t.Fatalf("output[0] content = %q, want first", got)
	}
	if got := response.Raw().GetOutputs()[1].GetMessage().GetContent(); got != "second" {
		t.Fatalf("output[1] content = %q, want second", got)
	}
}

func TestChatStreamCloseCancelsServerContext(t *testing.T) {
	server := newChatBufconnServer(t)
	server.blockStreamUntilCancel = true
	server.streamStarted = make(chan struct{})
	server.streamCanceled = make(chan struct{})
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("hello")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	stream, err := chat.Stream(context.Background())
	if err != nil {
		t.Fatalf("Stream() err = %v", err)
	}
	if !stream.Next() {
		t.Fatalf("stream Next() = false, err = %v", stream.Err())
	}
	if err := stream.Close(); err != nil {
		t.Fatalf("Close() err = %v", err)
	}
	select {
	case <-server.streamCanceled:
	case <-time.After(time.Second):
		t.Fatal("server stream context was not canceled after Close")
	}
}

func TestChatStreamBatchRecordsPythonGenAISpanAttributes(t *testing.T) {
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
	server.chunks = []*xaipb.GetChatCompletionChunk{
		{
			Id:    "stream-batch-response",
			Model: "grok-4.20-non-reasoning",
			Outputs: []*xaipb.CompletionOutputChunk{
				{
					Index: 0,
					Delta: &xaipb.Delta{
						Role:    xaipb.MessageRole_ROLE_ASSISTANT,
						Content: "first",
					},
				},
				{
					Index: 1,
					Delta: &xaipb.Delta{
						Role:    xaipb.MessageRole_ROLE_ASSISTANT,
						Content: "second",
					},
				},
			},
		},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("stream two")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	stream, err := chat.StreamBatch(context.Background(), 2)
	if err != nil {
		t.Fatalf("StreamBatch() err = %v", err)
	}
	defer stream.Close()
	for stream.Next() {
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream Err() = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "chat.stream_batch grok-4.20-non-reasoning")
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
	if _, ok := attrs["gen_ai.completion.start_time"]; !ok {
		t.Fatal("missing gen_ai.completion.start_time attribute")
	}
}

func TestChatStreamBatchYieldsIndexedChunksAndResponses(t *testing.T) {
	server := newChatBufconnServer(t)
	server.chunks = []*xaipb.GetChatCompletionChunk{
		{
			Id:    "batch-chunk-1",
			Model: "grok-4.20-non-reasoning",
			Usage: &xaipb.SamplingUsage{
				TotalTokens: 4,
			},
			Outputs: []*xaipb.CompletionOutputChunk{
				{
					Index: 0,
					Delta: &xaipb.Delta{
						Role:    xaipb.MessageRole_ROLE_ASSISTANT,
						Content: "fir",
					},
				},
				{
					Index: 1,
					Delta: &xaipb.Delta{
						Role:    xaipb.MessageRole_ROLE_ASSISTANT,
						Content: "sec",
					},
				},
			},
		},
		{
			Id:    "batch-chunk-2",
			Model: "grok-4.20-non-reasoning",
			Usage: &xaipb.SamplingUsage{
				TotalTokens: 8,
			},
			Outputs: []*xaipb.CompletionOutputChunk{
				{
					Index:        0,
					FinishReason: xaipb.FinishReason_REASON_STOP,
					Delta: &xaipb.Delta{
						Role:    xaipb.MessageRole_ROLE_ASSISTANT,
						Content: "st",
					},
				},
				{
					Index:        1,
					FinishReason: xaipb.FinishReason_REASON_STOP,
					Delta: &xaipb.Delta{
						Role:    xaipb.MessageRole_ROLE_ASSISTANT,
						Content: "ond",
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

	stream, err := chat.StreamBatch(context.Background(), 2)
	if err != nil {
		t.Fatalf("StreamBatch() err = %v", err)
	}
	defer stream.Close()

	var chunkContents [][]string
	for stream.Next() {
		chunks := stream.Chunks()
		if len(chunks) != 2 {
			t.Fatalf("chunks length = %d, want 2", len(chunks))
		}
		chunkContents = append(chunkContents, []string{chunks[0].Content(), chunks[1].Content()})
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream Err() = %v", err)
	}
	if !reflect.DeepEqual(chunkContents, [][]string{{"fir", "sec"}, {"st", "ond"}}) {
		t.Fatalf("chunk contents = %v, want indexed batch contents", chunkContents)
	}

	if server.streamRequest == nil {
		t.Fatal("server did not receive GetCompletionChunk request")
	}
	if server.streamRequest == chat.Raw() {
		t.Fatal("StreamBatch() sent the mutable chat request directly; want copied request")
	}
	if server.streamRequest.N == nil || server.streamRequest.GetN() != 2 {
		t.Fatalf("stream request n = %v, want 2", server.streamRequest.N)
	}
	if chat.Raw().N == nil || chat.Raw().GetN() != 7 {
		t.Fatalf("mutable chat n = %v, want original 7", chat.Raw().N)
	}

	responses := stream.Responses()
	if len(responses) != 2 {
		t.Fatalf("responses length = %d, want 2", len(responses))
	}
	if responses[0].Raw() != responses[1].Raw() {
		t.Fatal("batch responses do not share the accumulated raw response")
	}
	if got := responses[0].Content(); got != "first" {
		t.Fatalf("response[0] content = %q, want first", got)
	}
	if got := responses[1].Content(); got != "second" {
		t.Fatalf("response[1] content = %q, want second", got)
	}
	if got := responses[0].Usage().GetTotalTokens(); got != 8 {
		t.Fatalf("response usage total tokens = %d, want 8", got)
	}
}
