package providers

import (
	"strings"
	"time"
	"unicode/utf8"
)

// socialPost is a post from a user content platform. Posts are returned as
// web results, and as image or video results when they carry media.
type socialPost struct {
	Title       string
	URL         string
	Description string
	Author      string
	Published   time.Time

	ImageURL  string
	Thumbnail string
	Width     int
	Height    int
	IsVideo   bool
	Duration  string
}

// socialResults converts posts to results for the category.
func socialResults(posts []socialPost, c Category, provider string, page int) []SearchResult {
	var results []SearchResult
	for _, p := range posts {
		if p.URL == "" {
			continue
		}
		r := SearchResult{
			Title:       p.Title,
			URL:         p.URL,
			Description: p.Description,
			Author:      p.Author,
			Published:   p.Published,
			Page:        page,
			Position:    len(results),
			Provider:    provider,
		}
		switch c {
		case CategoryImages:
			if p.IsVideo || (p.ImageURL == "" && p.Thumbnail == "") {
				continue
			}
			r.ImageURL, r.Thumbnail, r.Width, r.Height = p.ImageURL, p.Thumbnail, p.Width, p.Height
		case CategoryVideos:
			if !p.IsVideo {
				continue
			}
			r.Thumbnail, r.Duration = p.Thumbnail, p.Duration
		}
		if r.Title == "" {
			r.Title = truncate(r.Description, 100)
		}
		if r.Title == "" {
			r.Title = r.URL
		}
		results = append(results, r)
	}
	return results
}

// truncate shortens s to at most n runes, cutting at a word boundary.
func truncate(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	cut := string([]rune(s)[:n])
	if i := strings.LastIndexByte(cut, ' '); i > n/2 {
		cut = cut[:i]
	}
	return cut + "…"
}
