package xai

import (
	"context"
	"errors"
	"net"
	"testing"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
)

func TestChatSampleCallsGetCompletionWithCopiedRequest(t *testing.T) {
	server := newChatBufconnServer(t)
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		WithMessages(User("hello")),
		WithN(7),
		WithTemperature(0.5),
	)
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	response, err := chat.Sample(context.Background())
	if err != nil {
		t.Fatalf("Sample() err = %v", err)
	}

	if server.request == nil {
		t.Fatal("server did not receive GetCompletion request")
	}
	if server.request == chat.Raw() {
		t.Fatal("Sample() sent the mutable chat request directly; want copied request")
	}
	if server.request.GetModel() != "grok-4.20-non-reasoning" {
		t.Fatalf("request model = %q, want grok-4.20-non-reasoning", server.request.GetModel())
	}
	if got := server.request.GetMessages()[0].GetContent()[0].GetText(); got != "hello" {
		t.Fatalf("request message = %q, want hello", got)
	}
	if server.request.N == nil || server.request.GetN() != 1 {
		t.Fatalf("request n = %v, want 1", server.request.N)
	}
	if chat.Raw().N == nil || chat.Raw().GetN() != 7 {
		t.Fatalf("mutable chat n = %v, want original 7", chat.Raw().N)
	}

	if response.Raw().GetId() != "response-1" {
		t.Fatalf("response raw id = %q, want response-1", response.Raw().GetId())
	}
	if got := response.Content(); got != "sample content" {
		t.Fatalf("response content = %q, want sample content", got)
	}
	if got := response.ReasoningContent(); got != "sample reasoning" {
		t.Fatalf("response reasoning = %q, want sample reasoning", got)
	}
	if got := response.EncryptedContent(); got != "sample encrypted" {
		t.Fatalf("response encrypted = %q, want sample encrypted", got)
	}
	if got := response.Role(); got != xaipb.MessageRole_ROLE_ASSISTANT {
		t.Fatalf("response role = %v, want assistant", got)
	}
	if response.Usage().GetTotalTokens() != 12 {
		t.Fatalf("usage total tokens = %d, want 12", response.Usage().GetTotalTokens())
	}
	if got := response.FinishReason(); got != xaipb.FinishReason_REASON_STOP {
		t.Fatalf("finish reason = %v, want stop", got)
	}
	if got := response.SystemFingerprint(); got != "fingerprint-1" {
		t.Fatalf("system fingerprint = %q, want fingerprint-1", got)
	}
	if got := response.ServiceTier(); got != xaipb.ServiceTier_SERVICE_TIER_PRIORITY {
		t.Fatalf("service tier = %v, want priority", got)
	}
	if got := response.Citations(); len(got) != 1 || got[0] != "https://example.com" {
		t.Fatalf("citations = %v, want example citation", got)
	}
	if got := response.ToolCalls(); len(got) != 1 || got[0].GetId() != "call-1" {
		t.Fatalf("tool calls = %v, want call-1", got)
	}
}

func TestChatSampleRejectsEmptyMessagesBeforeRPC(t *testing.T) {
	server := newChatBufconnServer(t)
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning")
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	_, err = chat.Sample(context.Background())
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("Sample() err = %v, want ErrInvalidOption", err)
	}
	if server.request != nil {
		t.Fatalf("server received request despite empty messages: %v", server.request)
	}
}

func TestChatSampleBatchCallsGetCompletionWithRequestedN(t *testing.T) {
	server := newChatBufconnServer(t)
	server.response.Outputs = []*xaipb.CompletionOutput{
		{
			Index:        0,
			FinishReason: xaipb.FinishReason_REASON_STOP,
			Message: &xaipb.CompletionMessage{
				Role:    xaipb.MessageRole_ROLE_ASSISTANT,
				Content: "first option",
			},
		},
		{
			Index:        1,
			FinishReason: xaipb.FinishReason_REASON_STOP,
			Message: &xaipb.CompletionMessage{
				Role:    xaipb.MessageRole_ROLE_ASSISTANT,
				Content: "second option",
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

	responses, err := chat.SampleBatch(context.Background(), 2)
	if err != nil {
		t.Fatalf("SampleBatch() err = %v", err)
	}

	if server.request == nil {
		t.Fatal("server did not receive GetCompletion request")
	}
	if server.request.N == nil || server.request.GetN() != 2 {
		t.Fatalf("request n = %v, want 2", server.request.N)
	}
	if len(responses) != 2 {
		t.Fatalf("responses length = %d, want 2", len(responses))
	}
	if got := responses[0].Content(); got != "first option" {
		t.Fatalf("response[0] content = %q, want first option", got)
	}
	if got := responses[1].Content(); got != "second option" {
		t.Fatalf("response[1] content = %q, want second option", got)
	}
	if responses[0].Raw().GetId() != "response-1" || responses[1].Raw().GetId() != "response-1" {
		t.Fatalf("responses do not share the raw batch response")
	}
}

func TestChatSampleAutoDetectsImplicitMultiOutputMode(t *testing.T) {
	server := newChatBufconnServer(t)
	server.response.Outputs = []*xaipb.CompletionOutput{
		{
			Index:        0,
			FinishReason: xaipb.FinishReason_REASON_STOP,
			Message: &xaipb.CompletionMessage{
				Role:    xaipb.MessageRole_ROLE_ASSISTANT,
				Content: "first assistant output",
			},
		},
		{
			Index:        1,
			FinishReason: xaipb.FinishReason_REASON_STOP,
			Message: &xaipb.CompletionMessage{
				Role:    xaipb.MessageRole_ROLE_ASSISTANT,
				Content: "second assistant output",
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
	response, err := chat.Sample(context.Background())
	if err != nil {
		t.Fatalf("Sample() err = %v", err)
	}
	if got := response.Content(); got != "second assistant output" {
		t.Fatalf("Content() = %q, want last assistant output in multi-output mode", got)
	}
	if _, err := chat.Append(response); err != nil {
		t.Fatalf("Append(response) err = %v", err)
	}
	if got := len(chat.Raw().GetMessages()); got != 3 {
		t.Fatalf("messages len after append = %d, want original user plus both outputs", got)
	}
}

func TestChatSampleUsesMultiOutputModeForServerSideTools(t *testing.T) {
	server := newChatBufconnServer(t)
	server.response.Outputs = []*xaipb.CompletionOutput{
		{
			Index: 0,
			Message: &xaipb.CompletionMessage{
				Role:    xaipb.MessageRole_ROLE_ASSISTANT,
				Content: "assistant output",
			},
		},
		{
			Index: 0,
			Message: &xaipb.CompletionMessage{
				Role:    xaipb.MessageRole_ROLE_TOOL,
				Content: "server-side tool output",
			},
		},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		WithMessages(User("search")),
		WithTools(WebSearch()),
	)
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	response, err := chat.Sample(context.Background())
	if err != nil {
		t.Fatalf("Sample() err = %v", err)
	}
	if _, err := chat.Append(response); err != nil {
		t.Fatalf("Append(response) err = %v", err)
	}
	messages := chat.Raw().GetMessages()
	if got := len(messages); got != 3 {
		t.Fatalf("messages len after append = %d, want original user plus assistant and tool outputs", got)
	}
	if got := messages[2].GetRole(); got != xaipb.MessageRole_ROLE_TOOL {
		t.Fatalf("appended tool role = %v, want tool", got)
	}
}

func TestChatSampleBatchRecordsPythonGenAISpanAttributes(t *testing.T) {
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
	server.response.Model = "grok-4.20-non-reasoning"
	server.response.Outputs = []*xaipb.CompletionOutput{
		{
			Index:        0,
			FinishReason: xaipb.FinishReason_REASON_STOP,
			Message: &xaipb.CompletionMessage{
				Role:    xaipb.MessageRole_ROLE_ASSISTANT,
				Content: "first option",
			},
		},
		{
			Index:        1,
			FinishReason: xaipb.FinishReason_REASON_STOP,
			Message: &xaipb.CompletionMessage{
				Role:    xaipb.MessageRole_ROLE_ASSISTANT,
				Content: "second option",
			},
		},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("pick two")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if _, err := chat.SampleBatch(context.Background(), 2); err != nil {
		t.Fatalf("SampleBatch() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "chat.sample_batch grok-4.20-non-reasoning")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":       "chat",
		"gen_ai.request.choice.count": int64(2),
		"gen_ai.completion.0.content": "first option",
		"gen_ai.completion.1.content": "second option",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func TestChatSampleRecordsPythonGenAISpanAttributes(t *testing.T) {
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
	costTicks := int64(1234)
	server.response.Model = "grok-4.20-non-reasoning"
	server.response.Usage = &xaipb.SamplingUsage{
		PromptTokens:           5,
		CompletionTokens:       7,
		TotalTokens:            12,
		ReasoningTokens:        2,
		CachedPromptTextTokens: 1,
		PromptTextTokens:       4,
		PromptImageTokens:      0,
		CostInUsdTicks:         &costTicks,
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		WithConversationID("conversation-1"),
		WithMessages(System("You are terse."), User("hello")),
		WithTemperature(0.5),
	)
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if _, err := chat.Sample(context.Background()); err != nil {
		t.Fatalf("Sample() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "chat.sample grok-4.20-non-reasoning")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":                  "chat",
		"gen_ai.provider.name":                   "xai",
		"gen_ai.output.type":                     "text",
		"gen_ai.request.model":                   "grok-4.20-non-reasoning",
		"gen_ai.conversation.id":                 "conversation-1",
		"gen_ai.prompt.0.role":                   "system",
		"gen_ai.prompt.0.content":                "You are terse.",
		"gen_ai.prompt.1.role":                   "user",
		"gen_ai.prompt.1.content":                "hello",
		"gen_ai.response.id":                     "response-1",
		"gen_ai.response.model":                  "grok-4.20-non-reasoning",
		"gen_ai.usage.input_tokens":              int64(5),
		"gen_ai.usage.output_tokens":             int64(7),
		"gen_ai.usage.total_tokens":              int64(12),
		"gen_ai.usage.reasoning_tokens":          int64(2),
		"gen_ai.usage.cached_prompt_text_tokens": int64(1),
		"gen_ai.usage.prompt_text_tokens":        int64(4),
		"gen_ai.usage.prompt_image_tokens":       int64(0),
		"gen_ai.usage.cost_in_usd_ticks":         int64(1234),
		"gen_ai.response.system_fingerprint":     "fingerprint-1",
		"gen_ai.completion.0.role":               "assistant",
		"gen_ai.completion.0.content":            "sample content",
		"gen_ai.completion.0.reasoning_content":  "sample reasoning",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func TestChatSampleOmitsSensitiveSpanAttributesWhenDisabled(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "true")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newChatBufconnServer(t)
	server.response.Model = "grok-4.20-non-reasoning"
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("secret prompt")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if _, err := chat.Sample(context.Background()); err != nil {
		t.Fatalf("Sample() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "chat.sample grok-4.20-non-reasoning")
	attrs := spanAttributes(span)
	if _, ok := attrs["gen_ai.prompt.0.content"]; ok {
		t.Fatalf("sensitive prompt content attribute present: %v", attrs["gen_ai.prompt.0.content"])
	}
	if _, ok := attrs["gen_ai.completion.0.content"]; ok {
		t.Fatalf("sensitive completion content attribute present: %v", attrs["gen_ai.completion.0.content"])
	}
	if got := attrs["gen_ai.request.model"]; got != "grok-4.20-non-reasoning" {
		t.Fatalf("non-sensitive model attribute = %#v, want model", got)
	}
}

func findSpanByName(t *testing.T, spans tracetest.SpanStubs, name string) tracetest.SpanStub {
	t.Helper()
	for _, span := range spans {
		if span.Name == name {
			return span
		}
	}
	t.Fatalf("span %q not found in %v", name, spans)
	return tracetest.SpanStub{}
}

func spanAttributes(span tracetest.SpanStub) map[string]any {
	attrs := make(map[string]any, len(span.Attributes))
	for _, attr := range span.Attributes {
		attrs[string(attr.Key)] = attr.Value.AsInterface()
	}
	return attrs
}

func newChatTestClient(t *testing.T, server *chatBufconnServer) *Client {
	t.Helper()
	client, err := NewClient(
		WithAPIKey("test-key"),
		WithHost(server.target),
		WithInsecure(),
		WithDialOption(grpc.WithContextDialer(server.dialer)),
	)
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	return client
}

type chatBufconnServer struct {
	xaipb.UnimplementedChatServer

	listener *bufconn.Listener
	server   *grpc.Server
	target   string

	request       *xaipb.GetCompletionsRequest
	streamRequest *xaipb.GetCompletionsRequest
	deferRequest  *xaipb.GetCompletionsRequest
	pollRequests  []*xaipb.GetDeferredRequest
	getStored     *xaipb.GetStoredCompletionRequest
	deleteStored  *xaipb.DeleteStoredCompletionRequest
	compact       *xaipb.CompactContextRequest
	response      *xaipb.GetChatCompletionResponse
	deleteID      string
	compactResult *xaipb.CompactContextResponse
	chunks        []*xaipb.GetChatCompletionChunk
	deferID       string
	deferred      []*xaipb.GetDeferredCompletionResponse

	blockStreamUntilCancel bool
	streamStarted          chan struct{}
	streamCanceled         chan struct{}
}

func newChatBufconnServer(t *testing.T) *chatBufconnServer {
	t.Helper()
	s := &chatBufconnServer{
		listener: bufconn.Listen(1024 * 1024),
		target:   "passthrough:///xai-chat-test",
		deferID:  "deferred-1",
		deleteID: "response-1",
		compactResult: &xaipb.CompactContextResponse{
			Id:                  "compact-1",
			EncryptedContent:    "compact-encrypted",
			DroppedMessageCount: 2,
			Usage:               &xaipb.SamplingUsage{TotalTokens: 7},
		},
		response: &xaipb.GetChatCompletionResponse{
			Id:                "response-1",
			SystemFingerprint: "fingerprint-1",
			Usage:             &xaipb.SamplingUsage{TotalTokens: 12},
			Citations:         []string{"https://example.com"},
			ServiceTier:       xaipb.ServiceTier_SERVICE_TIER_PRIORITY,
			Outputs: []*xaipb.CompletionOutput{
				{
					Index:        0,
					FinishReason: xaipb.FinishReason_REASON_STOP,
					Message: &xaipb.CompletionMessage{
						Role:             xaipb.MessageRole_ROLE_ASSISTANT,
						Content:          "sample content",
						ReasoningContent: "sample reasoning",
						EncryptedContent: "sample encrypted",
						ToolCalls:        []*xaipb.ToolCall{{Id: "call-1"}},
					},
				},
			},
		},
	}
	s.server = grpc.NewServer()
	xaipb.RegisterChatServer(s.server, s)
	go func() {
		if err := s.server.Serve(s.listener); err != nil {
			t.Errorf("bufconn server exited: %v", err)
		}
	}()
	return s
}

func (s *chatBufconnServer) close() {
	s.server.Stop()
	_ = s.listener.Close()
}

func (s *chatBufconnServer) dialer(ctx context.Context, _ string) (net.Conn, error) {
	return s.listener.DialContext(ctx)
}

func (s *chatBufconnServer) GetCompletion(_ context.Context, req *xaipb.GetCompletionsRequest) (*xaipb.GetChatCompletionResponse, error) {
	s.request = req
	return s.response, nil
}

func (s *chatBufconnServer) GetCompletionChunk(req *xaipb.GetCompletionsRequest, stream grpc.ServerStreamingServer[xaipb.GetChatCompletionChunk]) error {
	s.streamRequest = req
	if s.blockStreamUntilCancel {
		if s.streamStarted != nil {
			close(s.streamStarted)
		}
		if err := stream.Send(&xaipb.GetChatCompletionChunk{
			Id:    "blocking-stream",
			Model: req.GetModel(),
			Outputs: []*xaipb.CompletionOutputChunk{{
				Index: 0,
				Delta: &xaipb.Delta{Role: xaipb.MessageRole_ROLE_ASSISTANT, Content: "partial"},
			}},
		}); err != nil {
			return err
		}
		<-stream.Context().Done()
		if s.streamCanceled != nil {
			close(s.streamCanceled)
		}
		return stream.Context().Err()
	}
	for _, chunk := range s.chunks {
		if err := stream.Send(chunk); err != nil {
			return err
		}
	}
	return nil
}

func (s *chatBufconnServer) StartDeferredCompletion(_ context.Context, req *xaipb.GetCompletionsRequest) (*xaipb.StartDeferredResponse, error) {
	s.deferRequest = req
	return &xaipb.StartDeferredResponse{RequestId: s.deferID}, nil
}

func (s *chatBufconnServer) GetDeferredCompletion(_ context.Context, req *xaipb.GetDeferredRequest) (*xaipb.GetDeferredCompletionResponse, error) {
	s.pollRequests = append(s.pollRequests, req)
	if len(s.deferred) == 0 {
		return &xaipb.GetDeferredCompletionResponse{
			Status:   xaipb.DeferredStatus_DONE,
			Response: s.response,
		}, nil
	}
	response := s.deferred[0]
	s.deferred = s.deferred[1:]
	return response, nil
}

func (s *chatBufconnServer) GetStoredCompletion(_ context.Context, req *xaipb.GetStoredCompletionRequest) (*xaipb.GetChatCompletionResponse, error) {
	s.getStored = req
	return s.response, nil
}

func (s *chatBufconnServer) DeleteStoredCompletion(_ context.Context, req *xaipb.DeleteStoredCompletionRequest) (*xaipb.DeleteStoredCompletionResponse, error) {
	s.deleteStored = req
	return &xaipb.DeleteStoredCompletionResponse{ResponseId: s.deleteID}, nil
}

func (s *chatBufconnServer) CompactContext(_ context.Context, req *xaipb.CompactContextRequest) (*xaipb.CompactContextResponse, error) {
	s.compact = req
	return s.compactResult, nil
}
