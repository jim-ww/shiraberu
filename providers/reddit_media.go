package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Reddit paginates with tokens, so image and video search only return the
// first page: up to 100 posts, filtered to images or videos.

func (r *reddit) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	posts, err := r.searchPosts(ctx, query, page)
	if err != nil {
		return nil, err
	}
	return r.imageResults(posts), nil
}

func (r *reddit) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	posts, err := r.searchPosts(ctx, query, page)
	if err != nil {
		return nil, err
	}
	return r.videoResults(posts), nil
}

func (r *reddit) imageResults(posts []redditPost) []SearchResult {
	var results []SearchResult
	for _, p := range posts {
		if p.PostHint != "image" || p.URL == "" {
			continue
		}
		source := p.previewImage().Source
		results = append(results, SearchResult{
			Title:     p.Title,
			URL:       "https://www.reddit.com" + p.Permalink,
			ImageURL:  p.URL,
			Thumbnail: p.thumbnail(),
			Width:     source.Width,
			Height:    source.Height,
			Author:    p.SubredditPrefixed,
			Published: p.created(),
			Position:  len(results),
			Provider:  r.Name(),
		})
	}
	return results
}

func (r *reddit) videoResults(posts []redditPost) []SearchResult {
	var results []SearchResult
	for _, p := range posts {
		result := SearchResult{
			Title:     p.Title,
			Author:    p.SubredditPrefixed,
			Published: p.created(),
			Position:  len(results),
			Provider:  r.Name(),
		}
		switch {
		case p.IsVideo:
			result.URL = "https://www.reddit.com" + p.Permalink
			result.Thumbnail = p.thumbnail()
			result.Duration = FormatDuration(p.Media.RedditVideo.Duration)
		case p.PostHint == "rich:video" && p.URL != "":
			// linked video, e.g. YouTube
			result.URL = p.URL
			result.Thumbnail = p.Media.Oembed.ThumbnailURL
			if result.Thumbnail == "" {
				result.Thumbnail = p.thumbnail()
			}
		default:
			continue
		}
		results = append(results, result)
	}
	return results
}

func (r *reddit) searchPosts(ctx context.Context, query string, page int) ([]redditPost, error) {
	if query == "" || page > 0 {
		return nil, nil
	}
	params := url.Values{}
	params.Set("q", query)
	params.Set("limit", "100")
	params.Set("type", "link")
	params.Set("raw_json", "1")
	setRedditFilters(params, FiltersFrom(ctx))

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	header.Set("Accept", "application/json, text/plain, */*")
	header.Set("Accept-Language", "en-US,en;q=0.9")

	body, err := r.client.Do(ctx, http.MethodGet, "https://www.reddit.com/search.json?"+params.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	return parseRedditPosts(body)
}

type redditImage struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type redditPreviewImage struct {
	Source      redditImage   `json:"source"`
	Resolutions []redditImage `json:"resolutions"`
}

type redditPost struct {
	Title             string  `json:"title"`
	Permalink         string  `json:"permalink"`
	URL               string  `json:"url_overridden_by_dest"`
	PostHint          string  `json:"post_hint"`
	IsVideo           bool    `json:"is_video"`
	SubredditPrefixed string  `json:"subreddit_name_prefixed"`
	CreatedUTC        float64 `json:"created_utc"`
	Preview           struct {
		Images []redditPreviewImage `json:"images"`
	} `json:"preview"`
	Media struct {
		RedditVideo struct {
			Duration int `json:"duration"`
		} `json:"reddit_video"`
		Oembed struct {
			ThumbnailURL string `json:"thumbnail_url"`
		} `json:"oembed"`
	} `json:"secure_media"`
}

func (p redditPost) previewImage() redditPreviewImage {
	if len(p.Preview.Images) == 0 {
		return redditPreviewImage{}
	}
	return p.Preview.Images[0]
}

// thumbnail returns the first preview resolution at least 320px wide.
func (p redditPost) thumbnail() string {
	img := p.previewImage()
	thumb := img.Source.URL
	for _, res := range img.Resolutions {
		thumb = res.URL
		if res.Width >= 320 {
			break
		}
	}
	return thumb
}

func (p redditPost) created() time.Time {
	if p.CreatedUTC <= 0 {
		return time.Time{}
	}
	return time.Unix(int64(p.CreatedUTC), 0).UTC()
}

func parseRedditPosts(body []byte) ([]redditPost, error) {
	var resp struct {
		Data struct {
			Children []struct {
				Data redditPost `json:"data"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}
	posts := make([]redditPost, 0, len(resp.Data.Children))
	for _, c := range resp.Data.Children {
		if c.Data.Title != "" {
			posts = append(posts, c.Data)
		}
	}
	return posts, nil
}
