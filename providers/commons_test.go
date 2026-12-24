package providers

import (
	"reflect"
	"testing"
	"time"
)

func TestCommonsParseResponse(t *testing.T) {
	body := []byte(`{"query":{"pages":[
		{"title":"File:Second.ogv","index":2,"imageinfo":[{"url":"https://upload.wikimedia.org/b.ogv?utm_source=x","descriptionurl":"https://commons.wikimedia.org/wiki/File:Second.ogv","thumburl":"https://thumb.wikimedia.org/b.jpg?utm_source=x&utm_campaign=y","width":384,"height":240,"duration":117.8,
		 "extmetadata":{"ImageDescription":{"value":"Cats (<i>Felis catus</i>)"},"Artist":{"value":"<a href=\"//commons.wikimedia.org/wiki/User:A\">Some One</a>"},"DateTimeOriginal":{"value":"2007-05-02 10:00"}}}]},
		{"title":"File:First.ogv","index":1,"imageinfo":[{"url":"https://upload.wikimedia.org/a.ogv","descriptionurl":"https://commons.wikimedia.org/wiki/File:First.ogv","extmetadata":[]}]}
	]}}`)

	videos, err := NewCommons(nil).parseResponse(body, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(videos) != 2 || videos[0].Title != "First" {
		t.Fatalf("got %+v, want 2 results ordered by index", videos)
	}
	want := SearchResult{
		Title:       "Second",
		URL:         "https://commons.wikimedia.org/wiki/File:Second.ogv",
		Description: "Cats (Felis catus)",
		Thumbnail:   "https://thumb.wikimedia.org/b.jpg",
		Author:      "Some One",
		Duration:    "1:58",
		Published:   time.Date(2007, 5, 2, 0, 0, 0, 0, time.UTC),
		Position:    1,
		Provider:    "commons",
	}
	if !reflect.DeepEqual(videos[1], want) {
		t.Fatalf("got %+v\nwant %+v", videos[1], want)
	}

	images, _ := NewCommons(nil).parseResponse(body, 0, false)
	if images[1].ImageURL != "https://upload.wikimedia.org/b.ogv" || images[1].Width != 384 || images[1].Duration != "" {
		t.Fatalf("unexpected image result %+v", images[1])
	}
}
