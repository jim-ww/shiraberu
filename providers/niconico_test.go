package providers

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestNiconicoParseResponse(t *testing.T) {
	body := []byte(`{"meta":{"status":200},"data":[{"contentId":"sm25213041","title":"ミュージカル.b&amp;b","description":"みんな<br />大好き",
		"lengthSeconds":66,"startTime":"2014-12-27T04:39:10+09:00","thumbnailUrl":"https://nicovideo.cdn.nimg.jp/thumbnails/25213041/25213041"}]}`)
	results, err := NewNiconico(nil).parseResponse(body, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := SearchResult{
		Title:       "ミュージカル.b&b",
		URL:         "https://www.nicovideo.jp/watch/sm25213041",
		Description: "みんな 大好き",
		Thumbnail:   "https://nicovideo.cdn.nimg.jp/thumbnails/25213041/25213041",
		Duration:    "1:06",
		Published:   time.Date(2014, 12, 26, 19, 39, 10, 0, time.UTC),
		Provider:    "niconico",
	}
	if len(results) != 1 || !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results, want)
	}

	_, err = NewNiconico(nil).parseResponse([]byte(`{"meta":{"status":400,"errorCode":"QUERY_PARSE_ERROR"}}`), 0)
	if !errors.Is(err, ErrBadResponse) {
		t.Fatalf("got err %v, want ErrBadResponse", err)
	}
}
