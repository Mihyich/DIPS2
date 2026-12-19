package cars

import (
	"net/url"
	"testing"
)

func TestParsePagination(t *testing.T) {
	tests := []struct {
		name     string
		query    url.Values
		wantPage int
		wantSize int
	}{
		{"defaults", url.Values{}, 1, 10},
		{"explicit values", url.Values{"page": {"2"}, "size": {"25"}}, 2, 25},
		{"zero page is normalized", url.Values{"page": {"0"}}, 1, 10},
		{"negative page is normalized", url.Values{"page": {"-3"}}, 1, 10},
		{"size is capped", url.Values{"size": {"1000"}}, 1, 100},
		{"invalid values are ignored", url.Values{"page": {"abc"}, "size": {"-5"}}, 1, 10},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			page, size := parsePagination(test.query)
			if page != test.wantPage {
				t.Fatalf("page = %d, want %d", page, test.wantPage)
			}
			if size != test.wantSize {
				t.Fatalf("size = %d, want %d", size, test.wantSize)
			}
		})
	}
}
