package tui

import (
	"slices"
	"testing"
)

// downToModelRow walks the models cursor from the first row to the named one,
// however many client, lens or subagent rows the seeded selection drew before
// it: a test names the row it edits instead of counting rows from the top, which
// a row inserted anywhere would break (0490).
func downToModelRow(t *testing.T, m tuiModel, row string) tuiModel {
	t.Helper()
	at := slices.Index(m.modelRows(), row)
	if at < 0 {
		t.Fatalf("the models section has no %q row: %v", row, m.modelRows())
	}
	for i := 0; i < at; i++ {
		m, _ = press(t, m, downKey)
	}
	return m
}

// lastModelRow walks the models cursor to the section's last row, whatever it
// is: the row inventory is the section's, not the test's (0490).
func lastModelRow(t *testing.T, m tuiModel) tuiModel {
	t.Helper()
	rows := m.modelRows()
	return downToModelRow(t, m, rows[len(rows)-1])
}

// toLimitRow walks the limits cursor to the row a human reads by label, so a
// test names the row it edits instead of counting rows from the top -a row
// inserted above would break a counted walk on the wrong scalar (0490).
func toLimitRow(t *testing.T, m tuiModel, label string) tuiModel {
	t.Helper()
	want := -1
	for i, row := range limitRows() {
		if limitLabel(row) == label {
			want = i
			break
		}
	}
	if want < 0 {
		t.Fatalf("no limits row is labelled %q", label)
	}
	for m.limitsIndex() < want {
		m, _ = press(t, m, downKey)
	}
	if got := limitLabel(limitRows()[m.limitsIndex()]); got != label {
		t.Fatalf("the cursor stands on %q, want the %q row", got, label)
	}
	return m
}
