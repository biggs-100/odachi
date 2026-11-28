package main

import (
	"bytes"
	"strings"
	"testing"
)

// runUsageLineExact is the line the catalog must render in the usage block: the
// command, its three actions, the required flag and the machine switch (0366).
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
	for _, want := range []string{"status", "next", "events", "--run", "--json"} {
		if !strings.Contains(section, want) {
			t.Errorf("the run section does not name %q:\n%s", want, section)
		}
	}
	for _, want := range []string{"future mutating action", "fail closed", "coordinator step"} {
		if !strings.Contains(section, want) {
			t.Errorf("the run section does not explain %q:\n%s", want, section)
		}
	}

	flags := helpSection(t, out.String(), "run flags:")
	for _, want := range []string{"--run", "--json"} {
		if !strings.Contains(flags, want) {
			t.Errorf("the run flags section does not name %q:\n%s", want, flags)
		}
	}
}
