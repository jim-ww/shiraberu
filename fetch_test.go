package shiraberu

import (
	"strings"
	"testing"
)

func TestMainContent(t *testing.T) {
	tests := []struct {
		name, page string
		want, drop []string
	}{
		{
			name: "main element",
			page: `<body><nav>menu</nav><main><header>title</header><p>text</p><aside>side</aside></main><footer>foot</footer></body>`,
			want: []string{"title", "text"},
			drop: []string{"menu", "side", "foot"},
		},
		{
			name: "link lists and hidden elements",
			page: `<main><p>text</p><ul>` + strings.Repeat(`<li><a href="/x">lang</a></li>`, 10) + `</ul><ul><li><a href="/a">see also</a></li></ul><div hidden>secret</div><button>menu</button></main>`,
			want: []string{"text", "see also"},
			drop: []string{"lang", "secret", "menu"},
		},
		{
			name: "body fallback",
			page: `<body><header>top</header><p>text</p><footer>foot</footer></body>`,
			want: []string{"text"},
			drop: []string{"top", "foot"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := mainContent([]byte(tt.page))
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in %q", w, got)
				}
			}
			for _, d := range tt.drop {
				if strings.Contains(got, d) {
					t.Errorf("unexpected %q in %q", d, got)
				}
			}
		})
	}
}
