package providers

import "testing"

func TestRelatedToQuery(t *testing.T) {
	junk := []SearchResult{
		{Title: "Groene truien voor heren", URL: "https://www.zalando.nl/"},
		{Title: "Air Arabia", URL: "https://www.airarabia.com/"},
		{Title: "Download Google Chrome", URL: "https://www.google.com/chrome/"},
	}
	good := append([]SearchResult{{Title: "Go 1.28 Release Notes", URL: "https://go.dev/doc/go1.28"}}, junk[:2]...)
	if relatedToQuery("golang release", junk) {
		t.Error("junk results reported related")
	}
	if !relatedToQuery("golang release", good) {
		t.Error("one related result in three reported unrelated")
	}
	if !relatedToQuery("Katze", []SearchResult{{URL: "https://de.wikipedia.org/wiki/Katze"}}) {
		t.Error("match in URL, case-insensitive")
	}
	if !relatedToQuery("!!", junk) || !relatedToQuery("x", nil) {
		t.Error("no words or no results")
	}
}
