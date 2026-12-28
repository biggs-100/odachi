package skills_test

import (
	"strings"
	"testing"
)

// TestDriveTeachesBoundedMemoryViews: drive is what an agent loads before
// acting, so it must point at the bounded memory verbs and name the files it
// must never read whole (0562).
func TestDriveTeachesBoundedMemoryViews(t *testing.T) {
	body := string(mustSkill(t, "drive").Main())
	flat := strings.Join(strings.Fields(body), " ")

	for _, want := range []string{
		"run `odachi recall`",
		"`odachi progress --brief`",
		"`odachi changelog`",
		"`odachi resume`",
		"Never read `brief.md`, `CHANGELOG.md` or `docs/next-session.md` whole",
		"`odd/memory/`",
		"`odachi resume --write`",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("drive does not teach bounded memory view %q", want)
		}
	}
}
