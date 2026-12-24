package providers

import (
	"reflect"
	"testing"
	"time"
)

func TestArchiveParseResponse(t *testing.T) {
	body := []byte(`{"response":{"docs":[
		{"identifier":"cats1","title":"Cats","creator":["Some One","Other"],"description":["<p>Two cats</p>"],"date":"2024-04-20T00:00:00Z","runtime":"00:27:50"},
		{"identifier":"noTitle"},
		{"title":"no identifier"}
	]}}`)
	results, err := NewArchive(nil).parseResponse(body, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[1].Title != "noTitle" {
		t.Fatalf("got %+v", results)
	}
	want := SearchResult{
		Title:       "Cats",
		URL:         "https://archive.org/details/cats1",
		Description: "Two cats",
		Thumbnail:   "https://archive.org/services/img/cats1",
		Author:      "Some One",
		Duration:    "27:50",
		Published:   time.Date(2024, 4, 20, 0, 0, 0, 0, time.UTC),
		Provider:    "archive",
	}
	if !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results[0], want)
	}
}

func TestParseClockDuration(t *testing.T) {
	tests := map[string]string{"": "", "00:27:50": "27:50", "1:02:03": "1:02:03", "95": "1:35", "4:13": "4:13", "abc": ""}
	for in, want := range tests {
		if got := parseClockDuration(in); got != want {
			t.Errorf("parseClockDuration(%q) = %q, want %q", in, got, want)
		}
	}
}
