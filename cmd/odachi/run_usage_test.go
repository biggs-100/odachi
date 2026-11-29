package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/start"
)

// runUsageLineExact is the pinned top-level synopsis. Managed dispatch also has
// its own exact usage line with the flags its fresh attempt requires.
const runUsageLineExact = "  odachi run <status|next|events|dispatch> --run <id> [--json]"

func TestTheUsageBlockCarriesTheExactRunLine(t *testing.T) {
	var out bytes.Buffer
	usage(&out)

	if !strings.Contains(usageBlock(t, out.String()), runUsageLineExact) {
		t.Errorf("the usage block does not carry %q:\n%s", runUsageLineExact, usageBlock(t, out.String()))
	}
}

func TestRunHelpAndRefusalsNameDispatch(t *testing.T) {
	for _, testCase := range []struct {
		name string
		args []string
		code int
	}{
		{name: "help", args: []string{"-h"}, code: start.CodeOK},
		{name: "missing action", code: start.CodeBlocked},
		{name: "unknown action", args: []string{"frobnicate"}, code: start.CodeBlocked},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := runRun("", testCase.args, &stdout, &stderr); code != testCase.code {
				t.Fatalf("runRun() code = %d, want %d; stdout = %s; stderr = %s", code, testCase.code, stdout.String(), stderr.String())
			}
			output := stdout.String() + stderr.String()
			if !strings.Contains(output, "odachi run <status|next|events|dispatch> --run <id> [--json]") {
				t.Fatalf("run usage does not name dispatch:\n%s", output)
			}
		})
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
