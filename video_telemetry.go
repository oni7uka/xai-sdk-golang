package xai

import (
	"context"
	"fmt"
	"strings"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
)

func startVideoSpan(ctx context.Context, operation string, request *xaipb.GenerateVideoRequest) (context.Context, oteltrace.Span) {
	return getTracer("github.com/xai-org/xai-sdk-golang/video").Start(ctx,
		fmt.Sprintf("video.%s %s", operation, request.GetModel()),
		oteltrace.WithSpanKind(oteltrace.SpanKindClient),
		oteltrace.WithAttributes(videoSpanRequestAttributes(request)...),
	)
}

func startVideoExtendSpan(ctx context.Context, operation string, request *xaipb.ExtendVideoRequest) (context.Context, oteltrace.Span) {
	return getTracer("github.com/xai-org/xai-sdk-golang/video").Start(ctx,
		fmt.Sprintf("video.%s %s", operation, request.GetModel()),
		oteltrace.WithSpanKind(oteltrace.SpanKindClient),
		oteltrace.WithAttributes(videoExtendSpanRequestAttributes(request)...),
	)
}

func videoSpanRequestAttributes(request *xaipb.GenerateVideoRequest) []attribute.KeyValue {
	attrs := []attribute.KeyValue{
		attribute.String("gen_ai.operation.name", "generate_video"),
		attribute.String("gen_ai.request.model", request.GetModel()),
		attribute.String("gen_ai.provider.name", "xai"),
		attribute.String("server.address", "api.x.ai"),
		attribute.String("gen_ai.output.type", "video"),
	}
	if ShouldDisableSensitiveTelemetryAttributes() {
		return attrs
	}

	attrs = append(attrs, attribute.String("gen_ai.prompt", request.GetPrompt()))
	attrs = append(attrs, videoStorageSpanAttributes(request.GetStorageOptions())...)
	if request.Duration != nil {
		attrs = append(attrs, attribute.Int64("gen_ai.request.video.duration", int64(request.GetDuration())))
	}
	if request.AspectRatio != nil {
		attrs = append(attrs, attribute.String("gen_ai.request.video.aspect_ratio", videoAspectRatioTelemetryName(request.GetAspectRatio())))
	}
	if request.Resolution != nil {
		attrs = append(attrs, attribute.String("gen_ai.request.video.resolution", videoResolutionTelemetryName(request.GetResolution())))
	}
	return attrs
}

func videoExtendSpanRequestAttributes(request *xaipb.ExtendVideoRequest) []attribute.KeyValue {
	attrs := []attribute.KeyValue{
		attribute.String("gen_ai.operation.name", "extend_video"),
		attribute.String("gen_ai.request.model", request.GetModel()),
		attribute.String("gen_ai.provider.name", "xai"),
		attribute.String("server.address", "api.x.ai"),
		attribute.String("gen_ai.output.type", "video"),
	}
	if ShouldDisableSensitiveTelemetryAttributes() {
		return attrs
	}

	attrs = append(attrs, attribute.String("gen_ai.prompt", request.GetPrompt()))
	attrs = append(attrs, videoStorageSpanAttributes(request.GetStorageOptions())...)
	if request.Duration != nil {
		attrs = append(attrs, attribute.Int64("gen_ai.request.video.duration", int64(request.GetDuration())))
	}
	return attrs
}

func videoStorageSpanAttributes(storage *xaipb.StorageOptions) []attribute.KeyValue {
	if storage == nil {
		return nil
	}
	attrs := []attribute.KeyValue{attribute.Bool("gen_ai.request.storage", true)}
	if storage.GetFilename() != "" {
		attrs = append(attrs, attribute.String("gen_ai.request.storage.filename", storage.GetFilename()))
	}
	if storage.ExpiresAfter != nil {
		attrs = append(attrs, attribute.Int64("gen_ai.request.storage.expires_after", storage.GetExpiresAfter()))
	}
	if storage.GetPublicUrl() != nil {
		attrs = append(attrs, attribute.Bool("gen_ai.request.storage.public_url", true))
	}
	return attrs
}

func videoSpanResponseAttributes(request *xaipb.GenerateVideoRequest, response *VideoResponse) []attribute.KeyValue {
	return videoResponseSpanAttributes(request.GetModel(), response)
}

func videoExtendSpanResponseAttributes(request *xaipb.ExtendVideoRequest, response *VideoResponse) []attribute.KeyValue {
	return videoResponseSpanAttributes(request.GetModel(), response)
}

func videoResponseSpanAttributes(model string, response *VideoResponse) []attribute.KeyValue {
	attrs := []attribute.KeyValue{
		attribute.String("gen_ai.response.model", model),
	}
	if ShouldDisableSensitiveTelemetryAttributes() {
		return attrs
	}

	usage := response.Usage()
	if usage == nil {
		usage = &xaipb.SamplingUsage{}
	}
	attrs = append(attrs,
		attribute.Int64("gen_ai.usage.input_tokens", int64(usage.GetPromptTokens())),
		attribute.Int64("gen_ai.usage.output_tokens", int64(usage.GetCompletionTokens())),
		attribute.Int64("gen_ai.usage.total_tokens", int64(usage.GetTotalTokens())),
		attribute.Int64("gen_ai.usage.reasoning_tokens", int64(usage.GetReasoningTokens())),
		attribute.Int64("gen_ai.usage.cached_prompt_text_tokens", int64(usage.GetCachedPromptTextTokens())),
		attribute.Int64("gen_ai.usage.prompt_text_tokens", int64(usage.GetPromptTextTokens())),
		attribute.Int64("gen_ai.usage.prompt_image_tokens", int64(usage.GetPromptImageTokens())),
	)
	if usage.CostInUsdTicks != nil {
		attrs = append(attrs, attribute.Int64("gen_ai.usage.cost_in_usd_ticks", usage.GetCostInUsdTicks()))
	}

	video := response.video()
	attrs = append(attrs,
		attribute.Bool("gen_ai.response.0.video.respect_moderation", video.GetRespectModeration()),
		attribute.Int64("gen_ai.response.0.video.duration", int64(video.GetDuration())),
	)
	if video.GetUrl() != "" {
		attrs = append(attrs, attribute.String("gen_ai.response.0.video.url", video.GetUrl()))
	}
	if file := video.GetFileOutput(); file != nil {
		if file.GetFileId() != "" {
			attrs = append(attrs, attribute.String("gen_ai.response.0.video.file_id", file.GetFileId()))
		}
		if file.GetPublicUrl() != "" {
			attrs = append(attrs, attribute.String("gen_ai.response.0.video.public_url", file.GetPublicUrl()))
		}
		if file.GetPublicUrlError() != "" {
			attrs = append(attrs, attribute.String("gen_ai.response.0.video.public_url_error", file.GetPublicUrlError()))
		}
	}
	if video.GetStorageError() != "" {
		attrs = append(attrs, attribute.String("gen_ai.response.0.video.storage_error", video.GetStorageError()))
	}
	return attrs
}

func videoAspectRatioTelemetryName(aspectRatio xaipb.VideoAspectRatio) string {
	name := strings.TrimPrefix(aspectRatio.String(), "VIDEO_ASPECT_RATIO_")
	return strings.ReplaceAll(name, "_", ":")
}

func videoResolutionTelemetryName(resolution xaipb.VideoResolution) string {
	return strings.ToLower(strings.TrimPrefix(resolution.String(), "VIDEO_RESOLUTION_"))
}
