package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const bingImagesPerPage = 35

func (b *Bing) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	q := url.Values{}
	q.Set("q", query)
	q.Set("first", strconv.Itoa(page*bingImagesPerPage+1))
	q.Set("count", strconv.Itoa(bingImagesPerPage))
	f := FiltersFrom(ctx)
	searchURL := "https://www.bing.com/images/async?" + q.Encode()

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	header.Set("Accept", "text/html")
	header.Set("Accept-Language", "en-US,en;q=0.9")
	header.Set("Referer", "https://www.bing.com/images")
	if cookies := bingFilterCookies(f); len(cookies) > 0 {
		header.Set("Cookie", strings.Join(cookies, "; "))
	}

	body, err := b.client.Do(ctx, http.MethodGet, searchURL, header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, ErrMalformedResponse
	}

	results := b.parseImageResults(doc, page)
	if len(results) == 0 {
		return nil, nil
	}
	return results, nil
}

func (b *Bing) parseImageResults(doc *goquery.Document, page int) []SearchResult {
	type metadata struct {
		PageURL   string `json:"purl"`
		ImageURL  string `json:"murl"`
		Thumbnail string `json:"turl"`
		Title     string `json:"t"`
		Desc      string `json:"desc"`
	}

	var results []SearchResult
	doc.Find("a.iusc").Each(func(_ int, s *goquery.Selection) {
		var m metadata
		if err := json.Unmarshal([]byte(s.AttrOr("m", "")), &m); err != nil || m.ImageURL == "" {
			return
		}

		title := strings.TrimSpace(m.Title)
		if title == "" {
			title = strings.TrimSpace(m.Desc)
		}
		if title == "" {
			title = imageFileName(m.ImageURL)
		}
		result := SearchResult{
			Title:     title,
			URL:       m.PageURL,
			ImageURL:  m.ImageURL,
			Thumbnail: m.Thumbnail,
			Page:      page,
			Position:  len(results),
			Provider:  b.Name(),
		}
		if m.Desc != m.Title {
			result.Description = strings.TrimSpace(m.Desc)
		}
		if result.URL == "" {
			result.URL = m.ImageURL
		}
		if href, err := url.Parse(s.AttrOr("href", "")); err == nil {
			result.Width, _ = strconv.Atoi(href.Query().Get("expw"))
			result.Height, _ = strconv.Atoi(href.Query().Get("exph"))
		}
		results = append(results, result)
	})
	return results
}

// imageFileName returns the file name of an image URL without its extension.
func imageFileName(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	name := path.Base(u.Path)
	name = strings.TrimSuffix(name, path.Ext(name))
	if name == "." || name == "/" {
		return ""
	}
	return name
}
