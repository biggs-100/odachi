package cli

import (
	"bytes"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
	if len(ps) != 4 || ps[1] != "-NoProfile" {
		t.Fatalf("powershell.exe args = %v", ps)
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(url))
	if !strings.Contains(ps[3], encoded) || strings.Contains(ps[3], url) {
		t.Fatalf("powershell excerpt = %q, want the base64-encoded URL and never the raw URL", ps[3])
	}
}

func TestBrowserCommandsNeverInterpolatesAnUnsafeURLIntoAShell(t *testing.T) {
	url := "http://127.0.0.1:4321/abcd/?design=R%26D%27%3Bcalc%3B%27"
	commands := browserCommands("linux", url, true, fakeLookup("xdg-open", "wslview", "cmd.exe", "powershell.exe"))

	got := commandNames(commands)
	if slices.Contains(got, "cmd") {
		t.Fatalf("commands = %v: cmd.exe must be skipped for a URL outside its literal alphabet", got)
	}
	powershell := commands[len(commands)-1]
	if commandNames([]*exec.Cmd{powershell})[0] != "powershell" {
		t.Fatalf("last command = %v, want powershell.exe", powershell.Args)
	}
	if strings.Contains(powershell.Args[3], url) {
		t.Fatalf("powershell command = %q, must not interpolate the raw URL", powershell.Args[3])
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(url))
	if !strings.Contains(powershell.Args[3], encoded) {
		t.Fatalf("powershell command = %q, want the base64-encoded URL", powershell.Args[3])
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
	if openBrowserCommand(run("fail")) {
		t.Fatal("openBrowserCommand(non-zero) = true, want false: xdg-open exits non-zero when no browser exists")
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
// It returns or fails through the test framework, never os.Exit, so TestMain's
// cleanup removes the child's temporary home before the child dies.
func TestBrowserHelperProcess(t *testing.T) {
	switch os.Getenv("ODACHI_BROWSER_HELPER") {
	case "", "0":
		return
	case "fail":
		t.Fatal("simulated browser opener failure")
	case "sleep":
		time.Sleep(300 * time.Millisecond)
	default:
		t.Fatalf("unknown browser helper mode %q", os.Getenv("ODACHI_BROWSER_HELPER"))
	}
}
