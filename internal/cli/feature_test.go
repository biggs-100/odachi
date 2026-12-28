package cli

import "testing"

// TestFeatureNumberStripsPadding: zero-padded feature numbers copied from a task
// document name the feature they print, never an octal value; junk is refused.
func TestFeatureNumberStripsPadding(t *testing.T) {
	for _, tc := range []struct {
		text string
		want int
	}{
		{"0561", 561},
		{"0010", 10},
		{"0008", 8},
		{"2", 2},
		{"0", 0},
		{"", 0},
	} {
		got, err := FeatureNumber(tc.text)
		if err != nil || got != tc.want {
			t.Errorf("FeatureNumber(%q) = %d, %v; want %d", tc.text, got, err, tc.want)
		}
	}
	for _, text := range []string{"abc", "-1", "12x"} {
		if got, err := FeatureNumber(text); err == nil {
			t.Errorf("FeatureNumber(%q) = %d, want an error", text, got)
		}
	}
}
