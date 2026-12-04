package providers

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func init() {
	register(NewDeviantArt(NewHTTPClient()))
}

const deviantArtPerPage = 60

// DeviantArt searches artwork on DeviantArt via its RSS feed.
type DeviantArt struct {
	client HttpProvider
}

func NewDeviantArt(client HttpProvider) *DeviantArt {
	return &DeviantArt{client: client}
}

func (*DeviantArt) Name() string { return "deviantart" }

func (*DeviantArt) NoWebSearch() {}

func (d *DeviantArt) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (d *DeviantArt) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	q := url.Values{}
	q.Set("type", "deviation")
	q.Set("q", query)
	if page > 0 {
		q.Set("offset", strconv.Itoa(page*deviantArtPerPage))
	}

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	body, err := d.client.Do(ctx, http.MethodGet, "https://backend.deviantart.com/rss.xml?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	return d.parseFeed(body, page)
}

func (d *DeviantArt) parseFeed(body []byte, page int) ([]SearchResult, error) {
	type mediaImage struct {
		URL    string `xml:"url,attr"`
		Width  int    `xml:"width,attr"`
		Height int    `xml:"height,attr"`
	}
	var feed struct {
		Items []struct {
			Title       string       `xml:"title"`
			Link        string       `xml:"link"`
			PubDate     string       `xml:"pubDate"`
			Credits     []string     `xml:"http://search.yahoo.com/mrss/ credit"`
			Description string       `xml:"http://search.yahoo.com/mrss/ description"`
			Content     mediaImage   `xml:"http://search.yahoo.com/mrss/ content"`
			Thumbnails  []mediaImage `xml:"http://search.yahoo.com/mrss/ thumbnail"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, ErrMalformedResponse
	}

	var results []SearchResult
	for _, item := range feed.Items {
		if item.Link == "" || item.Content.URL == "" {
			continue
		}
		var thumbnail string
		for _, t := range item.Thumbnails {
			thumbnail = t.URL
			if t.Width >= 300 {
				break
			}
		}
		var author string
		if len(item.Credits) > 0 {
			author = item.Credits[0]
		}
		published, _ := time.Parse(time.RFC1123, item.PubDate)
		results = append(results, SearchResult{
			Title:       strings.TrimSpace(item.Title),
			URL:         item.Link,
			Description: truncate(htmlText(item.Description), 300),
			ImageURL:    item.Content.URL,
			Thumbnail:   thumbnail,
			Width:       item.Content.Width,
			Height:      item.Content.Height,
			Author:      author,
			Published:   published,
			Page:        page,
			Position:    len(results),
			Provider:    d.Name(),
		})
	}
	return results, nil
}
