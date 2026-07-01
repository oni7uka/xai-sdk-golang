package xai

import (
	"context"
	"fmt"
	"math"
	"strings"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
)

func (c *Chat) startChatSpan(ctx context.Context, operation string, request *xaipb.GetCompletionsRequest) (context.Context, oteltrace.Span) {
	return getTracer("github.com/xai-org/xai-sdk-golang/chat").Start(ctx,
		fmt.Sprintf("chat.%s %s", operation, request.GetModel()),
		oteltrace.WithSpanKind(oteltrace.SpanKindClient),
		oteltrace.WithAttributes(c.chatSpanRequestAttributes(request)...),
	)
}

func (c *Chat) chatSpanRequestAttributes(request *xaipb.GetCompletionsRequest) []attribute.KeyValue {
	attrs := []attribute.KeyValue{
		attribute.String("gen_ai.operation.name", "chat"),
		attribute.String("gen_ai.provider.name", "xai"),
		attribute.String("gen_ai.output.type", "text"),
		attribute.String("gen_ai.request.model", request.GetModel()),
		attribute.Int("server.port", 443),
		attribute.String("server.address", "api.x.ai"),
	}
	if ShouldDisableSensitiveTelemetryAttributes() {
		return attrs
	}

	attrs = append(attrs,
		attribute.Float64("gen_ai.request.frequency_penalty", 0),
		attribute.Float64("gen_ai.request.presence_penalty", 0),
		attribute.Float64("gen_ai.request.temperature", 1),
		attribute.Bool("gen_ai.request.parallel_tool_calls", true),
		attribute.Bool("gen_ai.request.store_messages", false),
		attribute.Bool("gen_ai.request.use_encrypted_content", false),
		attribute.Bool("gen_ai.request.logprobs", request.GetLogprobs()),
	)
	if request.FrequencyPenalty != nil {
		attrs = append(attrs, attribute.Float64("gen_ai.request.frequency_penalty", round6(float64(request.GetFrequencyPenalty()))))
	}
	if request.PresencePenalty != nil {
		attrs = append(attrs, attribute.Float64("gen_ai.request.presence_penalty", round6(float64(request.GetPresencePenalty()))))
	}
	if request.Temperature != nil {
		attrs = append(attrs, attribute.Float64("gen_ai.request.temperature", round6(float64(request.GetTemperature()))))
	}
	if request.TopP != nil {
		attrs = append(attrs, attribute.Float64("gen_ai.request.top_p", round6(float64(request.GetTopP()))))
	}
	if request.N != nil {
		attrs = append(attrs, attribute.Int64("gen_ai.request.choice.count", int64(request.GetN())))
	}
	if request.Seed != nil {
		attrs = append(attrs, attribute.Int64("gen_ai.request.seed", int64(request.GetSeed())))
	}
	if request.MaxTokens != nil {
		attrs = append(attrs, attribute.Int64("gen_ai.request.max_tokens", int64(request.GetMaxTokens())))
	}
	if request.TopLogprobs != nil {
		attrs = append(attrs, attribute.Int64("gen_ai.request.top_logprobs", int64(request.GetTopLogprobs())))
	}
	if c != nil && c.conversationID != "" {
		attrs = append(attrs, attribute.String("gen_ai.conversation.id", c.conversationID))
	}
	if len(request.GetStop()) > 0 {
		attrs = append(attrs, attribute.StringSlice("gen_ai.request.stop_sequences", request.GetStop()))
	}
	if request.GetResponseFormat() != nil {
		attrs = append(attrs, attribute.String("gen_ai.output.type", formatTypeTelemetryName(request.GetResponseFormat().GetFormatType())))
	}
	if request.ReasoningEffort != nil {
		attrs = append(attrs, attribute.String("gen_ai.request.reasoning_effort", reasoningEffortTelemetryName(request.GetReasoningEffort())))
	}
	if request.GetUser() != "" {
		attrs = append(attrs, attribute.String("user_id", request.GetUser()))
	}
	if request.ParallelToolCalls != nil {
		attrs = append(attrs, attribute.Bool("gen_ai.request.parallel_tool_calls", request.GetParallelToolCalls()))
	}
	if request.GetStoreMessages() {
		attrs = append(attrs, attribute.Bool("gen_ai.request.store_messages", request.GetStoreMessages()))
	}
	if request.GetPreviousResponseId() != "" {
		attrs = append(attrs, attribute.String("gen_ai.request.previous_response_id", request.GetPreviousResponseId()))
	}
	if request.GetUseEncryptedContent() {
		attrs = append(attrs, attribute.Bool("gen_ai.request.use_encrypted_content", request.GetUseEncryptedContent()))
	}

	for index, message := range request.GetMessages() {
		role := messageRoleTelemetryName(message.GetRole())
		if role == "" {
			continue
		}
		prefix := fmt.Sprintf("gen_ai.prompt.%d", index)
		attrs = append(attrs,
			attribute.String(prefix+".role", role),
			attribute.String(prefix+".content", textContent(message.GetContent())),
		)
	}
	return attrs
}

func (c *Chat) chatSpanResponseAttributes(responses ...*Response) []attribute.KeyValue {
	return chatSpanResponseAttributes(responses...)
}

func chatSpanResponseAttributes(responses ...*Response) []attribute.KeyValue {
	if ShouldDisableSensitiveTelemetryAttributes() || len(responses) == 0 || responses[0] == nil {
		return nil
	}
	response := responses[0]
	usage := response.Usage()
	attrs := []attribute.KeyValue{
		attribute.String("gen_ai.response.id", response.ID()),
		attribute.String("gen_ai.response.model", response.Raw().GetModel()),
		attribute.Int64("gen_ai.usage.input_tokens", int64(usage.GetPromptTokens())),
		attribute.Int64("gen_ai.usage.output_tokens", int64(usage.GetCompletionTokens())),
		attribute.Int64("gen_ai.usage.total_tokens", int64(usage.GetTotalTokens())),
		attribute.Int64("gen_ai.usage.reasoning_tokens", int64(usage.GetReasoningTokens())),
		attribute.Int64("gen_ai.usage.cached_prompt_text_tokens", int64(usage.GetCachedPromptTextTokens())),
		attribute.Int64("gen_ai.usage.prompt_text_tokens", int64(usage.GetPromptTextTokens())),
		attribute.Int64("gen_ai.usage.prompt_image_tokens", int64(usage.GetPromptImageTokens())),
		attribute.String("gen_ai.response.system_fingerprint", response.SystemFingerprint()),
	}
	if usage.CostInUsdTicks != nil {
		attrs = append(attrs, attribute.Int64("gen_ai.usage.cost_in_usd_ticks", usage.GetCostInUsdTicks()))
	}

	finishReasons := make([]string, 0, len(responses))
	for index, response := range responses {
		if response == nil {
			continue
		}
		finishReasons = append(finishReasons, response.FinishReason().String())
		prefix := fmt.Sprintf("gen_ai.completion.%d", index)
		attrs = append(attrs,
			attribute.String(prefix+".role", messageRoleTelemetryName(response.Role())),
			attribute.String(prefix+".content", response.Content()),
		)
		if reasoning := response.ReasoningContent(); reasoning != "" {
			attrs = append(attrs, attribute.String(prefix+".reasoning_content", reasoning))
		}
	}
	if len(finishReasons) > 0 {
		attrs = append(attrs, attribute.StringSlice("gen_ai.response.finish_reasons", finishReasons))
	}
	return attrs
}

func textContent(contents []*xaipb.Content) string {
	var builder strings.Builder
	for _, content := range contents {
		builder.WriteString(content.GetText())
	}
	return builder.String()
}

func messageRoleTelemetryName(role xaipb.MessageRole) string {
	name := role.String()
	name = strings.TrimPrefix(name, "ROLE_")
	name = strings.TrimPrefix(name, "MESSAGE_ROLE_")
	name = strings.ToLower(name)
	if name == "unspecified" || name == "invalid_role" {
		return ""
	}
	return name
}

func formatTypeTelemetryName(format xaipb.FormatType) string {
	name := strings.TrimPrefix(format.String(), "FORMAT_TYPE_")
	return strings.ToLower(name)
}

func reasoningEffortTelemetryName(effort xaipb.ReasoningEffort) string {
	name := strings.TrimPrefix(effort.String(), "EFFORT_")
	return strings.ToLower(name)
}

func round6(value float64) float64 {
	return math.Round(value*1_000_000) / 1_000_000
}
