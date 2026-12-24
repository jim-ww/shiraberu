package providers

import "testing"

func TestParseRegion(t *testing.T) {
	for in, want := range map[string]string{"": "", "en-us": "en-US", "de_DE": "de-DE", "EN-gb": "en-GB"} {
		if got, err := ParseRegion(in); err != nil || got != want {
			t.Errorf("ParseRegion(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"en", "english", "en-USA", "e1-US"} {
		if _, err := ParseRegion(in); err == nil {
			t.Errorf("ParseRegion(%q): want error", in)
		}
	}
	f := Filters{Region: "pt-BR"}
	if f.Lang() != "pt" || f.Country() != "br" {
		t.Errorf("Lang, Country = %q, %q", f.Lang(), f.Country())
	}
}
