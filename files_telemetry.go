package xai

import (
	"context"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type fileUploadSpanConfig struct {
	name               string
	operation          string
	responseAttributes func(*xaipb.File) []attribute.KeyValue
}

func startFileSpan(ctx context.Context, name, operation string) (context.Context, oteltrace.Span) {
	return getTracer("github.com/xai-org/xai-sdk-golang/files").Start(ctx,
		name,
		oteltrace.WithSpanKind(oteltrace.SpanKindClient),
		oteltrace.WithAttributes(
			attribute.String("operation.name", operation),
			attribute.String("provider.name", "xai"),
		),
	)
}

func finishFileSpan(span oteltrace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}

func defaultFileUploadSpanConfig() fileUploadSpanConfig {
	return fileUploadSpanConfig{
		name:               "file.upload",
		operation:          "upload_file",
		responseAttributes: fileUploadSpanResponseAttributes,
	}
}

func fileUploadSpanResponseAttributes(file *xaipb.File) []attribute.KeyValue {
	if ShouldDisableSensitiveTelemetryAttributes() || file == nil {
		return nil
	}
	return []attribute.KeyValue{
		attribute.String("file.id", file.GetId()),
		attribute.String("file.name", file.GetFilename()),
	}
}

func fileDeleteSpanResponseAttributes(response *xaipb.DeleteFileResponse) []attribute.KeyValue {
	if ShouldDisableSensitiveTelemetryAttributes() || response == nil {
		return nil
	}
	return []attribute.KeyValue{
		attribute.String("file.id", response.GetId()),
	}
}
