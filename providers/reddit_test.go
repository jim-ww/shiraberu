package providers

import (
	"reflect"
	"testing"
	"time"
)

const redditSearchJSON = `{"data":{"children":[
	{"data":{"title":"Cat pic","permalink":"/r/cats/comments/1/cat_pic/","url_overridden_by_dest":"https://i.redd.it/cat.jpg","post_hint":"image",
		"subreddit_name_prefixed":"r/cats","created_utc":1700000000,
		"preview":{"images":[{"source":{"url":"https://preview.redd.it/cat.jpg?w=2000","width":2000,"height":1500},
			"resolutions":[{"url":"https://preview.redd.it/cat.jpg?w=108","width":108,"height":81},{"url":"https://preview.redd.it/cat.jpg?w=320","width":320,"height":240},{"url":"https://preview.redd.it/cat.jpg?w=640","width":640,"height":480}]}]}}},
	{"data":{"title":"Cat video","permalink":"/r/cats/comments/2/cat_video/","url_overridden_by_dest":"https://v.redd.it/abc","post_hint":"hosted:video","is_video":true,
		"subreddit_name_prefixed":"r/cats","secure_media":{"reddit_video":{"duration":42}},
		"preview":{"images":[{"source":{"url":"https://preview.redd.it/v.jpg","width":1280,"height":720}}]}}},
	{"data":{"title":"YouTube cat","permalink":"/r/videos/comments/3/yt/","url_overridden_by_dest":"https://www.youtube.com/watch?v=AbC","post_hint":"rich:video",
		"subreddit_name_prefixed":"r/videos","secure_media":{"oembed":{"thumbnail_url":"https://i.ytimg.com/vi/AbC/hqdefault.jpg"}}}},
	{"data":{"title":"Self post","permalink":"/r/cats/comments/4/self/","post_hint":"self"}}
]}}`

func TestRedditImageResults(t *testing.T) {
	posts, err := parseRedditPosts([]byte(redditSearchJSON))
	if err != nil {
		t.Fatal(err)
	}
	results := NewReddit(nil).imageResults(posts)
	want := SearchResult{
		Title:     "Cat pic",
		URL:       "https://www.reddit.com/r/cats/comments/1/cat_pic/",
		ImageURL:  "https://i.redd.it/cat.jpg",
		Thumbnail: "https://preview.redd.it/cat.jpg?w=320",
		Width:     2000,
		Height:    1500,
		Author:    "r/cats",
		Published: time.Unix(1700000000, 0).UTC(),
		Provider:  "reddit",
	}
	if len(results) != 1 || !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results, want)
	}
}

func TestRedditVideoResults(t *testing.T) {
	posts, err := parseRedditPosts([]byte(redditSearchJSON))
	if err != nil {
		t.Fatal(err)
	}
	results := NewReddit(nil).videoResults(posts)
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2: %+v", len(results), results)
	}
	hosted := SearchResult{
		Title:     "Cat video",
		URL:       "https://www.reddit.com/r/cats/comments/2/cat_video/",
		Thumbnail: "https://preview.redd.it/v.jpg",
		Duration:  "0:42",
		Author:    "r/cats",
		Provider:  "reddit",
	}
	if !reflect.DeepEqual(results[0], hosted) {
		t.Fatalf("got %+v\nwant %+v", results[0], hosted)
	}
	if results[1].URL != "https://www.youtube.com/watch?v=AbC" || results[1].Thumbnail != "https://i.ytimg.com/vi/AbC/hqdefault.jpg" || results[1].Position != 1 {
		t.Fatalf("unexpected linked video result %+v", results[1])
	}
}
