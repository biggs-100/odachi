package verify

import (
	"path"
	"strings"
)

// Change kinds drive the verifier's policy: what evidence a change owes depends
// on what kind of file and requirement moved.
const (
	KindCode           = "code"
	KindPromptContract = "prompt-contract"
	KindExternalTool   = "external-tool"
	KindUserFix        = "user-fix"
)

// ChangeKind classifies a candidate from its changed paths and the requirement
// in the human's words. It is deterministic and has no side effects.
func ChangeKind(changed []string, requirement string) string {
	for _, p := range changed {
		if isPromptContractPath(p) {
			return KindPromptContract
		}
	}
	onlyTaskDocs := len(changed) > 0
	for _, p := range changed {
		if !isTaskOrBriefPath(p) {
			onlyTaskDocs = false
			break
		}
	}
	if onlyTaskDocs {
		return KindPromptContract
	}
	for _, p := range changed {
		if isExternalToolPath(p) {
			return KindExternalTool
		}
	}
	lower := strings.ToLower(requirement)
	for _, word := range []string{"bug", "reported", "regression", "fix", "fails", "failure", "arregla", "corrige", "corregir", "falla", "fallo"} {
		if containsWord(lower, word) {
			return KindUserFix
		}
	}
	return KindCode
}

func containsWord(text, word string) bool {
	for start := 0; start < len(text); {
		idx := strings.Index(text[start:], word)
		if idx < 0 {
			return false
		}
		idx += start
		beforeOK := idx == 0 || !isWordByte(text[idx-1])
		after := idx + len(word)
		afterOK := after >= len(text) || !isWordByte(text[after])
		if beforeOK && afterOK {
			return true
		}
		start = idx + 1
	}
	return false
}

func isWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_'
}

// HideTaskDocs removes task-document paths and diff sections from the baseline
// view: the task document is the specification the prompt already quotes, and
// including other features' documents would leak their requirements into this
// verification's prompt.
func HideTaskDocs(paths []string, diff string) ([]string, string) {
	kept := make([]string, 0, len(paths))
	for _, p := range paths {
		if !isTaskDocPath(p) {
			kept = append(kept, p)
		}
	}
	if strings.TrimSpace(diff) == "" {
		return kept, diff
	}
	lines := strings.SplitAfter(diff, "\n")
	var out strings.Builder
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
		if !isTaskDocPath(diffSectionPath(lines[i:j])) {
			for _, line := range lines[i:j] {
				out.WriteString(line)
			}
		}
		i = j
	}
	return kept, out.String()
}

func isTaskOrBriefPath(raw string) bool {
	p := strings.ToLower(strings.TrimPrefix(strings.ReplaceAll(raw, `\`, "/"), "./"))
	return path.Base(p) == "brief.md" || strings.HasPrefix(p, "odd/tasks/")
}

func isTaskDocPath(raw string) bool {
	p := strings.ToLower(strings.TrimPrefix(strings.ReplaceAll(raw, `\`, "/"), "./"))
	return strings.HasPrefix(p, "odd/tasks/")
}

func diffSectionPath(block []string) string {
	for _, line := range block {
		line = strings.TrimSuffix(line, "\n")
		if strings.HasPrefix(line, "+++ b/") {
			return strings.TrimPrefix(line, "+++ b/")
		}
		if strings.HasPrefix(line, "--- a/") {
			return strings.TrimPrefix(line, "--- a/")
		}
	}
	return ""
}

func isPromptContractPath(raw string) bool {
	p := strings.ToLower(strings.TrimPrefix(strings.ReplaceAll(raw, `\`, "/"), "./"))
	base := path.Base(p)
	if base == "agents.md" || base == "claude.md" || base == "skill.md" {
		return true
	}
	return strings.HasPrefix(p, "skills/") || strings.Contains(p, "/skills/")
}

func isExternalToolPath(raw string) bool {
	p := strings.ToLower(strings.TrimPrefix(strings.ReplaceAll(raw, `\`, "/"), "./"))
	base := path.Base(p)
	switch base {
	case "go.mod", "go.sum", "package.json", "package-lock.json", "pnpm-lock.yaml", "yarn.lock",
		"bun.lockb", "pyproject.toml", "requirements.txt", "cargo.toml", "cargo.lock",
		"gemfile", "gemfile.lock", "composer.json", "composer.lock", "dockerfile", "makefile":
		return true
	}
	if strings.HasPrefix(p, ".github/workflows/") || strings.HasPrefix(p, "scripts/") {
		return true
	}
	switch path.Ext(p) {
	case ".sh", ".ps1", ".bat", ".cmd":
		return true
	}
	return false
}
