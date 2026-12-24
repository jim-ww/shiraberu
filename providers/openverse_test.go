package providers

import (
	"reflect"
	"testing"
)

func TestOpenverseParseResponse(t *testing.T) {
	body := []byte(`{"results":[{"title":"Cat Fish 2","foreign_landing_url":"https://www.flickr.com/photos/1","url":"https://live.staticflickr.com/1.jpg",
		"thumbnail":"https://api.openverse.org/v1/images/1/thumb/","creator":"admiller","license":"by","license_version":"2.0","source":"flickr","width":716,"height":1024}]}`)
	results, err := NewOpenverse(nil).parseResponse(body, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := SearchResult{
		Title:       "Cat Fish 2",
		URL:         "https://www.flickr.com/photos/1",
		Description: "CC BY 2.0 · flickr",
		ImageURL:    "https://live.staticflickr.com/1.jpg",
		Thumbnail:   "https://api.openverse.org/v1/images/1/thumb/",
		Width:       716,
		Height:      1024,
		Author:      "admiller",
		Provider:    "openverse",
	}
	if len(results) != 1 || !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results, want)
	}

	results, err = NewOpenverse(nil).parseResponse([]byte(`{"detail":"Authentication credentials were not provided."}`), 30)
	if err != nil || results != nil {
		t.Fatalf("past last page: got %v, %v; want nil, nil", results, err)
	}
}
