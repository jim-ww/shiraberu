package shiraberu

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/jim-ww/shiraberu/providers"
	"golang.org/x/time/rate"
)

type SearchRequest struct {
	Query         string
	MinResults    int
	MaxResults    int
	StartFromPage int
	// Category to search in, web by default. Providers that don't support it are skipped.
	Category providers.Category
	// Filters applied by providers that support them. With a time range set,
	// providers that can't filter by time are skipped.
	Filters         providers.Filters
	providers       []providers.SearchProvider
	providerLimiter map[string]*rate.Limiter
	normalizeURL    func(url string) (normalized string)
	cache           providers.Cache
	debug           bool
	onResult        func(providers.SearchResult)
	block, boost    []string // domain patterns, see WithDomainRules
}

type SearchResponse struct {
	Results      []providers.SearchResult `json:"results"`
	HasMore      bool                     `json:"has_more"`
	RequestsMade uint64                   `json:"requests_made"`
	// Errors maps provider names to the first error each one returned.
	Errors map[string]string `json:"errors,omitempty"`
	// Skipped lists providers left out because they can't apply the time range.
	Skipped []string `json:"skipped,omitempty"`
}

var (
	ErrUnsupportedCategory = errors.New("no provider supports category")
	ErrNoTimeFilter        = errors.New("no provider can filter by time")
)

type Option func(SearchRequest) SearchRequest

func WithProviders(providers ...providers.SearchProvider) Option {
	return func(sr SearchRequest) SearchRequest {
		sr.providers = providers
		return sr
	}
}

func WithRatelimiters(providerLimiter map[string]*rate.Limiter) Option {
	return func(sr SearchRequest) SearchRequest {
		sr.providerLimiter = providerLimiter
		return sr
	}
}

func WithCustomNormalizeURL(normalizeURL func(url string) (normalized string)) Option {
	return func(sr SearchRequest) SearchRequest {
		sr.normalizeURL = normalizeURL
		return sr
	}
}

func WithCache(cache providers.Cache) Option {
	return func(sr SearchRequest) SearchRequest {
		sr.cache = cache
		return sr
	}
}

// WithOnResult calls fn for each unique result as soon as it arrives, before
// Search returns. fn is called from the goroutine that called Search. Cached
// results are passed in their final order.
func WithOnResult(fn func(providers.SearchResult)) Option {
	return func(sr SearchRequest) SearchRequest {
		sr.onResult = fn
		return sr
	}
}

func WithDebugLogging() Option {
	return func(sr SearchRequest) SearchRequest {
		sr.debug = true
		return sr
	}
}

func cacheKey(req SearchRequest, providers []string) string {
	encodedQuery := base64.StdEncoding.EncodeToString([]byte(strings.ToLower(req.Query)))
	f := req.Filters
	return fmt.Sprintf("category:%s|page:%d|min:%d|max:%d|providers:%s|block:%s|boost:%s|time:%s|safe:%s|region:%s|query:%s", req.Category, req.StartFromPage, req.MinResults, req.MaxResults, strings.Join(providers, ","), strings.Join(req.block, ","), strings.Join(req.boost, ","), f.Time, f.Safe, f.Region, encodedQuery)
}

func Search(ctx context.Context, req SearchRequest, opts ...Option) (SearchResponse, error) {
	for _, opt := range opts {
		req = opt(req)
	}
	if len(req.providers) == 0 {
		req.providers = []providers.SearchProvider{providers.NewDuckDuckGo(providers.NewHTTPClient())}
	}
	if req.normalizeURL == nil {
		req.normalizeURL = defaultNormalizeURL
	}

	if req.Category == "" {
		req.Category = providers.CategoryWeb
	}

	type searcher struct {
		name   string
		search providers.SearchFunc
	}
	searchers := []searcher{}
	names := []string{}
	var skipped []string
	for _, p := range req.providers {
		search, ok := providers.SearchFuncFor(p, req.Category)
		if !ok {
			continue
		}
		if req.Filters.Time != providers.AnyTime && !providers.FiltersTime(p, req.Category, req.Filters.Time) {
			skipped = append(skipped, p.Name())
			continue
		}
		searchers = append(searchers, searcher{p.Name(), search})
		names = append(names, p.Name())
	}
	if len(searchers) == 0 {
		if len(skipped) > 0 {
			return SearchResponse{Skipped: skipped}, fmt.Errorf("%w: %s", ErrNoTimeFilter, strings.Join(skipped, ", "))
		}
		return SearchResponse{}, fmt.Errorf("%w: %s", ErrUnsupportedCategory, req.Category)
	}

	cacheKey := cacheKey(req, names)

	resp := SearchResponse{Skipped: skipped}

	if req.cache != nil {
		if v, exists := req.cache.Get(cacheKey); exists {
			if req.debug {
				fmt.Println("returning cached results")
			}
			err := json.Unmarshal(v, &resp)
			if err == nil {
				if req.onResult != nil {
					for _, r := range resp.Results {
						req.onResult(r)
					}
				}
				return resp, nil
			}
			if req.debug {
				fmt.Fprintln(os.Stderr, "cache get: json unmarshal:", err)
			}
		}
	}

	ctx, cancel := context.WithCancel(providers.WithFilters(ctx, req.Filters))
	defer cancel()

	resultsChan := make(chan providers.SearchResult)
	wg := new(sync.WaitGroup)
	requestsMade := uint64(0)
	errsMu := new(sync.Mutex)
	errs := map[string]string{}
	providerHasMorePages := new(sync.Map)
	for _, sr := range searchers {
		providerHasMorePages.Store(sr.name, true)
	}

	queryPage := func(page int) {
		defer close(resultsChan)
		for _, provider := range searchers {
			wg.Go(func() {
				if hasMorePages, ok := providerHasMorePages.Load(provider.name); ok && !hasMorePages.(bool) {
					return
				}
				if req.providerLimiter != nil {
					if limiter := req.providerLimiter[provider.name]; limiter != nil {
						_ = limiter.Wait(ctx)
					}
				}
				if req.debug {
					log.Println("sending request...", "provider:", provider.name)
				}
				atomic.AddUint64(&requestsMade, 1)
				results, err := provider.search(ctx, req.Query, page)
				if err != nil {
					if req.debug {
						fmt.Fprintln(os.Stderr, provider.name, "err:", err)
					}
					errsMu.Lock()
					if _, ok := errs[provider.name]; !ok {
						errs[provider.name] = err.Error()
					}
					errsMu.Unlock()
					providerHasMorePages.Store(provider.name, false)
					return
				}
				if len(results) == 0 {
					providerHasMorePages.Store(provider.name, false)
				}
				for i := range results {
					select {
					case <-ctx.Done():
						return
					case resultsChan <- results[i]:
					}
				}
			})
		}
		wg.Wait()
	}

	page := req.StartFromPage
	resp.HasMore = true

	go queryPage(page)

	// url:result
	results := map[string]providers.SearchResult{}

OUTER:
	for {
		select {
		case v, ok := <-resultsChan:
			if !ok {
				resp.HasMore = false
				providerHasMorePages.Range(func(_, value any) bool {
					resp.HasMore = value.(bool)
					return !resp.HasMore
				})
				if !resp.HasMore || len(results) >= req.MinResults {
					break OUTER
				}
				resultsChan = make(chan providers.SearchResult)
				page++
				go queryPage(page)
				continue
			}
			if matchDomain(req.block, v.URL) {
				continue
			}
			v.Boosted = matchDomain(req.boost, v.URL)
			key := v.URL
			if v.ImageURL != "" {
				key = v.ImageURL
			}
			key = req.normalizeURL(key)
			if r, dup := results[key]; dup {
				if v.Provider != r.Provider && !slices.Contains(r.AlsoFrom, v.Provider) {
					r.AlsoFrom = append(r.AlsoFrom, v.Provider)
					results[key] = r
				}
				continue
			}
			results[key] = v
			if req.onResult != nil {
				req.onResult(v)
			}

			if req.MaxResults > 0 && len(results) >= req.MaxResults {
				break OUTER
			}

		case <-ctx.Done():
			break OUTER
		}
	}

	resp.RequestsMade = atomic.LoadUint64(&requestsMade)
	errsMu.Lock()
	if len(errs) > 0 {
		resp.Errors = maps.Clone(errs)
	}
	errsMu.Unlock()
	resp.Results = slices.SortedStableFunc(maps.Values(results), func(a, b providers.SearchResult) int {
		if a.Boosted != b.Boosted {
			if a.Boosted {
				return -1
			}
			return 1
		}
		if a.Page < b.Page {
			return -1
		} else if a.Page > b.Page {
			return 1
		}
		if a.Position < b.Position {
			return -1
		} else if a.Position > b.Position {
			return 1
		}
		return 0
	})

	if req.cache != nil && len(resp.Results) != 0 {
		data, err := json.Marshal(resp)
		if err != nil {
			if req.debug {
				fmt.Fprintln(os.Stderr, "cache get: json unmarshal:", err)
			}
		}
		req.cache.Set(cacheKey, data)
	}

	select {
	case <-ctx.Done():
		return resp, ctx.Err()
	default:
	}

	return resp, nil
}

// Normalizes URLs to avoid URL duplicates. e.g:
// https://example.com
// https://example.com/
// https://example.com/index.html
// https://example.com/?utm_source=
// all become:
// https://example.com
func defaultNormalizeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	if strings.HasSuffix(u.Path, "/index.html") {
		u.Path = strings.TrimSuffix(u.Path, "index.html")
	}
	if u.Path != "/" {
		u.Path = strings.TrimSuffix(u.Path, "/")
	}
	return u.String()
}
