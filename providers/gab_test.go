package providers

import (
	"reflect"
	"testing"
	"time"
)

func TestParseMastodonStatuses(t *testing.T) {
	body := []byte(`{"statuses":[
		{"url":"https://gab.com/a/posts/1","content":"<p>Cats are <b>great</b></p>","created_at":"2026-12-04T20:05:32Z","account":{"username":"a","display_name":"Alice"},
		 "media_attachments":[{"type":"image","url":"https://m3.gab.com/1.png","preview_url":"https://m3.gab.com/1s.png","meta":{"original":{"width":515,"height":588}}}]},
		{"url":"https://gab.com/b/posts/2","content":"<p>video</p>","account":{"username":"b"},
		 "media_attachments":[{"type":"video","url":"https://m3.gab.com/2.mp4","preview_url":"https://m3.gab.com/2.jpg","meta":{"original":{"duration":61.5}}}]}
	]}`)
	posts, err := parseMastodonStatuses(body)
	if err != nil {
		t.Fatal(err)
	}
	want := socialPost{
		URL:         "https://gab.com/a/posts/1",
		Description: "Cats are great",
		Author:      "Alice",
		Published:   time.Date(2026, 12, 4, 20, 5, 32, 0, time.UTC),
		ImageURL:    "https://m3.gab.com/1.png",
		Thumbnail:   "https://m3.gab.com/1s.png",
		Width:       515,
		Height:      588,
	}
	if len(posts) != 2 || !reflect.DeepEqual(posts[0], want) {
		t.Fatalf("got %+v\nwant %+v", posts[0], want)
	}
	if !posts[1].IsVideo || posts[1].Duration != "1:01" || posts[1].Author != "b" {
		t.Fatalf("unexpected video post %+v", posts[1])
	}
}
