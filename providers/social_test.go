package providers

import "testing"

func TestSocialResults(t *testing.T) {
	posts := []socialPost{
		{URL: "https://x/1", Description: "just text"},
		{URL: "https://x/2", Title: "pic", ImageURL: "https://x/2.jpg", Width: 10},
		{URL: "https://x/3", Title: "vid", IsVideo: true, Thumbnail: "https://x/3.jpg", Duration: "0:10"},
		{Title: "no url"},
	}

	web := socialResults(posts, CategoryWeb, "p", 1)
	if len(web) != 3 || web[0].Title != "just text" || web[1].ImageURL != "" || web[2].Page != 1 {
		t.Fatalf("web: %+v", web)
	}
	images := socialResults(posts, CategoryImages, "p", 0)
	if len(images) != 1 || images[0].ImageURL != "https://x/2.jpg" || images[0].Width != 10 {
		t.Fatalf("images: %+v", images)
	}
	videos := socialResults(posts, CategoryVideos, "p", 0)
	if len(videos) != 1 || videos[0].Duration != "0:10" || videos[0].Position != 0 {
		t.Fatalf("videos: %+v", videos)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		in   string
		n    int
		want string
	}{
		{"short", 10, "short"},
		{"  spaces \n collapse ", 20, "spaces collapse"},
		{"one two three four", 12, "one two…"},
		{"ねこねこねこ", 3, "ねこね…"},
	}
	for _, tt := range tests {
		if got := truncate(tt.in, tt.n); got != tt.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.in, tt.n, got, tt.want)
		}
	}
}

func TestHTMLText(t *testing.T) {
	tests := map[string]string{
		"<p>one</p><p>two</p>":     "one two",
		"a<br>b<br/>c<BR />d":      "a b c d",
		"<i>Felis</i> catus":       "Felis catus",
		"Cats &amp; dogs":          "Cats & dogs",
		"<ul><li>x</li><li>y</li>": "x y",
	}
	for in, want := range tests {
		if got := htmlText(in); got != want {
			t.Errorf("htmlText(%q) = %q, want %q", in, got, want)
		}
	}
}
