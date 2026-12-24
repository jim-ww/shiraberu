package shiraberu

import (
	"net/url"
	"path"
	"strings"
)

// WithDomainRules drops results from domains matching a block pattern and moves
// results from domains matching a boost pattern to the top, keeping their order.
// A pattern matches a host, without "www.", or any of its parent domains, and "*"
// matches any characters: "pinterest.*" matches www.pinterest.co.uk, and
// "quora.com" matches es.quora.com. See ValidDomainPattern.
func WithDomainRules(block, boost []string) Option {
	return func(sr SearchRequest) SearchRequest {
		sr.block = lower(block)
		sr.boost = lower(boost)
		return sr
	}
}

// ValidDomainPattern reports whether p is a well-formed domain pattern.
func ValidDomainPattern(p string) bool {
	_, err := path.Match(p, "")
	return err == nil && p != "" && !strings.Contains(p, "/")
}

// matchDomain reports whether the host of rawURL matches any of patterns.
func matchDomain(patterns []string, rawURL string) bool {
	if len(patterns) == 0 {
		return false
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" {
		return false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	for {
		for _, p := range patterns {
			if ok, _ := path.Match(p, host); ok {
				return true
			}
		}
		_, parent, found := strings.Cut(host, ".")
		if !found {
			return false
		}
		host = parent
	}
}

func lower(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = strings.ToLower(strings.TrimSpace(s))
	}
	return out
}
