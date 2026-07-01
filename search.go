package xai

import (
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SearchMode = xaipb.SearchMode

const (
	SearchModeOff  = xaipb.SearchMode_OFF_SEARCH_MODE
	SearchModeOn   = xaipb.SearchMode_ON_SEARCH_MODE
	SearchModeAuto = xaipb.SearchMode_AUTO_SEARCH_MODE
)

type SearchParameters struct {
	Sources          []*xaipb.Source
	Mode             SearchMode
	FromDate         *time.Time
	ToDate           *time.Time
	ReturnCitations  bool
	MaxSearchResults *int
}

func (p SearchParameters) Proto() *xaipb.SearchParameters {
	mode := p.Mode
	if mode == xaipb.SearchMode_INVALID_SEARCH_MODE {
		mode = SearchModeAuto
	}
	proto := &xaipb.SearchParameters{
		Sources:         p.Sources,
		Mode:            mode,
		ReturnCitations: p.ReturnCitations,
	}
	if p.FromDate != nil {
		proto.FromDate = timestamppb.New(*p.FromDate)
	}
	if p.ToDate != nil {
		proto.ToDate = timestamppb.New(*p.ToDate)
	}
	if p.MaxSearchResults != nil {
		value := int32(*p.MaxSearchResults)
		proto.MaxSearchResults = &value
	}
	return proto
}

func WithSearch(params SearchParameters) ChatOption {
	return WithSearchParameters(params.Proto())
}

type WebSourceOption interface {
	applyWebSource(*xaipb.WebSource)
}

type NewsSourceOption interface {
	applyNewsSource(*xaipb.NewsSource)
}

type webSourceOptionFunc func(*xaipb.WebSource)

func (f webSourceOptionFunc) applyWebSource(source *xaipb.WebSource) {
	f(source)
}

type newsSourceOptionFunc func(*xaipb.NewsSource)

func (f newsSourceOptionFunc) applyNewsSource(source *xaipb.NewsSource) {
	f(source)
}

type sourceCountryOption string

func (o sourceCountryOption) applyWebSource(source *xaipb.WebSource) {
	value := string(o)
	source.Country = &value
}

func (o sourceCountryOption) applyNewsSource(source *xaipb.NewsSource) {
	value := string(o)
	source.Country = &value
}

func WithCountry(country string) sourceCountryOption {
	return sourceCountryOption(country)
}

type excludedWebsitesOption []string

func (o excludedWebsitesOption) applyWebSource(source *xaipb.WebSource) {
	source.ExcludedWebsites = append(source.ExcludedWebsites, o...)
}

func (o excludedWebsitesOption) applyNewsSource(source *xaipb.NewsSource) {
	source.ExcludedWebsites = append(source.ExcludedWebsites, o...)
}

func WithExcludedWebsites(websites ...string) excludedWebsitesOption {
	return excludedWebsitesOption(websites)
}

func WithAllowedWebsites(websites ...string) WebSourceOption {
	return webSourceOptionFunc(func(source *xaipb.WebSource) {
		source.AllowedWebsites = append(source.AllowedWebsites, websites...)
	})
}

type safeSearchOption bool

func (o safeSearchOption) applyWebSource(source *xaipb.WebSource) {
	source.SafeSearch = bool(o)
}

func (o safeSearchOption) applyNewsSource(source *xaipb.NewsSource) {
	source.SafeSearch = bool(o)
}

func WithSafeSearch(safeSearch bool) safeSearchOption {
	return safeSearchOption(safeSearch)
}

func WebSource(options ...WebSourceOption) *xaipb.Source {
	source := &xaipb.WebSource{SafeSearch: true}
	for _, option := range options {
		if option != nil {
			option.applyWebSource(source)
		}
	}
	return &xaipb.Source{Source: &xaipb.Source_Web{Web: source}}
}

func NewsSource(options ...NewsSourceOption) *xaipb.Source {
	source := &xaipb.NewsSource{SafeSearch: true}
	for _, option := range options {
		if option != nil {
			option.applyNewsSource(source)
		}
	}
	return &xaipb.Source{Source: &xaipb.Source_News{News: source}}
}

type XSourceOption interface {
	applyXSource(*xaipb.XSource)
}

type xSourceOptionFunc func(*xaipb.XSource)

func (f xSourceOptionFunc) applyXSource(source *xaipb.XSource) {
	f(source)
}

func WithIncludedXHandles(handles ...string) XSourceOption {
	return xSourceOptionFunc(func(source *xaipb.XSource) {
		source.IncludedXHandles = append(source.IncludedXHandles, handles...)
	})
}

type excludedXHandlesOption []string

func (o excludedXHandlesOption) applyXSource(source *xaipb.XSource) {
	source.ExcludedXHandles = append(source.ExcludedXHandles, o...)
}

func (o excludedXHandlesOption) applyXSearchTool(search *xaipb.XSearch) {
	search.ExcludedXHandles = append(search.ExcludedXHandles, o...)
}

func WithExcludedXHandles(handles ...string) excludedXHandlesOption {
	return excludedXHandlesOption(handles)
}

func WithPostFavoriteCount(count int) XSourceOption {
	return xSourceOptionFunc(func(source *xaipb.XSource) {
		value := int32(count)
		source.PostFavoriteCount = &value
	})
}

func WithPostViewCount(count int) XSourceOption {
	return xSourceOptionFunc(func(source *xaipb.XSource) {
		value := int32(count)
		source.PostViewCount = &value
	})
}

func XSource(options ...XSourceOption) *xaipb.Source {
	source := &xaipb.XSource{}
	for _, option := range options {
		if option != nil {
			option.applyXSource(source)
		}
	}
	return &xaipb.Source{Source: &xaipb.Source_X{X: source}}
}

func RSSSource(links ...string) *xaipb.Source {
	return &xaipb.Source{
		Source: &xaipb.Source_Rss{
			Rss: &xaipb.RssSource{Links: links},
		},
	}
}
