package design

import (
	"strings"
	"testing"
)

// The layout is view state with a version from day one: a file that names
// another version is refused by name, like every format this package owns.
func TestALayoutNamesItsVersion(t *testing.T) {
	raw := []byte(`{"version":1,"arrangement":"row","positions":{"01-a.html":{"x":0,"y":0}}}`)
	layout, err := ParseLayout(raw)
	if err != nil {
		t.Fatalf("ParseLayout v1: %v", err)
	}
	if layout.Version != 1 || layout.Arrangement != ArrangementRow {
		t.Errorf("layout = %+v, want version 1 row", layout)
	}
	if pos := layout.Positions["01-a.html"]; pos.X != 0 || pos.Y != 0 {
		t.Errorf("position = %+v, want 0,0", pos)
	}

	for _, bad := range []string{
		`{"version":9,"arrangement":"row","positions":{}}`,
		`{"arrangement":"row","positions":{}}`,
	} {
		if _, err := ParseLayout([]byte(bad)); err == nil {
			t.Errorf("ParseLayout(%s) = nil error, want a version refusal", bad)
		}
	}
}

// A layout is validated whole or not at all: an unknown arrangement, a key
// that is not an artboard path or the system board, a non-integer or unbounded
// coordinate, or too many positions each refuse the document by name.
func TestALayoutIsValidatedAsAWhole(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"unknown arrangement", `{"version":1,"arrangement":"spiral","positions":{}}`, "spiral"},
		{"escaping key", `{"version":1,"arrangement":"row","positions":{"../x.html":{"x":0,"y":0}}}`, "../x.html"},
		{"non-html key", `{"version":1,"arrangement":"row","positions":{"notes.txt":{"x":0,"y":0}}}`, "notes.txt"},
		{"fractional coordinate", `{"version":1,"arrangement":"row","positions":{"01-a.html":{"x":1.5,"y":0}}}`, "x"},
		{"unbounded coordinate", `{"version":1,"arrangement":"row","positions":{"01-a.html":{"x":3000000,"y":0}}}`, "x"},
		{"extra position field", `{"version":1,"arrangement":"row","positions":{"01-a.html":{"x":0,"y":0,"z":1}}}`, "z"},
		{"unknown top field", `{"version":1,"arrangement":"row","positions":{},"zoom":2}`, "zoom"},
	}
	for _, tc := range cases {
		_, err := ParseLayout([]byte(tc.raw))
		if err == nil {
			t.Errorf("%s: ParseLayout = nil, want a refusal naming %q", tc.name, tc.want)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %q does not name %q", tc.name, err, tc.want)
		}
	}

	// The system board is a position of its own, keyed "system".
	layout, err := ParseLayout([]byte(`{"version":1,"arrangement":"free","positions":{"system":{"x":10,"y":20}}}`))
	if err != nil {
		t.Fatalf("ParseLayout system key: %v", err)
	}
	if layout.Positions["system"].X != 10 {
		t.Errorf("system position = %+v, want x=10", layout.Positions["system"])
	}

	// More than one hundred positions refuse: a manifest may list 64
	// artboards, and a layout past that is not a layout anybody saved.
	many := `{"version":1,"arrangement":"row","positions":{`
	for i := 0; i < 101; i++ {
		if i > 0 {
			many += ","
		}
		many += `"a` + strings.Repeat("b", i) + `.html":{"x":0,"y":0}`
	}
	many += "}}"
	if _, err := ParseLayout([]byte(many)); err == nil {
		t.Error("101 positions: ParseLayout = nil, want a refusal")
	}
}
