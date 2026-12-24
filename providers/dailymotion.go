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
	register(NewDailymotion(NewHTTPClient()))
}

const dailymotionPerPage = 50

// Dailymotion searches videos on Dailymotion via its public API.
type Dailymotion struct {
	client HttpProvider
}

func NewDailymotion(client HttpProvider) *Dailymotion {
	return &Dailymotion{client: client}
}

func (*Dailymotion) Name() string { return "dailymotion" }

func (*Dailymotion) NoWebSearch() {}

func (d *Dailymotion) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (d *Dailymotion) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	header := http.Header{}
	header.Set("User-Agent", "shiraberu/1.0 (https://github.com/jim-ww/shiraberu)")

	q := dailymotionQuery(query, page, FiltersFrom(ctx), time.Now())
	body, err := d.client.Do(ctx, http.MethodGet, "https://api.dailymotion.com/videos?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	return d.parseResponse(body, page)
}

func dailymotionQuery(query string, page int, f Filters, now time.Time) url.Values {
	q := url.Values{}
	q.Set("search", query)
	q.Set("fields", "title,description,url,owner.screenname,duration,created_time,thumbnail_360_url")
	q.Set("limit", strconv.Itoa(dailymotionPerPage))
	q.Set("page", strconv.Itoa(page+1))
	if since := timeRangeStart(f.Time, now); !since.IsZero() {
		q.Set("created_after", strconv.FormatInt(since.Unix(), 10))
	}
	switch f.Safe {
	case SafeOff:
		q.Set("family_filter", "false")
	case SafeModerate, SafeStrict:
		q.Set("family_filter", "true")
	}
	if lang := f.Lang(); lang != "" {
		q.Set("language", lang)
	}
	return q
}

func (*Dailymotion) FiltersTime(c Category, t TimeRange) bool {
	return c == CategoryVideos && t != AnyTime
}

func (d *Dailymotion) parseResponse(body []byte, page int) ([]SearchResult, error) {
	var resp struct {
		List []struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			URL         string `json:"url"`
			Owner       string `json:"owner.screenname"`
			Duration    int    `json:"duration"`
			CreatedTime int64  `json:"created_time"`
			Thumbnail   string `json:"thumbnail_360_url"`
		} `json:"list"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("%w: %s", ErrBadResponse, resp.Error.Message)
	}

	var results []SearchResult
	for _, v := range resp.List {
		if v.URL == "" {
			continue
		}
		result := SearchResult{
			Title:       strings.TrimSpace(v.Title),
			URL:         v.URL,
			Description: truncate(htmlText(v.Description), 300),
			Thumbnail:   v.Thumbnail,
			Duration:    FormatDuration(v.Duration),
			Author:      v.Owner,
			Page:        page,
			Position:    len(results),
			Provider:    d.Name(),
		}
		if v.CreatedTime > 0 {
			result.Published = time.Unix(v.CreatedTime, 0).UTC()
		}
		results = append(results, result)
	}
	return results, nil
}
