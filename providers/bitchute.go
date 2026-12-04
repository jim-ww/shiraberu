package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func init() {
	register(NewBitChute(NewHTTPClient()))
}

const bitchutePerPage = 30

// BitChute searches videos on BitChute.
type BitChute struct {
	client HttpProvider
}

func NewBitChute(client HttpProvider) *BitChute {
	return &BitChute{client: client}
}

func (*BitChute) Name() string { return "bitchute" }

func (*BitChute) NoWebSearch() {}

func (b *BitChute) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (b *BitChute) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	reqBody, err := json.Marshal(map[string]any{
		"query":          query,
		"offset":         page * bitchutePerPage,
		"limit":          bitchutePerPage,
		"sensitivity_id": "normal",
		"sort":           "views",
	})
	if err != nil {
		return nil, err
	}

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	header.Set("Content-Type", "application/json")

	body, err := b.client.Do(ctx, http.MethodPost, "https://api.bitchute.com/api/beta/search/videos", header, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	return b.parseResponse(body, page)
}

func (b *BitChute) parseResponse(body []byte, page int) ([]SearchResult, error) {
	if bytes.Contains(body, []byte("<title>Just a moment...</title>")) {
		return nil, ErrCaptcha
	}
	var resp struct {
		Videos []struct {
			VideoID     string    `json:"video_id"`
			Name        string    `json:"video_name"`
			Description string    `json:"description"`
			Published   time.Time `json:"date_published"`
			Duration    string    `json:"duration"`
			Thumbnail   string    `json:"thumbnail_url"`
			Channel     struct {
				Name string `json:"channel_name"`
			} `json:"channel"`
		} `json:"videos"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}

	var results []SearchResult
	for _, v := range resp.Videos {
		if v.VideoID == "" {
			continue
		}
		results = append(results, SearchResult{
			Title:       strings.TrimSpace(v.Name),
			URL:         "https://www.bitchute.com/video/" + v.VideoID + "/",
			Description: htmlText(v.Description),
			Thumbnail:   v.Thumbnail,
			Duration:    parseClockDuration(v.Duration),
			Author:      strings.TrimSpace(v.Channel.Name),
			Published:   v.Published,
			Page:        page,
			Position:    len(results),
			Provider:    b.Name(),
		})
	}
	return results, nil
}
