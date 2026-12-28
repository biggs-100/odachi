package changelog_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/changelog"
)

const fixture = "# Changelog\n\nIntro prose is not a release section.\n\n## Unreleased\n\n- a change in progress\n\n## v0.88.4 - 2026-12-27\n\n- **Shipped change.** Details here.\n\n## v0.88.3 - 2026-12-26\n\n- older release\n\n"

func TestParseKeepsSectionsAndDropsPreamble(t *testing.T) {
	t.Parallel()
	sections := changelog.Parse(fixture)

	if len(sections) != 3 {
		t.Fatalf("sections = %d, want 3: %+v", len(sections), sections)
	}
	if sections[0].Title != "Unreleased" || sections[0].Kind != changelog.KindUnreleased {
		t.Errorf("section 0 = %+v, want Unreleased", sections[0])
	}
	if sections[1].Title != "v0.88.4 - 2026-12-27" || sections[1].Kind != changelog.KindVersion {
		t.Errorf("section 1 = %+v, want version v0.88.4", sections[1])
	}
	if sections[1].Version != "v0.88.4" || sections[1].Date != "2026-12-27" {
		t.Errorf("section 1 version/date = %q/%q, want v0.88.4/2026-12-27", sections[1].Version, sections[1].Date)
	}
	if !strings.HasPrefix(sections[1].Text, "## v0.88.4 - 2026-12-27\n\n- **Shipped change.**") {
		t.Errorf("section 1 text = %q", sections[1].Text)
	}
	if strings.Contains(sections[0].Text, "Intro prose") {
		t.Errorf("preamble leaked into a section: %q", sections[0].Text)
	}
	if strings.HasSuffix(sections[2].Text, "\n") {
		t.Errorf("section text keeps a trailing newline: %q", sections[2].Text)
	}
}

func TestParseHandlesCRLFAndTrailingBlanks(t *testing.T) {
	t.Parallel()
	sections := changelog.Parse("## v1.0.0 - 2026-01-02\r\n\r\n- note\r\n\r\n## v0.9.0\r\n- old\r\n\r\n")

	if len(sections) != 2 {
		t.Fatalf("sections = %d, want 2", len(sections))
	}
	if sections[0].Text != "## v1.0.0 - 2026-01-02\n\n- note" {
		t.Errorf("section 0 text = %q", sections[0].Text)
	}
	if sections[1].Version != "v0.9.0" || sections[1].Date != "" {
		t.Errorf("section 1 = %+v, want version v0.9.0 with no date", sections[1])
	}
}

func TestSelectorsFindTheRequestedSection(t *testing.T) {
	t.Parallel()
	sections := changelog.Parse(fixture)

	newest, ok := changelog.Newest(sections)
	if !ok || newest.Title != "Unreleased" {
		t.Errorf("Newest = %+v, %v; want Unreleased", newest, ok)
	}
	unreleased, ok := changelog.Unreleased(sections)
	if !ok || unreleased.Title != "Unreleased" {
		t.Errorf("Unreleased = %+v, %v", unreleased, ok)
	}
	for _, spelling := range []string{"v0.88.4", "0.88.4"} {
		got, ok := changelog.ByVersion(sections, spelling)
		if !ok || got.Title != "v0.88.4 - 2026-12-27" {
			t.Errorf("ByVersion(%q) = %+v, %v", spelling, got, ok)
		}
	}
	if _, ok := changelog.ByVersion(sections, "v9.9.9"); ok {
		t.Error("ByVersion found a version that is not in the file")
	}
}

func TestNormalizeVersionAddsThePrefixOnlyOnce(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"0.88.4":    "v0.88.4",
		"v0.88.4":   "v0.88.4",
		"  v0.88.4": "v0.88.4",
	}
	for input, want := range cases {
		if got := changelog.NormalizeVersion(input); got != want {
			t.Errorf("NormalizeVersion(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestEmptyInputHasNoSections(t *testing.T) {
	t.Parallel()
	if got := changelog.Parse(""); len(got) != 0 {
		t.Errorf("Parse(\"\") = %+v, want none", got)
	}
}
