package providers

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"time"
)

// urlRecorder records request URLs and responds with body.
type urlRecorder struct {
	body string
	urls []string
}

func (r *urlRecorder) Do(_ context.Context, _, u string, _ http.Header, _ io.Reader) ([]byte, error) {
	r.urls = append(r.urls, u)
	return []byte(r.body), nil
}

func urlQuery(t *testing.T, rawURL string) url.Values {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query()
}

// requestQuery runs search with f and returns the query of the request.
func requestQuery(t *testing.T, rec *urlRecorder, f Filters, search func(context.Context) error) url.Values {
	t.Helper()
	rec.urls = nil
	if err := search(WithFilters(context.Background(), f)); err != nil {
		t.Fatal(err)
	}
	if len(rec.urls) != 1 {
		t.Fatalf("requests = %v", rec.urls)
	}
	return urlQuery(t, rec.urls[0])
}

func TestRedditFilters(t *testing.T) {
	r := NewReddit(nil)
	q := urlQuery(t, r.buildURL("go", 0, Filters{}))
	if q.Has("t") || q.Has("include_over_18") {
		t.Errorf("default query = %v", q)
	}
	q = urlQuery(t, r.buildURL("go", 0, Filters{Time: PastWeek, Safe: SafeOff}))
	if q.Get("t") != "week" || q.Get("include_over_18") != "on" {
		t.Errorf("query = %v", q)
	}
	if q := urlQuery(t, r.buildURL("go", 0, Filters{Safe: SafeStrict})); q.Has("include_over_18") {
		t.Errorf("strict query = %v", q)
	}

	rec := &urlRecorder{body: `{}`}
	r = NewReddit(rec)
	q = requestQuery(t, rec, Filters{Time: PastYear}, func(ctx context.Context) error {
		_, err := r.SearchImages(ctx, "go", 0)
		return err
	})
	if q.Get("t") != "year" {
		t.Errorf("images query = %v", q)
	}
	if r.FiltersTime(CategoryImages, AnyTime) || !r.FiltersTime(CategoryVideos, PastDay) {
		t.Error("FiltersTime")
	}
}

func TestLemmyFilters(t *testing.T) {
	rec := &urlRecorder{body: `{"posts":[]}`}
	l := NewLemmy(rec)
	search := func(ctx context.Context) error {
		_, err := l.SearchVideos(ctx, "go", 0)
		return err
	}
	if q := requestQuery(t, rec, Filters{}, search); q.Get("sort") != "TopAll" {
		t.Errorf("default sort = %q", q.Get("sort"))
	}
	if q := requestQuery(t, rec, Filters{Time: PastMonth}, search); q.Get("sort") != "TopMonth" {
		t.Errorf("sort = %q", q.Get("sort"))
	}
	if l.FiltersTime(CategoryWeb, AnyTime) || !l.FiltersTime(CategoryWeb, PastYear) {
		t.Error("FiltersTime")
	}
}

func TestMindsFilters(t *testing.T) {
	rec := &urlRecorder{body: `{"entities":[]}`}
	m := NewMinds(rec)
	search := func(ctx context.Context) error {
		_, err := m.Search(ctx, "go", 0)
		return err
	}
	for _, safe := range []SafeSearch{SafeDefault, SafeModerate, SafeStrict} {
		if q := requestQuery(t, rec, Filters{Safe: safe}, search); q.Has("nsfw") {
			t.Errorf("safe %q: query = %v", safe, q)
		}
	}
	if q := requestQuery(t, rec, Filters{Safe: SafeOff}, search); q.Get("nsfw") != "1,2,3,4,5,6" {
		t.Errorf("query = %v", q)
	}
}

func TestTumblrSearchURL(t *testing.T) {
	tests := []struct {
		c    Category
		t    TimeRange
		want string
	}{
		{CategoryWeb, AnyTime, "https://www.tumblr.com/search/cat%20gifs"},
		{CategoryWeb, PastDay, "https://www.tumblr.com/search/cat%20gifs?t=1"},
		{CategoryVideos, PastYear, "https://www.tumblr.com/search/cat%20gifs/video?t=365"},
	}
	for _, tt := range tests {
		if got := tumblrSearchURL("cat gifs", tt.c, tt.t); got != tt.want {
			t.Errorf("tumblrSearchURL(%q, %q) = %s, want %s", tt.c, tt.t, got, tt.want)
		}
	}
	if (&Tumblr{}).FiltersTime(CategoryImages, AnyTime) || !(&Tumblr{}).FiltersTime(CategoryImages, PastWeek) {
		t.Error("FiltersTime")
	}
}

func TestFoolFuukaFilters(t *testing.T) {
	// 2026-03-31 12:00 UTC is 08:00 in New York (daylight saving time)
	got := foolFuukaTime(time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC))
	if got != "2026-03-31 08:00" && got != "2026-03-31 07:00" {
		t.Errorf("foolFuukaTime = %s", got)
	}

	rec := &urlRecorder{body: `{"error":"No results found."}`}
	f := NewFoolFuuka(rec, "desuarchive", "https://desuarchive.org")
	search := func(ctx context.Context) error {
		_, err := f.SearchImages(ctx, "go", 0)
		return err
	}
	if q := requestQuery(t, rec, Filters{}, search); q.Has("start") {
		t.Errorf("default query = %v", q)
	}
	if q := requestQuery(t, rec, Filters{Time: PastDay}, search); q.Get("start") == "" {
		t.Errorf("query = %v", q)
	}
	if f.FiltersTime(CategoryVideos, PastDay) || !f.FiltersTime(CategoryWeb, PastDay) {
		t.Error("FiltersTime")
	}
}

func TestWikipediaHost(t *testing.T) {
	w := NewWikipedia(nil, WithWikipediaLanguage("fr"))
	if got := w.hostFor(Filters{}); got != "https://fr.wikipedia.org" {
		t.Errorf("default host = %s", got)
	}
	if got := w.hostFor(Filters{Region: "de-AT"}); got != "https://de.wikipedia.org" {
		t.Errorf("host = %s", got)
	}
	u := w.buildURL("https://de.wikipedia.org", "go", 1)
	if want := "https://de.wikipedia.org/w/index.php?"; u[:len(want)] != want {
		t.Errorf("URL = %s", u)
	}
}

func TestYandexWebFilters(t *testing.T) {
	y := NewYandex(nil)
	now := time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	q := urlQuery(t, y.buildURL("go", 0, Filters{}, now))
	if q.Get("lang") != "en" || q.Has("fyandex") || q.Has("within") {
		t.Errorf("default query = %v", q)
	}

	q = urlQuery(t, y.buildURL("go", 0, Filters{Time: PastWeek, Safe: SafeModerate, Region: "de-DE"}, now))
	want := map[string]string{
		"lang": "de", "fyandex": "1", "within": "777",
		"from_day": "24", "from_month": "3", "from_year": "2026",
		"to_day": "31", "to_month": "3", "to_year": "2026",
	}
	got := map[string]string{}
	for k := range want {
		got[k] = q.Get(k)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("query = %v, want %v", got, want)
	}

	// unsupported language
	if q := urlQuery(t, y.buildURL("go", 0, Filters{Region: "ja-JP", Safe: SafeOff}, now)); q.Get("lang") != "en" || q.Get("fyandex") != "0" {
		t.Errorf("query = %v", q)
	}
	if y.FiltersTime(CategoryImages, PastDay) || !y.FiltersTime(CategoryWeb, PastYear) {
		t.Error("FiltersTime")
	}
}

func TestYandexMediaFilters(t *testing.T) {
	rec := &urlRecorder{}
	y := NewYandex(rec)
	search := func(ctx context.Context) error {
		_, err := y.fetchMedia(ctx, "images", "go", 0)
		return err
	}
	for _, safe := range []SafeSearch{SafeDefault, SafeOff, SafeModerate} {
		if q := requestQuery(t, rec, Filters{Safe: safe}, search); q.Has("family") {
			t.Errorf("safe %q: query = %v", safe, q)
		}
	}
	if q := requestQuery(t, rec, Filters{Safe: SafeStrict}, search); q.Get("family") != "yes" {
		t.Errorf("query = %v", q)
	}
}
