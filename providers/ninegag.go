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
	register(NewNineGag(NewHTTPClient()))
}

const nineGagPerPage = 10

// NineGag searches posts on 9GAG.
type NineGag struct {
	client HttpProvider
}

func NewNineGag(client HttpProvider) *NineGag {
	return &NineGag{client: client}
}

func (*NineGag) Name() string { return "9gag" }

func (*NineGag) NoWebSearch() {}

func (n *NineGag) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (n *NineGag) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return n.search(ctx, query, page, CategoryImages)
}

func (n *NineGag) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return n.search(ctx, query, page, CategoryVideos)
}

func (n *NineGag) search(ctx context.Context, query string, page int, c Category) ([]SearchResult, error) {
	q := url.Values{}
	q.Set("query", query)
	if page > 0 {
		q.Set("c", strconv.Itoa(page*nineGagPerPage))
	}

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	header.Set("Accept", "application/json")

	body, err := n.client.Do(ctx, http.MethodGet, "https://9gag.com/v1/search-posts?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	posts, err := parseNineGagPosts(body)
	if err != nil {
		return nil, err
	}
	return socialResults(posts, c, n.Name(), page), nil
}

func parseNineGagPosts(body []byte) ([]socialPost, error) {
	type image struct {
		URL      string `json:"url"`
		Width    int    `json:"width"`
		Height   int    `json:"height"`
		Duration int    `json:"duration"`
	}
	var resp struct {
		Data struct {
			Posts []struct {
				URL        string `json:"url"`
				Title      string `json:"title"`
				Type       string `json:"type"`
				CreationTs int64  `json:"creationTs"`
				Images     struct {
					Image700 image  `json:"image700"`
					Image460 image  `json:"image460"`
					Video    *image `json:"image460sv"`
				} `json:"images"`
				Creator *struct {
					Username string `json:"username"`
				} `json:"creator"`
			} `json:"posts"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}

	posts := make([]socialPost, 0, len(resp.Data.Posts))
	for _, p := range resp.Data.Posts {
		post := socialPost{
			Title:     htmlText(p.Title),
			URL:       strings.Replace(p.URL, "http://", "https://", 1),
			Thumbnail: p.Images.Image460.URL,
		}
		if p.CreationTs > 0 {
			post.Published = time.Unix(p.CreationTs, 0).UTC()
		}
		if p.Creator != nil {
			post.Author = p.Creator.Username
		}
		if p.Type == "Photo" {
			post.ImageURL = p.Images.Image700.URL
			post.Width, post.Height = p.Images.Image700.Width, p.Images.Image700.Height
		} else if p.Images.Video != nil {
			post.IsVideo = true
			post.Duration = FormatDuration(p.Images.Video.Duration)
		}
		posts = append(posts, post)
	}
	return posts, nil
}
