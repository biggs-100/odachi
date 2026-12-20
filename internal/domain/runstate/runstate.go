// Package runstate owns the private status file long proof, review and verify
// runs write under the clone's store. It is pure: encode, parse and classify,
// with no filesystem or process calls.
package runstate

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Dir is the folder under the clone's store (.git/odachi/status) that holds the
// status files. It is read-only for doctor and owned by the runs that write it.
const Dir = "status"

// Schema is the status file version.
const Schema = 1

// StaleAfter is how old the last heartbeat may be before doctor calls a run
// stuck. Runs heartbeat every ten seconds, so this leaves room for scheduling
// and disk pauses without calling a live run stuck on the first slow tick.
const StaleAfter = 60 * time.Second

// State is one run's private status. Command carries no credentials or prompt
// content; Tree is optional.
type State struct {
	Schema    int    `json:"schema"`
	Purpose   string `json:"purpose"`
	Command   string `json:"command"`
	PID       int    `json:"pid"`
	StartedAt string `json:"started_at"`
	UpdatedAt string `json:"updated_at"`
	Tree      string `json:"tree,omitempty"`
}

// Render writes canonical JSON with a trailing newline.
func Render(state State) []byte {
	if state.Schema == 0 {
		state.Schema = Schema
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return []byte("{}\n")
	}
	return append(data, '\n')
}

// Parse reads one status file strictly enough for doctor to name corruption:
// unknown fields, empty purpose or PID, and unparseable timestamps are refused.
func Parse(data []byte) (State, error) {
	text := strings.TrimSpace(string(data))
	if text == "" {
		return State{}, fmt.Errorf("the run status is empty")
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	var state State
	if err := decoder.Decode(&state); err != nil {
		return State{}, fmt.Errorf("the run status is not valid JSON: %v", err)
	}
	if state.Schema <= 0 {
		state.Schema = Schema
	}
	if strings.TrimSpace(state.Purpose) == "" {
		return State{}, fmt.Errorf("the run status names no purpose")
	}
	if state.PID <= 0 {
		return State{}, fmt.Errorf("the run status names no pid")
	}
	if _, err := time.Parse(time.RFC3339, state.StartedAt); err != nil {
		return State{}, fmt.Errorf("the run status has an invalid started_at: %v", err)
	}
	if _, err := time.Parse(time.RFC3339, state.UpdatedAt); err != nil {
		return State{}, fmt.Errorf("the run status has an invalid updated_at: %v", err)
	}
	return state, nil
}

// Health classifies a run: "running" while its process is alive and the last
// heartbeat is within staleAfter, "stuck" when alive but the heartbeat is old,
// "orphan" when the pid is gone, and "" when the timestamps cannot be read.
func Health(state State, alive bool, now time.Time, staleAfter time.Duration) string {
	if !alive {
		return "orphan"
	}
	updated, err := time.Parse(time.RFC3339, state.UpdatedAt)
	if err != nil {
		return ""
	}
	if staleAfter <= 0 {
		staleAfter = StaleAfter
	}
	if now.Sub(updated) > staleAfter {
		return "stuck"
	}
	return "running"
}
