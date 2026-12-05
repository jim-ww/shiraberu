package main

import (
	"reflect"
	"testing"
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
