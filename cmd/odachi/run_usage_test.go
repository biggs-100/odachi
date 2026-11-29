package main

import (
	"bytes"
	"strings"
	"testing"
)

// runUsageLineExact is the pinned top-level synopsis. Managed dispatch is
// documented in the detailed run section and its own exact usage line.
const runUsageLineExact = "  odachi run <status|next|events> --run <id> [--json]"

func TestTheUsageBlockCarriesTheExactRunLine(t *testing.T) {
	var out bytes.Buffer
	usage(&out)

	if !strings.Contains(usageBlock(t, out.String()), runUsageLineExact) {
		t.Errorf("the usage block does not carry %q:\n%s", runUsageLineExact, usageBlock(t, out.String()))
	}
}

func TestTheRunHelpNamesItsActionsAndFlags(t *testing.T) {
	var out bytes.Buffer
	usage(&out)

	section := helpSection(t, out.String(), "run:")
	for _, want := range []string{"status", "next", "events", "dispatch", "--run", "--json"} {
		if !strings.Contains(section, want) {
			t.Errorf("the run section does not name %q:\n%s", want, section)
		}
	}
	for _, want := range []string{"fresh session", "pending", "future mutating action", "fail closed"} {
		if !strings.Contains(section, want) {
			t.Errorf("the run section does not explain %q:\n%s", want, section)
		}
	}

	flags := helpSection(t, out.String(), "run flags:")
	for _, want := range []string{"--run", "--expected", "--key", "--role", "--model", "--json"} {
		if !strings.Contains(flags, want) {
			t.Errorf("the run flags section does not name %q:\n%s", want, flags)
		}
	}
}
