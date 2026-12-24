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
	register(NewLemmy(NewHTTPClient()))
}

const lemmyPerPage = 50

// Lemmy searches posts on Lemmy, including posts federated from other instances.
type Lemmy struct {
	client   HttpProvider
	instance string
}

type LemmyOption func(*Lemmy)

// WithLemmyInstance sets the instance to search through (default https://lemmy.world).
func WithLemmyInstance(instance string) LemmyOption {
	return func(l *Lemmy) { l.instance = strings.TrimSuffix(instance, "/") }
}

func NewLemmy(client HttpProvider, opts ...LemmyOption) *Lemmy {
	l := &Lemmy{client: client, instance: "https://lemmy.world"}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

func (*Lemmy) Name() string { return "lemmy" }

func (l *Lemmy) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return l.search(ctx, query, page, CategoryWeb)
}

func (l *Lemmy) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return l.search(ctx, query, page, CategoryImages)
}

func (l *Lemmy) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return l.search(ctx, query, page, CategoryVideos)
}

func (l *Lemmy) search(ctx context.Context, query string, page int, c Category) ([]SearchResult, error) {
	q := url.Values{}
	q.Set("q", query)
	q.Set("type_", "Posts")
	q.Set("sort", lemmySort(FiltersFrom(ctx).Time))
	q.Set("limit", strconv.Itoa(lemmyPerPage))
	q.Set("page", strconv.Itoa(page+1))

	header := http.Header{}
	header.Set("User-Agent", "shiraberu/1.0 (https://github.com/jim-ww/shiraberu)")

	body, err := l.client.Do(ctx, http.MethodGet, l.instance+"/api/v3/search?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	posts, err := parseLemmyPosts(body)
	if err != nil {
		return nil, err
	}
	return socialResults(posts, c, l.Name(), page), nil
}

func (*Lemmy) FiltersTime(c Category, t TimeRange) bool {
	return lemmySort(t) != "TopAll"
}

// lemmySort returns the sort order, which also limits posts to the time range.
func lemmySort(t TimeRange) string {
	switch t {
	case PastDay:
		return "TopDay"
	case PastWeek:
		return "TopWeek"
	case PastMonth:
		return "TopMonth"
	case PastYear:
		return "TopYear"
	}
	return "TopAll"
}

func parseLemmyPosts(body []byte) ([]socialPost, error) {
	var resp struct {
		Posts []struct {
			Post struct {
				Name        string    `json:"name"`
				URL         string    `json:"url"`
				Body        string    `json:"body"`
				Thumbnail   string    `json:"thumbnail_url"`
				ContentType string    `json:"url_content_type"`
				Published   time.Time `json:"published"`
				APID        string    `json:"ap_id"`
			} `json:"post"`
			Creator struct {
				Name string `json:"name"`
			} `json:"creator"`
			Community struct {
				Name string `json:"name"`
			} `json:"community"`
			ImageDetails *struct {
				Width  int `json:"width"`
				Height int `json:"height"`
			} `json:"image_details"`
		} `json:"posts"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}

	posts := make([]socialPost, 0, len(resp.Posts))
	for _, p := range resp.Posts {
		post := socialPost{
			Title:       strings.TrimSpace(p.Post.Name),
			URL:         p.Post.APID,
			Description: truncate(p.Post.Body, 300),
			Author:      "c/" + p.Community.Name + " · u/" + p.Creator.Name,
			Published:   p.Post.Published,
			Thumbnail:   p.Post.Thumbnail,
		}
		switch {
		case strings.HasPrefix(p.Post.ContentType, "image/"):
			post.ImageURL = p.Post.URL
			if p.ImageDetails != nil {
				post.Width, post.Height = p.ImageDetails.Width, p.ImageDetails.Height
			}
		case strings.HasPrefix(p.Post.ContentType, "video/") || isVideoHost(p.Post.URL):
			post.IsVideo = true
		}
		posts = append(posts, post)
	}
	return posts, nil
}

// isVideoHost reports whether the URL points to a well-known video site.
func isVideoHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	switch host {
	case "youtube.com", "m.youtube.com", "youtu.be", "v.redd.it", "odysee.com", "vimeo.com", "dailymotion.com", "bitchute.com", "rumble.com":
		return true
	}
	return false
}
