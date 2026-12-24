package providers

import (
	"reflect"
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
	if !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results[0], want)
	}
}

func TestBingParseVideoResults(t *testing.T) {
	const page = `<div class="mc_vtvc" mmeta="{&quot;murl&quot;:&quot;https://www.youtube.com/watch?v=AbC&quot;,&quot;pgurl&quot;:&quot;https://www.youtube.com/watch?v=AbC&quot;,&quot;turl&quot;:&quot;https://ts.bing.net/small&quot;}">
<a class="mc_vtvc_link"><div class="mc_vtvc_th"><img data-src-hq="https://th.bing.com/big"></div>
<div class="mc_bc_rc items">30:52</div>
<div class="mc_vtvc_title" title="Funny Cats"><strong>Funny Cats</strong></div>
<div class="mc_vtvc_meta_row"><span class="meta_vc_content">248.7K views</span><span class="meta_pd_content">2 months ago</span></div>
<div class="mc_vtvc_meta_row"><span>YouTube</span><span class="mc_vtvc_meta_row_channel">Cat Channel</span></div></a></div>
<div class="mc_vtvc" mmeta="{}"></div>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	results := NewBing(nil).parseVideoResults(doc, 1)
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	want := SearchResult{
		Title:       "Funny Cats",
		URL:         "https://www.youtube.com/watch?v=AbC",
		Description: "248.7K views · 2 months ago",
		Thumbnail:   "https://th.bing.com/big",
		Duration:    "30:52",
		Author:      "Cat Channel",
		Page:        1,
		Provider:    "bing",
	}
	if !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results[0], want)
	}
}

func TestBingImageTitleFallback(t *testing.T) {
	const page = `<a class="iusc" m="{&quot;purl&quot;:&quot;https://example.com/p&quot;,&quot;murl&quot;:&quot;https://example.com/img/Funny-Cat-Memes-6.png?x=1&quot;,&quot;t&quot;:&quot;&quot;}"></a>`
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	results := NewBing(nil).parseImageResults(doc, 0)
	if len(results) != 1 || results[0].Title != "Funny-Cat-Memes-6" {
		t.Fatalf("got %+v, want title from file name", results)
	}
}
