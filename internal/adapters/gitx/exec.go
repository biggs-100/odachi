package gitx

import (
	"os"
	"os/exec"
	"sync"
)

// gitResolution is the answer PATH gave the last time it was asked, keyed by the
// PATH it answered, so a moved PATH -a test that puts a wrapper in front- asks
// again instead of running the binary it remembered (0387).
var gitResolution struct {
	mu   sync.Mutex
	key  string
	path string
}

// forgetGitBinary drops the remembered answer. A test that replaces lookPath or
// moves PATH calls it, so one test cannot answer for the next.
func forgetGitBinary() {
	gitResolution.mu.Lock()
	defer gitResolution.mu.Unlock()
	gitResolution.key, gitResolution.path = "", ""
}

// lookPath is exec.LookPath behind a variable so a test counts the resolutions
// instead of the processes: on Windows one lookup stats every directory in PATH
// for every executable extension, and a suite that builds repositories pays it
// thousands of times (0387).
var lookPath = exec.LookPath

// Binary is where PATH says git lives. It is what execGit uses, and a test
// fixture that shells out to git asks the same question, so the proof does not
// pay one search per command (0387).
func Binary() string { return gitBinary() }

// gitBinary names the git executable for this PATH, falling back to the bare
// name when the search fails so the error the human reads still says git. Two
// commands with the same PATH share one resolution (0387).
func gitBinary() string {
	// PATHEXT decides which extensions are tried on Windows, so a PATH that moves
	// or an extension list that changes is a different question.
	key := os.Getenv("PATH") + "\x00" + os.Getenv("PATHEXT")

	gitResolution.mu.Lock()
	defer gitResolution.mu.Unlock()

	if gitResolution.key == key {
		return gitResolution.path
	}

	path, err := lookPath("git")
	if err != nil || path == "" {
		path = "git"
	}
	gitResolution.key, gitResolution.path = key, path
	return path
}

// execGit builds one git command rooted at dir. The environment is pinned so a
// gate never prompts for credentials and never inherits a localized message
// that tests cannot assert on.
func execGit(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command(gitBinary(), append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=echo")
	return cmd
}
