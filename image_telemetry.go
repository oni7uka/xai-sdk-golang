package xai

import (
	"context"
	"fmt"
	"strings"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
)

func startImageSpan(ctx context.Context, operation string, request *xaipb.GenerateImageRequest) (context.Context, oteltrace.Span) {
	return getTracer("github.com/xai-org/xai-sdk-golang/image").Start(ctx,
		fmt.Sprintf("image.%s %s", operation, request.GetModel()),
		oteltrace.WithSpanKind(oteltrace.SpanKindClient),
		oteltrace.WithAttributes(imageSpanRequestAttributes(request)...),
	)
}

func imageSpanRequestAttributes(request *xaipb.GenerateImageRequest) []attribute.KeyValue {
	attrs := []attribute.KeyValue{
		attribute.String("gen_ai.operation.name", "generate_image"),
		attribute.String("gen_ai.request.model", request.GetModel()),
		attribute.String("gen_ai.provider.name", "xai"),
		attribute.String("gen_ai.output.type", "image"),
	}
	if ShouldDisableSensitiveTelemetryAttributes() {
		return attrs
	}

	attrs = append(attrs,
		attribute.String("gen_ai.request.image.format", imageFormatTelemetryName(request.GetFormat())),
		attribute.String("gen_ai.prompt", request.GetPrompt()),
	)
	if storage := request.GetStorageOptions(); storage != nil {
		attrs = append(attrs, attribute.Bool("gen_ai.request.storage", true))
		if storage.GetFilename() != "" {
			attrs = append(attrs, attribute.String("gen_ai.request.storage.filename", storage.GetFilename()))
		}
		if storage.ExpiresAfter != nil {
			attrs = append(attrs, attribute.Int64("gen_ai.request.storage.expires_after", storage.GetExpiresAfter()))
		}
		if storage.GetPublicUrl() != nil {
			attrs = append(attrs, attribute.Bool("gen_ai.request.storage.public_url", true))
		}
	}
	if request.N != nil {
		attrs = append(attrs, attribute.Int64("gen_ai.request.image.count", int64(request.GetN())))
	}
	if request.AspectRatio != nil {
		attrs = append(attrs, attribute.String("gen_ai.request.image.aspect_ratio", imageAspectRatioTelemetryName(request.GetAspectRatio())))
	}
	if request.Resolution != nil {
		attrs = append(attrs, attribute.String("gen_ai.request.image.resolution", imageResolutionTelemetryName(request.GetResolution())))
	}
	if request.GetUser() != "" {
		attrs = append(attrs, attribute.String("user_id", request.GetUser()))
	}
	return attrs
}

func imageSpanResponseAttributes(request *xaipb.GenerateImageRequest, responses ...*ImageResponse) []attribute.KeyValue {
	attrs := []attribute.KeyValue{
		attribute.String("gen_ai.response.model", request.GetModel()),
	}
	if ShouldDisableSensitiveTelemetryAttributes() {
		return attrs
	}

	if len(responses) > 0 && responses[0] != nil {
		usage := responses[0].Usage()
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
	}

	attrs = append(attrs, attribute.String("gen_ai.response.image.format", imageFormatTelemetryName(request.GetFormat())))
	for index, response := range responses {
		attrs = append(attrs, imageSpanSingleResponseAttributes(index, response, request.GetFormat())...)
	}
	return attrs
}

func imageSpanSingleResponseAttributes(index int, response *ImageResponse, format xaipb.ImageFormat) []attribute.KeyValue {
	if response == nil {
		return nil
	}
	prefix := fmt.Sprintf("gen_ai.response.%d.image", index)
	image := response.image()
	attrs := []attribute.KeyValue{
		attribute.Bool(prefix+".respect_moderation", image.GetRespectModeration()),
	}
	if format == xaipb.ImageFormat_IMG_FORMAT_URL && image.GetUrl() != "" {
		attrs = append(attrs, attribute.String(prefix+".url", image.GetUrl()))
	} else if format == xaipb.ImageFormat_IMG_FORMAT_BASE64 && image.GetBase64() != "" {
		attrs = append(attrs, attribute.String(prefix+".base64", image.GetBase64()))
	}
	if file := image.GetFileOutput(); file != nil {
		if file.GetFileId() != "" {
			attrs = append(attrs, attribute.String(prefix+".file_id", file.GetFileId()))
		}
		if file.GetPublicUrl() != "" {
			attrs = append(attrs, attribute.String(prefix+".public_url", file.GetPublicUrl()))
		}
		if file.GetPublicUrlError() != "" {
			attrs = append(attrs, attribute.String(prefix+".public_url_error", file.GetPublicUrlError()))
		}
	}
	if image.GetStorageError() != "" {
		attrs = append(attrs, attribute.String(prefix+".storage_error", image.GetStorageError()))
	}
	return attrs
}

func imageFormatTelemetryName(format xaipb.ImageFormat) string {
	return strings.ToLower(strings.TrimPrefix(format.String(), "IMG_FORMAT_"))
}

func imageResolutionTelemetryName(resolution xaipb.ImageResolution) string {
	return strings.ToLower(strings.TrimPrefix(resolution.String(), "IMG_RESOLUTION_"))
}

func imageAspectRatioTelemetryName(aspectRatio xaipb.ImageAspectRatio) string {
	name := strings.TrimPrefix(aspectRatio.String(), "IMG_ASPECT_RATIO_")
	if name == "AUTO" {
		return "auto"
	}
	return strings.ReplaceAll(strings.ReplaceAll(name, "19_5", "19.5"), "_", ":")
}
