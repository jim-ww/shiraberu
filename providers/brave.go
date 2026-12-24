package providers

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func init() {
	register(NewBrave(NewHTTPClient()))
}

type Brave struct {
	client     HttpProvider
	safeSearch uint8
}

func NewBrave(client HttpProvider) *Brave {
	return &Brave{
		client:     client,
		safeSearch: 0, // off by default
	}
}

func (*Brave) Name() string {
	return "brave"
}

func (b *Brave) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	f := FiltersFrom(ctx)
	searchURL := b.buildURL(query, page, f.Time)

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	header.Set("Accept-Language", "en-US,en;q=0.9")
	header.Set("Referer", "https://search.brave.com/")
	header.Set("Sec-Ch-Ua", `"Not_A Brand";v="8", "Chromium";v="120", "Google Chrome";v="120"`)
	header.Set("Sec-Ch-Ua-Mobile", "?0")
	header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
	header.Set("Sec-Fetch-Dest", "document")
	header.Set("Sec-Fetch-Mode", "navigate")
	header.Set("Sec-Fetch-Site", "same-origin")
	header.Set("Sec-Fetch-User", "?1")
	header.Set("Upgrade-Insecure-Requests", "1")
	header.Set("Cookie", b.buildCookie(f))

	body, err := b.client.Do(ctx, http.MethodGet, searchURL, header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, ErrMalformedResponse
	}

	results := b.parseResults(doc, page)

	if len(results) == 0 {
		return nil, nil
	}

	return results, nil
}

func (b *Brave) buildURL(query string, page int, t TimeRange) string {
	q := url.Values{"q": {query}, "source": {"web"}}
	if page > 0 {
		q.Set("offset", strconv.Itoa(page))
	}
	if tf := braveTime(t); tf != "" {
		q.Set("tf", tf)
	}
	return "https://search.brave.com/search?" + q.Encode()
}

// FiltersTime reports that web search filters by time.
func (*Brave) FiltersTime(c Category, _ TimeRange) bool {
	return c == CategoryWeb
}

// braveTime returns the tf parameter for t.
func braveTime(t TimeRange) string {
	switch t {
	case PastDay:
		return "pd"
	case PastWeek:
		return "pw"
	case PastMonth:
		return "pm"
	case PastYear:
		return "py"
	}
	return ""
}

func (b *Brave) buildCookie(f Filters) string {
	safe := b.safeSearchCookie()
	if f.Safe != SafeDefault {
		safe = string(f.Safe)
	}
	cookies := []string{
		"safesearch=" + safe,
		"useLocation=0",
		"summarizer=0",
	}
	if f.Region != "" {
		cookies = append(cookies, "country="+f.Country(), "ui_lang="+strings.ToLower(f.Region))
	}
	return strings.Join(cookies, "; ")
}

func (b *Brave) safeSearchCookie() string {
	switch b.safeSearch {
	case 0:
		return "off"
	case 1:
		return "moderate"
	default:
		return "strict"
	}
}

func (b *Brave) parseResults(doc *goquery.Document, page int) []SearchResult {
	const (
		resultSelector = `.snippet[data-type="web"]`
		titleSelector  = ".search-snippet-title"
		linkSelector   = "a.l1"
		citeSelector   = "cite.snippet-url"
		descSelector   = ".generic-snippet .content"
		dateSelector   = "span.t-secondary"
	)

	var results []SearchResult

	doc.Find(resultSelector).Each(func(i int, s *goquery.Selection) {
		title := strings.TrimSpace(s.Find(titleSelector).First().Text())
		if title == "" {
			return
		}

		href, _ := s.Find(linkSelector).First().Attr("href")
		href = strings.TrimSpace(href)
		if !strings.HasPrefix(href, "http://") && !strings.HasPrefix(href, "https://") {
			// result links are opaque /go/v1/<token> redirects; rebuild from displayed URL
			href = urlFromCite(s.Find(citeSelector).First().Text())
		}
		if href == "" {
			return
		}

		desc := s.Find(descSelector).First()
		desc.Find(dateSelector).Remove()
		description := strings.TrimSpace(desc.Text())

		results = append(results, SearchResult{
			Title:       title,
			URL:         href,
			Description: description,
			Page:        page,
			Position:    i,
			Provider:    b.Name(),
		})
	})

	return results
}

// urlFromCite rebuilds a URL from Brave's displayed form, e.g.
// "https://en.wikipedia.org › wiki › Go_(programming_language)".
// The path is kept only if every segment looks like a real path segment;
// otherwise (prettified titles, truncation) only the site root is returned.
func urlFromCite(cite string) string {
	parts := strings.Split(cite, "›")
	host := strings.TrimSpace(parts[0])
	if host == "" {
		return ""
	}
	if !strings.Contains(host, "://") {
		host = "https://" + host
	}

	var segs []string
	for _, p := range parts[1:] {
		p = strings.TrimSpace(p)
		// "home" marks a site breadcrumb rather than a URL path
		if p == "" || strings.ContainsAny(p, " \t…") || strings.EqualFold(p, "home") {
			return host
		}
		segs = append(segs, p)
	}
	if len(segs) == 0 {
		return host
	}
	return host + "/" + strings.Join(segs, "/")
}
