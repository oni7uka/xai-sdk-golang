package xai

import (
	"context"
	"fmt"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/attribute"
	"google.golang.org/grpc"
)

func newTokenizeService(conn grpc.ClientConnInterface) *TokenizeService {
	return &TokenizeService{client: xaipb.NewTokenizeClient(conn)}
}

func (s *TokenizeService) Text(ctx context.Context, text string, model string) ([]*xaipb.Token, error) {
	ctx, span := startPythonResourceSpan(ctx,
		"github.com/xai-org/xai-sdk-golang/tokenize",
		fmt.Sprintf("tokenize_text %s", model),
		attribute.String("gen_ai.request.model", model),
	)
	response, err := s.client.TokenizeText(ctx, &xaipb.TokenizeTextRequest{
		Text:  text,
		Model: model,
	})
	if err != nil {
		finishPythonResourceSpan(span, err)
		return nil, err
	}
	finishPythonResourceSpan(span, nil)
	return response.GetTokens(), nil
}
