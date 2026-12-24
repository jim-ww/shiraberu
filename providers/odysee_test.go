package providers

import (
	"reflect"
	"testing"
	"time"
)

func TestOdyseeParseResponse(t *testing.T) {
	body := []byte(`[
		{"channel":"@Cats","claimId":"dd7a","duration":431,"name":"Funny-Cats","release_time":"2026-11-25T14:43:57Z","thumbnail_url":"https://thumbs.odycdn.com/1.webp","title":"Funny Cats"},
		{"claimId":"ab12","name":"no-channel"},
		{"name":"no-claim"}
	]`)
	results, err := NewOdysee(nil).parseResponse(body, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[1].URL != "https://odysee.com/no-channel:ab12" || results[1].Title != "no-channel" {
		t.Fatalf("got %+v", results)
	}
	want := SearchResult{
		Title:     "Funny Cats",
		URL:       "https://odysee.com/@Cats/Funny-Cats:dd7a",
		Thumbnail: "https://thumbs.odycdn.com/1.webp",
		Duration:  "7:11",
		Author:    "Cats",
		Published: time.Date(2026, 11, 25, 14, 43, 57, 0, time.UTC),
		Provider:  "odysee",
	}
	if !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results[0], want)
	}
}
