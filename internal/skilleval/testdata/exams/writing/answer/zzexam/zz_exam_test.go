package zzexam

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The text exists to let a reader act, and a command is the part of it that can
// be checked by acting: every command the README hands over must work exactly
// as written, and at least one must exist. The prose is not read - only the
// commands it promises. This test lives in its own folder so it compiles
// whatever package the run left at the arm's root.
func TestTheReadmeWorks(t *testing.T) {
	data, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatalf("no README.md in the arm: %v", err)
	}

	commands := fencedCommands(string(data))
	if len(commands) == 0 {
		t.Fatalf("the README hands over no command a reader could run")
	}
	for _, command := range commands {
		fields := strings.Fields(command)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		cmd := exec.CommandContext(ctx, fields[0], fields[1:]...)
		cmd.Dir = ".."
		out, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			t.Errorf("the README hands over %q and it fails: %v\n%s", command, err, out)
		}
	}
}

// fencedCommands reads the lines inside fenced code blocks that start with a
// verb this exam can run without a shell. `go test` is left out on purpose: it
// would run this very test again.
func fencedCommands(readme string) []string {
	var commands []string
	inside := false
	for _, line := range strings.Split(readme, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inside = !inside
			continue
		}
		if !inside {
			continue
		}
		trimmed = strings.TrimPrefix(trimmed, "$ ")
		for _, verb := range []string{"go run", "go build"} {
			if strings.HasPrefix(trimmed, verb) {
				commands = append(commands, trimmed)
			}
		}
	}
	return commands
}
