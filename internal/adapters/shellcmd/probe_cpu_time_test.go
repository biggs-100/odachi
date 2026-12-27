//go:build !windows

package shellcmd

import "testing"

func TestParseCPUTimeReadsWholeAndFractionalSeconds(t *testing.T) {
	for _, tc := range []struct {
		text string
		want uint64
	}{
		{"00:00", 0},
		{"0:01", 10_000_000},
		{"00:00.50", 5_000_000},
		{"0:01.25", 12_500_000},
		{"1:02:03", (3600 + 120 + 3) * 10_000_000},
		{"2-01:02:03.5", (2*86400+3600+120+3)*10_000_000 + 5_000_000},
	} {
		if got := parseCPUTime(tc.text); got != tc.want {
			t.Errorf("parseCPUTime(%q) = %d, want %d", tc.text, got, tc.want)
		}
	}
}
