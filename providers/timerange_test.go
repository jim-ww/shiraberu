package providers

import (
	"net/url"
	"testing"
	"time"
)

var filtersNow = time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)

func TestTimeRangeStart(t *testing.T) {
	tests := []struct {
		t    TimeRange
		want time.Time
	}{
		{AnyTime, time.Time{}},
		{PastDay, time.Date(2026, 3, 30, 12, 0, 0, 0, time.UTC)},
		{PastWeek, time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)},
		{PastMonth, time.Date(2026, 3, 3, 12, 0, 0, 0, time.UTC)}, // Feb 31 normalized
		{PastYear, time.Date(2025, 3, 31, 12, 0, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		if got := timeRangeStart(tt.t, filtersNow); !got.Equal(tt.want) {
			t.Errorf("timeRangeStart(%q) = %v, want %v", tt.t, got, tt.want)
		}
	}
}

// checkParams fails unless q has want's values and none of the absent keys.
func checkParams(t *testing.T, q url.Values, want map[string]string, absent ...string) {
	t.Helper()
	for k, v := range want {
		if got := q.Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
	for _, k := range absent {
		if q.Has(k) {
			t.Errorf("unexpected %s = %q", k, q.Get(k))
		}
	}
}

func TestInvidiousQuery(t *testing.T) {
	checkParams(t, invidiousQuery("cats", 0, Filters{}), map[string]string{"q": "cats", "page": "1"}, "date", "region")
	q := invidiousQuery("cats", 1, Filters{Time: PastDay, Safe: SafeStrict, Region: "de-DE"})
	checkParams(t, q, map[string]string{"date": "today", "region": "DE", "page": "2"})
	checkParams(t, invidiousQuery("cats", 0, Filters{Time: PastYear}), map[string]string{"date": "year"})
}

func TestSepiaSearchBuildURL(t *testing.T) {
	s := NewSepiaSearch(nil)
	parse := func(raw string) url.Values {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		return u.Query()
	}
	checkParams(t, parse(s.buildURL("linux", 0, Filters{}, filtersNow)), map[string]string{"nsfw": "false"}, "startDate", "languageOneOf")
	checkParams(t, parse(s.buildURL("linux", 0, Filters{Safe: SafeStrict}, filtersNow)), map[string]string{"nsfw": "false"})
	q := parse(s.buildURL("linux", 0, Filters{Time: PastWeek, Safe: SafeOff, Region: "de-DE"}, filtersNow))
	checkParams(t, q, map[string]string{"nsfw": "both", "startDate": "2026-03-24T12:00:00Z", "languageOneOf": "de"})
}

func TestDailymotionQuery(t *testing.T) {
	checkParams(t, dailymotionQuery("cats", 0, Filters{}, filtersNow), map[string]string{"search": "cats"}, "created_after", "family_filter", "language")
	q := dailymotionQuery("cats", 0, Filters{Time: PastDay, Safe: SafeOff, Region: "fr-FR"}, filtersNow)
	checkParams(t, q, map[string]string{"created_after": "1774872000", "family_filter": "false", "language": "fr"})
	checkParams(t, dailymotionQuery("cats", 0, Filters{Safe: SafeModerate}, filtersNow), map[string]string{"family_filter": "true"})
}

func TestNiconicoQuery(t *testing.T) {
	checkParams(t, niconicoQuery("猫", 0, Filters{}, filtersNow), map[string]string{"q": "猫"}, "filters[startTime][gte]")
	q := niconicoQuery("猫", 0, Filters{Time: PastMonth}, filtersNow)
	checkParams(t, q, map[string]string{"filters[startTime][gte]": "2026-03-03T12:00:00Z"})
}

func TestOdyseeQuery(t *testing.T) {
	checkParams(t, odyseeQuery("linux", 0, Filters{Safe: SafeOff}), map[string]string{"s": "linux"}, "time_filter", "nsfw")
	q := odyseeQuery("linux", 0, Filters{Time: PastWeek, Safe: SafeStrict})
	checkParams(t, q, map[string]string{"time_filter": "thisweek", "nsfw": "false"})
}

func TestBilibiliQuery(t *testing.T) {
	checkParams(t, bilibiliQuery("cat", 0, Filters{}, filtersNow), map[string]string{"keyword": "cat"}, "pubtime_begin_s", "pubtime_end_s")
	q := bilibiliQuery("cat", 0, Filters{Time: PastDay}, filtersNow)
	checkParams(t, q, map[string]string{"pubtime_begin_s": "1774872000", "pubtime_end_s": "1774958400"})
}

func TestArchiveQuery(t *testing.T) {
	checkParams(t, archiveQuery("cats", "movies", 0, Filters{}, filtersNow), map[string]string{"q": "(cats) AND mediatype:(movies)"})
	q := archiveQuery("cats", "image", 0, Filters{Time: PastYear}, filtersNow)
	checkParams(t, q, map[string]string{"q": "(cats) AND mediatype:(image) AND publicdate:[2025-03-31T12:00:00Z TO null]"})
}

func TestCommonsSearch(t *testing.T) {
	tests := map[TimeRange]string{
		AnyTime:   "cat",
		PastDay:   "cat creationdate:>=now-1d",
		PastWeek:  "cat creationdate:>=now-7d",
		PastMonth: "cat creationdate:>=now-28d",
		PastYear:  "cat creationdate:>=now-365d",
	}
	for tr, want := range tests {
		if got := commonsSearch("cat", tr, filtersNow); got != want {
			t.Errorf("commonsSearch(%q) = %q, want %q", tr, got, want)
		}
	}
}

func TestOpenverseMature(t *testing.T) {
	for s, want := range map[SafeSearch]string{SafeDefault: "true", SafeOff: "true", SafeModerate: "false", SafeStrict: "false"} {
		if got := openverseMature(s); got != want {
			t.Errorf("openverseMature(%q) = %q, want %q", s, got, want)
		}
	}
}

func TestFiltersTimeCategories(t *testing.T) {
	tests := []struct {
		p    TimeFilterer
		c    Category
		want bool
	}{
		{NewInvidious(nil), CategoryVideos, true},
		{NewSepiaSearch(nil), CategoryVideos, true},
		{NewDailymotion(nil), CategoryVideos, true},
		{NewNiconico(nil), CategoryVideos, true},
		{NewOdysee(nil), CategoryVideos, true},
		{NewBilibili(nil), CategoryVideos, true},
		{NewArchive(nil), CategoryImages, true},
		{NewArchive(nil), CategoryVideos, true},
		{NewCommons(nil), CategoryImages, true},
		{NewCommons(nil), CategoryVideos, true},
		{NewArchive(nil), CategoryWeb, false},
		{NewDailymotion(nil), CategoryImages, false},
	}
	for _, tt := range tests {
		if got := tt.p.FiltersTime(tt.c, PastWeek); got != tt.want {
			t.Errorf("%T.FiltersTime(%s) = %v, want %v", tt.p, tt.c, got, tt.want)
		}
		if tt.p.FiltersTime(tt.c, AnyTime) {
			t.Errorf("%T.FiltersTime(%s, AnyTime) = true", tt.p, tt.c)
		}
	}
}
