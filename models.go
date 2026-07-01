package xai

import (
	"context"
	"fmt"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

func newModelsService(conn grpc.ClientConnInterface) *ModelsService {
	return &ModelsService{client: xaipb.NewModelsClient(conn)}
}

func (s *ModelsService) ListLanguageModels(ctx context.Context) ([]*xaipb.LanguageModel, error) {
	ctx, span := startPythonResourceSpan(ctx, "github.com/xai-org/xai-sdk-golang/models", "list_language_models")
	response, err := s.client.ListLanguageModels(ctx, &emptypb.Empty{})
	if err != nil {
		finishPythonResourceSpan(span, err)
		return nil, err
	}
	finishPythonResourceSpan(span, nil)
	return response.GetModels(), nil
}

func (s *ModelsService) GetLanguageModel(ctx context.Context, name string) (*xaipb.LanguageModel, error) {
	return s.getLanguageModel(ctx, "get_language_model", name)
}

func (s *ModelsService) ListEmbeddingModels(ctx context.Context) ([]*xaipb.EmbeddingModel, error) {
	ctx, span := startPythonResourceSpan(ctx, "github.com/xai-org/xai-sdk-golang/models", "list_embedding_models")
	response, err := s.client.ListEmbeddingModels(ctx, &emptypb.Empty{})
	if err != nil {
		finishPythonResourceSpan(span, err)
		return nil, err
	}
	finishPythonResourceSpan(span, nil)
	return response.GetModels(), nil
}

func (s *ModelsService) GetEmbeddingModel(ctx context.Context, name string) (*xaipb.EmbeddingModel, error) {
	ctx, span := startModelSpan(ctx, "get_embedding_model", name)
	response, err := s.client.GetEmbeddingModel(ctx, &xaipb.GetModelRequest{Name: name})
	finishPythonResourceSpan(span, err)
	return response, err
}

func (s *ModelsService) ListImageGenerationModels(ctx context.Context) ([]*xaipb.ImageGenerationModel, error) {
	ctx, span := startPythonResourceSpan(ctx, "github.com/xai-org/xai-sdk-golang/models", "list_image_generation_models")
	response, err := s.client.ListImageGenerationModels(ctx, &emptypb.Empty{})
	if err != nil {
		finishPythonResourceSpan(span, err)
		return nil, err
	}
	finishPythonResourceSpan(span, nil)
	return response.GetModels(), nil
}

func (s *ModelsService) GetImageGenerationModel(ctx context.Context, name string) (*xaipb.ImageGenerationModel, error) {
	ctx, span := startModelSpan(ctx, "get_image_generation_model", name)
	response, err := s.client.GetImageGenerationModel(ctx, &xaipb.GetModelRequest{Name: name})
	finishPythonResourceSpan(span, err)
	return response, err
}

func (s *ModelsService) getLanguageModel(ctx context.Context, operation, name string) (*xaipb.LanguageModel, error) {
	ctx, span := startModelSpan(ctx, operation, name)
	response, err := s.client.GetLanguageModel(ctx, &xaipb.GetModelRequest{Name: name})
	finishPythonResourceSpan(span, err)
	return response, err
}

func startModelSpan(ctx context.Context, operation, name string) (context.Context, oteltrace.Span) {
	return startPythonResourceSpan(ctx,
		"github.com/xai-org/xai-sdk-golang/models",
		fmt.Sprintf("%s %s", operation, name),
		attribute.String("gen_ai.request.model", name),
	)
}
