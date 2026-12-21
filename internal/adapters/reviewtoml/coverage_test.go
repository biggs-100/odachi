package reviewtoml_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestDecodeReadsTheCoverageRow: a check may declare the profile its command
// writes and the floor its changed lines must reach.
func TestDecodeReadsTheCoverageRow(t *testing.T) {
	data := `mode = "on"

[[check]]
name = "unit"
command = "go test -coverprofile=cover.out ./..."
severity = "WARNING"
remedy = "cover the changed lines"
coverage = "cover.out"
floor = 80
`
	got, err := reviewtoml.Decode([]byte(data))
	if err != nil {
		t.Fatalf("Decode = %v, want no error", err)
	}
	if len(got.Checks) != 1 || got.Checks[0].Coverage != "cover.out" || got.Checks[0].Floor != 80 {
		t.Errorf("Decode = %+v, want the coverage row", got.Checks)
	}
}

// TestRenderRoundTripsTheCoverageRow: what the writer wrote is what the reader
// reads, so editing the file through odachi keeps the floor.
func TestRenderRoundTripsTheCoverageRow(t *testing.T) {
	config := review.ProjectConfig{
		Mode:         review.ModeOn,
		KeepVerdicts: review.DefaultKeepVerdicts,
		Checks: []review.Check{{
			Name: "unit", Command: "go test -coverprofile=cover.out ./...",
			Severity: review.Warning, Remedy: "cover the changed lines",
			Coverage: "cover.out", Floor: 80,
		}},
	}

	data, err := reviewtoml.Render(config)
	if err != nil {
		t.Fatalf("Render = %v, want no error", err)
	}
	for _, want := range []string{`coverage = "cover.out"`, "floor = 80"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("Render does not write %q:\n%s", want, data)
		}
	}

	back, err := reviewtoml.Decode(data)
	if err != nil {
		t.Fatalf("Decode(Render(config)) = %v, want no error:\n%s", err, data)
	}
	if len(back.Checks) != 1 || back.Checks[0] != config.Checks[0] {
		t.Errorf("the coverage row came back as %+v, want %+v", back.Checks, config.Checks)
	}
}

// TestARowWithoutCoverageWritesNeitherKey: a check that did not declare the
// measurement keeps the bytes it always had, so an old project's file does not
// grow keys nobody chose.
func TestARowWithoutCoverageWritesNeitherKey(t *testing.T) {
	data, err := reviewtoml.Render(review.ProjectConfig{
		Mode:         review.ModeOn,
		KeepVerdicts: review.DefaultKeepVerdicts,
		Checks: []review.Check{{
			Name: "lint", Command: "golangci-lint run ./...",
			Severity: review.Warning, Remedy: "fix it",
		}},
	})
	if err != nil {
		t.Fatalf("Render = %v, want no error", err)
	}
	for _, unwanted := range []string{"coverage =", "floor ="} {
		if strings.Contains(string(data), unwanted) {
			t.Errorf("Render invented %q for a row that declared nothing:\n%s", unwanted, data)
		}
	}
}

// TestDecodeRefusesAFloorThatIsNotAPercent: the row is named, because a hundred
// and one percent is a typo a human has to find in one of several checks.
func TestDecodeRefusesAFloorThatIsNotAPercent(t *testing.T) {
	data := `mode = "on"

[[check]]
name = "unit"
command = "go test ./..."
severity = "WARNING"
remedy = "fix it"
floor = 101
`
	_, err := reviewtoml.Decode([]byte(data))
	if err == nil {
		t.Fatal("Decode accepted a floor over 100")
	}
	if !strings.Contains(err.Error(), "unit") {
		t.Errorf("the refusal %q does not name the check", err)
	}
}
