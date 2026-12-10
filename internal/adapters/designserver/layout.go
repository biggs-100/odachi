package designserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	domain "github.com/biggs-100/odachi/internal/domain/design"
)

// maxLayoutBody bounds one layout document beside its route cap: the largest
// layout the domain admits is far under this, and the cap exists so the route
// refuses a body that is not a layout before reading it whole.
const maxLayoutBody = 256 << 10

// layoutCap is the cap the layout route declares, beside the other POST caps.
const layoutBodyCap = maxLayoutBody

// defaultLayout is what a design with no readable layout shows: the row it
// opened with before layouts existed.
func defaultLayout() domain.Layout {
	return domain.Layout{Version: domain.Version, Arrangement: domain.ArrangementRow, Positions: map[string]domain.LayoutPosition{}}
}

// designLayout serves one design's layout: GET reads it (a missing or
// unreadable file answers the row default — view state never stops the
// canvas), POST validates the whole document and only then writes it.
func (s *Server) designLayout(w http.ResponseWriter, r *http.Request, slug string) {
	path := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug, domain.LayoutFile)

	switch r.Method {
	case http.MethodGet:
		raw, err := readFileCapped(path, maxLayoutBody)
		if err != nil {
			writeJSON(w, http.StatusOK, defaultLayout())
			return
		}
		layout, err := domain.ParseLayout(raw)
		if err != nil {
			writeJSON(w, http.StatusOK, defaultLayout())
			return
		}
		writeJSON(w, http.StatusOK, layout)
	case http.MethodPost:
		if !s.ownPage(w, r) || !s.jsonOnly(w, r) || !bodyWithin(w, r, layoutBodyCap) {
			return
		}
		dec := json.NewDecoder(r.Body)
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			if bodyTooLarge(err) {
				writeTooLarge(w, layoutBodyCap)
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the layout is not JSON: " + err.Error()})
			return
		}
		if !oneValue(w, dec, layoutBodyCap) {
			return
		}
		layout, err := domain.ParseLayout(raw)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		data, err := domain.MarshalLayout(layout)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		all, err := s.readDesigns(slug)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if len(all) == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "no design " + slug})
			return
		}
		s.writeMu.Lock()
		err = writeFileAtomic(path, append(data, '\n'))
		s.writeMu.Unlock()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, layout)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET or POST"})
	}
}

// writeFileAtomic replaces one file by temp+rename in its own folder: a
// reader never meets half a layout, and a crash mid-write keeps the last
// good document.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".layout-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("rename layout: %w", err)
	}
	return nil
}
