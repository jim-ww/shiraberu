package providers

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestDuckDuckGoParseVideoResults(t *testing.T) {
	body := []byte(`{"results":[
		{"content":"https://www.youtube.com/watch?v=AbC","title":"Funny Cats","description":"desc","duration":"1:04:08",
		 "published":"2026-06-24T14:02:16.0000000","publisher":"YouTube","uploader":"Cat Channel",
		 "images":{"large":"https://example.com/l.jpg","medium":"https://example.com/m.jpg"}},
		{"content":"","title":"no url"}
	]}`)
	results, err := NewDuckDuckGo(nil).parseVideoResults(body, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	want := SearchResult{
		Title:       "Funny Cats",
		URL:         "https://www.youtube.com/watch?v=AbC",
		Description: "desc",
		Thumbnail:   "https://example.com/m.jpg",
		Duration:    "1:04:08",
		Author:      "Cat Channel",
		Published:   time.Date(2026, 6, 24, 14, 2, 16, 0, time.UTC),
		Page:        1,
		Provider:    "ddg",
	}
	if !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results[0], want)
	}
}

func TestDuckDuckGoParseVideoResultsChallenge(t *testing.T) {
	_, err := NewDuckDuckGo(nil).parseVideoResults([]byte(`{"challenge":{"cc":"sre"}}`), 0)
	if !errors.Is(err, ErrCaptcha) {
		t.Fatalf("got err %v, want ErrCaptcha", err)
	}
}
