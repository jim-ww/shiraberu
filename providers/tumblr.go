package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func init() {
	register(NewTumblr(NewHTTPClient()))
}

// Tumblr searches posts on Tumblr. Only the first page is supported, as
// Tumblr paginates with cursors.
type Tumblr struct {
	client HttpProvider
}

func NewTumblr(client HttpProvider) *Tumblr {
	return &Tumblr{client: client}
}

func (*Tumblr) Name() string { return "tumblr" }

func (t *Tumblr) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return t.search(ctx, query, page, CategoryWeb)
}

func (t *Tumblr) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return t.search(ctx, query, page, CategoryImages)
}

func (t *Tumblr) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return t.search(ctx, query, page, CategoryVideos)
}

func (t *Tumblr) search(ctx context.Context, query string, page int, c Category) ([]SearchResult, error) {
	if page > 0 {
		return nil, nil
	}
	searchURL := tumblrSearchURL(query, c, FiltersFrom(ctx).Time)

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	header.Set("Accept", "text/html")
	header.Set("Accept-Language", "en-US,en;q=0.9")

	body, err := t.client.Do(ctx, http.MethodGet, searchURL, header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	posts, err := parseTumblrPosts(body)
	if err != nil {
		return nil, err
	}
	return socialResults(posts, c, t.Name(), page), nil
}

func (*Tumblr) FiltersTime(c Category, t TimeRange) bool {
	return tumblrDays(t) != ""
}

func tumblrSearchURL(query string, c Category, t TimeRange) string {
	searchURL := "https://www.tumblr.com/search/" + url.PathEscape(query)
	if c == CategoryVideos {
		searchURL += "/video"
	}
	if days := tumblrDays(t); days != "" {
		searchURL += "?t=" + days
	}
	return searchURL
}

// tumblrDays returns the number of days to search back for t.
func tumblrDays(t TimeRange) string {
	switch t {
	case PastDay:
		return "1"
	case PastWeek:
		return "7"
	case PastMonth:
		return "30"
	case PastYear:
		return "365"
	}
	return ""
}

type tumblrMedia struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type tumblrBlock struct {
	Type   string          `json:"type"`
	Text   string          `json:"text"`
	URL    string          `json:"url"`
	Media  tumblrMediaList `json:"media"`
	Poster tumblrMediaList `json:"poster"`
}

// tumblrMediaList decodes media given either as a list or a single object.
type tumblrMediaList []tumblrMedia

func (l *tumblrMediaList) UnmarshalJSON(data []byte) error {
	var list []tumblrMedia
	if err := json.Unmarshal(data, &list); err == nil {
		*l = list
		return nil
	}
	var single tumblrMedia
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}
	*l = tumblrMediaList{single}
	return nil
}

func parseTumblrPosts(body []byte) ([]socialPost, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, ErrMalformedResponse
	}
	state := doc.Find(`script#___INITIAL_STATE___`).Text()
	if state == "" {
		return nil, ErrMalformedResponse
	}

	var data struct {
		Queries struct {
			Queries []struct {
				State struct {
					Data json.RawMessage `json:"data"`
				} `json:"state"`
			} `json:"queries"`
		} `json:"queries"`
	}
	if err := json.Unmarshal([]byte(state), &data); err != nil {
		return nil, ErrMalformedResponse
	}

	var posts []socialPost
	for _, q := range data.Queries.Queries {
		var timeline struct {
			Pages []struct {
				Items []struct {
					ObjectType string        `json:"objectType"`
					PostURL    string        `json:"postUrl"`
					BlogName   string        `json:"blogName"`
					Summary    string        `json:"summary"`
					Timestamp  int64         `json:"timestamp"`
					Content    []tumblrBlock `json:"content"`
					Trail      []struct {
						Content []tumblrBlock `json:"content"`
					} `json:"trail"`
				} `json:"items"`
			} `json:"pages"`
		}
		if json.Unmarshal(q.State.Data, &timeline) != nil {
			continue
		}
		for _, p := range timeline.Pages {
			for _, item := range p.Items {
				if item.ObjectType != "post" || item.PostURL == "" {
					continue
				}
				blocks := item.Content
				if len(blocks) == 0 && len(item.Trail) > 0 {
					blocks = item.Trail[0].Content
				}
				post := socialPost{
					Title:     truncate(item.Summary, 100),
					URL:       item.PostURL,
					Author:    item.BlogName,
					Published: time.Unix(item.Timestamp, 0).UTC(),
				}
				applyTumblrBlocks(&post, blocks)
				posts = append(posts, post)
			}
		}
	}
	return posts, nil
}

// applyTumblrBlocks sets the description and first image or video of a post.
func applyTumblrBlocks(post *socialPost, blocks []tumblrBlock) {
	var text []string
	for _, b := range blocks {
		switch b.Type {
		case "text":
			text = append(text, b.Text)
		case "image":
			if post.ImageURL != "" || post.IsVideo || len(b.Media) == 0 {
				continue
			}
			// media is ordered from largest to smallest
			full := b.Media[0]
			post.ImageURL, post.Width, post.Height = full.URL, full.Width, full.Height
			post.Thumbnail = full.URL
			for _, m := range b.Media {
				if m.Width < 400 {
					break
				}
				post.Thumbnail = m.URL
			}
		case "video":
			if post.IsVideo {
				continue
			}
			post.IsVideo, post.ImageURL, post.Width, post.Height = true, "", 0, 0
			post.Thumbnail = ""
			if len(b.Poster) > 0 {
				post.Thumbnail = b.Poster[0].URL
			}
		}
	}
	post.Description = truncate(strings.Join(text, " "), 300)
}
