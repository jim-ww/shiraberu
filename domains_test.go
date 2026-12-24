package shiraberu

import (
	"strings"
	"testing"
)

func TestMatchDomain(t *testing.T) {
	tests := []struct {
		pattern, url string
		want         bool
	}{
		{"pinterest.com", "https://www.pinterest.com/pin/1", true},
		{"pinterest.com", "https://de.pinterest.com/", true},
		{"pinterest.com", "https://notpinterest.com/", false},
		{"pinterest.*", "https://www.pinterest.co.uk/", true},
		{"*.pinterest.*", "https://pinterest.com/", false},
		{"*.pinterest.*", "https://de.pinterest.com/", true},
		{"quora.com", "https://es.quora.com/x", true},
		{"*quora*", "https://quora.com/", true},
		{"example.com", "https://EXAMPLE.com/", true},
		{"example.com", "not a url", false},
	}
	for _, tt := range tests {
		if got := matchDomain(lower([]string{tt.pattern}), tt.url); got != tt.want {
			t.Errorf("matchDomain(%q, %q) = %v, want %v", tt.pattern, tt.url, got, tt.want)
		}
	}
}

func TestValidDomainPattern(t *testing.T) {
	for p, want := range map[string]bool{"*.pinterest.*": true, "a.com": true, "": false, "[a": false, "a.com/x": false} {
		if got := ValidDomainPattern(p); got != want {
			t.Errorf("ValidDomainPattern(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestSearchDomainRules(t *testing.T) {
	resp, err := Search(t.Context(), SearchRequest{Query: "q"},
		WithProviders(fakeProvider{name: "a", pages: 1, perPage: 2}, fakeProvider{name: "b", pages: 1, perPage: 2}, fakeProvider{name: "c", pages: 1, perPage: 2}),
		WithDomainRules([]string{"b.example"}, []string{"c.*"}))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Results) != 4 {
		t.Fatalf("got %d results, want 4", len(resp.Results))
	}
	for i, r := range resp.Results {
		boost := i < 2
		if strings.Contains(r.URL, "b.example") || r.Boosted != boost || (r.Provider == "c") != boost {
			t.Errorf("result %d: %s boosted=%v", i, r.URL, r.Boosted)
		}
	}
}
