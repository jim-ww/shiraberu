package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

func init() {
	register(NewBilibili(NewHTTPClient()))
}

// Bilibili searches videos on Bilibili.
type Bilibili struct {
	client HttpProvider
}

func NewBilibili(client HttpProvider) *Bilibili {
	return &Bilibili{client: client}
}

func (*Bilibili) Name() string { return "bilibili" }

func (*Bilibili) NoWebSearch() {}

func (b *Bilibili) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (b *Bilibili) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	q := bilibiliQuery(query, page, FiltersFrom(ctx), time.Now())

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	header.Set("Referer", "https://search.bilibili.com/")

	body, err := b.client.Do(ctx, http.MethodGet, "https://api.bilibili.com/x/web-interface/search/type?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	return b.parseResponse(body, page)
}

func bilibiliQuery(query string, page int, f Filters, now time.Time) url.Values {
	q := url.Values{}
	q.Set("search_type", "video")
	q.Set("keyword", query)
	q.Set("page", strconv.Itoa(page+1))
	if since := timeRangeStart(f.Time, now); !since.IsZero() {
		q.Set("pubtime_begin_s", strconv.FormatInt(since.Unix(), 10))
		q.Set("pubtime_end_s", strconv.FormatInt(now.Unix(), 10))
	}
	return q
}

func (*Bilibili) FiltersTime(c Category, t TimeRange) bool {
	return c == CategoryVideos && t != AnyTime
}

func (b *Bilibili) parseResponse(body []byte, page int) ([]SearchResult, error) {
	// risk control sometimes serves an HTML page instead of a JSON error
	if bytes.HasPrefix(bytes.TrimSpace(body), []byte("<")) {
		return nil, ErrRequestBlocked
	}
	var resp struct {
		Code int `json:"code"`
		Data struct {
			Result []struct {
				Type        string `json:"type"`
				BVID        string `json:"bvid"`
				Title       string `json:"title"`
				Description string `json:"description"`
				Author      string `json:"author"`
				Pic         string `json:"pic"`
				Duration    string `json:"duration"`
				PubDate     int64  `json:"pubdate"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}
	switch resp.Code {
	case 0:
	case -412: // risk control
		return nil, ErrRequestBlocked
	default:
		return nil, fmt.Errorf("%w: code %d", ErrBadResponse, resp.Code)
	}

	var results []SearchResult
	for _, v := range resp.Data.Result {
		if v.Type != "video" || v.BVID == "" {
			continue
		}
		result := SearchResult{
			Title:       htmlText(v.Title),
			URL:         "https://www.bilibili.com/video/" + v.BVID,
			Description: truncate(v.Description, 300),
			Thumbnail:   absoluteURL(v.Pic),
			Duration:    parseClockDuration(v.Duration),
			Author:      v.Author,
			Page:        page,
			Position:    len(results),
			Provider:    b.Name(),
		}
		if v.PubDate > 0 {
			result.Published = time.Unix(v.PubDate, 0).UTC()
		}
		results = append(results, result)
	}
	return results, nil
}
