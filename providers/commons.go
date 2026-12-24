package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

func init() {
	register(NewCommons(NewHTTPClient()))
}

const commonsPerPage = 30

// Commons searches Wikimedia Commons.
type Commons struct {
	client HttpProvider
}

func NewCommons(client HttpProvider) *Commons {
	return &Commons{client: client}
}

func (*Commons) Name() string { return "commons" }

func (*Commons) NoWebSearch() {}

func (c *Commons) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (c *Commons) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return c.search(ctx, query+" filetype:bitmap|drawing", page, false)
}

func (c *Commons) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return c.search(ctx, query+" filetype:video", page, true)
}

func (*Commons) FiltersTime(c Category, t TimeRange) bool {
	return (c == CategoryImages || c == CategoryVideos) && t != AnyTime
}

// commonsSearch adds a filter on the upload date of files to query.
func commonsSearch(query string, t TimeRange, now time.Time) string {
	if since := timeRangeStart(t, now); !since.IsZero() {
		days := int(math.Round(now.Sub(since).Hours() / 24))
		query += fmt.Sprintf(" creationdate:>=now-%dd", days)
	}
	return query
}

func (c *Commons) search(ctx context.Context, query string, page int, video bool) ([]SearchResult, error) {
	query = commonsSearch(query, FiltersFrom(ctx).Time, time.Now())
	q := url.Values{}
	q.Set("action", "query")
	q.Set("format", "json")
	q.Set("formatversion", "2")
	q.Set("generator", "search")
	q.Set("gsrsearch", query)
	q.Set("gsrnamespace", "6")
	q.Set("gsrlimit", strconv.Itoa(commonsPerPage))
	q.Set("gsroffset", strconv.Itoa(page*commonsPerPage))
	q.Set("prop", "imageinfo")
	q.Set("iiprop", "url|size|extmetadata")
	q.Set("iiurlwidth", "320")
	q.Set("iiextmetadatafilter", "ImageDescription|Artist|DateTimeOriginal")

	header := http.Header{}
	header.Set("User-Agent", "shiraberu/1.0 (https://github.com/jim-ww/shiraberu)")

	body, err := c.client.Do(ctx, http.MethodGet, "https://commons.wikimedia.org/w/api.php?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	return c.parseResponse(body, page, video)
}

type commonsPage struct {
	Title     string `json:"title"`
	Index     int    `json:"index"`
	ImageInfo []struct {
		URL         string          `json:"url"`
		DescURL     string          `json:"descriptionurl"`
		ThumbURL    string          `json:"thumburl"`
		Width       int             `json:"width"`
		Height      int             `json:"height"`
		Duration    float64         `json:"duration"`
		ExtMetadata commonsMetadata `json:"extmetadata"`
	} `json:"imageinfo"`
}

// commonsMetadata maps metadata names to values. The API sends an empty
// list instead of an empty object when a file has no metadata.
type commonsMetadata map[string]struct {
	Value string `json:"value"`
}

func (m *commonsMetadata) UnmarshalJSON(data []byte) error {
	if string(data) == "[]" {
		*m = nil
		return nil
	}
	type plain commonsMetadata
	return json.Unmarshal(data, (*plain)(m))
}

func (c *Commons) parseResponse(body []byte, page int, video bool) ([]SearchResult, error) {
	var resp struct {
		Query struct {
			Pages []commonsPage `json:"pages"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}

	pages := resp.Query.Pages
	slices.SortFunc(pages, func(a, b commonsPage) int { return a.Index - b.Index })

	var results []SearchResult
	for _, p := range pages {
		if len(p.ImageInfo) == 0 {
			continue
		}
		info := p.ImageInfo[0]
		title := strings.TrimPrefix(p.Title, "File:")
		title = strings.TrimSuffix(title, path.Ext(title))

		result := SearchResult{
			Title:       title,
			URL:         info.DescURL,
			Description: htmlText(info.ExtMetadata["ImageDescription"].Value),
			Thumbnail:   stripTracking(info.ThumbURL),
			Author:      htmlText(info.ExtMetadata["Artist"].Value),
			Page:        page,
			Position:    len(results),
			Provider:    c.Name(),
		}
		if date := info.ExtMetadata["DateTimeOriginal"].Value; len(date) >= 10 {
			result.Published, _ = time.Parse(time.DateOnly, date[:10])
		}
		if video {
			result.Duration = FormatDuration(int(math.Round(info.Duration)))
		} else {
			result.ImageURL = stripTracking(info.URL)
			result.Width = info.Width
			result.Height = info.Height
		}
		results = append(results, result)
	}
	return results, nil
}
