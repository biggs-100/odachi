package doctor

import (
	"os"
	"testing"
)

// TestMain clears ODACHI_HOME for the package: the resolution doctor
// performs reads the machine layer through that variable first, and a
// developer who exports it must not leak machine policy into fixtures
// whose home is the fake "hogar". The fake disk port makes any real path
// miss anyway; this keeps the resolved global path deterministic too.
func TestMain(m *testing.M) {
	previous, had := os.LookupEnv("ODACHI_HOME")
	_ = os.Setenv("ODACHI_HOME", "")
	code := m.Run()
	if had {
		_ = os.Setenv("ODACHI_HOME", previous)
	} else {
		_ = os.Unsetenv("ODACHI_HOME")
	}
	os.Exit(code)
}
