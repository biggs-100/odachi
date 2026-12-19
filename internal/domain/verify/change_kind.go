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
	for _, p := range changed {
		if isExternalToolPath(p) {
			return KindExternalTool
		}
	}
	lower := strings.ToLower(requirement)
	for _, word := range []string{"bug", "reported", "regression", "fix", "fails", "failure", "arregla", "corrige", "corregir", "falla", "fallo"} {
		if strings.Contains(lower, word) {
			return KindUserFix
		}
	}
	return KindCode
}

func isPromptContractPath(raw string) bool {
	p := strings.ToLower(strings.TrimPrefix(strings.ReplaceAll(raw, `\`, "/"), "./"))
	base := path.Base(p)
	if base == "agents.md" || base == "claude.md" || base == "skill.md" || base == "brief.md" {
		return true
	}
	return strings.HasPrefix(p, "skills/") || strings.HasPrefix(p, "odd/tasks/")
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
