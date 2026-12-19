package doctor

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	runstatefile "github.com/biggs-100/odachi/internal/adapters/runstate"
	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
	domainrunstate "github.com/biggs-100/odachi/internal/domain/runstate"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// runs is check 21: read-only inspection of the private status files long
// proof/review/verify runs write. It names corrupt files, live runs, stuck live
// runs whose heartbeat stopped, and orphaned statuses whose pid is gone.
func (r *runner) runs() domaindoctor.Check {
	if r.opts.Git == nil {
		return domaindoctor.OK(domaindoctor.CheckRuns, "no repository port: run status was not located in this run")
	}
	root, err := store.Root(r.opts.Dir, r.opts.Git)
	if err != nil {
		return domaindoctor.Broken(domaindoctor.CheckRuns,
			"could not locate the run status folder: "+oneLine(err.Error()),
			"check that this folder is a git repository and run odachi doctor again")
	}
	dir := filepath.Join(root, domainrunstate.Dir)
	names, err := r.files.List(dir)
	if err != nil {
		return domaindoctor.Broken(domaindoctor.CheckRuns,
			"could not read the run status folder at "+dir+": "+oneLine(err.Error()),
			"check the permissions on the store and run odachi doctor again")
	}
	now := time.Now()
	var bad []string
	var corrupt []string
	var live []string
	running := 0
	for _, name := range names {
		if !strings.HasSuffix(strings.ToLower(name), ".json") {
			continue
		}
		path := filepath.Join(dir, name)
		data, err := r.files.Read(path)
		if err != nil {
			corrupt = append(corrupt, "corrupt "+name+": "+oneLine(err.Error()))
			continue
		}
		state, err := domainrunstate.Parse(data)
		if err != nil {
			corrupt = append(corrupt, "corrupt "+name+": "+oneLine(err.Error()))
			continue
		}
		health := domainrunstate.Health(state, runstatefile.Alive(state.PID), now, domainrunstate.StaleAfter)
		if health == "" {
			corrupt = append(corrupt, "corrupt "+name+": the run status has an unreadable heartbeat")
			continue
		}
		row := fmt.Sprintf("%s pid %d %s (updated %s)", state.Purpose, state.PID, health, state.UpdatedAt)
		if health == "running" {
			running++
			live = append(live, row)
		} else {
			bad = append(bad, row)
		}
	}
	sort.Strings(corrupt)
	sort.Strings(bad)
	sort.Strings(live)
	if len(corrupt) > 0 || len(bad) > 0 {
		parts := append(corrupt, bad...)
		return domaindoctor.Warning(domaindoctor.CheckRuns,
			"run status needs a look: "+strings.Join(parts, "; ")+
				"; if the process is gone or stuck, remove the status file under "+dir+" or run odachi doctor again after it exits")
	}
	if running == 0 {
		return domaindoctor.OK(domaindoctor.CheckRuns, "no long run status files: nothing is running or orphaned")
	}
	return domaindoctor.OK(domaindoctor.CheckRuns,
		"long runs: "+strings.Join(live, "; "))
}
