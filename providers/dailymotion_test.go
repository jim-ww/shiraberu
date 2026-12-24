package providers

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestDailymotionParseResponse(t *testing.T) {
	body := []byte(`{"page":1,"list":[{"title":"Cats Cats Cats","description":"Cats","url":"https://www.dailymotion.com/video/x2zv4fm",
		"owner.screenname":"Vaultaspiring","duration":100,"created_time":1438344370,"thumbnail_360_url":"https://s2.dmcdn.net/v/x360"}]}`)
	results, err := NewDailymotion(nil).parseResponse(body, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := SearchResult{
		Title:       "Cats Cats Cats",
		URL:         "https://www.dailymotion.com/video/x2zv4fm",
		Description: "Cats",
		Thumbnail:   "https://s2.dmcdn.net/v/x360",
		Duration:    "1:40",
		Author:      "Vaultaspiring",
		Published:   time.Unix(1438344370, 0).UTC(),
		Provider:    "dailymotion",
	}
	if len(results) != 1 || !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results, want)
	}

	if _, err := NewDailymotion(nil).parseResponse([]byte(`{"error":{"code":400,"message":"bad"}}`), 0); !errors.Is(err, ErrBadResponse) {
		t.Fatalf("got err %v, want ErrBadResponse", err)
	}
}
