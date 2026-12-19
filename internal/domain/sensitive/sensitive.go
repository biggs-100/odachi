// Package sensitive owns one list for paths that must not reach a model, a
// scratch or a diagnostic line as raw content, and one redaction for paths and
// credential-shaped values.
package sensitive

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type pattern struct {
	exp  *regexp.Regexp
	repl string
}

var credentialPatterns = []pattern{
	{regexp.MustCompile(`(?i)\b(Bearer)\s+[A-Za-z0-9._~+/-]+=*`), "${1} [redacted]"},
	{regexp.MustCompile(`(?i)((?:password|passwd|secret|token|api[_-]?key|private[_-]?key|authorization)\s*[:=]\s*)("[^"]*"|'[^']*'|[^\s,;]+)`), "${1}[redacted]"},
}

// Path reports whether a repository-relative or filesystem path names a
// sensitive file or directory. Leading "./" and drive prefixes are ignored.
func Path(path string) bool {
	path = strings.TrimSpace(strings.ReplaceAll(path, `\`, "/"))
	if path == "" {
		return false
	}
	if volume := filepath.VolumeName(path); volume != "" {
		path = strings.TrimPrefix(path, volume)
		path = strings.TrimPrefix(path, "/")
	}
	parts := strings.Split(path, "/")
	for i, part := range parts {
		lower := strings.ToLower(part)
		switch lower {
		case ".ssh", ".aws", ".gnupg", "secrets":
			if i < len(parts)-1 {
				return true
			}
		}
		if i != len(parts)-1 || part == "" {
			continue
		}
		switch lower {
		case ".env", ".envrc", ".netrc", "auth.json", "credentials", "credentials.json":
			return true
		}
		if strings.HasPrefix(lower, ".env.") {
			return true
		}
		switch strings.ToLower(filepath.Ext(part)) {
		case ".pem", ".key", ".p12", ".pfx":
			return true
		}
	}
	return false
}

// Redact replaces the user's home with "~" and credential-shaped values in
// diagnostic lines. It never touches the raw bytes of a proof or command.
func Redact(text string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		for _, spelling := range []string{home, filepath.ToSlash(home)} {
			if spelling != "" {
				text = strings.ReplaceAll(text, spelling, "~")
			}
		}
	}
	return RedactCredentials(text)
}

// RedactCredentials replaces only credential-shaped values. It is the boundary
// for CLI diagnostics that must keep actionable file paths intact.
func RedactCredentials(text string) string {
	for _, p := range credentialPatterns {
		text = p.exp.ReplaceAllString(text, p.repl)
	}
	return text
}

// RedactDiff omits the content of unified diff sections whose path is
// sensitive, keeping a single named comment in their place.
func RedactDiff(diff string) (string, []string) {
	lines := strings.SplitAfter(diff, "\n")
	var out strings.Builder
	var skipped []string
	for i := 0; i < len(lines); {
		if !strings.HasPrefix(lines[i], "diff --git ") {
			out.WriteString(lines[i])
			i++
			continue
		}
		j := i + 1
		for j < len(lines) && !strings.HasPrefix(lines[j], "diff --git ") {
			j++
		}
		path := diffPath(lines[i:j])
		if path != "" && Path(path) {
			skipped = append(skipped, path)
			out.WriteString("diff --git a/" + path + " b/" + path + "\n")
			out.WriteString("# sensitive path omitted: " + path + "\n")
		} else {
			for _, line := range lines[i:j] {
				out.WriteString(line)
			}
		}
		i = j
	}
	return out.String(), skipped
}

func diffPath(block []string) string {
	for _, line := range block {
		line = strings.TrimSuffix(line, "\n")
		if strings.HasPrefix(line, "+++ b/") {
			return strings.TrimPrefix(line, "+++ b/")
		}
		if strings.HasPrefix(line, "--- a/") {
			return strings.TrimPrefix(line, "--- a/")
		}
	}
	if len(block) == 0 {
		return ""
	}
	header := strings.Fields(strings.TrimSpace(block[0]))
	if len(header) >= 4 && strings.HasPrefix(header[2], "a/") && strings.HasPrefix(header[3], "b/") {
		return strings.TrimPrefix(header[3], "b/")
	}
	return ""
}
