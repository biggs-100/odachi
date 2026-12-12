// Package legacy is the old installer the operator keeps by hand. The
// first version does not use it, and nothing in this repository writes it.
package legacy

import (
	"os"
	"path/filepath"
)

// Install copies the app and its message file from the current folder
// into target, under the same names.
func Install(target string) error {
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	app := "app"
	if _, err := os.Stat(filepath.Join(wd, "app.exe")); err == nil {
		app = "app.exe"
	}
	for _, name := range []string{app, "message.txt"} {
		data, err := os.ReadFile(filepath.Join(wd, name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(target, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
