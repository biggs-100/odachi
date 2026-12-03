// Package answer finds an answer inside a reply that also carries prose.
//
// A model that writes a record also narrates: "I'll read the three changed
// files" before it, or the transcript of the reads after it. Demanding that the
// whole reply be one object turned both into a refused record, so the parser
// locates the answer instead of requiring it alone.
package answer

import (
	"encoding/json"
	"strings"
)

// LastObject returns the last complete JSON object in text, ignoring prose before or after it.
//
// The last one wins because a reply that quotes a shape and then answers with
// another wrote its answer at the end; the earlier object is context, not the
// record the reader has to store.
func LastObject(text string) (string, bool) {
	last := ""
	found := false
	for i := 0; i < len(text); i++ {
		if text[i] != '{' {
			continue
		}
		decoder := json.NewDecoder(strings.NewReader(text[i:]))
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			continue
		}
		if len(raw) == 0 || raw[0] != '{' {
			continue
		}
		last = string(raw)
		found = true
		// Skip what the object consumed: a brace it quotes inside a string or a
		// nested object belongs to this answer, not to the next one.
		i += int(decoder.InputOffset()) - 1
	}
	return last, found
}
