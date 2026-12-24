package providers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

var (
	// bot protection
	ErrCaptcha = fmt.Errorf("captcha detected")
	// http 403, 429 errors
	ErrRequestBlocked = fmt.Errorf("request blocked")
	// invalid format
	ErrMalformedResponse = fmt.Errorf("malformed response")
	// API errors, etc
	ErrBadResponse = fmt.Errorf("bad response")
)

type SearchResult struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Page        int    `json:"page"`
	Position    int    `json:"position"`
	Provider    string `json:"provider"`
	// other providers that returned the same result
	AlsoFrom []string `json:"also_from,omitempty"`
	// from a domain boosted by the user
	Boosted bool `json:"boosted,omitempty"`

	// image and video results
	Thumbnail string `json:"thumbnail,omitempty"`
	// image results: URL is the page the image is on
	ImageURL string `json:"image_url,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
	// video results
	Duration  string    `json:"duration,omitempty"` // e.g. "4:13" or "1:02:03"
	Author    string    `json:"author,omitempty"`
	Published time.Time `json:"published,omitzero"`
}

type Category string

const (
	CategoryWeb    Category = "web"
	CategoryImages Category = "images"
	CategoryVideos Category = "videos"
)

type SearchFunc func(ctx context.Context, query string, page int) ([]SearchResult, error)

type HttpProvider interface {
	Do(ctx context.Context, method, url string, header http.Header, reqBody io.Reader) ([]byte, error)
}

// SearchProvider performs web search.
type SearchProvider interface {
	Name() string
	Search(ctx context.Context, query string, page int) ([]SearchResult, error)
}

// NoWebSearch is implemented by providers that only support image or video
// search. Their Search method is never called.
type NoWebSearch interface {
	NoWebSearch()
}

// ImageSearcher is implemented by providers that support image search.
type ImageSearcher interface {
	SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error)
}

// VideoSearcher is implemented by providers that support video search.
type VideoSearcher interface {
	SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error)
}

// SearchFuncFor returns the provider's search function for the category,
// or false if the provider doesn't support it.
func SearchFuncFor(p SearchProvider, c Category) (SearchFunc, bool) {
	switch c {
	case "", CategoryWeb:
		if _, ok := p.(NoWebSearch); !ok {
			return p.Search, true
		}
	case CategoryImages:
		if s, ok := p.(ImageSearcher); ok {
			return s.SearchImages, true
		}
	case CategoryVideos:
		if s, ok := p.(VideoSearcher); ok {
			return s.SearchVideos, true
		}
	}
	return nil, false
}

// FormatDuration formats seconds as "m:ss" or "h:mm:ss".
func FormatDuration(seconds int) string {
	if seconds <= 0 {
		return ""
	}
	h, m, s := seconds/3600, seconds/60%60, seconds%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

type Cache interface {
	Get(key string) (value []byte, exists bool)
	Set(key string, value []byte)
	Close() error
}
