package providers

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestBilibiliParseResponse(t *testing.T) {
	body := []byte(`{"code":0,"data":{"result":[{"type":"video","bvid":"BV1zW411G7Dx","title":"猫 <em class=\"keyword\">Cats</em> 1998","description":"desc",
		"author":"OriginLab","pic":"//i1.hdslb.com/bfs/archive/b87e.jpg","duration":"120:32","pubdate":1524632821}]}}`)
	results, err := NewBilibili(nil).parseResponse(body, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := SearchResult{
		Title:       "猫 Cats 1998",
		URL:         "https://www.bilibili.com/video/BV1zW411G7Dx",
		Description: "desc",
		Thumbnail:   "https://i1.hdslb.com/bfs/archive/b87e.jpg",
		Duration:    "2:00:32",
		Author:      "OriginLab",
		Published:   time.Unix(1524632821, 0).UTC(),
		Provider:    "bilibili",
	}
	if len(results) != 1 || !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results, want)
	}

	if _, err := NewBilibili(nil).parseResponse([]byte(`{"code":-412,"message":"request was banned"}`), 0); !errors.Is(err, ErrRequestBlocked) {
		t.Fatalf("got err %v, want ErrRequestBlocked", err)
	}
	if _, err := NewBilibili(nil).parseResponse([]byte("\n<!DOCTYPE html><html></html>"), 0); !errors.Is(err, ErrRequestBlocked) {
		t.Fatalf("HTML page: got err %v, want ErrRequestBlocked", err)
	}
}
