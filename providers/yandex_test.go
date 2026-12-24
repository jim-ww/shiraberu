package providers

import (
	"html"
	"reflect"
	"testing"
	"time"
)

func TestYandexParseImages(t *testing.T) {
	state := `{"initialState":{"serpList":{"items":{"keys":["b","a"],"entities":{
		"a":{"image":"//avatars.mds.yandex.net/a","alt":"alt a","origUrl":"https://example.com/a.jpg","origWidth":10,"origHeight":20,"snippet":{}},
		"b":{"image":"//avatars.mds.yandex.net/b","origUrl":"https://example.com/b.jpg","origWidth":474,"origHeight":842,"snippet":{"title":"Cat","url":"https://example.com/page"}}}}}}}`
	body := []byte(`<div class="Root" id="ImagesApp-x" data-state="` + html.EscapeString(state) + `"></div>`)

	results, err := NewYandex(nil).parseImages(body, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := SearchResult{
		Title:     "Cat",
		URL:       "https://example.com/page",
		ImageURL:  "https://example.com/b.jpg",
		Thumbnail: "https://avatars.mds.yandex.net/b",
		Width:     474,
		Height:    842,
		Provider:  "yandex",
	}
	if len(results) != 2 || !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant first %+v", results, want)
	}
	if results[1].Title != "alt a" || results[1].URL != "https://example.com/a.jpg" {
		t.Fatalf("fallbacks not applied: %+v", results[1])
	}
}

func TestYandexParseVideos(t *testing.T) {
	body := []byte(`<noframes id="UniAppVideo-PreloadedState" style="display:none">{
		"clips":{
			"items":{"p1":{"description":"Funny cats","preview":{"posterSrc":"//avatars.mds.yandex.net/poster"}}},
			"dups":{"v1":{"cleanTitle":"Cats","parentClipId":"p1","modifyTime":1580917785000,"duration":{"value":346},
				"host":{"href":"http://www.youtube.com/watch?v=AbC","secondPart":{"name":"Aww Animals"}}}}},
		"pages":{"search":{"serpItems":[{"type":"direct","props":{}},{"type":"videoSnippet","props":{"videoId":"v1"}},{"type":"videoSnippet","props":{"videoId":"missing"}}]}}
	}</noframes>`)

	results, err := NewYandex(nil).parseVideos(body, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := SearchResult{
		Title:       "Cats",
		URL:         "http://www.youtube.com/watch?v=AbC",
		Description: "Funny cats",
		Thumbnail:   "https://avatars.mds.yandex.net/poster",
		Duration:    "5:46",
		Author:      "Aww Animals",
		Published:   time.UnixMilli(1580917785000).UTC(),
		Provider:    "yandex",
	}
	if len(results) != 1 || !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results, want)
	}
}
