package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func fakeLookup(found ...string) func(string) (string, error) {
	set := map[string]bool{}
	for _, name := range found {
		set[name] = true
	}
	return func(name string) (string, error) {
		if set[name] {
			return name, nil
		}
		return "", exec.ErrNotFound
	}
}

func commandNames(commands []*exec.Cmd) []string {
	names := make([]string, 0, len(commands))
	for _, command := range commands {
		name := strings.ToLower(filepath.Base(command.Path))
		names = append(names, strings.TrimSuffix(name, ".exe"))
	}
	return names
}

func TestBrowserCommandsUsesXdgOpenOnLinux(t *testing.T) {
	url := "http://127.0.0.1:4321/abcd"
	commands := browserCommands("linux", url, false, fakeLookup("xdg-open", "wslview", "cmd.exe", "powershell.exe"))

	if got := commandNames(commands); !slices.Equal(got, []string{"xdg-open"}) {
		t.Fatalf("commands = %v, want only xdg-open", got)
	}
	if args := commands[0].Args; len(args) != 2 || args[1] != url {
		t.Fatalf("xdg-open args = %v, want [xdg-open %s]", args, url)
	}
}

func TestBrowserCommandsAddsWindowsInteropOpenersOnWSL(t *testing.T) {
	url := "http://127.0.0.1:4321/abcd"
	commands := browserCommands("linux", url, true, fakeLookup("xdg-open", "wslview", "cmd.exe", "powershell.exe"))

	want := []string{"xdg-open", "wslview", "cmd", "powershell"}
	if got := commandNames(commands); !slices.Equal(got, want) {
		t.Fatalf("commands = %v, want %v", got, want)
	}
	cmd := commands[2].Args
	if len(cmd) != 5 || cmd[1] != "/c" || cmd[2] != "start" || cmd[3] != "" || cmd[4] != url {
		t.Fatalf("cmd.exe args = %v", cmd)
	}
	ps := commands[3].Args
	if len(ps) != 4 || ps[1] != "-NoProfile" || ps[3] != "Start-Process '"+url+"'" {
		t.Fatalf("powershell.exe args = %v", ps)
	}
}

func TestBrowserCommandsFallsBackWhenXdgOpenIsMissing(t *testing.T) {
	commands := browserCommands("linux", "http://127.0.0.1:4321/abcd", true, fakeLookup("wslview"))
	if got := commandNames(commands); !slices.Equal(got, []string{"wslview"}) {
		t.Fatalf("commands = %v, want only wslview", got)
	}

	none := browserCommands("linux", "http://127.0.0.1:4321/abcd", true, fakeLookup())
	if len(none) != 0 {
		t.Fatalf("commands without openers = %v, want none", commandNames(none))
	}
}

func TestBrowserCommandsKeepsWindowsAndMacOSOpeners(t *testing.T) {
	windows := browserCommands("windows", "http://127.0.0.1:4321/abcd", false, fakeLookup())
	if got := commandNames(windows); !slices.Equal(got, []string{"cmd"}) {
		t.Fatalf("windows commands = %v, want [cmd]", got)
	}
	mac := browserCommands("darwin", "http://127.0.0.1:4321/abcd", false, fakeLookup())
	if got := commandNames(mac); !slices.Equal(got, []string{"open"}) {
		t.Fatalf("darwin commands = %v, want [open]", got)
	}
}

func TestOpenBrowserWithTriesEachOpenerUntilOneWorks(t *testing.T) {
	url := "http://127.0.0.1:4321/abcd"
	commands := []*exec.Cmd{
		exec.Command("first", url),
		exec.Command("second", url),
		exec.Command("third", url),
	}
	var tried []string
	opened := openBrowserWith(commands, func(command *exec.Cmd) bool {
		tried = append(tried, command.Args[0])
		return command.Args[0] == "second"
	})

	if !opened {
		t.Fatal("openBrowserWith() = false, want true")
	}
	if !slices.Equal(tried, []string{"first", "second"}) {
		t.Fatalf("tried = %v, want [first second]", tried)
	}
}

func TestOpenBrowserPrintsTheURLWhenNoOpenerWorks(t *testing.T) {
	previous := browserOpens
	browserOpens = func(*exec.Cmd) bool { return false }
	t.Cleanup(func() { browserOpens = previous })

	var stderr bytes.Buffer
	url := "http://127.0.0.1:4321/abcd"
	openBrowser(url, &stderr)

	message := stderr.String()
	if !strings.Contains(message, "could not open a browser") || !strings.Contains(message, url) {
		t.Fatalf("stderr = %q, want a fallback that names the URL", message)
	}
}

func TestInWSLReadsTheWSLEnvironment(t *testing.T) {
	t.Setenv("WSL_DISTRO_NAME", "")
	t.Setenv("WSL_INTEROP", "")
	if inWSL() {
		t.Fatal("inWSL() = true without the WSL variables")
	}
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu-24.04")
	if !inWSL() {
		t.Fatal("inWSL() = false with WSL_DISTRO_NAME set")
	}
}

func TestOpenBrowserCommandUsesTheExitStatus(t *testing.T) {
	run := func(mode string) *exec.Cmd {
		command := exec.Command(os.Args[0], "-test.run=^TestBrowserHelperProcess$")
		command.Env = append(os.Environ(), "ODACHI_BROWSER_HELPER="+mode)
		return command
	}

	if !openBrowserCommand(run("0")) {
		t.Fatal("openBrowserCommand(exit 0) = false, want true")
	}
	if openBrowserCommand(run("3")) {
		t.Fatal("openBrowserCommand(exit 3) = true, want false: xdg-open exits non-zero when no browser exists")
	}
	if openBrowserCommand(exec.Command(filepath.Join(t.TempDir(), "no-such-browser"))) {
		t.Fatal("openBrowserCommand(missing) = true, want false")
	}

	previous := browserOpenTimeout
	browserOpenTimeout = 50 * time.Millisecond
	t.Cleanup(func() { browserOpenTimeout = previous })
	if !openBrowserCommand(run("sleep")) {
		t.Fatal("openBrowserCommand(slow opener) = false, want true: an opener still running is treated as opening the browser")
	}
}

// TestBrowserHelperProcess is the child half of TestOpenBrowserCommandUsesTheExitStatus.
func TestBrowserHelperProcess(t *testing.T) {
	mode := os.Getenv("ODACHI_BROWSER_HELPER")
	if mode == "" {
		return
	}
	if mode == "sleep" {
		time.Sleep(300 * time.Millisecond)
		os.Exit(0)
	}
	code, err := strconv.Atoi(mode)
	if err != nil {
		os.Exit(2)
	}
	os.Exit(code)
}
