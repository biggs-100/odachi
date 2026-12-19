package start_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/start"
)

func TestStartBriefPathRefusesASensitiveFile(t *testing.T) {
	t.Parallel()
	got := start.Run(start.Options{Dir: t.TempDir(), BriefPath: ".env", Machine: true}, nil, nil, nil)
	if got.Code == start.CodeOK || !strings.Contains(got.Message, "sensitive") {
		t.Fatalf("start with sensitive brief = %+v, want blocked before reading", got)
	}
}
