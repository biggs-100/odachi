package design

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// PartsFile is the fourth file a design folder carries: partial implementation
// requests, one element at a time, written by the canvas and read by the agent.
const PartsFile = "parts.json"

// The two states a part can be in, matching a comment.
const (
	PartStatusOpen     = "open"
	PartStatusResolved = "resolved"
)

// Part is one element a person asked to implement on its own.
type Part struct {
	ID         string  `json:"id"`
	File       string  `json:"file"`
	Selector   string  `json:"selector"`
	Excerpt    string  `json:"excerpt,omitempty"`
	Note       string  `json:"note"`
	CreatedAt  string  `json:"createdAt"`
	Status     string  `json:"status"`
	SentAt     *string `json:"sentAt"`
	ResolvedAt *string `json:"resolvedAt"`
}

// Parts is design/<slug>/parts.json.
type Parts struct {
	Version int    `json:"version"`
	Parts   []Part `json:"parts"`
}

// ParseParts reads parts.json, refusing a version this binary does not know and
// a part that cannot be applied: no id, no artboard, no element, no note.
func ParseParts(raw []byte) (Parts, error) {
	var p Parts
	if err := json.Unmarshal(raw, &p); err != nil {
		return Parts{}, fmt.Errorf("design: parts.json is not valid JSON: %w", err)
	}
	if p.Version != Version {
		return Parts{}, fmt.Errorf("design: parts.json says version %d and this binary reads version %d", p.Version, Version)
	}
	for i, part := range p.Parts {
		if strings.TrimSpace(part.ID) == "" {
			return Parts{}, fmt.Errorf("design: part %d has no id", i+1)
		}
		if strings.TrimSpace(part.File) == "" {
			return Parts{}, fmt.Errorf("design: part %q names no artboard", part.ID)
		}
		if strings.TrimSpace(part.Selector) == "" {
			return Parts{}, fmt.Errorf("design: part %q names no element", part.ID)
		}
		if strings.TrimSpace(part.Note) == "" {
			return Parts{}, fmt.Errorf("design: part %q has no note", part.ID)
		}
		if part.Status != PartStatusOpen && part.Status != PartStatusResolved {
			return Parts{}, fmt.Errorf("design: part %q is %q, and the states are %s or %s", part.ID, part.Status, PartStatusOpen, PartStatusResolved)
		}
	}
	return p, nil
}

// RenderParts writes the canonical parts file: two-space JSON, a trailing newline
// and an empty list instead of null.
func RenderParts(p Parts) []byte {
	if p.Version == 0 {
		p.Version = Version
	}
	if p.Parts == nil {
		p.Parts = []Part{}
	}
	out, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		panic("design: a parts file a struct cannot encode: " + err.Error())
	}
	return append(out, '\n')
}

// Resolve marks the named parts resolved at the given moment, keeping every other
// field and the order, and names the ids it did not find.
func (p Parts) Resolve(ids []string, at string) (Parts, []string) {
	return p.mark(ids, func(part *Part) {
		part.Status = PartStatusResolved
		resolved := at
		part.ResolvedAt = &resolved
	})
}

// Reopen marks the named resolved parts open again, keeping every other field
// (including SentAt) and the order, and names the ids it did not find.
func (p Parts) Reopen(ids []string) (Parts, []string) {
	return p.mark(ids, func(part *Part) {
		part.Status = PartStatusOpen
		part.ResolvedAt = nil
	})
}

// mark applies one state change to every named part on a copy, so the old list
// is never mutated and a missing id is reported instead of guessed.
func (p Parts) mark(ids []string, apply func(*Part)) (Parts, []string) {
	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			wanted[id] = true
		}
	}

	found := make(map[string]bool, len(wanted))
	out := p
	out.Parts = make([]Part, len(p.Parts))
	copy(out.Parts, p.Parts)
	for i := range out.Parts {
		if !wanted[out.Parts[i].ID] {
			continue
		}
		found[out.Parts[i].ID] = true
		apply(&out.Parts[i])
	}

	missing := make([]string, 0, len(wanted))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" && !found[id] {
			missing = append(missing, id)
		}
	}
	sort.Strings(missing)
	return out, missing
}
