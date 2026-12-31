## Installer tests run the built odachi setup

- The `cmd/odachi` installer tests build the current binary and execute
  `install.sh`/`install.ps1`, which runs `odachi setup`. They must set both
  `HOME` and `USERPROFILE` (not `HOME` alone) to a throwaway folder; measured
  during feature 0567, the first proof wrote the user-level doors and runtime
  sections into the developer's real `~/.config/opencode/AGENTS.md`,
  `~/.claude/CLAUDE.md`, `~/.commandcode/AGENTS.md` and `~/.gemini/AGENTS.md`
  and widened `CLAUDE.md` to 0644. Fixed by redirecting both seams in
  `cmd/odachi/install_test.go` and `install_powershell_windows_test.go`; the
  runtime-section writer itself also switched to `WriteProfile` to keep an
  existing file's mode.
