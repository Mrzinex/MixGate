package api

import "testing"

func TestParseProcStatmRSS(t *testing.T) {
	cases := []struct {
		name     string
		raw      string
		pageSize int
		want     int64
		wantOK   bool
	}{
		{
			name:     "valid linux statm 4k pages",
			raw:      "345678 19200 8421 120 0 24500 0\n",
			pageSize: 4096,
			want:     19200 * 4096,
			wantOK:   true,
		},
		{
			name:     "valid arm64 64k pages",
			raw:      "10000 1250 400 10 0 900 0",
			pageSize: 65536,
			want:     1250 * 65536,
			wantOK:   true,
		},
		{
			name:     "empty input",
			raw:      "",
			pageSize: 4096,
			want:     0,
			wantOK:   false,
		},
		{
			name:     "single field",
			raw:      "345678\n",
			pageSize: 4096,
			want:     0,
			wantOK:   false,
		},
		{
			name:     "non-numeric rss",
			raw:      "345678 abc 8421",
			pageSize: 4096,
			want:     0,
			wantOK:   false,
		},
		{
			name:     "zero rss pages",
			raw:      "345678 0 8421",
			pageSize: 4096,
			want:     0,
			wantOK:   false,
		},
		{
			name:     "negative rss pages",
			raw:      "345678 -5 8421",
			pageSize: 4096,
			want:     0,
			wantOK:   false,
		},
		{
			name:     "invalid page size",
			raw:      "345678 19200 8421",
			pageSize: 0,
			want:     0,
			wantOK:   false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseProcStatmRSS(tc.raw, tc.pageSize)
			if ok != tc.wantOK {
				t.Fatalf("parseProcStatmRSS(%q, %d) ok = %v, want %v", tc.raw, tc.pageSize, ok, tc.wantOK)
			}
			if got != tc.want {
				t.Fatalf("parseProcStatmRSS(%q, %d) = %d, want %d", tc.raw, tc.pageSize, got, tc.want)
			}
		})
	}
}

func TestReadProcessRSSBytes(t *testing.T) {
	rss := readProcessRSSBytes()
	if rss <= 0 {
		t.Fatalf("readProcessRSSBytes() = %d, want > 0", rss)
	}
}
