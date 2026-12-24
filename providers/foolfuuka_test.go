package providers

import (
	"reflect"
	"testing"
	"time"
)

func TestFoolFuukaParsePosts(t *testing.T) {
	body := []byte(`{"0":{"posts":[
		{"num":"226738333","timestamp":1796408928,"title":null,"comment":">>226738306\ncats","name":"Anonymous","board":{"shortname":"int"},
		 "media":{"media_link":"https://desu-usergeneratedcontent.xyz/int/image/1.jpg","thumb_link":"https://desu-usergeneratedcontent.xyz/int/thumb/1s.jpg","media_filename":"IMG.jpg","media_w":"1170","media_h":"1384"}},
		{"num":"2","timestamp":0,"title":"thread title","comment":"","name":"Anonymous","board":{"shortname":"a"},"media":null}
	]},"meta":{}}`)
	f := NewFoolFuuka(nil, "desuarchive", "https://desuarchive.org/")
	posts, err := f.parsePosts(body)
	if err != nil {
		t.Fatal(err)
	}
	want := socialPost{
		URL:         "https://desuarchive.org/int/post/226738333/",
		Description: ">>226738306 cats",
		Author:      "/int/ · Anonymous",
		Published:   time.Unix(1796408928, 0).UTC(),
		ImageURL:    "https://desu-usergeneratedcontent.xyz/int/image/1.jpg",
		Thumbnail:   "https://desu-usergeneratedcontent.xyz/int/thumb/1s.jpg",
		Width:       1170,
		Height:      1384,
	}
	if len(posts) != 2 || !reflect.DeepEqual(posts[0], want) {
		t.Fatalf("got %+v\nwant %+v", posts, want)
	}
	if posts[1].Title != "thread title" || posts[1].ImageURL != "" {
		t.Fatalf("unexpected text post %+v", posts[1])
	}

	posts, err = f.parsePosts([]byte(`{"error":"No results found."}`))
	if err != nil || posts != nil {
		t.Fatalf("no results: got %v, %v", posts, err)
	}
}
