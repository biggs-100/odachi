package cli

import "github.com/biggs-100/odachi/internal/domain/oneline"

// OneLine keeps a CLI message on one line whatever an adapter said.
func OneLine(message string) string {
	return oneline.Line(message)
}
