package providers

import (
	"reflect"
	"testing"
	"time"
)

func TestParseNineGagPosts(t *testing.T) {
	body := []byte(`{"data":{"posts":[
		{"url":"http://9gag.com/gag/a","title":"Just cats &amp; things","type":"Photo","creationTs":1796207201,
		 "images":{"image700":{"url":"https://img/a_700b.jpg","width":700,"height":609},"image460":{"url":"https://img/a_460s.jpg"}},"creator":{"username":"solo"}},
		{"url":"http://9gag.com/gag/b","title":"Jump","type":"Animated","creationTs":1796246001,
		 "images":{"image460":{"url":"https://img/b_460s.jpg"},"image460sv":{"url":"https://img/b.mp4","duration":9}},"creator":null}
	]}}`)
	posts, err := parseNineGagPosts(body)
	if err != nil {
		t.Fatal(err)
	}
	want := socialPost{
		Title:     "Just cats & things",
		URL:       "https://9gag.com/gag/a",
		Author:    "solo",
		Published: time.Unix(1796207201, 0).UTC(),
		ImageURL:  "https://img/a_700b.jpg",
		Thumbnail: "https://img/a_460s.jpg",
		Width:     700,
		Height:    609,
	}
	if len(posts) != 2 || !reflect.DeepEqual(posts[0], want) {
		t.Fatalf("got %+v\nwant %+v", posts, want)
	}
	if !posts[1].IsVideo || posts[1].Duration != "0:09" || posts[1].Thumbnail != "https://img/b_460s.jpg" {
		t.Fatalf("unexpected video post %+v", posts[1])
	}
}
