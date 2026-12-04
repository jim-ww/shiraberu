package providers

import "testing"

func TestFormatDuration(t *testing.T) {
	tests := map[int]string{0: "", 5: "0:05", 253: "4:13", 3723: "1:02:03"}
	for in, want := range tests {
		if got := FormatDuration(in); got != want {
			t.Errorf("FormatDuration(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestSupporting(t *testing.T) {
	for _, name := range Supporting(CategoryWeb) {
		if name == "sepiasearch" {
			t.Fatal("sepiasearch listed as web provider")
		}
	}
}
