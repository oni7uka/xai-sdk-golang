package xai

import (
	"context"
	"fmt"
	"io"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
)

func (c *Chat) Stream(ctx context.Context) (*ChatStream, error) {
	request, err := c.makeRequest(1)
	if err != nil {
		return nil, err
	}
	if c == nil || c.service == nil || c.service.client == nil {
		return nil, fmt.Errorf("%w: chat service is not configured", ErrInvalidOption)
	}
	ctx, span := c.startChatSpan(ctx, "stream", request)
	grpcStream, err := c.service.client.GetCompletionChunk(ctx, request)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		span.End()
		return nil, err
	}
	var index *int32
	if !c.usesServerSideTools() {
		value := int32(0)
		index = &value
	}
	return &ChatStream{
		stream:   grpcStream,
		response: newResponse(&xaipb.GetChatCompletionResponse{Outputs: []*xaipb.CompletionOutput{{}}}, index),
		index:    index,
		span:     span,
	}, nil
}

// Deprecated: use Stream.
func (c *Chat) StreamBatch(ctx context.Context, n int) (*ChatBatchStream, error) {
	request, err := c.makeRequest(int32(n))
	if err != nil {
		return nil, err
	}
	if c == nil || c.service == nil || c.service.client == nil {
		return nil, fmt.Errorf("%w: chat service is not configured", ErrInvalidOption)
	}
	ctx, span := c.startChatSpan(ctx, "stream_batch", request)
	grpcStream, err := c.service.client.GetCompletionChunk(ctx, request)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		span.End()
		return nil, err
	}
	raw := &xaipb.GetChatCompletionResponse{
		Outputs: make([]*xaipb.CompletionOutput, 0, n),
	}
	responses := make([]*Response, 0, n)
	for i := 0; i < n; i++ {
		index := int32(i)
		raw.Outputs = append(raw.Outputs, &xaipb.CompletionOutput{Index: index})
		responses = append(responses, newResponse(raw, &index))
	}
	return &ChatBatchStream{
		stream:    grpcStream,
		responses: responses,
		span:      span,
	}, nil
}

type ChatStream struct {
	stream   grpc.ServerStreamingClient[xaipb.GetChatCompletionChunk]
	response *Response
	index    *int32
	chunk    *Chunk
	err      error
	done     bool
	span     oteltrace.Span
	spanDone bool
	started  bool
}

func (s *ChatStream) Next() bool {
	if s == nil || s.done || s.err != nil {
		return false
	}
	raw, err := s.stream.Recv()
	if err == io.EOF {
		s.done = true
		s.finishSpan(nil, true)
		return false
	}
	if err != nil {
		s.err = err
		s.finishSpan(err, false)
		return false
	}
	s.markFirstChunk()
	s.index = autoDetectMultiOutputMode(s.index, raw.GetOutputs())
	if s.response != nil {
		s.response.index = s.index
		s.response.processChunk(raw)
	}
	s.chunk = newChunk(raw, s.index)
	return true
}

func (s *ChatStream) Chunk() *Chunk {
	if s == nil {
		return nil
	}
	return s.chunk
}

func (s *ChatStream) Response() *Response {
	if s == nil {
		return newResponse(nil, nil)
	}
	return s.response
}

func (s *ChatStream) Err() error {
	if s == nil {
		return nil
	}
	return s.err
}

func (s *ChatStream) Close() error {
	if s == nil || s.stream == nil {
		return nil
	}
	s.finishSpan(nil, false)
	return s.stream.CloseSend()
}

func (s *ChatStream) markFirstChunk() {
	if s == nil || s.started || s.span == nil {
		return
	}
	s.span.SetAttributes(attribute.String("gen_ai.completion.start_time", time.Now().UTC().Format(time.RFC3339Nano)))
	s.started = true
}

func (s *ChatStream) finishSpan(err error, withResponse bool) {
	if s == nil || s.span == nil || s.spanDone {
		return
	}
	if err != nil {
		s.span.RecordError(err)
		s.span.SetStatus(codes.Error, err.Error())
	} else if withResponse && s.response != nil {
		s.span.SetAttributes(chatSpanResponseAttributes(s.response)...)
	}
	s.span.End()
	s.spanDone = true
}

type ChatBatchStream struct {
	stream    grpc.ServerStreamingClient[xaipb.GetChatCompletionChunk]
	responses []*Response
	chunks    []*Chunk
	err       error
	done      bool
	span      oteltrace.Span
	spanDone  bool
	started   bool
}

func (s *ChatBatchStream) Next() bool {
	if s == nil || s.done || s.err != nil {
		return false
	}
	raw, err := s.stream.Recv()
	if err == io.EOF {
		s.done = true
		s.finishSpan(nil, true)
		return false
	}
	if err != nil {
		s.err = err
		s.finishSpan(err, false)
		return false
	}
	s.markFirstChunk()
	if len(s.responses) > 0 {
		s.responses[0].processChunk(raw)
	}
	s.chunks = make([]*Chunk, 0, len(s.responses))
	for i := range s.responses {
		index := int32(i)
		s.chunks = append(s.chunks, newChunk(raw, &index))
	}
	return true
}

func (s *ChatBatchStream) Chunks() []*Chunk {
	if s == nil {
		return nil
	}
	return s.chunks
}

func (s *ChatBatchStream) Responses() []*Response {
	if s == nil {
		return nil
	}
	return s.responses
}

func (s *ChatBatchStream) Err() error {
	if s == nil {
		return nil
	}
	return s.err
}

func (s *ChatBatchStream) Close() error {
	if s == nil || s.stream == nil {
		return nil
	}
	s.finishSpan(nil, false)
	return s.stream.CloseSend()
}

func (s *ChatBatchStream) markFirstChunk() {
	if s == nil || s.started || s.span == nil {
		return
	}
	s.span.SetAttributes(attribute.String("gen_ai.completion.start_time", time.Now().UTC().Format(time.RFC3339Nano)))
	s.started = true
}

func (s *ChatBatchStream) finishSpan(err error, withResponses bool) {
	if s == nil || s.span == nil || s.spanDone {
		return
	}
	if err != nil {
		s.span.RecordError(err)
		s.span.SetStatus(codes.Error, err.Error())
	} else if withResponses {
		s.span.SetAttributes(chatSpanResponseAttributes(s.responses...)...)
	}
	s.span.End()
	s.spanDone = true
}

type Chunk struct {
	raw   *xaipb.GetChatCompletionChunk
	index *int32
}

func newChunk(raw *xaipb.GetChatCompletionChunk, index *int32) *Chunk {
	if raw == nil {
		raw = &xaipb.GetChatCompletionChunk{}
	}
	return &Chunk{raw: raw, index: index}
}

func (c *Chunk) Raw() *xaipb.GetChatCompletionChunk {
	if c == nil {
		return nil
	}
	return c.raw
}

func (c *Chunk) Choices() []*CompletionOutputChunk {
	choices := c.choices()
	wrapped := make([]*CompletionOutputChunk, 0, len(choices))
	for _, choice := range choices {
		wrapped = append(wrapped, newCompletionOutputChunk(choice))
	}
	return wrapped
}

func (c *Chunk) Output() string {
	var output string
	for _, choice := range c.choices() {
		delta := choice.GetDelta()
		output += delta.GetContent() + delta.GetReasoningContent()
	}
	return output
}

func (c *Chunk) Content() string {
	var content string
	for _, choice := range c.choices() {
		content += choice.GetDelta().GetContent()
	}
	return content
}

func (c *Chunk) ReasoningContent() string {
	var content string
	for _, choice := range c.choices() {
		content += choice.GetDelta().GetReasoningContent()
	}
	return content
}

func (c *Chunk) ToolCalls() []*xaipb.ToolCall {
	var toolCalls []*xaipb.ToolCall
	for _, choice := range c.choices() {
		toolCalls = append(toolCalls, choice.GetDelta().GetToolCalls()...)
	}
	return toolCalls
}

func (c *Chunk) Citations() []string {
	if c == nil || c.raw == nil {
		return nil
	}
	return c.raw.GetCitations()
}

func (c *Chunk) InlineCitations() []*xaipb.InlineCitation {
	var citations []*xaipb.InlineCitation
	for _, choice := range c.choices() {
		citations = append(citations, choice.GetDelta().GetCitations()...)
	}
	return citations
}

func (c *Chunk) ToolOutputs() []*xaipb.CompletionOutputChunk {
	if c == nil || c.raw == nil {
		return nil
	}
	var outputs []*xaipb.CompletionOutputChunk
	for _, output := range c.raw.GetOutputs() {
		if !c.matchesIndex(output.GetIndex()) {
			continue
		}
		if output.GetDelta().GetRole() == xaipb.MessageRole_ROLE_TOOL {
			outputs = append(outputs, output)
		}
	}
	return outputs
}

func (c *Chunk) ServerSideToolUsage() map[string]int {
	if c == nil || c.raw == nil {
		return map[string]int{}
	}
	return serverSideToolUsage(c.raw.GetUsage())
}

func (c *Chunk) Usage() *xaipb.SamplingUsage {
	if c == nil || c.raw == nil || c.raw.GetUsage() == nil {
		return &xaipb.SamplingUsage{}
	}
	return c.raw.GetUsage()
}

func (c *Chunk) ServiceTier() xaipb.ServiceTier {
	if c == nil || c.raw == nil {
		return xaipb.ServiceTier_SERVICE_TIER_UNSPECIFIED
	}
	return c.raw.GetServiceTier()
}

func (c *Chunk) DebugOutput() *xaipb.DebugOutput {
	if c == nil || c.raw == nil {
		return nil
	}
	return c.raw.GetDebugOutput()
}

func (c *Chunk) choices() []*xaipb.CompletionOutputChunk {
	if c == nil || c.raw == nil {
		return nil
	}
	var choices []*xaipb.CompletionOutputChunk
	for _, output := range c.raw.GetOutputs() {
		if !c.matchesIndex(output.GetIndex()) {
			continue
		}
		if output.GetDelta().GetRole() == xaipb.MessageRole_ROLE_ASSISTANT {
			choices = append(choices, output)
		}
	}
	return choices
}

func (c *Chunk) matchesIndex(outputIndex int32) bool {
	return c.index == nil || outputIndex == *c.index
}

type CompletionOutputChunk struct {
	raw *xaipb.CompletionOutputChunk
}

func newCompletionOutputChunk(raw *xaipb.CompletionOutputChunk) *CompletionOutputChunk {
	if raw == nil {
		raw = &xaipb.CompletionOutputChunk{}
	}
	return &CompletionOutputChunk{raw: raw}
}

func (c *CompletionOutputChunk) Raw() *xaipb.CompletionOutputChunk {
	if c == nil {
		return nil
	}
	return c.raw
}

func (c *CompletionOutputChunk) Content() string {
	if c == nil || c.raw == nil {
		return ""
	}
	return c.raw.GetDelta().GetContent()
}

func (c *CompletionOutputChunk) ReasoningContent() string {
	if c == nil || c.raw == nil {
		return ""
	}
	return c.raw.GetDelta().GetReasoningContent()
}

func (c *CompletionOutputChunk) Role() xaipb.MessageRole {
	if c == nil || c.raw == nil {
		return xaipb.MessageRole_INVALID_ROLE
	}
	return c.raw.GetDelta().GetRole()
}

func (c *CompletionOutputChunk) ToolCalls() []*xaipb.ToolCall {
	if c == nil || c.raw == nil {
		return nil
	}
	return c.raw.GetDelta().GetToolCalls()
}

func (c *CompletionOutputChunk) FinishReason() xaipb.FinishReason {
	if c == nil || c.raw == nil {
		return xaipb.FinishReason_REASON_INVALID
	}
	return c.raw.GetFinishReason()
}

func (c *CompletionOutputChunk) Logprobs() *xaipb.LogProbs {
	if c == nil || c.raw == nil {
		return nil
	}
	return c.raw.GetLogprobs()
}

func (r *Response) processChunk(chunk *xaipb.GetChatCompletionChunk) {
	if r == nil || chunk == nil {
		return
	}
	if r.raw == nil {
		r.raw = &xaipb.GetChatCompletionResponse{}
	}
	r.raw.Id = chunk.GetId()
	r.raw.Created = chunk.GetCreated()
	r.raw.Model = chunk.GetModel()
	r.raw.SystemFingerprint = chunk.GetSystemFingerprint()
	r.raw.Usage = chunk.GetUsage()
	r.raw.DebugOutput = chunk.GetDebugOutput()
	r.raw.OutputFiles = chunk.GetOutputFiles()
	r.raw.Citations = append(r.raw.Citations, chunk.GetCitations()...)
	if chunk.GetServiceTier() != xaipb.ServiceTier_SERVICE_TIER_UNSPECIFIED {
		r.raw.ServiceTier = chunk.GetServiceTier()
	}

	for _, outputChunk := range chunk.GetOutputs() {
		output := r.ensureOutput(outputChunk.GetIndex())
		output.Index = outputChunk.GetIndex()
		output.FinishReason = outputChunk.GetFinishReason()
		output.Logprobs = outputChunk.GetLogprobs()
		if output.Message == nil {
			output.Message = &xaipb.CompletionMessage{}
		}
		delta := outputChunk.GetDelta()
		output.Message.Role = delta.GetRole()
		output.Message.Content += delta.GetContent()
		output.Message.ReasoningContent += delta.GetReasoningContent()
		output.Message.EncryptedContent += delta.GetEncryptedContent()
		output.Message.ToolCalls = append(output.Message.ToolCalls, delta.GetToolCalls()...)
		output.Message.Citations = append(output.Message.Citations, delta.GetCitations()...)
	}
}

func (r *Response) ensureOutput(index int32) *xaipb.CompletionOutput {
	if r.raw == nil {
		r.raw = &xaipb.GetChatCompletionResponse{}
	}
	for int32(len(r.raw.Outputs)) <= index {
		r.raw.Outputs = append(r.raw.Outputs, &xaipb.CompletionOutput{})
	}
	if r.raw.Outputs[index] == nil {
		r.raw.Outputs[index] = &xaipb.CompletionOutput{}
	}
	return r.raw.Outputs[index]
}

func autoDetectMultiOutputMode(index *int32, outputs []*xaipb.CompletionOutputChunk) *int32 {
	if index == nil || *index != 0 {
		return index
	}
	for _, output := range outputs {
		if output.GetIndex() > 0 {
			return nil
		}
	}
	return index
}
