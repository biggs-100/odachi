package design

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// LayoutFile is the view state one design folder carries beside its manifest:
// where each board sits on the canvas. It is not design content — the manifest
// stays the truth — and a layout nobody can read never stops the canvas.
const LayoutFile = "layout.json"

// The arrangements the canvas offers. Free means positions are the person's
// own; the others are computed from the manifest order.
const (
	ArrangementRow    = "row"
	ArrangementColumn = "column"
	ArrangementGrid   = "grid"
	ArrangementFree   = "free"
)

// Arrangements is every arrangement Parse accepts, in menu order.
var Arrangements = []string{ArrangementRow, ArrangementColumn, ArrangementGrid, ArrangementFree}

// MaxLayoutPositions bounds one layout: the most artboards a manifest may
// list, plus the system board, with room.
const MaxLayoutPositions = 100

// MaxLayoutCoordinate bounds how far a board may sit from the origin, in
// canvas pixels on each axis: a row of the largest boards fits inside it.
const MaxLayoutCoordinate = 2000000

// SystemBoardKey is the layout key of design/system.html, the first board of
// every design. It is never an artboard path, which ends in .html.
const SystemBoardKey = "system"

// LayoutPosition is one board's place on the canvas.
type LayoutPosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Layout is design/<slug>/layout.json: the arrangement last chosen and where
// each board sits under it. Versioned from its first day, like every file
// this package owns, so a future format migrates instead of breaking.
type Layout struct {
	Version     int                       `json:"version"`
	Arrangement string                    `json:"arrangement"`
	Positions   map[string]LayoutPosition `json:"positions"`
}

// ParseLayout reads a layout and validates it whole: the version it names, an
// arrangement the canvas knows, keys that are artboard paths or the system
// board, and integer coordinates inside the bound. The first defect refuses
// the document by name; nothing partial is returned.
func ParseLayout(raw []byte) (Layout, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(raw, &probe); err != nil {
		return Layout{}, fmt.Errorf("the layout is not JSON: %v", err)
	}
	for key := range probe {
		switch key {
		case "version", "arrangement", "positions":
		default:
			return Layout{}, fmt.Errorf("the layout has an unknown field %q", key)
		}
	}

	versionRaw, ok := probe["version"]
	if !ok {
		return Layout{}, fmt.Errorf("the layout names no version at all")
	}
	var version int
	if err := json.Unmarshal(versionRaw, &version); err != nil || version != Version {
		return Layout{}, fmt.Errorf("the layout is version %s; this build reads version %d", strings.TrimSpace(string(versionRaw)), Version)
	}

	var arrangement string
	if err := json.Unmarshal(probe["arrangement"], &arrangement); err != nil {
		return Layout{}, fmt.Errorf("arrangement must be one of %s", strings.Join(Arrangements, ", "))
	}
	known := false
	for _, name := range Arrangements {
		if arrangement == name {
			known = true
			break
		}
	}
	if !known {
		return Layout{}, fmt.Errorf("arrangement %q is not one of %s", arrangement, strings.Join(Arrangements, ", "))
	}

	var rawPositions map[string]map[string]json.RawMessage
	if err := json.Unmarshal(probe["positions"], &rawPositions); err != nil || rawPositions == nil {
		return Layout{}, fmt.Errorf("positions must be an object of x/y per board")
	}
	if len(rawPositions) > MaxLayoutPositions {
		return Layout{}, fmt.Errorf("positions may hold at most %d boards; this one holds %d", MaxLayoutPositions, len(rawPositions))
	}

	positions := map[string]LayoutPosition{}
	for key, fields := range rawPositions {
		if key != SystemBoardKey && !isLayoutKey(key) {
			return Layout{}, fmt.Errorf("positions key %q is not an artboard path or %q", key, SystemBoardKey)
		}
		for field := range fields {
			if field != "x" && field != "y" {
				return Layout{}, fmt.Errorf("positions[%q] may hold only x and y; %q is neither", key, field)
			}
		}
		x, err := layoutCoordinate(fields["x"])
		if err != nil {
			return Layout{}, fmt.Errorf("positions[%q] x %s", key, err)
		}
		y, err := layoutCoordinate(fields["y"])
		if err != nil {
			return Layout{}, fmt.Errorf("positions[%q] y %s", key, err)
		}
		positions[key] = LayoutPosition{X: x, Y: y}
	}

	return Layout{Version: Version, Arrangement: arrangement, Positions: positions}, nil
}

// isLayoutKey is an artboard path inside its folder: a bare .html name, never
// a separator, a dot-escape or another extension.
func isLayoutKey(key string) bool {
	return key != "" && key == strings.TrimSpace(key) &&
		!strings.ContainsAny(key, `/\`) &&
		!strings.HasPrefix(key, ".") &&
		strings.HasSuffix(strings.ToLower(key), ".html")
}

// layoutCoordinate reads one integer coordinate inside the bound.
func layoutCoordinate(raw json.RawMessage) (int, error) {
	if len(raw) == 0 {
		return 0, fmt.Errorf("is missing")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return 0, fmt.Errorf("is not a number: %v", err)
	}
	number, ok := value.(json.Number)
	if !ok {
		return 0, fmt.Errorf("is not a number")
	}
	n, err := number.Int64()
	if err != nil {
		return 0, fmt.Errorf("must be an integer between -%d and %d", MaxLayoutCoordinate, MaxLayoutCoordinate)
	}
	if n < -MaxLayoutCoordinate || n > MaxLayoutCoordinate {
		return 0, fmt.Errorf("must be an integer between -%d and %d", MaxLayoutCoordinate, MaxLayoutCoordinate)
	}
	return int(n), nil
}

// MarshalLayout renders a layout for its file. encoding/json writes map keys
// in sorted order, so the file a person diffs reads the same from every
// writer.
func MarshalLayout(layout Layout) ([]byte, error) {
	if layout.Positions == nil {
		layout.Positions = map[string]LayoutPosition{}
	}
	layout.Version = Version
	return json.MarshalIndent(layout, "", "  ")
}
