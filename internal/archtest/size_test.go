package archtest_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// lineCap is the most lines a Go file may have before it needs an exception.
// It governs new files and growth: a file already over it is pinned in
// size.baseline, so the number only moves in a commit a reviewer sees.
const lineCap = 800

// sizeBaselineFile is the exception list: one "path lines" per file that is
// already over the cap. It is measured, never typed, and it ratchets both ways.
const sizeBaselineFile = "size.baseline"

// TestNoGoFileGrowsWithoutAnException: a file nobody can read in one sitting is
// a file nobody reviews, and this project already treats a prose number with no
// measurement as a claim. The cap is for the file that does not exist yet; the
// baseline is the debt that exists, frozen so paying it down is visible too.
//
// What this does not prove: that the code inside a small file is good. Size is
// the cost of reading it, not the quality of what it says.
func TestNoGoFileGrowsWithoutAnException(t *testing.T) {
	measured, err := measureGoFiles(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("measuring the tree: %v", err)
	}
	pinned, err := readSizeBaseline(sizeBaselineFile)
	if err != nil {
		t.Fatalf("reading %s: %v", sizeBaselineFile, err)
	}

	for _, issue := range sizeIssues(measured, pinned, lineCap) {
		t.Error(issue)
	}
}

// TestTheSizeRatchetSeesEveryWayItCanFail: the ratchet is one comparison, and a
// comparison that misses a direction is a number that permits anything. Each row
// is a way a Go file's size can move, and the message a person reads when it does.
//
// What this does not prove: that the cap is the right number. A cap is a
// decision, and the row it refuses is the only place it becomes visible.
func TestTheSizeRatchetSeesEveryWayItCanFail(t *testing.T) {
	tests := []struct {
		name     string
		measured map[string]int
		pinned   map[string]int
		want     []string
	}{
		{
			name:     "a new file over the cap is refused",
			measured: map[string]int{"internal/new.go": 801},
			pinned:   map[string]int{},
			want:     []string{"over the cap"},
		},
		{
			name:     "a new file at the cap is allowed",
			measured: map[string]int{"internal/new.go": 800},
			pinned:   map[string]int{},
			want:     nil,
		},
		{
			name:     "a pinned file that grew is refused",
			measured: map[string]int{"internal/big.go": 901},
			pinned:   map[string]int{"internal/big.go": 900},
			want:     []string{"grew from 900 to 901"},
		},
		{
			name:     "a pinned file at its pin is quiet",
			measured: map[string]int{"internal/big.go": 900},
			pinned:   map[string]int{"internal/big.go": 900},
			want:     nil,
		},
		{
			name:     "a pinned file that shrank is refused until the pin follows",
			measured: map[string]int{"internal/big.go": 850},
			pinned:   map[string]int{"internal/big.go": 900},
			want:     []string{"shrank from 900 to 850"},
		},
		{
			name:     "a pin whose file is gone is refused",
			measured: map[string]int{},
			pinned:   map[string]int{"internal/gone.go": 900},
			want:     []string{"no file measures it"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sizeIssues(tt.measured, tt.pinned, 800)
			joined := strings.Join(got, "\n")
			for _, want := range tt.want {
				if !strings.Contains(joined, want) {
					t.Errorf("issues = %q, want one naming %q", joined, want)
				}
			}
			if len(got) != len(tt.want) {
				t.Errorf("issues = %d (%q), want %d", len(got), joined, len(tt.want))
			}
		})
	}
}

// sizeIssues compares what the tree measures with what the baseline pins. Every
// direction speaks: a file over the cap with no pin, a pin that no longer
// matches its file, and a file that shrank so the pin does not lie upward.
func sizeIssues(measured, pinned map[string]int, cap int) []string {
	var issues []string
	for path, lines := range measured {
		pin, isPinned := pinned[path]
		switch {
		case !isPinned && lines > cap:
			issues = append(issues, fmt.Sprintf("%s has %d lines, over the cap of %d: split it, or pin it in %s with a reason", path, lines, cap, sizeBaselineFile))
		case isPinned && lines > pin:
			issues = append(issues, fmt.Sprintf("%s grew from %d to %d lines: split it, or raise its pin in %s in a commit a reviewer sees", path, pin, lines, sizeBaselineFile))
		case isPinned && lines < pin:
			issues = append(issues, fmt.Sprintf("%s shrank from %d to %d lines: lower its pin in %s so the number does not lie", path, pin, lines, sizeBaselineFile))
		}
	}
	for path := range pinned {
		if _, ok := measured[path]; !ok {
			issues = append(issues, fmt.Sprintf("%s is pinned in %s but no file measures it: remove the pin", path, sizeBaselineFile))
		}
	}
	sort.Strings(issues)
	return issues
}

// measureGoFiles counts the lines of every Go file under root, keyed by a
// slash-separated path so the baseline reads the same on the three systems CI
// runs. testdata is skipped: a fixture is data the tree does not build.
func measureGoFiles(root string) (map[string]int, error) {
	measured := map[string]int{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", ".codegraph", "dist", "node_modules", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := bytes.Count(data, []byte("\n"))
		if len(data) > 0 && data[len(data)-1] != '\n' {
			lines++
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		measured[filepath.ToSlash(rel)] = lines
		return nil
	})
	return measured, err
}

// readSizeBaseline reads one "path lines" per line. A malformed row is an error,
// not a zero: a baseline nobody can read is a ratchet that silently permits.
func readSizeBaseline(path string) (map[string]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	pinned := map[string]int{}
	for number, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("%s:%d: want \"path lines\", got %q", path, number+1, line)
		}
		lines, err := strconv.Atoi(fields[1])
		if err != nil || lines <= 0 {
			return nil, fmt.Errorf("%s:%d: %q is not a line count", path, number+1, fields[1])
		}
		pinned[fields[0]] = lines
	}
	return pinned, nil
}
