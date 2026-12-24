package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func init() {
	register(NewInvidious(NewHTTPClient()))
}

// Invidious searches YouTube through public Invidious instances, taken from
// the official instance list.
type Invidious struct {
	client HttpProvider
	pool   *instancePool
}

func NewInvidious(client HttpProvider) *Invidious {
	i := &Invidious{client: client}
	i.pool = &instancePool{fetch: i.fetchInstances}
	return i
}

func (*Invidious) Name() string { return "invidious" }

func (*Invidious) NoWebSearch() {}

func (i *Invidious) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (i *Invidious) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	f := FiltersFrom(ctx)
	return i.pool.try(ctx, func(ctx context.Context, instance string) ([]SearchResult, error) {
		body, err := i.client.Do(ctx, http.MethodGet, instance+"/api/v1/search?"+invidiousQuery(query, page, f).Encode(), invidiousHeader(), nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", instance, err)
		}
		return i.parseResponse(body, instance, page)
	})
}

func invidiousQuery(query string, page int, f Filters) url.Values {
	q := url.Values{}
	q.Set("q", query)
	q.Set("type", "video")
	q.Set("page", strconv.Itoa(page+1))
	if date := invidiousDate(f.Time); date != "" {
		q.Set("date", date)
	}
	if country := f.Country(); country != "" {
		q.Set("region", strings.ToUpper(country))
	}
	return q
}

func (*Invidious) FiltersTime(c Category, t TimeRange) bool {
	return c == CategoryVideos && invidiousDate(t) != ""
}

func invidiousDate(t TimeRange) string {
	switch t {
	case PastDay:
		return "today"
	case PastWeek, PastMonth, PastYear:
		return string(t)
	}
	return ""
}

func invidiousHeader() http.Header {
	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	return header
}

func (i *Invidious) fetchInstances(ctx context.Context) ([]string, error) {
	body, err := i.client.Do(ctx, http.MethodGet, "https://api.invidious.io/instances.json?sort_by=health", invidiousHeader(), nil)
	if err != nil {
		return nil, fmt.Errorf("fetch invidious instances: %w", err)
	}
	return parseInvidiousInstances(body)
}

// parseInvidiousInstances parses the official list: [["name", {...}], ...].
func parseInvidiousInstances(body []byte) ([]string, error) {
	var list [][2]json.RawMessage
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, ErrMalformedResponse
	}
	var instances []string
	for _, entry := range list {
		var inst struct {
			Type    string `json:"type"`
			URI     string `json:"uri"`
			API     bool   `json:"api"`
			Monitor *struct {
				Down bool `json:"down"`
			} `json:"monitor"`
		}
		if json.Unmarshal(entry[1], &inst) != nil {
			continue
		}
		if inst.Type != "https" || !inst.API || (inst.Monitor != nil && inst.Monitor.Down) {
			continue
		}
		instances = append(instances, strings.TrimSuffix(inst.URI, "/"))
	}
	return instances, nil
}

func (i *Invidious) parseResponse(body []byte, instance string, page int) ([]SearchResult, error) {
	var resp []struct {
		Type          string `json:"type"`
		Title         string `json:"title"`
		VideoID       string `json:"videoId"`
		Author        string `json:"author"`
		Description   string `json:"description"`
		LengthSeconds int    `json:"lengthSeconds"`
		Published     int64  `json:"published"`
		Thumbnails    []struct {
			Quality string `json:"quality"`
			URL     string `json:"url"`
		} `json:"videoThumbnails"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("%s: %w", instance, ErrMalformedResponse)
	}

	var results []SearchResult
	for _, v := range resp {
		if v.Type != "video" || v.VideoID == "" {
			continue
		}
		var thumbnail string
		for _, t := range v.Thumbnails {
			if thumbnail == "" || t.Quality == "medium" {
				thumbnail = t.URL
			}
		}
		if strings.HasPrefix(thumbnail, "/") {
			thumbnail = instance + thumbnail
		}
		result := SearchResult{
			Title:       strings.TrimSpace(v.Title),
			URL:         "https://www.youtube.com/watch?v=" + v.VideoID,
			Description: strings.TrimSpace(v.Description),
			Thumbnail:   thumbnail,
			Duration:    FormatDuration(v.LengthSeconds),
			Author:      v.Author,
			Page:        page,
			Position:    len(results),
			Provider:    i.Name(),
		}
		if v.Published > 0 {
			result.Published = time.Unix(v.Published, 0).UTC()
		}
		results = append(results, result)
	}
	return results, nil
}
