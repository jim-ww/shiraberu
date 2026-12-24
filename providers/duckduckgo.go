package providers

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func init() {
	register(NewDuckDuckGo(NewHTTPClient()))
}

type DuckDuckGo struct {
	client HttpProvider
}

func NewDuckDuckGo(client HttpProvider) *DuckDuckGo {
	return &DuckDuckGo{client: client}
}

func (*DuckDuckGo) Name() string {
	return "ddg"
}

func (d *DuckDuckGo) Search(
	ctx context.Context,
	query string,
	page int,
) ([]SearchResult, error) {
	f := FiltersFrom(ctx)
	searchURL := d.buildURL(query, page, f)

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0")
	header.Set("Referer", "https://google.com/")
	header.Set("Content-Type", "application/x-www-form-urlencoded")
	cookie := "kl=" + ddgRegion(f)
	if kp := ddgSafeSearch(f.Safe); kp != "" {
		cookie += "; kp=" + kp
	}
	header.Set("Cookie", cookie)

	body, err := d.client.Do(ctx, http.MethodGet, searchURL, header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewBuffer(body))
	if err != nil {
		return nil, ErrMalformedResponse
	}

	const noResultsSelector = ".no-results"

	if doc.Find(noResultsSelector).Length() > 0 {
		return nil, nil
	}

	results := d.parseResults(doc, page)

	if len(results) == 0 {
		return nil, nil
	}

	return results, nil
}

func (d *DuckDuckGo) buildURL(query string, page int, f Filters) string {
	q := url.Values{"q": {query}, "v": {"1"}, "o": {"json"}, "api": {"/d.js"}, "kl": {ddgRegion(f)}}
	if df := ddgTime(f.Time); df != "" {
		q.Set("df", df)
	}
	if kp := ddgSafeSearch(f.Safe); kp != "" {
		q.Set("kp", kp)
	}
	if page == 0 {
		q.Set("s", "")
		q.Set("dc", "")
		return "https://html.duckduckgo.com/html/?" + q.Encode()
	}
	offset := page * 30
	q.Set("s", strconv.Itoa(offset))
	q.Set("dc", strconv.Itoa(offset+1))
	return "https://duckduckgo.com/html/?" + q.Encode()
}

// FiltersTime reports that web search filters by any time range, and video
// search by day, week or month.
func (*DuckDuckGo) FiltersTime(c Category, t TimeRange) bool {
	switch c {
	case CategoryWeb:
		return true
	case CategoryVideos:
		return t != PastYear
	}
	return false
}

// ddgTime returns the df parameter for t.
func ddgTime(t TimeRange) string {
	switch t {
	case PastDay:
		return "d"
	case PastWeek:
		return "w"
	case PastMonth:
		return "m"
	case PastYear:
		return "y"
	}
	return ""
}

// ddgSafeSearch returns the kp parameter for s, empty for the default.
func ddgSafeSearch(s SafeSearch) string {
	switch s {
	case SafeOff:
		return "-2"
	case SafeModerate:
		return "-1"
	case SafeStrict:
		return "1"
	}
	return ""
}

// ddgRegion returns the kl parameter: country-language, e.g. "us-en", or "wt-wt" for no region.
func ddgRegion(f Filters) string {
	if f.Region == "" {
		return "wt-wt"
	}
	country := f.Country()
	if country == "gb" {
		country = "uk"
	}
	return country + "-" + f.Lang()
}

func (d *DuckDuckGo) parseResults(doc *goquery.Document, page int) []SearchResult {
	const (
		resultSelector = ".results>.result"
		titleSelector  = ".result__title>.result__a"
		urlSelector    = ".result__url"
		descSelector   = ".result__snippet"
	)

	var results []SearchResult

	doc.Find(resultSelector).Each(func(i int, s *goquery.Selection) {
		title := strings.TrimSpace(
			s.Find(titleSelector).First().Text(),
		)

		resultURL := strings.TrimSpace(
			s.Find(urlSelector).First().Text(),
		)

		if resultURL == "" {
			return
		}

		description := strings.TrimSpace(
			s.Find(descSelector).First().Text(),
		)

		if !strings.HasPrefix(resultURL, "https://") {
			resultURL = "https://" + resultURL
		}

		results = append(results, SearchResult{
			Title:       title,
			URL:         resultURL,
			Description: description,
			Page:        page,
			Position:    i,
			Provider:    d.Name(),
		})
	})

	return results
}
