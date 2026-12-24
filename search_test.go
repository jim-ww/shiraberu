package shiraberu

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jim-ww/shiraberu/providers"
)

// fakeProvider returns perPage results for pages below pages, then none.
type fakeProvider struct {
	name    string
	pages   int
	perPage int
	err     error
	host    string // host of result URLs, name if empty
}

func (f fakeProvider) Name() string { return f.name }

func (f fakeProvider) Search(_ context.Context, _ string, page int) ([]providers.SearchResult, error) {
	if f.err != nil {
		return nil, f.err
	}
	if page >= f.pages {
		return nil, nil
	}
	host := f.host
	if host == "" {
		host = f.name
	}
	results := make([]providers.SearchResult, f.perPage)
	for i := range results {
		results[i] = providers.SearchResult{
			URL:      fmt.Sprintf("https://%s.example/%d/%d", host, page, i),
			Page:     page,
			Position: i,
			Provider: f.name,
		}
	}
	return results, nil
}

func search(t *testing.T, req SearchRequest, ps ...providers.SearchProvider) SearchResponse {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	resp, err := Search(ctx, req, WithProviders(ps...))
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	return resp
}

func TestSearchMinResultsNoEmptyEntries(t *testing.T) {
	resp := search(t, SearchRequest{Query: "q", MinResults: 5}, fakeProvider{name: "a", pages: 3, perPage: 2})
	if len(resp.Results) != 6 {
		t.Fatalf("got %d results, want 6", len(resp.Results))
	}
	for _, r := range resp.Results {
		if r.URL == "" {
			t.Fatal("got empty result")
		}
	}
}

func TestSearchContinuesWhenFirstProviderExhausted(t *testing.T) {
	resp := search(t, SearchRequest{Query: "q", MinResults: 4},
		fakeProvider{name: "a", pages: 1, perPage: 1},
		fakeProvider{name: "b", pages: 3, perPage: 1},
	)
	if len(resp.Results) < 4 {
		t.Fatalf("got %d results, want at least 4", len(resp.Results))
	}
}

func TestSearchStopsWhenAllProvidersExhausted(t *testing.T) {
	resp := search(t, SearchRequest{Query: "q", MinResults: 100}, fakeProvider{name: "a", pages: 2, perPage: 1})
	if len(resp.Results) != 2 {
		t.Fatalf("got %d results, want 2", len(resp.Results))
	}
	if resp.HasMore {
		t.Fatal("HasMore = true, want false")
	}
}

func TestSearchStopsWhenProviderFails(t *testing.T) {
	resp := search(t, SearchRequest{Query: "q", MinResults: 100},
		fakeProvider{name: "a", err: errors.New("blocked")},
		fakeProvider{name: "b", pages: 1, perPage: 1},
	)
	if len(resp.Results) != 1 {
		t.Fatalf("got %d results, want 1", len(resp.Results))
	}
	if got := resp.Errors["a"]; got != "blocked" {
		t.Errorf("errors[a] = %q, want %q", got, "blocked")
	}
	if _, ok := resp.Errors["b"]; ok {
		t.Errorf("unexpected error for b: %v", resp.Errors)
	}
}

type fakeImageProvider struct{ fakeProvider }

func (f fakeImageProvider) SearchImages(ctx context.Context, q string, page int) ([]providers.SearchResult, error) {
	results, err := f.Search(ctx, q, page)
	for i := range results {
		results[i].ImageURL = fmt.Sprintf("%s/img%d.png", results[i].URL, i)
		results[i].URL = "https://same-page.example"
	}
	return results, err
}

func TestSearchCategory(t *testing.T) {
	resp := search(t, SearchRequest{Query: "q", Category: providers.CategoryImages},
		fakeProvider{name: "web", pages: 1, perPage: 3},
		fakeImageProvider{fakeProvider{name: "img", pages: 1, perPage: 3}},
	)
	if len(resp.Results) != 3 {
		t.Fatalf("got %d results, want 3 (deduplicated by image URL)", len(resp.Results))
	}
	for _, r := range resp.Results {
		if r.Provider != "img" {
			t.Fatalf("got result from %q, want only img", r.Provider)
		}
	}
}

func TestSearchUnsupportedCategory(t *testing.T) {
	_, err := Search(context.Background(), SearchRequest{Query: "q", Category: providers.CategoryVideos},
		WithProviders(fakeProvider{name: "web", pages: 1, perPage: 1}))
	if !errors.Is(err, ErrUnsupportedCategory) {
		t.Fatalf("got err %v, want ErrUnsupportedCategory", err)
	}
}

func TestSearchOnResultCalledOncePerUniqueResult(t *testing.T) {
	var got []string
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	resp, err := Search(ctx, SearchRequest{Query: "q"},
		WithProviders(fakeProvider{name: "a", pages: 1, perPage: 3}, fakeProvider{name: "a", pages: 1, perPage: 3}),
		WithOnResult(func(r providers.SearchResult) { got = append(got, r.URL) }),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || len(resp.Results) != 3 {
		t.Fatalf("got %d callbacks and %d results, want 3 each", len(got), len(resp.Results))
	}
}

func TestSearchAlsoFrom(t *testing.T) {
	resp := search(t, SearchRequest{Query: "q"},
		fakeProvider{name: "a", pages: 1, perPage: 2},
		fakeProvider{name: "b", pages: 1, perPage: 2, host: "a"},
		fakeProvider{name: "c", pages: 1, perPage: 2, host: "a"},
	)
	if len(resp.Results) != 2 {
		t.Fatalf("got %d results, want 2", len(resp.Results))
	}
	for _, r := range resp.Results {
		got := append([]string{r.Provider}, r.AlsoFrom...)
		slices.Sort(got)
		if !slices.Equal(got, []string{"a", "b", "c"}) {
			t.Errorf("%s: provider %q, also from %v; want a, b and c", r.URL, r.Provider, r.AlsoFrom)
		}
	}
}

// timeProvider filters by time and returns one result per page, recording the filters it got.
type timeProvider struct {
	fakeProvider
	got *providers.Filters
}

func (p timeProvider) FiltersTime(providers.Category, providers.TimeRange) bool { return true }

func (p timeProvider) Search(ctx context.Context, q string, page int) ([]providers.SearchResult, error) {
	*p.got = providers.FiltersFrom(ctx)
	return p.fakeProvider.Search(ctx, q, page)
}

func TestSearchTimeFilterSkipsProviders(t *testing.T) {
	var got providers.Filters
	f := providers.Filters{Time: providers.PastWeek, Safe: providers.SafeStrict, Region: "de-DE"}
	resp := search(t, SearchRequest{Query: "q", Filters: f},
		fakeProvider{name: "plain", pages: 1, perPage: 1},
		timeProvider{fakeProvider{name: "timed", pages: 1, perPage: 1}, &got},
	)
	if len(resp.Results) != 1 || resp.Results[0].Provider != "timed" {
		t.Fatalf("got %+v, want one result from timed", resp.Results)
	}
	if !slices.Equal(resp.Skipped, []string{"plain"}) {
		t.Errorf("skipped = %v, want [plain]", resp.Skipped)
	}
	if got != f {
		t.Errorf("provider got filters %+v, want %+v", got, f)
	}
	_, err := Search(t.Context(), SearchRequest{Query: "q", Filters: f}, WithProviders(fakeProvider{name: "plain", pages: 1, perPage: 1}))
	if !errors.Is(err, ErrNoTimeFilter) {
		t.Errorf("err = %v, want ErrNoTimeFilter", err)
	}
}
