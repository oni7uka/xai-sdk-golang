package xai

import (
	"reflect"
	"testing"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
)

func TestSearchParametersMapsSourcesDatesModeAndLimits(t *testing.T) {
	from := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	to := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	maxResults := 10

	params := SearchParameters{
		Sources: []*xaipb.Source{
			WebSource(
				WithCountry("US"),
				WithExcludedWebsites("spam.example"),
				WithAllowedWebsites("x.ai"),
				WithSafeSearch(false),
			),
			NewsSource(WithCountry("GB"), WithSafeSearch(true)),
			XSource(
				WithIncludedXHandles("xai"),
				WithExcludedXHandles("oldxai"),
				WithPostFavoriteCount(100),
				WithPostViewCount(1000),
			),
			RSSSource("https://example.com/feed.xml"),
		},
		Mode:             SearchModeOn,
		FromDate:         &from,
		ToDate:           &to,
		ReturnCitations:  true,
		MaxSearchResults: &maxResults,
	}

	proto := params.Proto()
	if got := proto.GetMode(); got != xaipb.SearchMode_ON_SEARCH_MODE {
		t.Fatalf("mode = %v, want ON_SEARCH_MODE", got)
	}
	if got := proto.GetFromDate().AsTime(); !got.Equal(from) {
		t.Fatalf("from date = %v, want %v", got, from)
	}
	if got := proto.GetToDate().AsTime(); !got.Equal(to) {
		t.Fatalf("to date = %v, want %v", got, to)
	}
	if !proto.GetReturnCitations() {
		t.Fatal("return citations = false, want true")
	}
	if proto.MaxSearchResults == nil || proto.GetMaxSearchResults() != 10 {
		t.Fatalf("max search results = %v, want 10", proto.MaxSearchResults)
	}

	web := proto.GetSources()[0].GetWeb()
	if web.GetCountry() != "US" || web.GetSafeSearch() {
		t.Fatalf("web source country/safe_search = %q/%v, want US/false", web.GetCountry(), web.GetSafeSearch())
	}
	if !reflect.DeepEqual(web.GetExcludedWebsites(), []string{"spam.example"}) {
		t.Fatalf("web excluded websites = %v", web.GetExcludedWebsites())
	}
	if !reflect.DeepEqual(web.GetAllowedWebsites(), []string{"x.ai"}) {
		t.Fatalf("web allowed websites = %v", web.GetAllowedWebsites())
	}

	xSource := proto.GetSources()[2].GetX()
	if !reflect.DeepEqual(xSource.GetIncludedXHandles(), []string{"xai"}) {
		t.Fatalf("included X handles = %v", xSource.GetIncludedXHandles())
	}
	if xSource.PostFavoriteCount == nil || xSource.GetPostFavoriteCount() != 100 {
		t.Fatalf("post favorite count = %v, want 100", xSource.PostFavoriteCount)
	}
	if xSource.PostViewCount == nil || xSource.GetPostViewCount() != 1000 {
		t.Fatalf("post view count = %v, want 1000", xSource.PostViewCount)
	}

	if got := proto.GetSources()[3].GetRss().GetLinks(); !reflect.DeepEqual(got, []string{"https://example.com/feed.xml"}) {
		t.Fatalf("rss links = %v", got)
	}
}

func TestWithSearchAddsTypedParametersToChatRequest(t *testing.T) {
	chat, err := (&ChatService{}).Create(
		"grok-4.20-non-reasoning",
		WithMessages(User("hello")),
		WithSearch(SearchParameters{Mode: SearchModeOff}),
	)
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if got := chat.Raw().GetSearchParameters().GetMode(); got != xaipb.SearchMode_OFF_SEARCH_MODE {
		t.Fatalf("search mode = %v, want off", got)
	}
}

func TestServerSideToolHelpersMapToProto(t *testing.T) {
	webTool := WebSearch(
		WithExcludedDomains("spam.example"),
		WithAllowedDomains("x.ai"),
		WithEnableImageUnderstanding(true),
		WithEnableImageSearch(true),
		WithUserLocation("US", "San Francisco", "CA", "America/Los_Angeles"),
	)
	web := webTool.GetWebSearch()
	if web == nil {
		t.Fatal("WebSearch() did not create a web_search tool")
	}
	if !reflect.DeepEqual(web.GetExcludedDomains(), []string{"spam.example"}) {
		t.Fatalf("excluded domains = %v", web.GetExcludedDomains())
	}
	if !web.GetEnableImageUnderstanding() || !web.GetEnableImageSearch() {
		t.Fatalf("image flags = %v/%v, want true/true", web.GetEnableImageUnderstanding(), web.GetEnableImageSearch())
	}
	if got := web.GetUserLocation().GetTimezone(); got != "America/Los_Angeles" {
		t.Fatalf("timezone = %q", got)
	}

	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	xTool := XSearchTool(
		WithXSearchFromDate(from),
		WithAllowedXHandles("xai"),
		WithExcludedXHandles("oldxai"),
		WithEnableXImageUnderstanding(true),
		WithEnableXVideoUnderstanding(true),
	)
	xSearch := xTool.GetXSearch()
	if xSearch == nil {
		t.Fatal("XSearchTool() did not create an x_search tool")
	}
	if got := xSearch.GetFromDate().AsTime(); !got.Equal(from) {
		t.Fatalf("x search from date = %v, want %v", got, from)
	}
	if !reflect.DeepEqual(xSearch.GetAllowedXHandles(), []string{"xai"}) {
		t.Fatalf("allowed X handles = %v", xSearch.GetAllowedXHandles())
	}
	if !reflect.DeepEqual(xSearch.GetExcludedXHandles(), []string{"oldxai"}) {
		t.Fatalf("excluded X handles = %v", xSearch.GetExcludedXHandles())
	}
	if !xSearch.GetEnableImageUnderstanding() || !xSearch.GetEnableVideoUnderstanding() {
		t.Fatalf("x media flags = %v/%v, want true/true", xSearch.GetEnableImageUnderstanding(), xSearch.GetEnableVideoUnderstanding())
	}

	if CodeExecution().GetCodeExecution() == nil {
		t.Fatal("CodeExecution() did not create code_execution")
	}

	limit := 5
	collections := CollectionsSearch(
		[]string{"collection-1"},
		WithCollectionsSearchLimit(limit),
		WithCollectionsSearchInstructions("prefer fresh docs"),
		WithCollectionsSearchRetrievalMode(RetrievalModeSemantic),
	).GetCollectionsSearch()
	if collections == nil {
		t.Fatal("CollectionsSearch() did not create collections_search")
	}
	if collections.Limit == nil || collections.GetLimit() != 5 {
		t.Fatalf("collections limit = %v, want 5", collections.Limit)
	}
	if collections.GetSemanticRetrieval() == nil {
		t.Fatalf("retrieval mode = %T, want semantic", collections.GetRetrievalMode())
	}

	mcp := MCPTool(
		"https://mcp.example",
		WithMCPServerLabel("docs"),
		WithMCPAuthorization("bearer token"),
		WithMCPExtraHeaders(map[string]string{"X-Test": "1"}),
	).GetMcp()
	if mcp == nil {
		t.Fatal("MCPTool() did not create mcp")
	}
	if mcp.GetServerUrl() != "https://mcp.example" || mcp.GetAuthorization() != "bearer token" {
		t.Fatalf("mcp url/auth = %q/%q", mcp.GetServerUrl(), mcp.GetAuthorization())
	}
	if got := mcp.GetExtraHeaders()["X-Test"]; got != "1" {
		t.Fatalf("mcp extra header = %q", got)
	}

	attachment := AttachmentSearch(WithAttachmentSearchLimit(3)).GetAttachmentSearch()
	if attachment == nil || attachment.GetLimit() != 3 {
		t.Fatalf("attachment search = %#v, want limit 3", attachment)
	}
}

func TestGetToolCallTypeMatchesPythonLowercaseName(t *testing.T) {
	toolCall := &xaipb.ToolCall{Type: xaipb.ToolCallType_TOOL_CALL_TYPE_WEB_SEARCH_TOOL}
	if got := GetToolCallType(toolCall); got != "web_search_tool" {
		t.Fatalf("GetToolCallType() = %q, want web_search_tool", got)
	}
	if got := GetToolCallType(nil); got != "invalid" {
		t.Fatalf("GetToolCallType(nil) = %q, want invalid", got)
	}
}
