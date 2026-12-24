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
	register(NewOdysee(NewHTTPClient()))
}

const odyseePerPage = 20

// Odysee searches videos on Odysee (LBRY) via its Lighthouse search API.
type Odysee struct {
	client HttpProvider
}

func NewOdysee(client HttpProvider) *Odysee {
	return &Odysee{client: client}
}

func (*Odysee) Name() string { return "odysee" }

func (*Odysee) NoWebSearch() {}

func (o *Odysee) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (o *Odysee) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	q := odyseeQuery(query, page, FiltersFrom(ctx))

	header := http.Header{}
	header.Set("User-Agent", "shiraberu/1.0 (https://github.com/jim-ww/shiraberu)")

	body, err := o.client.Do(ctx, http.MethodGet, "https://lighthouse.odysee.tv/search?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	return o.parseResponse(body, page)
}

func odyseeQuery(query string, page int, f Filters) url.Values {
	q := url.Values{}
	q.Set("s", query)
	q.Set("size", strconv.Itoa(odyseePerPage))
	q.Set("from", strconv.Itoa(page*odyseePerPage))
	q.Set("claimType", "file")
	q.Set("mediaType", "video")
	q.Set("free_only", "true")
	q.Set("resolve", "true")
	if tf := odyseeTimeFilter(f.Time); tf != "" {
		q.Set("time_filter", tf)
	}
	// nsfw=true returns only mature content, so there is no value for "off"
	if f.Safe == SafeModerate || f.Safe == SafeStrict {
		q.Set("nsfw", "false")
	}
	return q
}

func (*Odysee) FiltersTime(c Category, t TimeRange) bool {
	return c == CategoryVideos && odyseeTimeFilter(t) != ""
}

func odyseeTimeFilter(t TimeRange) string {
	switch t {
	case PastDay:
		return "today"
	case PastWeek:
		return "thisweek"
	case PastMonth:
		return "thismonth"
	case PastYear:
		return "thisyear"
	}
	return ""
}

func (o *Odysee) parseResponse(body []byte, page int) ([]SearchResult, error) {
	var resp []struct {
		ClaimID     string    `json:"claimId"`
		Name        string    `json:"name"`
		Title       string    `json:"title"`
		Channel     string    `json:"channel"`
		Duration    int       `json:"duration"`
		ReleaseTime time.Time `json:"release_time"`
		Thumbnail   string    `json:"thumbnail_url"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}

	var results []SearchResult
	for _, v := range resp {
		if v.ClaimID == "" || v.Name == "" {
			continue
		}
		path := url.PathEscape(v.Name) + ":" + v.ClaimID
		if v.Channel != "" {
			path = url.PathEscape(v.Channel) + "/" + path
		}
		title := strings.TrimSpace(v.Title)
		if title == "" {
			title = v.Name
		}
		results = append(results, SearchResult{
			Title:     title,
			URL:       "https://odysee.com/" + path,
			Thumbnail: v.Thumbnail,
			Duration:  FormatDuration(v.Duration),
			Author:    strings.TrimPrefix(v.Channel, "@"),
			Published: v.ReleaseTime,
			Page:      page,
			Position:  len(results),
			Provider:  o.Name(),
		})
	}
	return results, nil
}
