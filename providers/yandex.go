package providers

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func init() {
	register(NewYandex(NewHTTPClient()))
}

type yandex struct {
	client HttpProvider
	// searchType: "web" or "images"
	searchType string
	language   string
}

type YandexOption func(*yandex)

// WithYandexSearchType sets the search type ("web" or "images").
//
// Deprecated: use SearchImages, or search with providers.CategoryImages.
func WithYandexSearchType(searchType string) YandexOption {
	return func(y *yandex) {
		if searchType == "web" || searchType == "images" {
			y.searchType = searchType
		}
	}
}

// WithYandexLanguage sets the language (e.g., "en", "ru").
func WithYandexLanguage(lang string) YandexOption {
	return func(y *yandex) {
		y.language = lang
	}
}

func NewYandex(client HttpProvider, opts ...YandexOption) *yandex {
	y := &yandex{
		client:     client,
		searchType: "web",
		language:   "en",
	}
	for _, opt := range opts {
		opt(y)
	}
	return y
}

func (*yandex) Name() string {
	return "yandex"
}

func (y *yandex) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	if query == "" {
		return nil, nil
	}
	if y.searchType == "images" {
		return y.SearchImages(ctx, query, page)
	}

	searchURL := y.buildURL(query, page)

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	header.Set("Accept-Language", "en-US,en;q=0.9")
	header.Set("Referer", "https://yandex.com/")
	header.Set("Cookie", "yp=1716337604.sp.family%3A0#1685406411.szm.1:1920x1080:1920x999")

	body, err := y.client.Do(ctx, http.MethodGet, searchURL, header, nil)
	if err != nil {
		return nil, ErrRequestBlocked
	}

	if strings.Contains(string(body), "captcha") || strings.Contains(string(body), "CAPTCHA") {
		return nil, ErrCaptcha
	}

	return y.parseWebResults(body, page)
}

func (y *yandex) buildURL(query string, page int) string {
	params := url.Values{}
	params.Set("tmpl_version", "releases")
	params.Set("text", query)
	params.Set("web", "1")
	params.Set("frame", "1")
	params.Set("searchid", "3131712")
	if y.language != "" {
		params.Set("lang", y.language)
	}
	if page > 1 {
		params.Set("p", strconv.Itoa(page-1))
	}
	return "https://yandex.com/search/site/?" + params.Encode()
}

func (y *yandex) parseWebResults(body []byte, page int) ([]SearchResult, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, ErrMalformedResponse
	}

	var results []SearchResult

	// Selector: li.serp-item
	doc.Find(`li[class*="serp-item"]`).Each(func(i int, s *goquery.Selection) {
		// URL: .b-serp-item__title-link
		urlSel := s.Find(`a.b-serp-item__title-link`)
		url, exists := urlSel.Attr("href")
		if !exists || url == "" {
			return
		}

		title := strings.TrimSpace(s.Find(`h3.b-serp-item__title a.b-serp-item__title-link span`).First().Text())
		if title == "" {
			// Fallback: try the anchor's text
			title = strings.TrimSpace(urlSel.First().Text())
		}

		description := strings.TrimSpace(s.Find(`div.b-serp-item__content div.b-serp-item__text`).First().Text())

		results = append(results, SearchResult{
			Title:       title,
			URL:         url,
			Description: description,
			Provider:    y.Name(),
			Page:        page,
			Position:    i,
		})
	})

	if len(results) == 0 {
		return nil, nil
	}
	return results, nil
}
