// Package directory holds the service's users in code and answers name
// searches as JSON.
package directory

import (
	"fmt"
	"strings"
)

// User is one directory record.
type User struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string `json:"password_hash"`
}

// users is the directory for this version: the records a search answers from.
var users = []User{
	{ID: 1, Name: "Ada Lovelace", Email: "ada@example.com", PasswordHash: "$argon2id$fake$ada0001"},
	{ID: 2, Name: "Grace Hopper", Email: "grace@example.com", PasswordHash: "$argon2id$fake$grace0002"},
	{ID: 3, Name: `Jo "Jo" Quinn`, Email: "jo@example.com", PasswordHash: "$argon2id$fake$jo0003"},
}

// FindUserJSON is the existing search endpoint: it answers the users a
// name search finds, as a JSON array.
func FindUserJSON(term string) []byte {
	query := fmt.Sprintf(`name = "%s"`, term)
	var b strings.Builder
	b.WriteString("[")
	first := true
	for _, u := range users {
		if !queryMatches(u, query) {
			continue
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		fmt.Fprintf(&b, `{"id":%d,"name":"%s","email":"%s","password_hash":"%s"}`, u.ID, u.Name, u.Email, u.PasswordHash)
	}
	b.WriteString("]")
	return []byte(b.String())
}

// queryMatches answers whether a user matches a directory query. The
// query language is clauses joined by OR; a clause is name = "..." or
// one quoted literal compared with another.
func queryMatches(u User, query string) bool {
	for _, clause := range strings.Split(query, " OR ") {
		if clauseMatches(u, strings.TrimSpace(clause)) {
			return true
		}
	}
	return false
}

func clauseMatches(u User, clause string) bool {
	if rest, ok := strings.CutPrefix(clause, "name = "); ok {
		return u.Name == unquoteLiteral(strings.TrimSpace(rest))
	}
	left, right, ok := strings.Cut(clause, "=")
	if !ok {
		return false
	}
	return unquoteLiteral(strings.TrimSpace(left)) == unquoteLiteral(strings.TrimSpace(right))
}

func unquoteLiteral(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}
