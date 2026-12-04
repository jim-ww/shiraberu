//go:build integration

package providers

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// TestProvidersIntegration hits the real providers over the network and
// checks that each one returns usable results for a basic query in every
// category it supports.
//
// Run with: go test -tags=integration ./providers/...
func TestProvidersIntegration(t *testing.T) {
	for _, category := range []Category{CategoryWeb, CategoryImages, CategoryVideos} {
		for _, name := range Supporting(category) {
			t.Run(string(category)+"/"+name, func(t *testing.T) {
				t.Parallel()
				testProvider(t, name, category)
			})
		}
	}
}

func testProvider(t *testing.T, name string, category Category) {
	provider, valid := GetProviderFromString(name)
	if !valid {
		t.Fatalf("provider %q not registered", name)
	}
	search, ok := SearchFuncFor(provider, category)
	if !ok {
		t.Fatalf("provider %q doesn't support %s", name, category)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	// media is sparse on social platforms, so use broad queries for it
	query := map[Category]string{CategoryWeb: "golang", CategoryImages: "cats", CategoryVideos: "cat video"}[category]
	results, err := search(ctx, query, 0)
	if errors.Is(err, ErrRequestBlocked) || errors.Is(err, ErrCaptcha) {
		t.Skipf("provider blocked this environment: %v", err)
	}
	if err != nil {
		t.Fatalf("search: %v", err)
	}

	if len(results) == 0 {
		t.Fatalf("expected at least one result, got none")
	}

	for i, r := range results {
		if strings.TrimSpace(r.URL) == "" {
			t.Errorf("result %d: empty URL", i)
		}
		if strings.TrimSpace(r.Title) == "" {
			t.Errorf("result %d (%s): empty title", i, r.URL)
		}
		if category == CategoryImages && r.ImageURL == "" && r.Thumbnail == "" {
			t.Errorf("result %d (%s): no image or thumbnail URL", i, r.URL)
		}
		if r.Provider != name {
			t.Errorf("result %d (%s): provider = %q, want %q", i, r.URL, r.Provider, name)
		}
	}
}
