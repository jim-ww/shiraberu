package providers

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestBingParseImageResults(t *testing.T) {
	const page = `<ul><li><a class="iusc" m="{&quot;purl&quot;:&quot;https://example.com/page&quot;,&quot;murl&quot;:&quot;https://example.com/Cat.jpg&quot;,&quot;turl&quot;:&quot;https://ts.bing.net/th?id=1&amp;pid=15.1&quot;,&quot;t&quot;:&quot;Cat &amp; kitten&quot;,&quot;desc&quot;:&quot;Cat &amp; kitten&quot;}" href="/images/search?exph=853&amp;expw=1280"></a></li>
<li><a class="iusc" m="broken"></a></li></ul>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	results := NewBing(nil).parseImageResults(doc, 2)
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	want := SearchResult{
		Title:     "Cat & kitten",
		URL:       "https://example.com/page",
		ImageURL:  "https://example.com/Cat.jpg",
		Thumbnail: "https://ts.bing.net/th?id=1&pid=15.1",
		Width:     1280,
		Height:    853,
		Page:      2,
		Provider:  "bing",
	}
	if results[0] != want {
		t.Fatalf("got %+v\nwant %+v", results[0], want)
	}
}
