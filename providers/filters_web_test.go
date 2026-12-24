package providers

import (
	"net/url"
	"slices"
	"strings"
	"testing"
)

func query(t *testing.T, rawURL string) url.Values {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query()
}

func TestDuckDuckGoFilters(t *testing.T) {
	d := NewDuckDuckGo(nil)
	q := query(t, d.buildURL("go", 0, Filters{Time: PastWeek, Safe: SafeStrict, Region: "en-GB"}))
	if q.Get("df") != "w" || q.Get("kp") != "1" || q.Get("kl") != "uk-en" || q.Get("q") != "go" {
		t.Errorf("filtered URL query = %v", q)
	}
	q = query(t, d.buildURL("go", 2, Filters{}))
	if q.Has("df") || q.Has("kp") || q.Get("kl") != "wt-wt" || q.Get("s") != "60" {
		t.Errorf("unfiltered URL query = %v", q)
	}
	if ddgVideoFilter(PastMonth) != "publishedAfter:m,,," || ddgVideoFilter(PastYear) != ",,," {
		t.Error("ddgVideoFilter")
	}
	if !d.FiltersTime(CategoryWeb, PastYear) || d.FiltersTime(CategoryVideos, PastYear) || !d.FiltersTime(CategoryVideos, PastDay) {
		t.Error("FiltersTime")
	}
}

func TestBraveFilters(t *testing.T) {
	b := NewBrave(nil)
	if q := query(t, b.buildURL("go", 1, PastMonth)); q.Get("tf") != "pm" || q.Get("offset") != "1" {
		t.Errorf("URL query = %v", q)
	}
	cookie := b.buildCookie(Filters{Safe: SafeModerate, Region: "de-DE"})
	for _, want := range []string{"safesearch=moderate", "country=de", "ui_lang=de-de"} {
		if !strings.Contains(cookie, want) {
			t.Errorf("cookie %q lacks %q", cookie, want)
		}
	}
	if cookie := b.buildCookie(Filters{}); !strings.Contains(cookie, "safesearch=off") || strings.Contains(cookie, "country") {
		t.Errorf("default cookie = %q", cookie)
	}
}

func TestBingFilterCookies(t *testing.T) {
	got := bingFilterCookies(Filters{Region: "de-DE", Safe: SafeStrict})
	want := []string{"_EDGE_CD=m=de-de&u=de", "_EDGE_S=mkt=de-de&ui=de", "SRCHHPGUSR=ADLT=STRICT"}
	if !slices.Equal(got, want) {
		t.Errorf("bingFilterCookies = %q, want %q", got, want)
	}
	if got := bingFilterCookies(Filters{}); len(got) != 0 {
		t.Errorf("no filters: %q", got)
	}
}

func TestStartpageFilters(t *testing.T) {
	s := NewStartpage(nil)
	data := s.buildFormData("go", 0, "sc", Filters{Time: PastDay, Safe: SafeStrict})
	if data.Get("with_date") != "d" || data.Get("qadf") != "heavy" {
		t.Errorf("form = %v", data)
	}
	if data := s.buildFormData("go", 0, "sc", Filters{}); data.Get("with_date") != "" || data.Get("qadf") != "none" {
		t.Errorf("default form = %v", data)
	}
	if c := s.buildPreferencesCookie(Filters{Region: "de-DE"}); !strings.Contains(c, "search_results_regionEEEde-DE") {
		t.Errorf("cookie = %q", c)
	}
}

func TestYahooFilters(t *testing.T) {
	y := NewYahoo(nil)
	u := y.buildURL("go", 0, Filters{Time: PastWeek, Region: "de-DE"})
	if !strings.HasPrefix(u, "https://de.search.yahoo.com/") {
		t.Errorf("URL = %s", u)
	}
	if q := query(t, u); q.Get("btf") != "w" || q.Get("age") != "1w" || q.Get("fr2") != "time" {
		t.Errorf("URL query = %v", q)
	}
	if y.FiltersTime(CategoryWeb, PastYear) || !y.FiltersTime(CategoryWeb, PastDay) {
		t.Error("FiltersTime")
	}
	if c := y.buildSBCookie(Filters{Safe: SafeStrict}); !strings.Contains(c, "vm=r") {
		t.Errorf("cookie = %q", c)
	}
}
