// Package shellpath owns the marked block odachi writes into a shell startup
// file so a new shell keeps the odachi binary on PATH, and the rules that
// decide which file a shell reads and whether it may be edited safely.
package shellpath

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Begin and End delimit the one block odachi owns inside a startup file. Every
// other byte of the file belongs to the human.
const (
	Begin = "# >>> odachi managed PATH >>>"
	End   = "# <<< odachi managed PATH <<<"
)

// Kind is the syntax a startup file reads.
type Kind string

const (
	// POSIX is bash, zsh, sh, dash and ksh.
	POSIX Kind = "posix"
	// Fish is fish's own conf.d file.
	Fish Kind = "fish"
)

// Target is the startup file chosen for a shell.
type Target struct {
	// Path is the file on disk.
	Path string
	// Display is the short name a human reads: ~/.profile, ~/.zprofile,
	// ~/.config/fish/conf.d/odachi.fish.
	Display string
	// Kind is the syntax the file reads.
	Kind Kind
}

// Plan chooses the startup file a shell reads when a new terminal starts.
// zdotDir is zsh's ZDOTDIR and xdgConfigHome fish's XDG_CONFIG_HOME; both
// travel as values so a test can pin every shell on every OS. exists says
// which files are already on disk: a bash login shell reads only the first of
// .bash_profile, .bash_login and .profile that exists, so creating
// .bash_profile over an existing .profile would shadow it (the WSL Ubuntu
// default). The second answer explains why no file was chosen when the shell
// is unknown; it is empty when a Target is returned.
func Plan(home, shell, zdotDir, xdgConfigHome string, exists func(string) bool) (Target, string) {
	home = strings.TrimSpace(home)
	if home == "" {
		return Target{}, "there is no home to resolve the shell startup file"
	}
	raw := strings.TrimSpace(shell)
	name := filepath.Base(raw)
	if raw == "" || name == "." || name == string(filepath.Separator) {
		return Target{}, "SHELL is not set"
	}

	switch name {
	case "bash":
		for _, candidate := range []string{".bash_profile", ".bash_login", ".profile"} {
			path := filepath.Join(home, candidate)
			if exists != nil && exists(path) {
				return Target{Path: path, Display: display(home, path), Kind: POSIX}, ""
			}
		}
		path := filepath.Join(home, ".profile")
		return Target{Path: path, Display: display(home, path), Kind: POSIX}, ""
	case "zsh":
		root := home
		if strings.TrimSpace(zdotDir) != "" {
			root = zdotDir
		}
		path := filepath.Join(root, ".zprofile")
		return Target{Path: path, Display: display(home, path), Kind: POSIX}, ""
	case "sh", "dash", "ksh":
		path := filepath.Join(home, ".profile")
		return Target{Path: path, Display: display(home, path), Kind: POSIX}, ""
	case "fish":
		root := filepath.Join(home, ".config")
		if strings.TrimSpace(xdgConfigHome) != "" {
			root = xdgConfigHome
		}
		path := filepath.Join(root, "fish", "conf.d", "odachi.fish")
		return Target{Path: path, Display: display(home, path), Kind: Fish}, ""
	default:
		return Target{}, fmt.Sprintf("the shell %q is not supported for automatic PATH persistence", raw)
	}
}

func display(home, path string) string {
	rel, err := filepath.Rel(home, path)
	if err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "~/" + filepath.ToSlash(rel)
	}
	return filepath.ToSlash(path)
}

// quote makes one shell word out of a path: single quotes in POSIX shells,
// backslash escapes inside single quotes in fish.
func quote(kind Kind, value string) string {
	if kind == Fish {
		replacer := strings.NewReplacer(`\`, `\\`, `'`, `\'`)
		return "'" + replacer.Replace(value) + "'"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// ExportLine is the one line that puts binDir at the front of PATH.
func ExportLine(kind Kind, binDir string) string {
	quoted := quote(kind, binDir)
	if kind == Fish {
		return "set -gx PATH " + quoted + " $PATH"
	}
	return "export PATH=" + quoted + `:"$PATH"`
}

// Render is the whole block, markers included, with LF endings and a trailing
// newline.
func Render(kind Kind, binDir string) string {
	return Begin + "\n" + ExportLine(kind, binDir) + "\n" + End + "\n"
}

type block struct {
	start int
	end   int
	dir   string
}

// splitLines keeps each line's own ending, so rewriting one block preserves
// every other byte of the file exactly as it was.
func splitLines(text string) []string {
	var lines []string
	for len(text) > 0 {
		i := strings.IndexByte(text, '\n')
		if i < 0 {
			lines = append(lines, text)
			break
		}
		lines = append(lines, text[:i+1])
		text = text[i+1:]
	}
	return lines
}

func findBlock(lines []string, kind Kind) (*block, error) {
	starts := []int{}
	ends := []int{}
	for i, line := range lines {
		switch strings.TrimRight(line, "\r\n") {
		case Begin:
			starts = append(starts, i)
		case End:
			ends = append(ends, i)
		}
	}
	if len(starts) == 0 && len(ends) == 0 {
		return nil, nil
	}
	if len(starts) != 1 || len(ends) != 1 || ends[0] != starts[0]+2 {
		return nil, fmt.Errorf("the odachi PATH block is malformed: expected one %q line, one export line and one %q line", Begin, End)
	}
	line := strings.TrimRight(lines[starts[0]+1], "\r\n")
	dir, err := parseExportLine(kind, line)
	if err != nil {
		return nil, err
	}
	return &block{start: starts[0], end: ends[0], dir: dir}, nil
}

// parseExportLine reads the directory back from the one line odachi writes.
// Anything else between the markers is an edited block and is refused instead
// of being overwritten: the human's bytes are never guessed.
func parseExportLine(kind Kind, line string) (string, error) {
	prefix, suffix := "export PATH='", `':"$PATH"`
	if kind == Fish {
		prefix, suffix = "set -gx PATH '", "' $PATH"
	}
	if !strings.HasPrefix(line, prefix) || !strings.HasSuffix(line, suffix) || len(line) < len(prefix)+len(suffix) {
		return "", fmt.Errorf("the odachi PATH block was edited: expected %q", ExportLine(kind, "<folder>"))
	}
	inner := line[len(prefix) : len(line)-len(suffix)]
	var out strings.Builder
	if kind == Fish {
		for i := 0; i < len(inner); i++ {
			if inner[i] == '\\' && i+1 < len(inner) {
				i++
				out.WriteByte(inner[i])
				continue
			}
			if inner[i] == '\'' {
				return "", fmt.Errorf("the odachi PATH block was edited: expected %q", ExportLine(kind, "<folder>"))
			}
			out.WriteByte(inner[i])
		}
		return out.String(), nil
	}
	for i := 0; i < len(inner); {
		if strings.HasPrefix(inner[i:], `'\''`) {
			out.WriteByte('\'')
			i += 4
			continue
		}
		if inner[i] == '\'' {
			return "", fmt.Errorf("the odachi PATH block was edited: expected %q", ExportLine(kind, "<folder>"))
		}
		out.WriteByte(inner[i])
		i++
	}
	return out.String(), nil
}

// Inspect reports the directory the managed block names and whether it exists.
// A malformed or edited block is an error, never a silent "not found".
func Inspect(content []byte, kind Kind) (binDir string, found bool, err error) {
	block, err := findBlock(splitLines(string(content)), kind)
	if err != nil {
		return "", false, err
	}
	if block == nil {
		return "", false, nil
	}
	return block.dir, true, nil
}

func validateDir(binDir string) error {
	if strings.TrimSpace(binDir) == "" {
		return fmt.Errorf("the binary folder is empty: there is nothing to put on PATH")
	}
	if strings.ContainsAny(binDir, "\r\n") {
		return fmt.Errorf("the binary folder contains a line break: it cannot be written safely in a shell list")
	}
	return nil
}

// Update returns the file with the managed block for binDir: appended when
// absent, replaced when it named another directory, and unchanged when it is
// already right. Every byte outside the block is preserved.
func Update(content []byte, kind Kind, binDir string) (updated []byte, changed bool, err error) {
	if err := validateDir(binDir); err != nil {
		return nil, false, err
	}
	lines := splitLines(string(content))
	block, err := findBlock(lines, kind)
	if err != nil {
		return nil, false, err
	}
	if block == nil {
		text := string(content)
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		return []byte(text + Render(kind, binDir)), true, nil
	}
	if block.dir == binDir {
		return content, false, nil
	}
	eol := "\n"
	if strings.HasSuffix(lines[block.start], "\r\n") {
		eol = "\r\n"
	}
	replacement := Begin + eol + ExportLine(kind, binDir) + eol + End + eol
	updatedText := strings.Join(lines[:block.start], "") + replacement + strings.Join(lines[block.end+1:], "")
	return []byte(updatedText), true, nil
}

// NamesDir reports whether a non-comment line of a profile already names
// binDir, literally or as a ~/$HOME/${HOME} form under home. It is the
// evidence for the default Ubuntu .profile, whose `if [ -d "$HOME/.local/bin" ]`
// block keeps the folder on PATH without odachi writing a second line.
func NamesDir(content []byte, home, binDir string) bool {
	binDir = strings.TrimSpace(binDir)
	if binDir == "" {
		return false
	}
	home = strings.TrimSpace(home)
	spellings := []string{filepath.ToSlash(binDir)}
	if home != "" {
		if rel, err := filepath.Rel(home, binDir); err == nil && rel != "." && rel != ".." &&
			!strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			slash := filepath.ToSlash(rel)
			spellings = append(spellings, "~/"+slash, "$HOME/"+slash, "${HOME}/"+slash)
		}
	}
	for _, raw := range strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		normalized := strings.ReplaceAll(line, `\`, "/")
		for _, spelling := range spellings {
			if spelling != "" && strings.Contains(normalized, spelling) {
				return true
			}
		}
	}
	return false
}
