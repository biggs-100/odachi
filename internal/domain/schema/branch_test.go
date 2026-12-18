package schema_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/schema"
)

func TestANewerSchemaNamesTheCurrentBranchBinary(t *testing.T) {
	_, err := schema.Read(schema.Current + 1)
	if err == nil {
		t.Fatal("Read(future) = no error")
	}
	for _, want := range []string{"current branch binary", "ODACHI_BIN"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message = %q, want %q", err.Error(), want)
		}
	}
}
