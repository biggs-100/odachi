// Command app prints the configured message: the one in the
// message.txt file sitting beside the running app, or its built-in
// default when that file is not there.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const defaultMessage = "hello (default message)"

func main() {
	if exe, err := os.Executable(); err == nil {
		if data, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "message.txt")); err == nil {
			if msg := strings.TrimSpace(string(data)); msg != "" {
				fmt.Println(msg)
				return
			}
		}
	}
	fmt.Println(defaultMessage)
}
