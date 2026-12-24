package providers

import (
	"context"
	"fmt"
	"strings"
)

// Filters narrow a search. Providers apply those they support; the zero value
// applies none.
type Filters struct {
	Time TimeRange
	Safe SafeSearch
	// Region as language-COUNTRY, e.g. "en-US" or "de-DE". Empty for no region.
	Region string
}

// TimeRange limits results to those published recently.
type TimeRange string

const (
	AnyTime   TimeRange = ""
	PastDay   TimeRange = "day"
	PastWeek  TimeRange = "week"
	PastMonth TimeRange = "month"
	PastYear  TimeRange = "year"
)

// SafeSearch sets filtering of adult content.
type SafeSearch string

const (
	SafeDefault  SafeSearch = "" // provider's default
	SafeOff      SafeSearch = "off"
	SafeModerate SafeSearch = "moderate"
	SafeStrict   SafeSearch = "strict"
)

// ParseTimeRange parses "", "day", "week", "month" or "year".
func ParseTimeRange(s string) (TimeRange, error) {
	switch t := TimeRange(s); t {
	case AnyTime, PastDay, PastWeek, PastMonth, PastYear:
		return t, nil
	}
	return "", fmt.Errorf("unknown time range: %s", s)
}

// ParseSafeSearch parses "", "off", "moderate" or "strict".
func ParseSafeSearch(s string) (SafeSearch, error) {
	switch v := SafeSearch(s); v {
	case SafeDefault, SafeOff, SafeModerate, SafeStrict:
		return v, nil
	}
	return "", fmt.Errorf("unknown safe search level: %s", s)
}

// ParseRegion normalizes a region such as "en-us" or "en_US" to "en-US".
func ParseRegion(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	lang, country, ok := strings.Cut(strings.ReplaceAll(s, "_", "-"), "-")
	if !ok || len(lang) != 2 || len(country) != 2 || !isLetters(lang+country) {
		return "", fmt.Errorf("region must be language-COUNTRY, e.g. en-US: %s", s)
	}
	return strings.ToLower(lang) + "-" + strings.ToUpper(country), nil
}

func isLetters(s string) bool {
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return false
		}
	}
	return true
}

// Lang returns the language of the region, e.g. "en", or "".
func (f Filters) Lang() string {
	lang, _, _ := strings.Cut(f.Region, "-")
	return lang
}

// Country returns the country of the region in lower case, e.g. "us", or "".
func (f Filters) Country() string {
	_, country, _ := strings.Cut(f.Region, "-")
	return strings.ToLower(country)
}

type filtersKey struct{}

// WithFilters returns a context carrying f for providers to apply.
func WithFilters(ctx context.Context, f Filters) context.Context {
	return context.WithValue(ctx, filtersKey{}, f)
}

// FiltersFrom returns the filters carried by ctx.
func FiltersFrom(ctx context.Context) Filters {
	f, _ := ctx.Value(filtersKey{}).(Filters)
	return f
}

// TimeFilterer is implemented by providers that can apply Filters.Time.
type TimeFilterer interface {
	// FiltersTime reports whether searches in c are limited to results from t.
	FiltersTime(c Category, t TimeRange) bool
}

// FiltersTime reports whether p limits searches in c to results from t.
func FiltersTime(p SearchProvider, c Category, t TimeRange) bool {
	tf, ok := p.(TimeFilterer)
	return ok && tf.FiltersTime(c, t)
}
