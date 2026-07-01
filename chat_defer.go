package xai

import (
	"context"
	"fmt"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/codes"
)

func (c *Chat) Defer(ctx context.Context, options ...PollOption) (*Response, error) {
	response, err := c.deferRaw(ctx, 1, options...)
	if err != nil {
		return nil, err
	}
	index := int32(0)
	return newResponse(response, &index), nil
}

// Deprecated: use Defer.
func (c *Chat) DeferBatch(ctx context.Context, n int, options ...PollOption) ([]*Response, error) {
	response, err := c.deferRaw(ctx, int32(n), options...)
	if err != nil {
		return nil, err
	}
	responses := make([]*Response, 0, n)
	for i := 0; i < n; i++ {
		index := int32(i)
		responses = append(responses, newResponse(response, &index))
	}
	return responses, nil
}

func (c *Chat) deferRaw(ctx context.Context, n int32, options ...PollOption) (*xaipb.GetChatCompletionResponse, error) {
	cfg, err := newPollConfig(options...)
	if err != nil {
		return nil, err
	}
	request, err := c.makeRequest(n)
	if err != nil {
		return nil, err
	}
	if c == nil || c.service == nil || c.service.client == nil {
		return nil, fmt.Errorf("%w: chat service is not configured", ErrInvalidOption)
	}
	operation := "defer"
	if n != 1 {
		operation = "defer_batch"
	}
	ctx, span := c.startChatSpan(ctx, operation, request)
	defer span.End()

	started, err := c.service.client.StartDeferredCompletion(ctx, request)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	start := time.Now()
	for {
		result, err := c.service.client.GetDeferredCompletion(ctx, &xaipb.GetDeferredRequest{
			RequestId: started.GetRequestId(),
		})
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return nil, err
		}
		switch result.GetStatus() {
		case xaipb.DeferredStatus_DONE:
			responses := make([]*Response, 0, n)
			for i := int32(0); i < n; i++ {
				index := i
				responses = append(responses, newResponse(result.GetResponse(), &index))
			}
			span.SetAttributes(chatSpanResponseAttributes(responses...)...)
			return result.GetResponse(), nil
		case xaipb.DeferredStatus_EXPIRED:
			err := fmt.Errorf("%w: deferred request expired", ErrPollingExpired)
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return nil, err
		case xaipb.DeferredStatus_PENDING:
			sleep, err := nextPollSleep(start, cfg)
			if err != nil {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
				return nil, err
			}
			timer := time.NewTimer(sleep)
			select {
			case <-ctx.Done():
				if !timer.Stop() {
					<-timer.C
				}
				span.RecordError(ctx.Err())
				span.SetStatus(codes.Error, ctx.Err().Error())
				return nil, ctx.Err()
			case <-timer.C:
			}
		default:
			err := fmt.Errorf("%w: unknown deferred status %v", ErrInvalidOption, result.GetStatus())
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return nil, err
		}
	}
}

func nextPollSleep(start time.Time, cfg pollConfig) (time.Duration, error) {
	elapsed := time.Since(start)
	if elapsed > cfg.timeout {
		return 0, fmt.Errorf("%w: waiting for deferred chat completion timed out after %.1fs", ErrPollingExpired, elapsed.Seconds())
	}
	remaining := cfg.timeout - elapsed
	if cfg.interval < remaining {
		return cfg.interval, nil
	}
	return remaining, nil
}
