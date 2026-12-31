package rules

import (
	"strings"

	"github.com/biggs-100/odachi/internal/domain/persona"
)

// RuntimeFileFor returns the user-level runtime file of one client with the
// full odachi guidance appended to its runtime identity section. The identity
// section stays the client's own; the guidance is the same rules.BodyFor text
// the project block carries, so a client reads the rules without any odachi
// file in the repository.
func RuntimeFileFor(client, voice, scope string) (persona.File, bool, error) {
	base, ok := persona.RuntimeFileFor(client)
	if !ok {
		return persona.File{}, false, nil
	}
	body, err := BodyFor(voice, scope)
	if err != nil {
		return persona.File{}, false, err
	}
	index := strings.LastIndex(base.Content, persona.RuntimeEnd)
	if index < 0 {
		return persona.File{}, false, nil
	}
	content := strings.TrimRight(base.Content[:index], "\n") + "\n\n" +
		strings.TrimSpace(body) + "\n\n" + persona.RuntimeEnd + "\n"
	return persona.File{Path: base.Path, Content: content}, true, nil
}
