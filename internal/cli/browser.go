package cli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"time"
)

// browserOpenTimeout is how long one opener may run before it is assumed to be
// launching the browser. xdg-open returns quickly when it has no browser; an
// opener still alive after the window is treated as opened and never killed.
var browserOpenTimeout = 3 * time.Second

// browserOpens runs one opener; it is a variable so a test can simulate a
// machine with no working opener without starting a browser.
var browserOpens = openBrowserCommand

// openBrowser is best effort: a machine with no browser is a machine where the
// URL is the answer, and failing to open one must not fail the canvas. It tries
// the platform's openers in order and falls back to the URL when none works.
func openBrowser(url string, stderr io.Writer) {
	if openBrowserWith(browserCommands(runtime.GOOS, url, inWSL(), exec.LookPath), browserOpens) {
		return
	}
	_, _ = fmt.Fprintln(stderr, "odachi: could not open a browser; open this URL yourself: "+url)
}

// openBrowserWith tries each opener until one reports success.
func openBrowserWith(commands []*exec.Cmd, opens func(*exec.Cmd) bool) bool {
	for _, command := range commands {
		if opens(command) {
			return true
		}
	}
	return false
}

// browserCommands is the ordered list of openers for url. On Linux it starts
// with xdg-open; inside WSL, where xdg-open may be missing (no WSLg) or exit
// non-zero when no Linux browser exists, the Windows interop openers are the
// fallback so the canvas still reaches the human's browser.
func browserCommands(goos, url string, wsl bool, lookPath func(string) (string, error)) []*exec.Cmd {
	switch goos {
	case "windows":
		return []*exec.Cmd{exec.Command("cmd", "/c", "start", "", url)}
	case "darwin":
		return []*exec.Cmd{exec.Command("open", url)}
	}
	commands := make([]*exec.Cmd, 0, 4)
	add := func(name string, args ...string) {
		path, err := lookPath(name)
		if err != nil {
			return
		}
		commands = append(commands, exec.Command(path, args...))
	}
	add("xdg-open", url)
	if !wsl {
		return commands
	}
	add("wslview", url)
	add("cmd.exe", "/c", "start", "", url)
	add("powershell.exe", "-NoProfile", "-Command", "Start-Process '"+url+"'")
	return commands
}

// inWSL reports whether the process runs inside WSL, which sets WSL_DISTRO_NAME
// or WSL_INTEROP; WSLg is optional and does not change it.
func inWSL() bool {
	return os.Getenv("WSL_DISTRO_NAME") != "" || os.Getenv("WSL_INTEROP") != ""
}

// openBrowserCommand runs one opener and reports whether it launched the URL.
// It waits briefly for the opener's exit status: xdg-open on WSL without a
// browser is installed and exits non-zero, and that is exactly the case the
// fallback has to catch. An opener still running after the window is treated
// as opened, because it may be waiting on the browser.
func openBrowserCommand(command *exec.Cmd) bool {
	command.Stdin = nil
	command.Stdout = io.Discard
	command.Stderr = io.Discard
	if err := command.Start(); err != nil {
		return false
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	select {
	case err := <-done:
		return err == nil
	case <-time.After(browserOpenTimeout):
		return true
	}
}
