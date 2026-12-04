package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

func init() {
	register(NewPiped(NewHTTPClient()))
}

// Piped searches YouTube through public Piped instances, taken from the
// official instance list. Only the first page is supported, as Piped
// paginates with tokens.
type Piped struct {
	client HttpProvider
	pool   *instancePool
}

func NewPiped(client HttpProvider) *Piped {
	p := &Piped{client: client}
	p.pool = &instancePool{fetch: p.fetchInstances}
	return p
}

func (*Piped) Name() string { return "piped" }

func (*Piped) NoWebSearch() {}

func (p *Piped) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (p *Piped) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	if page > 0 {
		return nil, nil
	}
	return p.pool.try(ctx, func(ctx context.Context, instance string) ([]SearchResult, error) {
		q := url.Values{}
		q.Set("q", query)
		q.Set("filter", "videos")
		body, err := p.client.Do(ctx, http.MethodGet, instance+"/search?"+q.Encode(), invidiousHeader(), nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", instance, err)
		}
		return p.parseResponse(body, instance)
	})
}

func (p *Piped) fetchInstances(ctx context.Context) ([]string, error) {
	const listURL = "https://raw.githubusercontent.com/TeamPiped/documentation/main/content/docs/public-instances/index.md"
	body, err := p.client.Do(ctx, http.MethodGet, listURL, invidiousHeader(), nil)
	if err != nil {
		return nil, fmt.Errorf("fetch piped instances: %w", err)
	}
	return parsePipedInstances(body), nil
}

// matches the API URL column of the instance table: "name | https://api | ..."
var pipedInstancePattern = regexp.MustCompile(`(?m)^[^|\n]+\|\s*(https://[^\s|]+)\s*\|`)

func parsePipedInstances(body []byte) []string {
	var instances []string
	for _, m := range pipedInstancePattern.FindAllSubmatch(body, -1) {
		instances = append(instances, strings.TrimSuffix(string(m[1]), "/"))
	}
	return instances
}

func (p *Piped) parseResponse(body []byte, instance string) ([]SearchResult, error) {
	var resp struct {
		Items []struct {
			URL              string `json:"url"`
			Type             string `json:"type"`
			Title            string `json:"title"`
			Thumbnail        string `json:"thumbnail"`
			UploaderName     string `json:"uploaderName"`
			ShortDescription string `json:"shortDescription"`
			Duration         int    `json:"duration"`
			Uploaded         int64  `json:"uploaded"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || resp.Items == nil {
		return nil, fmt.Errorf("%s: %w", instance, ErrMalformedResponse)
	}

	var results []SearchResult
	for _, v := range resp.Items {
		if v.Type != "stream" || !strings.HasPrefix(v.URL, "/watch?") {
			continue
		}
		result := SearchResult{
			Title:       strings.TrimSpace(v.Title),
			URL:         "https://www.youtube.com" + v.URL,
			Description: strings.TrimSpace(v.ShortDescription),
			Thumbnail:   v.Thumbnail,
			Duration:    FormatDuration(v.Duration),
			Author:      v.UploaderName,
			Position:    len(results),
			Provider:    p.Name(),
		}
		if v.Uploaded > 0 {
			result.Published = time.UnixMilli(v.Uploaded).UTC()
		}
		results = append(results, result)
	}
	return results, nil
}
