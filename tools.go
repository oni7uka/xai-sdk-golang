package xai

import (
	"strings"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type WebSearchOption interface {
	applyWebSearch(*webSearchConfig)
}

type webSearchConfig struct {
	tool *xaipb.WebSearch
}

type webSearchOptionFunc func(*webSearchConfig)

func (f webSearchOptionFunc) applyWebSearch(cfg *webSearchConfig) {
	f(cfg)
}

func WithExcludedDomains(domains ...string) WebSearchOption {
	return webSearchOptionFunc(func(cfg *webSearchConfig) {
		cfg.tool.ExcludedDomains = append(cfg.tool.ExcludedDomains, domains...)
	})
}

func WithAllowedDomains(domains ...string) WebSearchOption {
	return webSearchOptionFunc(func(cfg *webSearchConfig) {
		cfg.tool.AllowedDomains = append(cfg.tool.AllowedDomains, domains...)
	})
}

func WithEnableImageUnderstanding(enabled bool) WebSearchOption {
	return webSearchOptionFunc(func(cfg *webSearchConfig) {
		cfg.tool.EnableImageUnderstanding = &enabled
	})
}

func WithEnableImageSearch(enabled bool) WebSearchOption {
	return webSearchOptionFunc(func(cfg *webSearchConfig) {
		cfg.tool.EnableImageSearch = &enabled
	})
}

func WithUserLocation(country, city, region, timezone string) WebSearchOption {
	return webSearchOptionFunc(func(cfg *webSearchConfig) {
		cfg.tool.UserLocation = &xaipb.WebSearchUserLocation{}
		if country != "" {
			cfg.tool.UserLocation.Country = &country
		}
		if city != "" {
			cfg.tool.UserLocation.City = &city
		}
		if region != "" {
			cfg.tool.UserLocation.Region = &region
		}
		if timezone != "" {
			cfg.tool.UserLocation.Timezone = &timezone
		}
	})
}

func WebSearch(options ...WebSearchOption) *xaipb.Tool {
	cfg := webSearchConfig{tool: &xaipb.WebSearch{}}
	for _, option := range options {
		if option != nil {
			option.applyWebSearch(&cfg)
		}
	}
	return &xaipb.Tool{Tool: &xaipb.Tool_WebSearch{WebSearch: cfg.tool}}
}

type XSearchToolOption interface {
	applyXSearchTool(*xaipb.XSearch)
}

type xSearchToolOptionFunc func(*xaipb.XSearch)

func (f xSearchToolOptionFunc) applyXSearchTool(search *xaipb.XSearch) {
	f(search)
}

func WithXSearchFromDate(from time.Time) XSearchToolOption {
	return xSearchToolOptionFunc(func(search *xaipb.XSearch) {
		search.FromDate = timestamppb.New(from)
	})
}

func WithXSearchToDate(to time.Time) XSearchToolOption {
	return xSearchToolOptionFunc(func(search *xaipb.XSearch) {
		search.ToDate = timestamppb.New(to)
	})
}

func WithAllowedXHandles(handles ...string) XSearchToolOption {
	return xSearchToolOptionFunc(func(search *xaipb.XSearch) {
		search.AllowedXHandles = append(search.AllowedXHandles, handles...)
	})
}

func WithEnableXImageUnderstanding(enabled bool) XSearchToolOption {
	return xSearchToolOptionFunc(func(search *xaipb.XSearch) {
		search.EnableImageUnderstanding = &enabled
	})
}

func WithEnableXVideoUnderstanding(enabled bool) XSearchToolOption {
	return xSearchToolOptionFunc(func(search *xaipb.XSearch) {
		search.EnableVideoUnderstanding = &enabled
	})
}

func XSearchTool(options ...XSearchToolOption) *xaipb.Tool {
	search := &xaipb.XSearch{}
	for _, option := range options {
		if option != nil {
			option.applyXSearchTool(search)
		}
	}
	return &xaipb.Tool{Tool: &xaipb.Tool_XSearch{XSearch: search}}
}

func CodeExecution() *xaipb.Tool {
	return &xaipb.Tool{Tool: &xaipb.Tool_CodeExecution{CodeExecution: &xaipb.CodeExecution{}}}
}

type RetrievalMode int

const (
	RetrievalModeHybrid RetrievalMode = iota
	RetrievalModeSemantic
	RetrievalModeKeyword
)

type CollectionsSearchOption interface {
	applyCollectionsSearch(*xaipb.CollectionsSearch)
}

type collectionsSearchOptionFunc func(*xaipb.CollectionsSearch)

func (f collectionsSearchOptionFunc) applyCollectionsSearch(search *xaipb.CollectionsSearch) {
	f(search)
}

func WithCollectionsSearchLimit(limit int) CollectionsSearchOption {
	return collectionsSearchOptionFunc(func(search *xaipb.CollectionsSearch) {
		value := int32(limit)
		search.Limit = &value
	})
}

func WithCollectionsSearchInstructions(instructions string) CollectionsSearchOption {
	return collectionsSearchOptionFunc(func(search *xaipb.CollectionsSearch) {
		search.Instructions = &instructions
	})
}

func WithCollectionsSearchRetrievalMode(mode RetrievalMode) CollectionsSearchOption {
	return collectionsSearchOptionFunc(func(search *xaipb.CollectionsSearch) {
		switch mode {
		case RetrievalModeSemantic:
			search.RetrievalMode = &xaipb.CollectionsSearch_SemanticRetrieval{SemanticRetrieval: &xaipb.SemanticRetrieval{}}
		case RetrievalModeKeyword:
			search.RetrievalMode = &xaipb.CollectionsSearch_KeywordRetrieval{KeywordRetrieval: &xaipb.KeywordRetrieval{}}
		default:
			search.RetrievalMode = &xaipb.CollectionsSearch_HybridRetrieval{HybridRetrieval: &xaipb.HybridRetrieval{}}
		}
	})
}

func CollectionsSearch(collectionIDs []string, options ...CollectionsSearchOption) *xaipb.Tool {
	search := &xaipb.CollectionsSearch{CollectionIds: collectionIDs}
	for _, option := range options {
		if option != nil {
			option.applyCollectionsSearch(search)
		}
	}
	return &xaipb.Tool{Tool: &xaipb.Tool_CollectionsSearch{CollectionsSearch: search}}
}

type MCPOption interface {
	applyMCP(*xaipb.MCP)
}

type mcpOptionFunc func(*xaipb.MCP)

func (f mcpOptionFunc) applyMCP(mcp *xaipb.MCP) {
	f(mcp)
}

func WithMCPServerLabel(label string) MCPOption {
	return mcpOptionFunc(func(mcp *xaipb.MCP) {
		mcp.ServerLabel = label
	})
}

func WithMCPServerDescription(description string) MCPOption {
	return mcpOptionFunc(func(mcp *xaipb.MCP) {
		mcp.ServerDescription = description
	})
}

func WithMCPAllowedToolNames(names ...string) MCPOption {
	return mcpOptionFunc(func(mcp *xaipb.MCP) {
		mcp.AllowedToolNames = append(mcp.AllowedToolNames, names...)
	})
}

func WithMCPAuthorization(authorization string) MCPOption {
	return mcpOptionFunc(func(mcp *xaipb.MCP) {
		mcp.Authorization = &authorization
	})
}

func WithMCPExtraHeaders(headers map[string]string) MCPOption {
	return mcpOptionFunc(func(mcp *xaipb.MCP) {
		mcp.ExtraHeaders = headers
	})
}

func MCPTool(serverURL string, options ...MCPOption) *xaipb.Tool {
	mcp := &xaipb.MCP{ServerUrl: serverURL}
	for _, option := range options {
		if option != nil {
			option.applyMCP(mcp)
		}
	}
	return &xaipb.Tool{Tool: &xaipb.Tool_Mcp{Mcp: mcp}}
}

type AttachmentSearchOption interface {
	applyAttachmentSearch(*xaipb.AttachmentSearch)
}

type attachmentSearchOptionFunc func(*xaipb.AttachmentSearch)

func (f attachmentSearchOptionFunc) applyAttachmentSearch(search *xaipb.AttachmentSearch) {
	f(search)
}

func WithAttachmentSearchLimit(limit int) AttachmentSearchOption {
	return attachmentSearchOptionFunc(func(search *xaipb.AttachmentSearch) {
		value := int32(limit)
		search.Limit = &value
	})
}

func AttachmentSearch(options ...AttachmentSearchOption) *xaipb.Tool {
	search := &xaipb.AttachmentSearch{}
	for _, option := range options {
		if option != nil {
			option.applyAttachmentSearch(search)
		}
	}
	return &xaipb.Tool{Tool: &xaipb.Tool_AttachmentSearch{AttachmentSearch: search}}
}

func GetToolCallType(toolCall *xaipb.ToolCall) string {
	toolCallType := xaipb.ToolCallType_TOOL_CALL_TYPE_INVALID
	if toolCall != nil {
		toolCallType = toolCall.GetType()
	}
	name := strings.TrimPrefix(toolCallType.String(), "TOOL_CALL_TYPE_")
	return strings.ToLower(name)
}
