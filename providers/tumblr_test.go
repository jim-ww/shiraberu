package providers

import (
	"reflect"
	"testing"
	"time"
)

func TestParseTumblrPosts(t *testing.T) {
	body := []byte(`<html><script type="application/json" id="___INITIAL_STATE___">{"queries":{"queries":[
		{"state":{"data":{"isLoggedIn":false}}},
		{"state":{"data":{"pages":[{"items":[
			{"objectType":"post","postUrl":"https://a.tumblr.com/post/1","blogName":"a","summary":"Portraits of cats","timestamp":1795395860,
			 "content":[{"type":"text","text":"Portraits of cats"},{"type":"image","media":[
				{"url":"https://64.media.tumblr.com/2048.jpg","width":1400,"height":1200},
				{"url":"https://64.media.tumblr.com/640.jpg","width":640,"height":549},
				{"url":"https://64.media.tumblr.com/250.jpg","width":250,"height":214}]}]},
			{"objectType":"client_side_ad_waterfall"},
			{"objectType":"post","postUrl":"https://b.tumblr.com/post/2","blogName":"b","summary":"","timestamp":1795395000,"content":[],
			 "trail":[{"content":[{"type":"video","url":"https://va.media.tumblr.com/v.mp4","media":{"url":"https://va.media.tumblr.com/v.mp4","width":540,"height":960},"poster":[{"url":"https://64.media.tumblr.com/poster.jpg"}]},{"type":"text","text":"reblogged video"}]}]}
		]}]}}}
	]}}</script></html>`)
	posts, err := parseTumblrPosts(body)
	if err != nil {
		t.Fatal(err)
	}
	want := socialPost{
		Title:       "Portraits of cats",
		URL:         "https://a.tumblr.com/post/1",
		Description: "Portraits of cats",
		Author:      "a",
		Published:   time.Unix(1795395860, 0).UTC(),
		ImageURL:    "https://64.media.tumblr.com/2048.jpg",
		Thumbnail:   "https://64.media.tumblr.com/640.jpg",
		Width:       1400,
		Height:      1200,
	}
	if len(posts) != 2 || !reflect.DeepEqual(posts[0], want) {
		t.Fatalf("got %+v\nwant %+v", posts, want)
	}
	if !posts[1].IsVideo || posts[1].Thumbnail != "https://64.media.tumblr.com/poster.jpg" || posts[1].Description != "reblogged video" {
		t.Fatalf("unexpected reblogged video post %+v", posts[1])
	}
}
