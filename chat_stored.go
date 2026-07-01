package xai

import (
	"context"
	"fmt"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
)

func (s *ChatService) GetStoredCompletion(ctx context.Context, responseID string) ([]*Response, error) {
	if s == nil || s.client == nil {
		return nil, fmt.Errorf("%w: chat service is not configured", ErrInvalidOption)
	}
	response, err := s.client.GetStoredCompletion(ctx, &xaipb.GetStoredCompletionRequest{
		ResponseId: responseID,
	})
	if err != nil {
		return nil, err
	}
	responses := make([]*Response, 0, len(response.GetOutputs()))
	for i := range response.GetOutputs() {
		index := int32(i)
		responses = append(responses, newResponse(response, &index))
	}
	return responses, nil
}

func (s *ChatService) DeleteStoredCompletion(ctx context.Context, responseID string) (string, error) {
	if s == nil || s.client == nil {
		return "", fmt.Errorf("%w: chat service is not configured", ErrInvalidOption)
	}
	response, err := s.client.DeleteStoredCompletion(ctx, &xaipb.DeleteStoredCompletionRequest{
		ResponseId: responseID,
	})
	if err != nil {
		return "", err
	}
	return response.GetResponseId(), nil
}
