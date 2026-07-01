package xai

import (
	"context"
	"encoding/json"
	"fmt"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/codes"
	"google.golang.org/protobuf/proto"
)

type ReasoningEffort = xaipb.ReasoningEffort

const (
	ReasoningEffortNone   = xaipb.ReasoningEffort_EFFORT_NONE
	ReasoningEffortLow    = xaipb.ReasoningEffort_EFFORT_LOW
	ReasoningEffortMedium = xaipb.ReasoningEffort_EFFORT_MEDIUM
	ReasoningEffortHigh   = xaipb.ReasoningEffort_EFFORT_HIGH
)

type ToolMode = xaipb.ToolMode

const (
	ToolModeAuto     = xaipb.ToolMode_TOOL_MODE_AUTO
	ToolModeNone     = xaipb.ToolMode_TOOL_MODE_NONE
	ToolModeRequired = xaipb.ToolMode_TOOL_MODE_REQUIRED
)

type FormatType = xaipb.FormatType

const (
	FormatTypeText       = xaipb.FormatType_FORMAT_TYPE_TEXT
	FormatTypeJSONObject = xaipb.FormatType_FORMAT_TYPE_JSON_OBJECT
	FormatTypeJSONSchema = xaipb.FormatType_FORMAT_TYPE_JSON_SCHEMA
)

type IncludeOption = xaipb.IncludeOption

const (
	IncludeWebSearchCallOutput         = xaipb.IncludeOption_INCLUDE_OPTION_WEB_SEARCH_CALL_OUTPUT
	IncludeXSearchCallOutput           = xaipb.IncludeOption_INCLUDE_OPTION_X_SEARCH_CALL_OUTPUT
	IncludeCodeExecutionCallOutput     = xaipb.IncludeOption_INCLUDE_OPTION_CODE_EXECUTION_CALL_OUTPUT
	IncludeCollectionsSearchCallOutput = xaipb.IncludeOption_INCLUDE_OPTION_COLLECTIONS_SEARCH_CALL_OUTPUT
	IncludeAttachmentSearchCallOutput  = xaipb.IncludeOption_INCLUDE_OPTION_ATTACHMENT_SEARCH_CALL_OUTPUT
	IncludeMCPCallOutput               = xaipb.IncludeOption_INCLUDE_OPTION_MCP_CALL_OUTPUT
	IncludeInlineCitations             = xaipb.IncludeOption_INCLUDE_OPTION_INLINE_CITATIONS
	IncludeVerboseStreaming            = xaipb.IncludeOption_INCLUDE_OPTION_VERBOSE_STREAMING
)

type AgentCount = xaipb.AgentCount

const (
	AgentCount4  = xaipb.AgentCount_AGENT_COUNT_4
	AgentCount16 = xaipb.AgentCount_AGENT_COUNT_16
)

type ServiceTier = xaipb.ServiceTier

const (
	ServiceTierDefault  = xaipb.ServiceTier_SERVICE_TIER_DEFAULT
	ServiceTierPriority = xaipb.ServiceTier_SERVICE_TIER_PRIORITY
)

type ImageDetail = xaipb.ImageDetail

const (
	ImageDetailAuto = xaipb.ImageDetail_DETAIL_AUTO
	ImageDetailLow  = xaipb.ImageDetail_DETAIL_LOW
	ImageDetailHigh = xaipb.ImageDetail_DETAIL_HIGH
)

type Chat struct {
	service        *ChatService
	request        *xaipb.GetCompletionsRequest
	conversationID string
	batchRequestID string
}

func (s *ChatService) Create(model string, options ...ChatOption) (*Chat, error) {
	cfg := chatConfig{
		request: &xaipb.GetCompletionsRequest{Model: model},
	}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyChat(&cfg); err != nil {
			return nil, err
		}
	}
	return &Chat{
		service:        s,
		request:        cfg.request,
		conversationID: cfg.conversationID,
		batchRequestID: cfg.batchRequestID,
	}, nil
}

func (c *Chat) Append(items ...any) (*Chat, error) {
	if c == nil || c.request == nil {
		return c, nil
	}
	for _, item := range items {
		switch v := item.(type) {
		case *xaipb.Message:
			c.request.Messages = append(c.request.Messages, v)
		case xaipb.Message:
			c.request.Messages = append(c.request.Messages, &v)
		case *Response:
			if v == nil {
				return nil, fmt.Errorf("%w: nil response", ErrInvalidOption)
			}
			c.appendResponse(v)
		case Response:
			c.appendResponse(&v)
		case *CompactContextResponse:
			if v == nil {
				return nil, fmt.Errorf("%w: nil compact context response", ErrInvalidOption)
			}
			c.appendCompactContextResponse(v)
		case CompactContextResponse:
			c.appendCompactContextResponse(&v)
		default:
			return nil, fmt.Errorf("%w: unrecognized chat append item type %T", ErrInvalidOption, item)
		}
	}
	return c, nil
}

func (c *Chat) Sample(ctx context.Context) (*Response, error) {
	request, err := c.makeRequest(1)
	if err != nil {
		return nil, err
	}
	if c == nil || c.service == nil || c.service.client == nil {
		return nil, fmt.Errorf("%w: chat service is not configured", ErrInvalidOption)
	}
	ctx, span := c.startChatSpan(ctx, "sample", request)
	defer span.End()

	response, err := c.service.client.GetCompletion(ctx, request)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	var index *int32
	if !c.usesServerSideTools() {
		value := int32(0)
		index = &value
	}
	index = autoDetectCompletionMultiOutputMode(index, response.GetOutputs())
	result := newResponse(response, index)
	span.SetAttributes(c.chatSpanResponseAttributes(result)...)
	return result, nil
}

// Deprecated: use Sample.
func (c *Chat) SampleBatch(ctx context.Context, n int) ([]*Response, error) {
	request, err := c.makeRequest(int32(n))
	if err != nil {
		return nil, err
	}
	if c == nil || c.service == nil || c.service.client == nil {
		return nil, fmt.Errorf("%w: chat service is not configured", ErrInvalidOption)
	}
	ctx, span := c.startChatSpan(ctx, "sample_batch", request)
	defer span.End()

	response, err := c.service.client.GetCompletion(ctx, request)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	responses := make([]*Response, 0, n)
	for i := 0; i < n; i++ {
		index := int32(i)
		responses = append(responses, newResponse(response, &index))
	}
	span.SetAttributes(c.chatSpanResponseAttributes(responses...)...)
	return responses, nil
}

func (c *Chat) Raw() *xaipb.GetCompletionsRequest {
	if c == nil {
		return nil
	}
	return c.request
}

func (c *Chat) ConversationID() string {
	if c == nil {
		return ""
	}
	return c.conversationID
}

func (c *Chat) BatchRequestID() string {
	if c == nil {
		return ""
	}
	return c.batchRequestID
}

func (c *Chat) makeRequest(n int32) (*xaipb.GetCompletionsRequest, error) {
	if c == nil || c.request == nil {
		return nil, fmt.Errorf("%w: chat request is not configured", ErrInvalidOption)
	}
	if len(c.request.GetMessages()) == 0 {
		return nil, fmt.Errorf("%w: cannot create a completion request with no messages", ErrInvalidOption)
	}
	request := proto.Clone(c.request).(*xaipb.GetCompletionsRequest)
	request.N = &n
	return request, nil
}

func (c *Chat) appendResponse(response *Response) {
	if response.index == nil {
		for _, output := range response.Raw().GetOutputs() {
			c.request.Messages = append(c.request.Messages, messageFromCompletionOutput(output))
		}
		return
	}
	c.request.Messages = append(c.request.Messages, messageFromCompletionOutput(response.output()))
}

func (c *Chat) appendCompactContextResponse(response *CompactContextResponse) {
	c.request.Messages = c.request.Messages[:0]
	c.request.Messages = append(c.request.Messages, &xaipb.Message{
		Role:             xaipb.MessageRole_ROLE_USER,
		EncryptedContent: response.EncryptedContent(),
	})
}

type Response struct {
	raw   *xaipb.GetChatCompletionResponse
	index *int32
}

func newResponse(raw *xaipb.GetChatCompletionResponse, index *int32) *Response {
	if raw == nil {
		raw = &xaipb.GetChatCompletionResponse{}
	}
	return &Response{raw: raw, index: index}
}

func (r *Response) Raw() *xaipb.GetChatCompletionResponse {
	if r == nil || r.raw == nil {
		return nil
	}
	return r.raw
}

func (r *Response) ID() string {
	if r == nil || r.raw == nil {
		return ""
	}
	return r.raw.GetId()
}

func (r *Response) Content() string {
	return r.output().GetMessage().GetContent()
}

func (r *Response) ReasoningContent() string {
	return r.output().GetMessage().GetReasoningContent()
}

func (r *Response) EncryptedContent() string {
	return r.output().GetMessage().GetEncryptedContent()
}

func (r *Response) Role() xaipb.MessageRole {
	return r.output().GetMessage().GetRole()
}

func (r *Response) Usage() *xaipb.SamplingUsage {
	if r == nil || r.raw == nil || r.raw.GetUsage() == nil {
		return &xaipb.SamplingUsage{}
	}
	return r.raw.GetUsage()
}

func (r *Response) CostUSD() *float64 {
	if r == nil || r.raw == nil {
		return nil
	}
	return CostUSDFromUsage(r.raw.GetUsage())
}

func (r *Response) FinishReason() xaipb.FinishReason {
	return r.output().GetFinishReason()
}

func (r *Response) Logprobs() *xaipb.LogProbs {
	return r.output().GetLogprobs()
}

func (r *Response) SystemFingerprint() string {
	if r == nil || r.raw == nil {
		return ""
	}
	return r.raw.GetSystemFingerprint()
}

func (r *Response) ServiceTier() xaipb.ServiceTier {
	if r == nil || r.raw == nil {
		return xaipb.ServiceTier_SERVICE_TIER_UNSPECIFIED
	}
	return r.raw.GetServiceTier()
}

func (r *Response) ToolCalls() []*xaipb.ToolCall {
	if r == nil || r.raw == nil {
		return nil
	}
	var toolCalls []*xaipb.ToolCall
	for _, output := range r.raw.GetOutputs() {
		if output.GetMessage().GetRole() == xaipb.MessageRole_ROLE_ASSISTANT {
			toolCalls = append(toolCalls, output.GetMessage().GetToolCalls()...)
		}
	}
	return toolCalls
}

func (r *Response) Citations() []string {
	if r == nil || r.raw == nil {
		return nil
	}
	return r.raw.GetCitations()
}

func (r *Response) InlineCitations() []*xaipb.InlineCitation {
	if r == nil || r.raw == nil {
		return nil
	}
	var citations []*xaipb.InlineCitation
	for _, output := range r.raw.GetOutputs() {
		if output.GetMessage().GetRole() == xaipb.MessageRole_ROLE_ASSISTANT {
			citations = append(citations, output.GetMessage().GetCitations()...)
		}
	}
	return citations
}

func (r *Response) ToolOutputs() []*xaipb.CompletionOutput {
	if r == nil || r.raw == nil {
		return nil
	}
	var outputs []*xaipb.CompletionOutput
	for _, output := range r.raw.GetOutputs() {
		if output.GetMessage().GetRole() == xaipb.MessageRole_ROLE_TOOL {
			outputs = append(outputs, output)
		}
	}
	return outputs
}

func (r *Response) ServerSideToolUsage() map[string]int {
	if r == nil || r.raw == nil {
		return map[string]int{}
	}
	return serverSideToolUsage(r.raw.GetUsage())
}

func (r *Response) RequestSettings() *xaipb.RequestSettings {
	if r == nil || r.raw == nil {
		return nil
	}
	return r.raw.GetSettings()
}

func (r *Response) DebugOutput() *xaipb.DebugOutput {
	if r == nil || r.raw == nil {
		return nil
	}
	return r.raw.GetDebugOutput()
}

func (r *Response) output() *xaipb.CompletionOutput {
	if r == nil || r.raw == nil {
		return &xaipb.CompletionOutput{}
	}
	var selected *xaipb.CompletionOutput
	for _, output := range r.raw.GetOutputs() {
		if output.GetMessage().GetRole() != xaipb.MessageRole_ROLE_ASSISTANT {
			continue
		}
		if r.index != nil && output.GetIndex() != *r.index {
			continue
		}
		selected = output
	}
	if selected == nil {
		return &xaipb.CompletionOutput{}
	}
	return selected
}

type CompactContextResponse struct {
	raw *xaipb.CompactContextResponse
}

func newCompactContextResponse(raw *xaipb.CompactContextResponse) *CompactContextResponse {
	if raw == nil {
		raw = &xaipb.CompactContextResponse{}
	}
	return &CompactContextResponse{raw: raw}
}

func (r *CompactContextResponse) Raw() *xaipb.CompactContextResponse {
	if r == nil || r.raw == nil {
		return nil
	}
	return r.raw
}

func (r *CompactContextResponse) ID() string {
	if r == nil || r.raw == nil {
		return ""
	}
	return r.raw.GetId()
}

func (r *CompactContextResponse) EncryptedContent() string {
	if r == nil || r.raw == nil {
		return ""
	}
	return r.raw.GetEncryptedContent()
}

func (r *CompactContextResponse) DroppedMessageCount() uint32 {
	if r == nil || r.raw == nil {
		return 0
	}
	return r.raw.GetDroppedMessageCount()
}

func (r *CompactContextResponse) Usage() *xaipb.SamplingUsage {
	if r == nil || r.raw == nil {
		return nil
	}
	return r.raw.GetUsage()
}

func messageFromCompletionOutput(output *xaipb.CompletionOutput) *xaipb.Message {
	completion := output.GetMessage()
	reasoningContent := completion.GetReasoningContent()
	return &xaipb.Message{
		Role:             completion.GetRole(),
		Content:          []*xaipb.Content{Text(completion.GetContent())},
		ReasoningContent: &reasoningContent,
		EncryptedContent: completion.GetEncryptedContent(),
		ToolCalls:        completion.GetToolCalls(),
	}
}

type ChatOption interface {
	applyChat(*chatConfig) error
}

type chatConfig struct {
	request        *xaipb.GetCompletionsRequest
	conversationID string
	batchRequestID string
}

type chatOptionFunc func(*chatConfig) error

func (f chatOptionFunc) applyChat(cfg *chatConfig) error {
	return f(cfg)
}

func WithConversationID(conversationID string) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.conversationID = conversationID
		return nil
	})
}

func WithMessages(messages ...*xaipb.Message) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.Messages = append(cfg.request.Messages, messages...)
		return nil
	})
}

func WithUser(user string) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.User = user
		return nil
	})
}

func WithN(n int) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		value := int32(n)
		cfg.request.N = &value
		return nil
	})
}

func WithMaxTokens(maxTokens int) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		value := int32(maxTokens)
		cfg.request.MaxTokens = &value
		return nil
	})
}

func WithSeed(seed int) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		value := int32(seed)
		cfg.request.Seed = &value
		return nil
	})
}

func WithStop(stop ...string) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.Stop = append(cfg.request.Stop, stop...)
		return nil
	})
}

func WithTemperature(temperature float32) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.Temperature = &temperature
		return nil
	})
}

func WithTopP(topP float32) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.TopP = &topP
		return nil
	})
}

func WithLogprobs(logprobs bool) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.Logprobs = logprobs
		return nil
	})
}

func WithTopLogprobs(topLogprobs int) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		value := int32(topLogprobs)
		cfg.request.TopLogprobs = &value
		return nil
	})
}

func WithTools(tools ...*xaipb.Tool) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.Tools = append(cfg.request.Tools, tools...)
		return nil
	})
}

func WithToolChoice(toolChoice *xaipb.ToolChoice) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.ToolChoice = toolChoice
		return nil
	})
}

func WithToolMode(mode ToolMode) ChatOption {
	return WithToolChoice(&xaipb.ToolChoice{
		ToolChoice: &xaipb.ToolChoice_Mode{Mode: mode},
	})
}

func WithParallelToolCalls(parallel bool) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.ParallelToolCalls = &parallel
		return nil
	})
}

func WithResponseFormat(responseFormat *xaipb.ResponseFormat) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.ResponseFormat = responseFormat
		return nil
	})
}

func WithResponseFormatType(formatType FormatType) ChatOption {
	return WithResponseFormat(&xaipb.ResponseFormat{FormatType: formatType})
}

func WithFrequencyPenalty(frequencyPenalty float32) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.FrequencyPenalty = &frequencyPenalty
		return nil
	})
}

func WithPresencePenalty(presencePenalty float32) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.PresencePenalty = &presencePenalty
		return nil
	})
}

func WithReasoningEffort(effort ReasoningEffort) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.ReasoningEffort = &effort
		return nil
	})
}

func WithSearchParameters(searchParameters *xaipb.SearchParameters) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.SearchParameters = searchParameters
		return nil
	})
}

func WithStoreMessages(storeMessages bool) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.StoreMessages = storeMessages
		return nil
	})
}

func WithPreviousResponseID(previousResponseID string) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.PreviousResponseId = &previousResponseID
		return nil
	})
}

func WithUseEncryptedContent(useEncryptedContent bool) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.UseEncryptedContent = useEncryptedContent
		return nil
	})
}

func WithMaxTurns(maxTurns int) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		value := int32(maxTurns)
		cfg.request.MaxTurns = &value
		return nil
	})
}

func WithInclude(include ...IncludeOption) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.Include = append(cfg.request.Include, include...)
		return nil
	})
}

func WithAgentCount(agentCount AgentCount) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.AgentCount = &agentCount
		return nil
	})
}

func WithAgentCountValue(agentCount int) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		var value AgentCount
		switch agentCount {
		case 4:
			value = AgentCount4
		case 16:
			value = AgentCount16
		default:
			return fmt.Errorf("%w: invalid agent count %d; must be 4 or 16", ErrInvalidOption, agentCount)
		}
		cfg.request.AgentCount = &value
		return nil
	})
}

func WithBatchRequestID(batchRequestID string) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.batchRequestID = batchRequestID
		return nil
	})
}

func WithServiceTier(serviceTier ServiceTier) ChatOption {
	return chatOptionFunc(func(cfg *chatConfig) error {
		cfg.request.ServiceTier = serviceTier
		return nil
	})
}

// User creates a user message and panics if a content item is invalid.
// Use UserE when content comes from dynamic input and should return an error.
func User(contents ...any) *xaipb.Message {
	return MustUser(contents...)
}

// Assistant creates an assistant message and panics if a content item is invalid.
// Use AssistantE when content comes from dynamic input and should return an error.
func Assistant(contents ...any) *xaipb.Message {
	return MustAssistant(contents...)
}

// System creates a system message and panics if a content item is invalid.
// Use SystemE when content comes from dynamic input and should return an error.
func System(contents ...any) *xaipb.Message {
	return MustSystem(contents...)
}

// Developer creates a developer message and panics if a content item is invalid.
// Use DeveloperE when content comes from dynamic input and should return an error.
func Developer(contents ...any) *xaipb.Message {
	return MustDeveloper(contents...)
}

// UserE creates a user message and returns ErrInvalidOption for invalid content.
func UserE(contents ...any) (*xaipb.Message, error) {
	return messageE(xaipb.MessageRole_ROLE_USER, contents...)
}

// AssistantE creates an assistant message and returns ErrInvalidOption for invalid content.
func AssistantE(contents ...any) (*xaipb.Message, error) {
	return messageE(xaipb.MessageRole_ROLE_ASSISTANT, contents...)
}

// SystemE creates a system message and returns ErrInvalidOption for invalid content.
func SystemE(contents ...any) (*xaipb.Message, error) {
	return messageE(xaipb.MessageRole_ROLE_SYSTEM, contents...)
}

// DeveloperE creates a developer message and returns ErrInvalidOption for invalid content.
func DeveloperE(contents ...any) (*xaipb.Message, error) {
	return messageE(xaipb.MessageRole_ROLE_DEVELOPER, contents...)
}

// MustUser creates a user message and panics if a content item is invalid.
func MustUser(contents ...any) *xaipb.Message {
	return mustMessage(xaipb.MessageRole_ROLE_USER, contents...)
}

// MustAssistant creates an assistant message and panics if a content item is invalid.
func MustAssistant(contents ...any) *xaipb.Message {
	return mustMessage(xaipb.MessageRole_ROLE_ASSISTANT, contents...)
}

// MustSystem creates a system message and panics if a content item is invalid.
func MustSystem(contents ...any) *xaipb.Message {
	return mustMessage(xaipb.MessageRole_ROLE_SYSTEM, contents...)
}

// MustDeveloper creates a developer message and panics if a content item is invalid.
func MustDeveloper(contents ...any) *xaipb.Message {
	return mustMessage(xaipb.MessageRole_ROLE_DEVELOPER, contents...)
}

func ToolResult(result string, options ...ToolResultOption) *xaipb.Message {
	cfg := toolResultConfig{
		message: &xaipb.Message{
			Role:    xaipb.MessageRole_ROLE_TOOL,
			Content: []*xaipb.Content{Text(result)},
		},
	}
	for _, option := range options {
		if option != nil {
			option.applyToolResult(&cfg)
		}
	}
	return cfg.message
}

type ToolResultOption interface {
	applyToolResult(*toolResultConfig)
}

type toolResultConfig struct {
	message *xaipb.Message
}

type toolResultOptionFunc func(*toolResultConfig)

func (f toolResultOptionFunc) applyToolResult(cfg *toolResultConfig) {
	f(cfg)
}

func WithToolCallID(toolCallID string) ToolResultOption {
	return toolResultOptionFunc(func(cfg *toolResultConfig) {
		cfg.message.ToolCallId = &toolCallID
	})
}

func Text(content string) *xaipb.Content {
	return &xaipb.Content{
		Content: &xaipb.Content_Text{Text: content},
	}
}

func Image(imageURL string, options ...ImageOption) *xaipb.Content {
	cfg := imageConfig{detail: xaipb.ImageDetail_DETAIL_AUTO}
	for _, option := range options {
		if option != nil {
			option.applyImage(&cfg)
		}
	}
	return &xaipb.Content{
		Content: &xaipb.Content_ImageUrl{
			ImageUrl: &xaipb.ImageUrlContent{
				Detail: cfg.detail,
				Source: &xaipb.ImageUrlContent_ImageUrl{
					ImageUrl: imageURL,
				},
			},
		},
	}
}

type ImageOption interface {
	applyImage(*imageConfig)
}

type imageConfig struct {
	detail xaipb.ImageDetail
}

type imageOptionFunc func(*imageConfig)

func (f imageOptionFunc) applyImage(cfg *imageConfig) {
	f(cfg)
}

func WithImageDetail(detail ImageDetail) ImageOption {
	return imageOptionFunc(func(cfg *imageConfig) {
		cfg.detail = detail
	})
}

func File(options ...FileOption) (*xaipb.Content, error) {
	cfg := fileConfig{}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyFile(&cfg); err != nil {
			return nil, err
		}
	}
	provided := 0
	if cfg.fileID != "" {
		provided++
	}
	if cfg.data != nil {
		provided++
	}
	if cfg.url != "" {
		provided++
	}
	if provided != 1 {
		return nil, fmt.Errorf("%w: exactly one of file ID, data, or URL must be set", ErrInvalidOption)
	}
	if cfg.fileID != "" && (cfg.filename != "" || cfg.mimeType != "") {
		return nil, fmt.Errorf("%w: filename and MIME type are only supported for inline data or URL files", ErrInvalidOption)
	}

	file := &xaipb.FileContent{
		FileId:   cfg.fileID,
		Data:     cfg.data,
		Url:      cfg.url,
		Filename: cfg.filename,
		MimeType: cfg.mimeType,
	}
	return &xaipb.Content{
		Content: &xaipb.Content_File{File: file},
	}, nil
}

type FileOption interface {
	applyFile(*fileConfig) error
}

type fileConfig struct {
	fileID   string
	data     []byte
	url      string
	filename string
	mimeType string
}

type fileOptionFunc func(*fileConfig) error

func (f fileOptionFunc) applyFile(cfg *fileConfig) error {
	return f(cfg)
}

func FileID(fileID string) FileOption {
	return fileOptionFunc(func(cfg *fileConfig) error {
		cfg.fileID = fileID
		return nil
	})
}

func FileData(data []byte) FileOption {
	return fileOptionFunc(func(cfg *fileConfig) error {
		cfg.data = data
		return nil
	})
}

func FileURL(url string) FileOption {
	return fileOptionFunc(func(cfg *fileConfig) error {
		cfg.url = url
		return nil
	})
}

func WithFilename(filename string) FileOption {
	return fileOptionFunc(func(cfg *fileConfig) error {
		cfg.filename = filename
		return nil
	})
}

func WithMIMEType(mimeType string) FileOption {
	return fileOptionFunc(func(cfg *fileConfig) error {
		cfg.mimeType = mimeType
		return nil
	})
}

func Tool(name, description string, parameters any) (*xaipb.Tool, error) {
	parametersJSON, err := json.Marshal(parameters)
	if err != nil {
		return nil, fmt.Errorf("%w: tool parameters must be JSON serializable: %v", ErrInvalidOption, err)
	}
	return &xaipb.Tool{
		Tool: &xaipb.Tool_Function{
			Function: &xaipb.Function{
				Name:        name,
				Description: description,
				Parameters:  string(parametersJSON),
			},
		},
	}, nil
}

func RequiredTool(name string) *xaipb.ToolChoice {
	return &xaipb.ToolChoice{
		ToolChoice: &xaipb.ToolChoice_FunctionName{
			FunctionName: name,
		},
	}
}

func messageE(role xaipb.MessageRole, contents ...any) (*xaipb.Message, error) {
	processed := make([]*xaipb.Content, 0, len(contents))
	for _, content := range contents {
		switch c := content.(type) {
		case string:
			processed = append(processed, Text(c))
		case *xaipb.Content:
			if c == nil {
				return nil, fmt.Errorf("%w: message content must not be nil", ErrInvalidOption)
			}
			processed = append(processed, c)
		case xaipb.Content:
			processed = append(processed, &c)
		default:
			return nil, fmt.Errorf("%w: message content must be a string, *xai_api.Content, or xai_api.Content; got %T", ErrInvalidOption, content)
		}
	}
	return &xaipb.Message{
		Role:    role,
		Content: processed,
	}, nil
}

func mustMessage(role xaipb.MessageRole, contents ...any) *xaipb.Message {
	msg, err := messageE(role, contents...)
	if err != nil {
		panic(err)
	}
	return msg
}
