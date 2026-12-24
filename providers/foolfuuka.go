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
	register(NewFoolFuuka(NewHTTPClient(), "desuarchive", "https://desuarchive.org"))
}

// FoolFuuka searches imageboard archives running FoolFuuka, such as desuarchive.
type FoolFuuka struct {
	client HttpProvider
	name   string
	base   string
}

// NewFoolFuuka returns a provider for the FoolFuuka archive at base URL.
func NewFoolFuuka(client HttpProvider, name, base string) *FoolFuuka {
	return &FoolFuuka{client: client, name: name, base: strings.TrimSuffix(base, "/")}
}

func (f *FoolFuuka) Name() string { return f.name }

func (f *FoolFuuka) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return f.search(ctx, query, page, CategoryWeb)
}

func (f *FoolFuuka) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return f.search(ctx, query, page, CategoryImages)
}

func (f *FoolFuuka) search(ctx context.Context, query string, page int, c Category) ([]SearchResult, error) {
	q := url.Values{}
	q.Set("text", query)
	q.Set("page", strconv.Itoa(page+1))
	if c == CategoryImages {
		q.Set("filter", "text")
	}
	if since := timeRangeStart(FiltersFrom(ctx).Time, time.Now()); !since.IsZero() {
		q.Set("start", foolFuukaTime(since))
	}

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	body, err := f.client.Do(ctx, http.MethodGet, f.base+"/_/api/chan/search/?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	posts, err := f.parsePosts(body)
	if err != nil {
		return nil, err
	}
	return socialResults(posts, c, f.Name(), page), nil
}

func (*FoolFuuka) FiltersTime(c Category, t TimeRange) bool {
	return (c == CategoryWeb || c == CategoryImages) && t != AnyTime
}

// foolFuukaTime formats t for date parameters, which are read in the
// imageboard's time zone, US Eastern.
func foolFuukaTime(t time.Time) string {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		// standard time; in daylight saving time this includes an hour more
		loc = time.FixedZone("EST", -5*60*60)
	}
	return t.In(loc).Format("2006-01-02 15:04")
}

func (f *FoolFuuka) parsePosts(body []byte) ([]socialPost, error) {
	type post struct {
		Num       string `json:"num"`
		Timestamp int64  `json:"timestamp"`
		Title     string `json:"title"`
		Comment   string `json:"comment"`
		Name      string `json:"name"`
		Board     struct {
			Shortname string `json:"shortname"`
		} `json:"board"`
		Media *struct {
			MediaLink string `json:"media_link"`
			ThumbLink string `json:"thumb_link"`
			Filename  string `json:"media_filename"`
			Width     string `json:"media_w"`
			Height    string `json:"media_h"`
		} `json:"media"`
	}
	var resp map[string]json.RawMessage
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}
	// no results: {"error": "No results found."}
	if _, ok := resp["error"]; ok {
		return nil, nil
	}
	var group struct {
		Posts []post `json:"posts"`
	}
	if err := json.Unmarshal(resp["0"], &group); err != nil {
		return nil, ErrMalformedResponse
	}

	posts := make([]socialPost, 0, len(group.Posts))
	for _, p := range group.Posts {
		if p.Num == "" || p.Board.Shortname == "" {
			continue
		}
		sp := socialPost{
			Title:       strings.TrimSpace(p.Title),
			URL:         fmt.Sprintf("%s/%s/post/%s/", f.base, p.Board.Shortname, p.Num),
			Description: truncate(p.Comment, 300),
			Author:      "/" + p.Board.Shortname + "/ · " + p.Name,
		}
		if p.Timestamp > 0 {
			sp.Published = time.Unix(p.Timestamp, 0).UTC()
		}
		if p.Media != nil && p.Media.MediaLink != "" {
			sp.ImageURL, sp.Thumbnail = p.Media.MediaLink, p.Media.ThumbLink
			sp.Width, _ = strconv.Atoi(p.Media.Width)
			sp.Height, _ = strconv.Atoi(p.Media.Height)
			if sp.Title == "" && sp.Description == "" {
				sp.Title = p.Media.Filename
			}
		}
		posts = append(posts, sp)
	}
	return posts, nil
}
