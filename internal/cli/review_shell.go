package cli

import "github.com/biggs-100/odachi/internal/adapters/shellcmd"

// ReviewShell is the review lane's shell: a reviewer may wait on a remote model
// and print only when the answer is ready, so it carries no silence clock and
// the total --timeout remains its only stop. skills eval keeps Shell.RunInput
// and its model silence budgets.
type ReviewShell struct{ Shell }

func (ReviewShell) RunInput(dir, command, input string, timeoutSeconds int) (string, string, int, bool, error) {
	return shellcmd.RunInputNoSilence(dir, command, input, timeoutSeconds)
}
