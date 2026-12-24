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
	register(NewArchive(NewHTTPClient()))
}

const archivePerPage = 50

// Archive searches the Internet Archive.
type Archive struct {
	client HttpProvider
}

func NewArchive(client HttpProvider) *Archive {
	return &Archive{client: client}
}

func (*Archive) Name() string { return "archive" }

func (*Archive) NoWebSearch() {}

func (a *Archive) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (a *Archive) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return a.search(ctx, query, "image", page)
}

func (a *Archive) SearchVideos(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return a.search(ctx, query, "movies", page)
}

func (*Archive) FiltersTime(c Category, t TimeRange) bool {
	return (c == CategoryImages || c == CategoryVideos) && t != AnyTime
}

func (a *Archive) search(ctx context.Context, query, mediatype string, page int) ([]SearchResult, error) {
	q := archiveQuery(query, mediatype, page, FiltersFrom(ctx), time.Now())

	header := http.Header{}
	header.Set("User-Agent", "shiraberu/1.0 (https://github.com/jim-ww/shiraberu)")

	body, err := a.client.Do(ctx, http.MethodGet, "https://archive.org/advancedsearch.php?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	return a.parseResponse(body, page)
}

func archiveQuery(query, mediatype string, page int, f Filters, now time.Time) url.Values {
	search := fmt.Sprintf("(%s) AND mediatype:(%s)", query, mediatype)
	// publicdate is when the item was made public on the archive
	if since := timeRangeStart(f.Time, now); !since.IsZero() {
		search += fmt.Sprintf(" AND publicdate:[%s TO null]", since.UTC().Format(time.RFC3339))
	}
	q := url.Values{}
	q.Set("q", search)
	for _, field := range []string{"identifier", "title", "creator", "date", "description", "runtime"} {
		q.Add("fl[]", field)
	}
	q.Set("rows", strconv.Itoa(archivePerPage))
	q.Set("page", strconv.Itoa(page+1))
	q.Set("output", "json")
	return q
}

func (a *Archive) parseResponse(body []byte, page int) ([]SearchResult, error) {
	var resp struct {
		Response struct {
			Docs []struct {
				Identifier  string          `json:"identifier"`
				Title       json.RawMessage `json:"title"`
				Creator     json.RawMessage `json:"creator"`
				Description json.RawMessage `json:"description"`
				Date        string          `json:"date"`
				Runtime     json.RawMessage `json:"runtime"`
			} `json:"docs"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}

	var results []SearchResult
	for _, d := range resp.Response.Docs {
		if d.Identifier == "" {
			continue
		}
		title := firstString(d.Title)
		if title == "" {
			title = d.Identifier
		}
		published, _ := time.Parse(time.RFC3339, d.Date)
		results = append(results, SearchResult{
			Title:       title,
			URL:         "https://archive.org/details/" + d.Identifier,
			Description: htmlText(firstString(d.Description)),
			Thumbnail:   "https://archive.org/services/img/" + d.Identifier,
			Author:      firstString(d.Creator),
			Duration:    parseClockDuration(firstString(d.Runtime)),
			Published:   published,
			Page:        page,
			Position:    len(results),
			Provider:    a.Name(),
		})
	}
	return results, nil
}

// firstString decodes a JSON value that is either a string or a list of strings.
func firstString(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var list []string
	if json.Unmarshal(raw, &list) == nil && len(list) > 0 {
		return strings.TrimSpace(list[0])
	}
	return ""
}

// parseClockDuration normalizes "hh:mm:ss", "mm:ss" or seconds to FormatDuration output.
func parseClockDuration(s string) string {
	if s == "" {
		return ""
	}
	seconds := 0
	for part := range strings.SplitSeq(s, ":") {
		n, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return ""
		}
		seconds = seconds*60 + int(n)
	}
	return FormatDuration(seconds)
}
