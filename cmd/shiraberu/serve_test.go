package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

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
		{"all,-yandex", strings.Join(slices.DeleteFunc(providers.Supporting(providers.CategoryImages), func(n string) bool { return n == "yandex" }), ","), providers.CategoryImages},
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

func TestDomainPatterns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "block")
	if err := os.WriteFile(path, []byte("# spam\npinterest.*\n\n *.quora.com # answers\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := domainPatterns("a.com, b.*", path)
	want := []string{"a.com", "b.*", "pinterest.*", "*.quora.com"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("domainPatterns = %q, %v; want %q", got, err, want)
	}
	if got, err := domainPatterns("", filepath.Join(t.TempDir(), "missing")); err != nil || len(got) != 0 {
		t.Errorf("missing file: %q, %v", got, err)
	}
	if _, err := domainPatterns("[bad", ""); err == nil {
		t.Error("want error for bad pattern")
	}
}

func TestDomainListReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "boost")
	l := domainList{flag: "a.com", file: path}
	if got, _ := l.get(); !reflect.DeepEqual(got, []string{"a.com"}) {
		t.Fatalf("without file: %q", got)
	}
	if err := os.WriteFile(path, []byte("b.com\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, _ := l.get(); !reflect.DeepEqual(got, []string{"a.com", "b.com"}) {
		t.Fatalf("after write: %q", got)
	}
	if err := os.WriteFile(path, []byte("[bad\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Hour)
	_ = os.Chtimes(path, future, future)
	if got, err := l.get(); err == nil || !reflect.DeepEqual(got, []string{"a.com", "b.com"}) {
		t.Fatalf("bad file: %q, %v; want previous patterns and error", got, err)
	}
}
