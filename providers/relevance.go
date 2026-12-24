package providers

import (
	"fmt"
	"strings"
	"unicode"
)

// ErrUnrelatedResults is returned when a provider's results don't match the
// query, as Bing serves to clients it takes for bots.
var ErrUnrelatedResults = fmt.Errorf("%w: results unrelated to query", ErrBadResponse)

// relatedToQuery reports whether at least a third of results contain a word
// of query in their title, description or URL. It's true if query has no
// words or there are no results.
func relatedToQuery(query string, results []SearchResult) bool {
	words := strings.FieldsFunc(strings.ToLower(query), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) == 0 || len(results) == 0 {
		return true
	}
	related := 0
	for _, r := range results {
		text := strings.ToLower(r.Title + " " + r.Description + " " + r.URL)
		for _, w := range words {
			if strings.Contains(text, w) {
				related++
				break
			}
		}
	}
	return related*3 >= len(results)
}
