package xai

import (
	"context"
	"fmt"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
)

func (s *ChatService) CompactContext(ctx context.Context, model string, messages ...*xaipb.Message) (*CompactContextResponse, error) {
	if s == nil || s.client == nil {
		return nil, fmt.Errorf("%w: chat service is not configured", ErrInvalidOption)
	}
	response, err := s.client.CompactContext(ctx, &xaipb.CompactContextRequest{
		Model: model,
		Input: messages,
	})
	if err != nil {
		return nil, err
	}
	return newCompactContextResponse(response), nil
}

func (c *Chat) Compact(ctx context.Context) (*CompactContextResponse, error) {
	if c == nil || c.request == nil {
		return nil, fmt.Errorf("%w: chat request is not configured", ErrInvalidOption)
	}
	if c.service == nil || c.service.client == nil {
		return nil, fmt.Errorf("%w: chat service is not configured", ErrInvalidOption)
	}
	response, err := c.service.client.CompactContext(ctx, &xaipb.CompactContextRequest{
		Model: c.request.GetModel(),
		Input: c.request.GetMessages(),
	})
	if err != nil {
		return nil, err
	}
	result := newCompactContextResponse(response)
	if _, err := c.Append(result); err != nil {
		return nil, err
	}
	return result, nil
}
