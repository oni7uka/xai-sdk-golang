package xai

import (
	"context"

	collpb "github.com/xai-org/xai-sdk-golang/proto/collections"
	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
)

func startCollectionsSpan(ctx context.Context, name, operation string) (context.Context, oteltrace.Span) {
	return getTracer("github.com/xai-org/xai-sdk-golang/collections").Start(ctx,
		name,
		oteltrace.WithSpanKind(oteltrace.SpanKindClient),
		oteltrace.WithAttributes(
			attribute.String("operation.name", operation),
			attribute.String("provider.name", "xai"),
		),
	)
}

func finishCollectionsSpan(span oteltrace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}

func collectionSpanResponseAttributes(collection *collpb.CollectionMetadata) []attribute.KeyValue {
	if collection == nil {
		return nil
	}
	return []attribute.KeyValue{
		attribute.String("collection.id", collection.GetCollectionId()),
		attribute.String("collection.name", collection.GetCollectionName()),
	}
}

func collectionIDSpanAttributes(collectionID string) []attribute.KeyValue {
	return []attribute.KeyValue{attribute.String("collection.id", collectionID)}
}

func collectionFileSpanAttributes(collectionID, fileID string) []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String("collection.id", collectionID),
		attribute.String("file.id", fileID),
	}
}

func collectionUploadDocumentSpanConfig() fileUploadSpanConfig {
	return fileUploadSpanConfig{
		name:               "collections.upload_document",
		operation:          "upload_document",
		responseAttributes: collectionUploadDocumentSpanResponseAttributes,
	}
}

func collectionUploadDocumentSpanResponseAttributes(file *xaipb.File) []attribute.KeyValue {
	if file == nil {
		return nil
	}
	return []attribute.KeyValue{
		attribute.String("file.id", file.GetId()),
		attribute.String("file.name", file.GetFilename()),
	}
}

func documentSpanResponseAttributes(document *collpb.DocumentMetadata) []attribute.KeyValue {
	if document == nil || document.GetFileMetadata() == nil {
		return nil
	}
	return []attribute.KeyValue{
		attribute.String("document.id", document.GetFileMetadata().GetFileId()),
		attribute.String("document.name", document.GetFileMetadata().GetName()),
	}
}
