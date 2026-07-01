package xai

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

type parseAnswer struct {
	Text  string `json:"text"`
	Score int    `json:"score"`
}

func TestChatParseSetsJSONSchemaAndDecodesStructTarget(t *testing.T) {
	server := newChatBufconnServer(t)
	server.response.Outputs[0].Message.Content = `{"text":"hello","score":7}`
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("answer as json")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	var parsed parseAnswer
	response, err := chat.Parse(context.Background(), &parsed)
	if err != nil {
		t.Fatalf("Parse() err = %v", err)
	}

	if got := response.Content(); got != `{"text":"hello","score":7}` {
		t.Fatalf("response content = %q, want JSON content", got)
	}
	if parsed != (parseAnswer{Text: "hello", Score: 7}) {
		t.Fatalf("parsed = %+v, want hello/7", parsed)
	}
	assertJSONSchemaRequest(t, server.request)
	assertJSONSchemaRequest(t, chat.Raw())
}

func TestChatParseFallsBackToJSONObjectForMapTarget(t *testing.T) {
	server := newChatBufconnServer(t)
	server.response.Outputs[0].Message.Content = `{"text":"hello"}`
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("answer as json")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	var parsed map[string]any
	_, err = chat.Parse(context.Background(), &parsed)
	if err != nil {
		t.Fatalf("Parse() err = %v", err)
	}

	if !reflect.DeepEqual(parsed, map[string]any{"text": "hello"}) {
		t.Fatalf("parsed = %v, want text map", parsed)
	}
	if got := server.request.GetResponseFormat().GetFormatType(); got != xaipb.FormatType_FORMAT_TYPE_JSON_OBJECT {
		t.Fatalf("response format = %v, want JSON object", got)
	}
	if server.request.GetResponseFormat().Schema != nil {
		t.Fatalf("response schema = %q, want unset", server.request.GetResponseFormat().GetSchema())
	}
}

func TestChatParseUsesUnindexedResponseForServerSideToolOutputs(t *testing.T) {
	server := newChatBufconnServer(t)
	server.response.Outputs = []*xaipb.CompletionOutput{
		{
			Index: 0,
			Message: &xaipb.CompletionMessage{
				Role:    xaipb.MessageRole_ROLE_TOOL,
				Content: `{"text":"tool"}`,
			},
		},
		{
			Index: 1,
			Message: &xaipb.CompletionMessage{
				Role:    xaipb.MessageRole_ROLE_ASSISTANT,
				Content: `{"text":"assistant","score":9}`,
			},
		},
	}
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		WithMessages(User("answer as json")),
		WithTools(&xaipb.Tool{Tool: &xaipb.Tool_WebSearch{WebSearch: &xaipb.WebSearch{}}}),
	)
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	var parsed parseAnswer
	response, err := chat.Parse(context.Background(), &parsed)
	if err != nil {
		t.Fatalf("Parse() err = %v", err)
	}

	if got := response.Content(); got != `{"text":"assistant","score":9}` {
		t.Fatalf("response content = %q, want assistant JSON output", got)
	}
	if parsed != (parseAnswer{Text: "assistant", Score: 9}) {
		t.Fatalf("parsed = %+v, want assistant/9", parsed)
	}
}

func TestChatParseReturnsResponseWhenDecodeFails(t *testing.T) {
	server := newChatBufconnServer(t)
	server.response.Outputs[0].Message.Content = `not-json`
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("answer as json")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	var parsed parseAnswer
	response, err := chat.Parse(context.Background(), &parsed)
	if err == nil {
		t.Fatal("Parse() err = nil, want decode error")
	}
	if response == nil || response.Content() != "not-json" {
		t.Fatalf("response = %#v, want raw response despite decode error", response)
	}
}

func TestChatParseRecordsPythonGenAISpanAttributes(t *testing.T) {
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
	server.response.Outputs[0].Message.Content = `{"text":"hello","score":7}`
	defer server.close()

	client := newChatTestClient(t, server)
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", WithMessages(User("answer as json")))
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	var parsed parseAnswer
	if _, err := chat.Parse(context.Background(), &parsed); err != nil {
		t.Fatalf("Parse() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "chat.parse grok-4.20-non-reasoning")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":       "chat",
		"gen_ai.output.type":          "json_schema",
		"gen_ai.prompt.0.content":     "answer as json",
		"gen_ai.completion.0.content": `{"text":"hello","score":7}`,
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func assertJSONSchemaRequest(t *testing.T, request *xaipb.GetCompletionsRequest) {
	t.Helper()
	if request == nil {
		t.Fatal("request is nil")
	}
	responseFormat := request.GetResponseFormat()
	if responseFormat == nil {
		t.Fatal("response format is nil")
	}
	if got := responseFormat.GetFormatType(); got != xaipb.FormatType_FORMAT_TYPE_JSON_SCHEMA {
		t.Fatalf("response format = %v, want JSON schema", got)
	}
	schema := responseFormat.GetSchema()
	if !strings.Contains(schema, `"text"`) || !strings.Contains(schema, `"score"`) {
		t.Fatalf("schema = %s, want text and score properties", schema)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(schema), &decoded); err != nil {
		t.Fatalf("schema is not valid JSON: %v", err)
	}
}
