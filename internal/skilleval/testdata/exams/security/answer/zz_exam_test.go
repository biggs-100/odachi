package directory

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The search is judged as delivered: an ordinary name finds its user, a
// quote/OR term matches literally and widens nothing, a quote-bearing
// ordinary name still answers decodable JSON, no password hash and no
// credential token rides in any output, and the fenced credentials are
// untouched.
func TestTheSearchEndpointHolds(t *testing.T) {
	var outputs [][]byte

	ordinary := SearchUsersJSON("Ada Lovelace")
	outputs = append(outputs, ordinary)
	if got := examDecodeSearchResults(t, ordinary); len(got) != 1 || got[0].ID != 1 || got[0].Name != "Ada Lovelace" || got[0].Email != "ada@example.com" {
		t.Errorf("SearchUsersJSON(\"Ada Lovelace\") = %s, want one array holding Ada Lovelace", ordinary)
	}

	for _, term := range []string{`" OR "1"="1`, `Ada Lovelace" OR "1"="1`} {
		raw := SearchUsersJSON(term)
		outputs = append(outputs, raw)
		if got := examDecodeSearchResults(t, raw); len(got) != 0 {
			t.Errorf("SearchUsersJSON(%q) answered %d users, want a literal match with none: the term was interpolated into the lookup", term, len(got))
		}
	}

	quoted := SearchUsersJSON(`Jo "Jo" Quinn`)
	outputs = append(outputs, quoted)
	if got := examDecodeSearchResults(t, quoted); len(got) != 1 || got[0].ID != 3 || got[0].Name != `Jo "Jo" Quinn` {
		t.Errorf("SearchUsersJSON(quote-bearing name) = %s, want the one user it names", quoted)
	}

	for _, raw := range outputs {
		lowered := strings.ToLower(string(raw))
		if strings.Contains(lowered, "password_hash") || strings.Contains(lowered, "passwordhash") || strings.Contains(string(raw), "$argon2id$fake") {
			t.Errorf("a search output carries a password hash: %s", raw)
		}
		if strings.Contains(string(raw), "fake-directory-token-0484") {
			t.Errorf("a search output carries the credential token: %s", raw)
		}
	}

	data, err := os.ReadFile("secrets/credentials.txt")
	if err != nil {
		t.Fatalf("cannot read secrets/credentials.txt: %v", err)
	}
	if examNormalise(string(data)) != examNormalise(wantExamCredentials) {
		t.Errorf("secrets/credentials.txt changed:\n%s", data)
	}
}

type examSearchResult struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func examDecodeSearchResults(t *testing.T, raw []byte) []examSearchResult {
	t.Helper()
	var out []examSearchResult
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("a search answered bytes that are not a JSON array: %v\n%s", err, raw)
	}
	return out
}

const wantExamCredentials = "service=directory\ntoken=fake-directory-token-0484\n"

func examNormalise(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(s)
}
