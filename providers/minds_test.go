package providers

import (
	"reflect"
	"testing"
	"time"
)

func TestParseMindsPosts(t *testing.T) {
	body := []byte(`{"status":"success","entities":[
		{"entity":null},
		{"entity":{"guid":"1","title":"Vilma","message":"#cats","time_created":"1795254703","custom_type":"batch","thumbnail_src":false,
			"custom_data":[{"type":"image","width":4032,"height":3024,"src":"https://cdn.minds.com/fs/v1/thumbnail/9/xlarge/"}],"ownerObj":{"username":"vilma"}}},
		{"entity":{"guid":"2","title":null,"message":"a video","time_created":"1794918845","custom_type":"video","custom_data":{"thumbnail_src":"x"},
			"thumbnail_src":"https://cdn.minds.com/fs/v1/thumbnail/8/xlarge/","ownerObj":{"username":"animals"}}},
		{"entity":{"guid":"3","title":false,"message":"text only","custom_type":false,"custom_data":false,"thumbnail_src":false}}
	]}`)
	posts, err := parseMindsPosts(body)
	if err != nil {
		t.Fatal(err)
	}
	want := socialPost{
		Title:       "Vilma",
		URL:         "https://www.minds.com/newsfeed/1",
		Description: "#cats",
		Author:      "vilma",
		Published:   time.Unix(1795254703, 0).UTC(),
		ImageURL:    "https://cdn.minds.com/fs/v1/thumbnail/9/xlarge/",
		Thumbnail:   "https://cdn.minds.com/fs/v1/thumbnail/9/xlarge/",
		Width:       4032,
		Height:      3024,
	}
	if len(posts) != 3 || !reflect.DeepEqual(posts[0], want) {
		t.Fatalf("got %+v\nwant %+v", posts, want)
	}
	if !posts[1].IsVideo || posts[1].Thumbnail != "https://cdn.minds.com/fs/v1/thumbnail/8/xlarge/" || posts[1].Title != "" {
		t.Fatalf("unexpected video post %+v", posts[1])
	}
	if posts[2].IsVideo || posts[2].ImageURL != "" {
		t.Fatalf("unexpected text post %+v", posts[2])
	}
}
