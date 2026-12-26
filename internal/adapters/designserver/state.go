package designserver

import "net/http"

// applyStateRoute runs one id-based state change (resolve or reopen) for
// comments or parts: the same guards, write lock, read, 404 naming the noun,
// write, broadcast and status reply for both resources, so their route policy
// cannot drift.
func applyStateRoute[T any](
	s *Server,
	w http.ResponseWriter,
	r *http.Request,
	noun, event, reply string,
	read func() (T, error),
	change func(T) (T, []string),
	write func(T) error,
) {
	if !s.ownPage(w, r) || !bodyWithin(w, r, maxEmptyBody) {
		return
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	state, err := read()
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	updated, missing := change(state)
	if len(missing) > 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no " + noun + " " + missing[0]})
		return
	}
	if err := write(updated); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.broadcast(event)
	writeJSON(w, http.StatusOK, map[string]string{"status": reply})
}
