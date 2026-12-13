package init

import (
	"path/filepath"
)

// The file `odachi init` leaves at the project root when the project has none.
// Without it, git on Windows rewrites every file the tool creates to CRLF and
// warns that LF will be replaced, so a clean tree starts dirty in a project
// whose hooks and scripts run cross-platform. One rule is the whole file: the
// project's own .gitattributes, when it has one, already says more than this.
const (
	attributesFile = ".gitattributes"
	attributesLine = "* text=auto eol=lf"
)

// writeAttributes leaves the LF rule at the root of the project, writing only
// when there is no .gitattributes yet. An existing file is the human's —
// byte for byte, never backed up, never rewritten — and the report names it
// the way the .gitignore path names a block that is already there. A
// brand-new file needs no backup either.
func (r *runner) writeAttributes() *Result {
	path := filepath.Join(r.dir, attributesFile)

	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked("could not check " + attributesFile + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}
	if exists {
		r.lines = append(r.lines, attributesFile+": unchanged, it is already here and init does not rewrite it")
		return nil
	}

	if err := r.files.Write(path, []byte(attributesLine+"\n")); err != nil {
		problem := blocked("could not write " + attributesFile + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}

	r.changed = append(r.changed, attributesFile)
	r.lines = append(r.lines, attributesFile+": created with the odachi line: "+attributesLine+" keeps line endings LF on every platform")
	return nil
}
