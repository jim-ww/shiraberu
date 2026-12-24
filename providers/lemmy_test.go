package providers

import (
	"reflect"
	"testing"
	"time"
)

func TestParseLemmyPosts(t *testing.T) {
	body := []byte(`{"posts":[
		{"post":{"name":"made me chuckle","url":"https://lemmy.blahaj.zone/pictrs/image/1.webp","body":"","thumbnail_url":"https://lemmy.world/pictrs/image/t.webp",
			"url_content_type":"image/webp","published":"2026-03-24T14:24:19Z","ap_id":"https://lemmy.blahaj.zone/post/1"},
		 "creator":{"name":"not_IO"},"community":{"name":"linuxmemes"},"image_details":{"width":800,"height":600}},
		{"post":{"name":"vid","url":"https://youtu.be/AbC","ap_id":"https://lemmy.world/post/2"},"creator":{"name":"a"},"community":{"name":"videos"}},
		{"post":{"name":"text","body":"hello","ap_id":"https://lemmy.world/post/3"},"creator":{"name":"b"},"community":{"name":"c"}}
	]}`)
	posts, err := parseLemmyPosts(body)
	if err != nil {
		t.Fatal(err)
	}
	want := socialPost{
		Title:     "made me chuckle",
		URL:       "https://lemmy.blahaj.zone/post/1",
		Author:    "c/linuxmemes · u/not_IO",
		Published: time.Date(2026, 3, 24, 14, 24, 19, 0, time.UTC),
		ImageURL:  "https://lemmy.blahaj.zone/pictrs/image/1.webp",
		Thumbnail: "https://lemmy.world/pictrs/image/t.webp",
		Width:     800,
		Height:    600,
	}
	if len(posts) != 3 || !reflect.DeepEqual(posts[0], want) {
		t.Fatalf("got %+v\nwant %+v", posts[0], want)
	}
	if !posts[1].IsVideo || posts[2].IsVideo || posts[2].ImageURL != "" || posts[2].Description != "hello" {
		t.Fatalf("unexpected classification: %+v", posts[1:])
	}
}
