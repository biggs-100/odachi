package skills_test

import (
	"strings"
	"testing"
)

// TestDriveNamesTheStepCharacterLimit: a requirement or step is one line of at
// most 120 characters; the drive skill is what an agent reads before it runs
// start --light or plan, so the limit lives there too (0547).
func TestDriveNamesTheStepCharacterLimit(t *testing.T) {
	body := strings.Join(strings.Fields(string(mustSkill(t, "drive").Main())), " ")

	if !strings.Contains(body, "120 characters") {
		t.Error("drive does not name the 120-character step limit")
	}
}
