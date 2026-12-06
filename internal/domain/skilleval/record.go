package skilleval

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"path/filepath"
	"sort"
)

// RecordSchema is the shape this binary writes. A record from another schema is
// read by the binary that wrote it, and an older one says so instead of guessing.
const RecordSchema = 2

// Record is what one exam leaves in the clone: which skill, which text, the model
// that drew it, and what each draw showed. It is filed under the identity of what
// was measured -the skill's files, the key, the exam's task, its world and its
// answer- so the next run can say "this was already paid for" instead of paying
// again, and a skill that changes answers a new name.
type Record struct {
	Schema   int    `json:"schema"`
	Skill    string `json:"skill"`
	Identity string `json:"identity"`
	Model    string `json:"model,omitempty"`
	At       string `json:"at"`
	Draws    []Draw `json:"draws"`
}

// Draw is one paid answer, as the record keeps it: the arm, the run number, the
// event that loaded the skill, and the behaviours with the event that decided each
// one.
type Draw struct {
	Arm        string      `json:"arm"`
	Run        int         `json:"run"`
	Loaded     bool        `json:"loaded"`
	Load       string      `json:"load,omitempty"`
	Behaviours []Behaviour `json:"behaviours"`
	Problem    string      `json:"problem,omitempty"`
	// Responder names why the evaluator's answer to an open question did not
	// land, on a draw that was measured all the same: unlike Problem, which
	// means this draw measured nothing, this says the harness failed the run
	// while the run itself was scored (0433's review).
	Responder string `json:"responder,omitempty"`
}

// Identity answers the hash of what an exam measures: the skill's files, by path,
// the task the same files are asked about, the key that decides how the run is
// read, the world the run works in, the answer it is judged by and the response
// it is given when it asks. Two runs over the same text are the same
// measurement, whatever folder they were built in; a changed criterion is a
// different measurement, so a record paid for one world cannot answer for
// another (0401, 0418, 0433).
func Identity(skill string, files map[string][]byte, task string, key Key, world, answer map[string][]byte, respond string) string {
	sum := sha256.New()
	_, _ = fmt.Fprintf(sum, "skill:%s\n", skill)
	hashNamed(sum, "files", files)
	_, _ = fmt.Fprintf(sum, "task:%x\n", sha256.Sum256([]byte(task)))
	rendered, _ := json.Marshal(key)
	_, _ = fmt.Fprintf(sum, "key:%x\n", sha256.Sum256(rendered))
	hashNamed(sum, "world", world)
	hashNamed(sum, "answer", answer)
	_, _ = fmt.Fprintf(sum, "respond:%x\n", sha256.Sum256([]byte(respond)))
	return hex.EncodeToString(sum.Sum(nil))[:16]
}

// hashNamed writes one named group of files -path and byte hash, in path order-
// so the skill text, the world and the answer are compared in one place and a
// file that moves between groups answers a different identity (0418).
func hashNamed(sum hash.Hash, section string, files map[string][]byte) {
	_, _ = fmt.Fprintf(sum, "%s:\n", section)
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		_, _ = fmt.Fprintf(sum, "%s:%x\n", path, sha256.Sum256(files[path]))
	}
}

// Path is where a record lives: the store's evals folder, named by the skill and
// the identity.
func Path(root, skill, identity string) string {
	return filepath.Join(root, "evals", skill+"-"+identity+".json")
}

// ParseRecord reads a record the tool wrote. A file that is not one is a refusal,
// not an empty measurement: the run that finds a broken record must not guess
// what it said.
func ParseRecord(data []byte) (Record, error) {
	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return Record{}, fmt.Errorf("the record is not JSON: %w", err)
	}
	if record.Schema != RecordSchema {
		return Record{}, fmt.Errorf("the record was written by schema %d, and this binary writes schema %d: read it with the binary that wrote it, or measure again",
			record.Schema, RecordSchema)
	}
	if record.Skill == "" || record.Identity == "" {
		return Record{}, fmt.Errorf("the record names no skill or no identity: %+v", record)
	}
	return record, nil
}

// RenderRecord writes the record the way ParseRecord reads it.
func RenderRecord(record Record) ([]byte, error) {
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("the record cannot be written: %w", err)
	}
	return append(data, '\n'), nil
}

// Summarize is the one line a reader greps: the skill, the identity, what the draws
// met, and who drew them.
func (r Record) Summarize() string {
	met, of := 0, 0
	for _, draw := range r.Draws {
		for _, behaviour := range draw.Behaviours {
			of++
			if behaviour.Met {
				met++
			}
		}
	}
	who := r.Model
	if who == "" {
		who = "an unnamed model"
	}
	return fmt.Sprintf("%s %s: %d of %d behaviours across %d draw(s), drawn by %s",
		r.Skill, r.Identity, met, of, len(r.Draws), who)
}
