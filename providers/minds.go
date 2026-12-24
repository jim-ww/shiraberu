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
	register(NewMinds(NewHTTPClient()))
}

// Minds searches posts on Minds. Only the first page is supported, as the
// search API ignores paging parameters.
type Minds struct {
	client HttpProvider
}

func NewMinds(client HttpProvider) *Minds {
	return &Minds{client: client}
}

func (*Minds) Name() string { return "minds" }

func (m *Minds) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return m.search(ctx, query, page, CategoryWeb)
}

func (m *Minds) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return m.search(ctx, query, page, CategoryImages)
}

func (m *Minds) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return m.search(ctx, query, page, CategoryVideos)
}

func (m *Minds) search(ctx context.Context, query string, page int, c Category) ([]SearchResult, error) {
	if page > 0 {
		return nil, nil
	}
	q := url.Values{}
	q.Set("q", query)
	q.Set("algorithm", "top")
	q.Set("type", "activities")
	if FiltersFrom(ctx).Safe == SafeOff {
		// all NSFW categories; adult posts are excluded by default
		q.Set("nsfw", "1,2,3,4,5,6")
	}

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	header.Set("Accept", "application/json")

	body, err := m.client.Do(ctx, http.MethodGet, "https://www.minds.com/api/v3/discovery/search?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	posts, err := parseMindsPosts(body)
	if err != nil {
		return nil, err
	}
	return socialResults(posts, c, m.Name(), page), nil
}

func parseMindsPosts(body []byte) ([]socialPost, error) {
	type image struct {
		Type   string `json:"type"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
		Src    string `json:"src"`
	}
	var resp struct {
		Entities []struct {
			Entity *struct {
				GUID        string          `json:"guid"`
				Title       json.RawMessage `json:"title"`
				Message     string          `json:"message"`
				TimeCreated string          `json:"time_created"`
				CustomType  json.RawMessage `json:"custom_type"`
				// list of images for "batch" posts, an object for videos
				CustomData   json.RawMessage `json:"custom_data"`
				ThumbnailSrc json.RawMessage `json:"thumbnail_src"`
				Owner        struct {
					Username string `json:"username"`
				} `json:"ownerObj"`
			} `json:"entity"`
		} `json:"entities"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}

	var posts []socialPost
	for _, e := range resp.Entities {
		if e.Entity == nil || e.Entity.GUID == "" {
			continue
		}
		ent := e.Entity
		post := socialPost{
			Title:       firstString(ent.Title),
			URL:         "https://www.minds.com/newsfeed/" + ent.GUID,
			Description: truncate(ent.Message, 300),
			Author:      ent.Owner.Username,
		}
		if secs, err := strconv.ParseInt(ent.TimeCreated, 10, 64); err == nil {
			post.Published = time.Unix(secs, 0).UTC()
		}
		switch firstString(ent.CustomType) {
		case "batch":
			var images []image
			if json.Unmarshal(ent.CustomData, &images) == nil && len(images) > 0 && images[0].Src != "" {
				post.ImageURL, post.Thumbnail = images[0].Src, images[0].Src
				post.Width, post.Height = images[0].Width, images[0].Height
			}
		case "video":
			post.IsVideo = true
			post.Thumbnail = firstString(ent.ThumbnailSrc)
		}
		posts = append(posts, post)
	}
	return posts, nil
}
