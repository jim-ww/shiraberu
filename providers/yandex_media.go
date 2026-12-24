package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func (y *yandex) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	body, err := y.fetchMedia(ctx, "images", query, page)
	if err != nil {
		return nil, err
	}
	return y.parseImages(body, page)
}

func (y *yandex) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	body, err := y.fetchMedia(ctx, "video", query, page)
	if err != nil {
		return nil, err
	}
	return y.parseVideos(body, page)
}

func (y *yandex) fetchMedia(ctx context.Context, kind, query string, page int) ([]byte, error) {
	q := url.Values{}
	q.Set("text", query)
	if page > 0 {
		q.Set("p", strconv.Itoa(page))
	}
	// adult results are shown with blurred thumbnails by default
	if FiltersFrom(ctx).Safe == SafeStrict {
		q.Set("family", "yes")
	}

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	header.Set("Accept", "text/html")
	header.Set("Accept-Language", "en-US,en;q=0.9")

	body, err := y.client.Do(ctx, http.MethodGet, "https://yandex.com/"+kind+"/search?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	if bytes.Contains(body, []byte("showcaptcha")) || bytes.Contains(body, []byte("SmartCaptcha")) {
		return nil, ErrCaptcha
	}
	return body, nil
}

func (y *yandex) parseImages(body []byte, page int) ([]SearchResult, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, ErrMalformedResponse
	}
	state, ok := doc.Find(`[id^="ImagesApp-"][data-state]`).First().Attr("data-state")
	if !ok {
		return nil, ErrMalformedResponse
	}

	type entity struct {
		Image      string `json:"image"`
		Alt        string `json:"alt"`
		OrigURL    string `json:"origUrl"`
		OrigWidth  int    `json:"origWidth"`
		OrigHeight int    `json:"origHeight"`
		Snippet    struct {
			Title string `json:"title"`
			URL   string `json:"url"`
		} `json:"snippet"`
	}
	var data struct {
		InitialState struct {
			SerpList struct {
				Items struct {
					Keys     []string          `json:"keys"`
					Entities map[string]entity `json:"entities"`
				} `json:"items"`
			} `json:"serpList"`
		} `json:"initialState"`
	}
	if err := json.Unmarshal([]byte(state), &data); err != nil {
		return nil, ErrMalformedResponse
	}

	items := data.InitialState.SerpList.Items
	var results []SearchResult
	for _, key := range items.Keys {
		e, ok := items.Entities[key]
		if !ok || e.OrigURL == "" {
			continue
		}
		title := strings.TrimSpace(e.Snippet.Title)
		if title == "" {
			title = strings.TrimSpace(e.Alt)
		}
		pageURL := e.Snippet.URL
		if pageURL == "" {
			pageURL = e.OrigURL
		}
		results = append(results, SearchResult{
			Title:     title,
			URL:       pageURL,
			ImageURL:  e.OrigURL,
			Thumbnail: absoluteURL(e.Image),
			Width:     e.OrigWidth,
			Height:    e.OrigHeight,
			Page:      page,
			Position:  len(results),
			Provider:  y.Name(),
		})
	}
	return results, nil
}

func (y *yandex) parseVideos(body []byte, page int) ([]SearchResult, error) {
	const marker = `<noframes id="UniAppVideo-PreloadedState"`
	start := bytes.Index(body, []byte(marker))
	if start < 0 {
		return nil, ErrMalformedResponse
	}
	start += bytes.IndexByte(body[start:], '>') + 1
	end := bytes.Index(body[start:], []byte("</noframes>"))
	if end < 0 {
		return nil, ErrMalformedResponse
	}

	type clip struct {
		CleanTitle   string `json:"cleanTitle"`
		ParentClipID string `json:"parentClipId"`
		ModifyTime   int64  `json:"modifyTime"`
		Description  string `json:"description"`
		Duration     struct {
			Value int `json:"value"`
		} `json:"duration"`
		Host struct {
			Href       string `json:"href"`
			SecondPart struct {
				Name string `json:"name"`
			} `json:"secondPart"`
		} `json:"host"`
		Preview struct {
			PosterSrc string `json:"posterSrc"`
		} `json:"preview"`
	}
	var data struct {
		Clips struct {
			Items map[string]clip `json:"items"`
			Dups  map[string]clip `json:"dups"`
		} `json:"clips"`
		Pages struct {
			Search struct {
				SerpItems []struct {
					Type  string `json:"type"`
					Props struct {
						VideoID string `json:"videoId"`
					} `json:"props"`
				} `json:"serpItems"`
			} `json:"search"`
		} `json:"pages"`
	}
	if err := json.Unmarshal(body[start:start+end], &data); err != nil {
		return nil, ErrMalformedResponse
	}

	var results []SearchResult
	for _, item := range data.Pages.Search.SerpItems {
		if item.Type != "videoSnippet" {
			continue
		}
		v, ok := data.Clips.Dups[item.Props.VideoID]
		if !ok || v.Host.Href == "" {
			continue
		}
		// description and poster are stored on the parent clip
		parent := data.Clips.Items[v.ParentClipID]
		result := SearchResult{
			Title:       strings.TrimSpace(v.CleanTitle),
			URL:         v.Host.Href,
			Description: strings.TrimSpace(parent.Description),
			Thumbnail:   absoluteURL(parent.Preview.PosterSrc),
			Duration:    FormatDuration(v.Duration.Value),
			Author:      v.Host.SecondPart.Name,
			Page:        page,
			Position:    len(results),
			Provider:    y.Name(),
		}
		if v.ModifyTime > 0 {
			result.Published = time.UnixMilli(v.ModifyTime).UTC()
		}
		results = append(results, result)
	}
	return results, nil
}

// absoluteURL adds https: to protocol-relative URLs.
func absoluteURL(u string) string {
	if strings.HasPrefix(u, "//") {
		return "https:" + u
	}
	return u
}
