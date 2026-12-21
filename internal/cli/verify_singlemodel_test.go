package cli

import "testing"

// TestSingleModelLine: the line appears only when the verifier and the session
// are the same judge, and a variant of one model is the same judge (0048).
func TestSingleModelLine(t *testing.T) {
	cases := []struct {
		name     string
		verifier string
		session  string
		same     bool
	}{
		{"same identity", "provider/model", "provider/model", true},
		{"a variant is the same judge", "provider/model#high", "provider/model", true},
		{"another judge", "provider/other", "provider/model", false},
		{"no session model", "provider/model", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := singleModelLine(c.verifier, c.session)
			if c.same && got == "" {
				t.Errorf("singleModelLine(%q, %q) said nothing, want the honest line", c.verifier, c.session)
			}
			if !c.same && got != "" {
				t.Errorf("singleModelLine(%q, %q) = %q, want nothing", c.verifier, c.session, got)
			}
		})
	}
}
