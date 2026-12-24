package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

func init() {
	register(NewNiconico(NewHTTPClient()))
}

const niconicoPerPage = 50

// Niconico searches videos on Niconico via its snapshot search API.
type Niconico struct {
	client HttpProvider
}

func NewNiconico(client HttpProvider) *Niconico {
	return &Niconico{client: client}
}

func (*Niconico) Name() string { return "niconico" }

func (*Niconico) NoWebSearch() {}

func (n *Niconico) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (n *Niconico) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	q := niconicoQuery(query, page, FiltersFrom(ctx), time.Now())

	header := http.Header{}
	header.Set("User-Agent", "shiraberu/1.0 (https://github.com/jim-ww/shiraberu)")

	body, err := n.client.Do(ctx, http.MethodGet, "https://snapshot.search.nicovideo.jp/api/v2/snapshot/video/contents/search?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	return n.parseResponse(body, page)
}

func niconicoQuery(query string, page int, f Filters, now time.Time) url.Values {
	q := url.Values{}
	q.Set("q", query)
	q.Set("targets", "title,description,tags")
	q.Set("fields", "contentId,title,description,lengthSeconds,startTime,thumbnailUrl")
	q.Set("_sort", "-viewCounter")
	q.Set("_limit", strconv.Itoa(niconicoPerPage))
	q.Set("_offset", strconv.Itoa(page*niconicoPerPage))
	q.Set("_context", "shiraberu")
	if since := timeRangeStart(f.Time, now); !since.IsZero() {
		q.Set("filters[startTime][gte]", since.UTC().Format(time.RFC3339))
	}
	return q
}

func (*Niconico) FiltersTime(c Category, t TimeRange) bool {
	return c == CategoryVideos && t != AnyTime
}

func (n *Niconico) parseResponse(body []byte, page int) ([]SearchResult, error) {
	var resp struct {
		Meta struct {
			Status int `json:"status"`
		} `json:"meta"`
		Data []struct {
			ContentID     string    `json:"contentId"`
			Title         string    `json:"title"`
			Description   string    `json:"description"`
			LengthSeconds int       `json:"lengthSeconds"`
			StartTime     time.Time `json:"startTime"`
			ThumbnailURL  string    `json:"thumbnailUrl"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}
	if resp.Meta.Status != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrBadResponse, resp.Meta.Status)
	}

	var results []SearchResult
	for _, v := range resp.Data {
		if v.ContentID == "" {
			continue
		}
		results = append(results, SearchResult{
			Title:       htmlText(v.Title),
			URL:         "https://www.nicovideo.jp/watch/" + v.ContentID,
			Description: truncate(htmlText(v.Description), 300),
			Thumbnail:   v.ThumbnailURL,
			Duration:    FormatDuration(v.LengthSeconds),
			Published:   v.StartTime.UTC(),
			Page:        page,
			Position:    len(results),
			Provider:    n.Name(),
		})
	}
	return results, nil
}
