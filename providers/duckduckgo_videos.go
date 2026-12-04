package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const ddgVideosPerPage = 60

var ddgVQDPattern = regexp.MustCompile(`vqd=["']?([0-9-]+)`)

func (d *DuckDuckGo) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	header.Set("Referer", "https://duckduckgo.com/")

	vqd, err := d.fetchVQD(ctx, query, header)
	if err != nil {
		return nil, err
	}

	q := url.Values{}
	q.Set("q", query)
	q.Set("o", "json")
	q.Set("l", "wt-wt")
	q.Set("f", ",,,")
	q.Set("p", "1")
	q.Set("s", strconv.Itoa(page*ddgVideosPerPage))
	q.Set("vqd", vqd)

	body, err := d.client.Do(ctx, http.MethodGet, "https://duckduckgo.com/v.js?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}

	results, err := d.parseVideoResults(body, page)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return results, nil
}

// fetchVQD gets the per-query token required by DuckDuckGo's JSON endpoints.
func (d *DuckDuckGo) fetchVQD(ctx context.Context, query string, header http.Header) (string, error) {
	body, err := d.client.Do(ctx, http.MethodGet, "https://duckduckgo.com/?q="+url.QueryEscape(query), header, nil)
	if err != nil {
		return "", fmt.Errorf("fetch vqd: %w", err)
	}
	m := ddgVQDPattern.FindSubmatch(body)
	if m == nil {
		return "", fmt.Errorf("fetch vqd: %w", ErrMalformedResponse)
	}
	return string(m[1]), nil
}

func (d *DuckDuckGo) parseVideoResults(body []byte, page int) ([]SearchResult, error) {
	type video struct {
		Content     string `json:"content"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Duration    string `json:"duration"`
		Published   string `json:"published"`
		Publisher   string `json:"publisher"`
		Uploader    string `json:"uploader"`
		Images      struct {
			Large  string `json:"large"`
			Medium string `json:"medium"`
		} `json:"images"`
	}
	var resp struct {
		Results   []video         `json:"results"`
		Challenge json.RawMessage `json:"challenge"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}
	if resp.Challenge != nil {
		return nil, ErrCaptcha
	}

	results := make([]SearchResult, 0, len(resp.Results))
	for _, v := range resp.Results {
		if v.Content == "" || v.Title == "" {
			continue
		}
		thumbnail := v.Images.Medium
		if thumbnail == "" {
			thumbnail = v.Images.Large
		}
		author := v.Uploader
		if author == "" {
			author = v.Publisher
		}
		published, _ := time.Parse("2006-01-02T15:04:05.9999999", v.Published)

		results = append(results, SearchResult{
			Title:       strings.TrimSpace(v.Title),
			URL:         v.Content,
			Description: strings.TrimSpace(v.Description),
			Thumbnail:   thumbnail,
			Duration:    v.Duration,
			Author:      strings.TrimSpace(author),
			Published:   published,
			Page:        page,
			Position:    len(results),
			Provider:    d.Name(),
		})
	}
	return results, nil
}
