package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

const bingVideosPerPage = 35

func (b *Bing) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	q := url.Values{}
	q.Set("q", query)
	q.Set("async", "content")
	q.Set("first", strconv.Itoa(page*bingVideosPerPage))
	q.Set("count", strconv.Itoa(bingVideosPerPage))
	f := FiltersFrom(ctx)
	searchURL := "https://www.bing.com/videos/asyncv2?" + q.Encode()

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	header.Set("Accept", "text/html")
	header.Set("Accept-Language", "en-US,en;q=0.9")
	header.Set("Referer", "https://www.bing.com/videos")
	if cookies := bingFilterCookies(f); len(cookies) > 0 {
		header.Set("Cookie", strings.Join(cookies, "; "))
	}

	body, err := b.client.Do(ctx, http.MethodGet, searchURL, header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}

	// results are inside <noscript>, which is only parsed as markup with scripting disabled
	node, err := html.ParseWithOptions(bytes.NewReader(body), html.ParseOptionEnableScripting(false))
	if err != nil {
		return nil, ErrMalformedResponse
	}

	results := b.parseVideoResults(goquery.NewDocumentFromNode(node), page)
	if len(results) == 0 {
		return nil, nil
	}
	return results, nil
}

func (b *Bing) parseVideoResults(doc *goquery.Document, page int) []SearchResult {
	type metadata struct {
		MediaURL  string `json:"murl"`
		PageURL   string `json:"pgurl"`
		Thumbnail string `json:"turl"`
	}

	var results []SearchResult
	doc.Find(".mc_vtvc[mmeta]").Each(func(_ int, s *goquery.Selection) {
		var m metadata
		if err := json.Unmarshal([]byte(s.AttrOr("mmeta", "")), &m); err != nil {
			return
		}
		videoURL := m.PageURL
		if videoURL == "" {
			videoURL = m.MediaURL
		}
		title := strings.TrimSpace(s.Find(".mc_vtvc_title").AttrOr("title", ""))
		if videoURL == "" || title == "" {
			return
		}

		thumbnail := s.Find(".mc_vtvc_th img").AttrOr("data-src-hq", "")
		if thumbnail == "" {
			thumbnail = m.Thumbnail
		}

		var details []string
		s.Find(".mc_vtvc_meta_row").First().Find("span").Each(func(_ int, span *goquery.Selection) {
			if text := strings.TrimSpace(span.Text()); text != "" {
				details = append(details, text)
			}
		})

		results = append(results, SearchResult{
			Title:       title,
			URL:         videoURL,
			Description: strings.Join(details, " · "),
			Thumbnail:   thumbnail,
			Duration:    strings.TrimSpace(s.Find(".mc_bc_rc.items").First().Text()),
			Author:      strings.TrimSpace(s.Find(".mc_vtvc_meta_row_channel").First().Text()),
			Page:        page,
			Position:    len(results),
			Provider:    b.Name(),
		})
	})
	return results
}
