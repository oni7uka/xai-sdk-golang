package xai

import (
	"math"
	"reflect"
	"testing"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
)

func TestCostUSDFromUsageMirrorsOptionalPythonCost(t *testing.T) {
	if got := CostUSDFromUsage(nil); got != nil {
		t.Fatalf("CostUSDFromUsage(nil) = %v, want nil", *got)
	}
	if got := CostUSDFromUsage(&xaipb.SamplingUsage{}); got != nil {
		t.Fatalf("CostUSDFromUsage(empty usage) = %v, want nil", *got)
	}

	ticks := int64(1234567890)
	got := CostUSDFromUsage(&xaipb.SamplingUsage{CostInUsdTicks: &ticks})
	if got == nil {
		t.Fatal("CostUSDFromUsage(reported ticks) = nil, want cost")
	}
	want := float64(ticks) * 1e-10
	if math.Abs(*got-want) > 1e-12 {
		t.Fatalf("CostUSDFromUsage() = %.12f, want %.12f", *got, want)
	}
}

func TestResponseCostIDAndServerSideToolUsage(t *testing.T) {
	ticks := int64(2500000000)
	response := newResponse(&xaipb.GetChatCompletionResponse{
		Id: "response-cost",
		Usage: &xaipb.SamplingUsage{
			CostInUsdTicks: &ticks,
			ServerSideToolsUsed: []xaipb.ServerSideTool{
				xaipb.ServerSideTool_SERVER_SIDE_TOOL_WEB_SEARCH,
				xaipb.ServerSideTool_SERVER_SIDE_TOOL_WEB_SEARCH,
				xaipb.ServerSideTool_SERVER_SIDE_TOOL_CODE_EXECUTION,
			},
		},
		Outputs: []*xaipb.CompletionOutput{
			{
				Index: 0,
				Message: &xaipb.CompletionMessage{
					Role:    xaipb.MessageRole_ROLE_ASSISTANT,
					Content: "hello",
				},
			},
		},
	}, nil)

	if got := response.ID(); got != "response-cost" {
		t.Fatalf("response ID() = %q, want response-cost", got)
	}
	gotCost := response.CostUSD()
	if gotCost == nil {
		t.Fatal("response CostUSD() = nil, want cost")
	}
	wantCost := float64(ticks) * 1e-10
	if math.Abs(*gotCost-wantCost) > 1e-12 {
		t.Fatalf("response CostUSD() = %.12f, want %.12f", *gotCost, wantCost)
	}
	wantTools := map[string]int{
		"SERVER_SIDE_TOOL_WEB_SEARCH":     2,
		"SERVER_SIDE_TOOL_CODE_EXECUTION": 1,
	}
	if got := response.ServerSideToolUsage(); !reflect.DeepEqual(got, wantTools) {
		t.Fatalf("response ServerSideToolUsage() = %v, want %v", got, wantTools)
	}
}

func TestChunkChoicesOutputAndServerSideToolUsage(t *testing.T) {
	logprobs := &xaipb.LogProbs{}
	chunk := newChunk(&xaipb.GetChatCompletionChunk{
		Usage: &xaipb.SamplingUsage{
			ServerSideToolsUsed: []xaipb.ServerSideTool{
				xaipb.ServerSideTool_SERVER_SIDE_TOOL_X_SEARCH,
				xaipb.ServerSideTool_SERVER_SIDE_TOOL_X_SEARCH,
				xaipb.ServerSideTool_SERVER_SIDE_TOOL_IMAGE_SEARCH,
			},
		},
		Outputs: []*xaipb.CompletionOutputChunk{
			{
				Index:        0,
				FinishReason: xaipb.FinishReason_REASON_STOP,
				Logprobs:     logprobs,
				Delta: &xaipb.Delta{
					Role:             xaipb.MessageRole_ROLE_ASSISTANT,
					Content:          "hel",
					ReasoningContent: "why",
					ToolCalls:        []*xaipb.ToolCall{{Id: "call-1"}},
				},
			},
			{
				Index: 0,
				Delta: &xaipb.Delta{
					Role:    xaipb.MessageRole_ROLE_TOOL,
					Content: "tool output",
				},
			},
			{
				Index: 1,
				Delta: &xaipb.Delta{
					Role:    xaipb.MessageRole_ROLE_ASSISTANT,
					Content: "other",
				},
			},
		},
	}, int32Ptr(0))

	choices := chunk.Choices()
	if len(choices) != 1 {
		t.Fatalf("chunk Choices() length = %d, want 1", len(choices))
	}
	choice := choices[0]
	if got := choice.Content(); got != "hel" {
		t.Fatalf("choice Content() = %q, want hel", got)
	}
	if got := choice.ReasoningContent(); got != "why" {
		t.Fatalf("choice ReasoningContent() = %q, want why", got)
	}
	if got := choice.Role(); got != xaipb.MessageRole_ROLE_ASSISTANT {
		t.Fatalf("choice Role() = %v, want assistant", got)
	}
	if got := choice.FinishReason(); got != xaipb.FinishReason_REASON_STOP {
		t.Fatalf("choice FinishReason() = %v, want stop", got)
	}
	if got := choice.Logprobs(); got != logprobs {
		t.Fatalf("choice Logprobs() = %v, want original logprobs", got)
	}
	if got := choice.ToolCalls(); len(got) != 1 || got[0].GetId() != "call-1" {
		t.Fatalf("choice ToolCalls() = %v, want call-1", got)
	}
	if got := chunk.Output(); got != "helwhy" {
		t.Fatalf("chunk Output() = %q, want helwhy", got)
	}

	wantTools := map[string]int{
		"SERVER_SIDE_TOOL_X_SEARCH":     2,
		"SERVER_SIDE_TOOL_IMAGE_SEARCH": 1,
	}
	if got := chunk.ServerSideToolUsage(); !reflect.DeepEqual(got, wantTools) {
		t.Fatalf("chunk ServerSideToolUsage() = %v, want %v", got, wantTools)
	}
}

func int32Ptr(value int32) *int32 {
	return &value
}
