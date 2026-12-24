package providers

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestBitChuteParseResponse(t *testing.T) {
	body := []byte(`{"videos":[{"video_id":"81l05sMrv6si","video_name":"Cats","description":"<p>Funny</p> <p>cats</p>","date_published":"2026-12-04T02:58:16Z",
		"duration":"0:27","thumbnail_url":"https://static-3.bitchute.com/1.jpg","channel":{"channel_name":"Poor Queen"}},{"video_name":"no id"}]}`)
	results, err := NewBitChute(nil).parseResponse(body, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := SearchResult{
		Title:       "Cats",
		URL:         "https://www.bitchute.com/video/81l05sMrv6si/",
		Description: "Funny cats",
		Thumbnail:   "https://static-3.bitchute.com/1.jpg",
		Duration:    "0:27",
		Author:      "Poor Queen",
		Published:   time.Date(2026, 12, 4, 2, 58, 16, 0, time.UTC),
		Provider:    "bitchute",
	}
	if len(results) != 1 || !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results, want)
	}

	_, err = NewBitChute(nil).parseResponse([]byte(`<html><head><title>Just a moment...</title></head></html>`), 0)
	if !errors.Is(err, ErrCaptcha) {
		t.Fatalf("got err %v, want ErrCaptcha", err)
	}
}
