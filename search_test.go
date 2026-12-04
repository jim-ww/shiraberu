package shiraberu

import (
	"context"
	"errors"
	"fmt"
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
}

func (f fakeProvider) Name() string { return f.name }

func (f fakeProvider) Search(_ context.Context, _ string, page int) ([]providers.SearchResult, error) {
	if f.err != nil {
		return nil, f.err
	}
	if page >= f.pages {
		return nil, nil
	}
	results := make([]providers.SearchResult, f.perPage)
	for i := range results {
		results[i] = providers.SearchResult{
			URL:      fmt.Sprintf("https://%s.example/%d/%d", f.name, page, i),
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
}
