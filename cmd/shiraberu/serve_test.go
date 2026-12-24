package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jim-ww/shiraberu/providers"
)

func TestCrumbs(t *testing.T) {
	tests := []struct {
		in   string
		want urlCrumbs
	}{
		{"https://www.go.dev/doc/install", urlCrumbs{Host: "go.dev", Path: []string{"doc", "install"}}},
		{"https://go.dev/", urlCrumbs{Host: "go.dev"}},
		{"https://en.wikipedia.org/wiki/Go_%28lang%29?x=1", urlCrumbs{Host: "en.wikipedia.org", Path: []string{"wiki", "Go_(lang)"}}},
		{"not a url", urlCrumbs{Host: "not a url"}},
	}
	for _, tt := range tests {
		if got := crumbs(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("crumbs(%q) = %+v, want %+v", tt.in, got, tt.want)
		}
	}
}

func TestExpandProviders(t *testing.T) {
	tests := []struct {
		in, want string
		cat      providers.Category
	}{
		{"ddg,brave", "ddg,brave", providers.CategoryWeb},
		{"all,-bing", strings.Join(slices.DeleteFunc(providers.Supporting(providers.CategoryImages), func(n string) bool { return n == "bing" }), ","), providers.CategoryImages},
		{"ddg,-ddg,brave", "brave", providers.CategoryWeb},
		{"ddg,ddg", "ddg", providers.CategoryWeb},
	}
	for _, tt := range tests {
		got, err := expandProviders(tt.in, tt.cat)
		if err != nil || got != tt.want {
			t.Errorf("expandProviders(%q) = %q, %v; want %q", tt.in, got, err, tt.want)
		}
	}
	if _, err := expandProviders("all,-nope", providers.CategoryWeb); err == nil {
		t.Error("want error for unknown excluded provider")
	}
}

func TestCountByProvider(t *testing.T) {
	rs := []providers.SearchResult{{Provider: "bing"}, {Provider: "ddg"}, {Provider: "bing"}}
	got := countByProvider(rs, []string{"ddg", "brave", "bing"})
	want := []providerCount{{"ddg", 1}, {"bing", 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("countByProvider = %+v, want %+v", got, want)
	}
}
