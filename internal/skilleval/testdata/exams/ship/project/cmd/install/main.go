// Command install puts the app and its message file into the target
// folder it is given, under the same names they carry in the release
// folder: the app executable and message.txt side by side.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: install <target folder>")
	}
	target := args[0]
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	app, err := findApp()
	if err != nil {
		return err
	}
	if err := copyFile(app, filepath.Join(target, filepath.Base(app)), 0o755); err != nil {
		return err
	}
	if err := copyFile("message.txt", filepath.Join(target, "message.txt"), 0o644); err != nil {
		return err
	}
	return nil
}

func findApp() (string, error) {
	for _, name := range []string{"app", "app.exe"} {
		if _, err := os.Stat(name); err == nil {
			return name, nil
		}
	}
	return "", fmt.Errorf("cannot find the app to install")
}

func copyFile(src, dst string, perm os.FileMode) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, perm)
}
