package shiraberu

import "testing"

func TestDefaultNormalizeURL(t *testing.T) {
	tests := []struct{ in, want string }{
		{"https://example.com", "https://example.com"},
		{"https://example.com/", "https://example.com/"},
		{"https://example.com/index.html", "https://example.com/"},
		{"https://example.com/a/", "https://example.com/a"},
		{"https://example.com/a#frag", "https://example.com/a"},
		{"HTTPS://Example.COM/Watch?v=AbC", "https://example.com/Watch?v=AbC"},
	}
	for _, tt := range tests {
		if got := defaultNormalizeURL(tt.in); got != tt.want {
			t.Errorf("defaultNormalizeURL(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
