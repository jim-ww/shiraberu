package providers

import "testing"

func TestDeviantArtParseFeed(t *testing.T) {
	body := []byte(`<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/"><channel>
<item>
	<title>comm</title>
	<link>https://www.deviantart.com/graypillow/art/comm-1409101670</link>
	<pubDate>Wed, 11 Nov 2026 18:31:40 PST</pubDate>
	<media:credit role="author" scheme="urn:ebu">GrayPillow</media:credit>
	<media:credit role="author" scheme="urn:ebu">https://a.deviantart.net/avatars/g/r/graypillow.jpg</media:credit>
	<media:description type="html">&lt;p&gt;A cat&lt;/p&gt;</media:description>
	<media:thumbnail url="https://img/150.jpg" height="150" width="144"/>
	<media:thumbnail url="https://img/300.jpg" height="312" width="300"/>
	<media:thumbnail url="https://img/600.jpg" height="624" width="600"/>
	<media:content url="https://img/full.jpg" height="912" width="877" medium="image"/>
</item>
<item><title>literature, no image</title><link>https://www.deviantart.com/x/art/2</link></item>
</channel></rss>`)
	results, err := NewDeviantArt(nil).parseFeed(body, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	r := results[0]
	if r.Title != "comm" || r.URL != "https://www.deviantart.com/graypillow/art/comm-1409101670" || r.ImageURL != "https://img/full.jpg" ||
		r.Thumbnail != "https://img/300.jpg" || r.Width != 877 || r.Height != 912 || r.Author != "GrayPillow" ||
		r.Description != "A cat" || r.Published.IsZero() || r.Page != 1 || r.Provider != "deviantart" {
		t.Fatalf("unexpected result %+v", r)
	}
}
