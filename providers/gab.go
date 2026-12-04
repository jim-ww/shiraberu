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
	register(NewGab(NewHTTPClient()))
}

// Gab searches posts on Gab.
type Gab struct {
	client HttpProvider
}

func NewGab(client HttpProvider) *Gab {
	return &Gab{client: client}
}

func (*Gab) Name() string { return "gab" }

func (g *Gab) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return g.search(ctx, query, page, CategoryWeb)
}

func (g *Gab) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return g.search(ctx, query, page, CategoryImages)
}

func (g *Gab) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return g.search(ctx, query, page, CategoryVideos)
}

func (g *Gab) search(ctx context.Context, query string, page int, c Category) ([]SearchResult, error) {
	q := url.Values{}
	q.Set("type", "status")
	q.Set("q", query)
	q.Set("page", strconv.Itoa(page+1))

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	header.Set("Accept", "application/json")

	body, err := g.client.Do(ctx, http.MethodGet, "https://gab.com/api/v3/search?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	posts, err := parseMastodonStatuses(body)
	if err != nil {
		return nil, err
	}
	return socialResults(posts, c, g.Name(), page), nil
}

// parseMastodonStatuses parses {"statuses": [...]} in the Mastodon API format.
func parseMastodonStatuses(body []byte) ([]socialPost, error) {
	var resp struct {
		Statuses []struct {
			URL       string    `json:"url"`
			Content   string    `json:"content"`
			CreatedAt time.Time `json:"created_at"`
			Account   struct {
				Username    string `json:"username"`
				DisplayName string `json:"display_name"`
			} `json:"account"`
			Media []struct {
				Type       string `json:"type"`
				URL        string `json:"url"`
				PreviewURL string `json:"preview_url"`
				Meta       struct {
					Original struct {
						Width    int     `json:"width"`
						Height   int     `json:"height"`
						Duration float64 `json:"duration"`
					} `json:"original"`
				} `json:"meta"`
			} `json:"media_attachments"`
		} `json:"statuses"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}

	posts := make([]socialPost, 0, len(resp.Statuses))
	for _, s := range resp.Statuses {
		author := s.Account.DisplayName
		if author == "" {
			author = s.Account.Username
		}
		post := socialPost{
			URL:         s.URL,
			Description: truncate(htmlText(s.Content), 300),
			Author:      author,
			Published:   s.CreatedAt,
		}
		if len(s.Media) > 0 {
			m := s.Media[0]
			post.Thumbnail = m.PreviewURL
			switch m.Type {
			case "image":
				post.ImageURL = m.URL
				post.Width, post.Height = m.Meta.Original.Width, m.Meta.Original.Height
			case "video", "gifv":
				post.IsVideo = true
				post.Duration = FormatDuration(int(m.Meta.Original.Duration))
			}
		}
		posts = append(posts, post)
	}
	return posts, nil
}
