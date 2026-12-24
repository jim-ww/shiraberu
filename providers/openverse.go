package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func init() {
	register(NewOpenverse(NewHTTPClient()))
}

// anonymous requests are limited to 20 results per page and a few pages
const openversePerPage = 20

// Openverse searches openly licensed images from Openverse.
type Openverse struct {
	client HttpProvider
}

func NewOpenverse(client HttpProvider) *Openverse {
	return &Openverse{client: client}
}

func (*Openverse) Name() string { return "openverse" }

func (*Openverse) NoWebSearch() {}

func (o *Openverse) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	return nil, nil
}

func (o *Openverse) SearchImages(ctx context.Context, query string, page int) ([]SearchResult, error) {
	q := url.Values{}
	q.Set("q", query)
	q.Set("page", strconv.Itoa(page+1))
	q.Set("page_size", strconv.Itoa(openversePerPage))
	q.Set("mature", openverseMature(FiltersFrom(ctx).Safe))

	header := http.Header{}
	header.Set("User-Agent", "shiraberu/1.0 (https://github.com/jim-ww/shiraberu)")

	body, err := o.client.Do(ctx, http.MethodGet, "https://api.openverse.org/v1/images/?"+q.Encode(), header, nil)
	if err != nil {
		return nil, fmt.Errorf("request do: %w", err)
	}
	return o.parseResponse(body, page)
}

// openverseMature reports whether to include sensitive results; they are
// included unless safe search is on.
func openverseMature(s SafeSearch) string {
	if s == SafeModerate || s == SafeStrict {
		return "false"
	}
	return "true"
}

func (o *Openverse) parseResponse(body []byte, page int) ([]SearchResult, error) {
	var resp struct {
		Results *[]struct {
			Title          string `json:"title"`
			LandingURL     string `json:"foreign_landing_url"`
			URL            string `json:"url"`
			Thumbnail      string `json:"thumbnail"`
			Creator        string `json:"creator"`
			License        string `json:"license"`
			LicenseVersion string `json:"license_version"`
			Source         string `json:"source"`
			Width          int    `json:"width"`
			Height         int    `json:"height"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, ErrMalformedResponse
	}
	// past the last page available to anonymous clients
	if resp.Results == nil {
		return nil, nil
	}

	var results []SearchResult
	for _, r := range *resp.Results {
		if r.URL == "" {
			continue
		}
		pageURL := r.LandingURL
		if pageURL == "" {
			pageURL = r.URL
		}
		license := strings.TrimSpace("CC " + strings.ToUpper(r.License) + " " + r.LicenseVersion)
		if r.License == "pdm" || r.License == "cc0" {
			license = strings.ToUpper(r.License)
		}
		results = append(results, SearchResult{
			Title:       strings.TrimSpace(r.Title),
			URL:         pageURL,
			Description: license + " · " + r.Source,
			ImageURL:    r.URL,
			Thumbnail:   r.Thumbnail,
			Width:       r.Width,
			Height:      r.Height,
			Author:      r.Creator,
			Page:        page,
			Position:    len(results),
			Provider:    o.Name(),
		})
	}
	return results, nil
}
