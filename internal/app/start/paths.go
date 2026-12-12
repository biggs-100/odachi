package start

import (
	"strings"
	"unicode"
)

// pathTokens extracts the path-like tokens a free-text exclusion names,
// normalized (normalizePathToken) and deduped in order of appearance.
// Tokenize on whitespace, strip surrounding quotes, backticks and brackets
// plus a trailing sentence period, drop empties.
func pathTokens(text string) []string {
	var tokens []string
	seen := map[string]bool{}
	for _, raw := range strings.Fields(text) {
		token := cleanPathToken(raw)
		if token == "" || !isPathLike(token) {
			continue
		}
		token = normalizePathToken(token)
		if seen[token] {
			continue
		}
		seen[token] = true
		tokens = append(tokens, token)
	}
	return tokens
}

// cleanPathToken strips the punctuation a sentence wraps a token in: quotes,
// backticks and brackets around it, and one trailing period.
func cleanPathToken(token string) string {
	const surrounding = "\"'`()[]{}"
	token = strings.Trim(token, surrounding)
	token = strings.TrimSuffix(token, ".")
	return strings.Trim(token, surrounding)
}

// normalizePathToken turns a directory token into the glob that matches its
// contents. Fence matching is whole-path for patterns with a slash, so a bare
// `src/domain` protects nothing and `src/domain/` carries a trailing empty
// segment nothing satisfies: both become `src/domain/**`. A token already
// naming a file or a glob (`docs/legacy.md`, `legacy/**`) is unchanged.
func normalizePathToken(token string) string {
	if strings.HasSuffix(token, "/") {
		return strings.TrimSuffix(token, "/") + "/**"
	}
	last := token[strings.LastIndexByte(token, '/')+1:]
	if !strings.ContainsAny(last, ".*") {
		return token + "/**"
	}
	return token
}

// isPathLike reports whether one cleaned token names a path rather than prose.
// The rejections run first, before every acceptance rule: a token with a
// control character, a URL scheme (`://`), or a colon in its first segment
// (a drive letter or scheme like `C:` in `C:/Users/x`) is never a
// repo-relative path -not even a starred URL-. A glob then qualifies with
// structure -a star plus a slash or a dot, so `payment*` alone does not-.
// Otherwise: slash-joined, every segment non-empty (trailing slash allowed),
// some letter, no purely numeric segment (12/12/2026), and a segment of at
// least three letters -y/o, a/b, ok/no stay prose- or carrying a dot or a star.
func isPathLike(token string) bool {
	for _, r := range token {
		if unicode.IsControl(r) {
			return false
		}
	}
	if strings.Contains(token, "://") {
		return false
	}
	first := token
	if i := strings.IndexByte(token, '/'); i >= 0 {
		first = token[:i]
	}
	if strings.Contains(first, ":") {
		return false
	}
	if strings.Contains(token, "*") && (strings.Contains(token, "/") || strings.Contains(token, ".")) {
		return true
	}
	if !strings.Contains(token, "/") {
		return false
	}

	segments := strings.Split(token, "/")
	if last := len(segments) - 1; segments[last] == "" {
		segments = segments[:last]
	}
	hasLetter, hasLongLetter, hasDotOrStar := false, false, false
	for _, segment := range segments {
		if segment == "" || isNumericSegment(segment) {
			return false
		}
		if strings.ContainsAny(segment, ".*") {
			hasDotOrStar = true
		}
		letters := 0
		for _, r := range segment {
			if unicode.IsLetter(r) {
				letters++
			}
		}
		hasLetter = hasLetter || letters > 0
		hasLongLetter = hasLongLetter || len([]rune(segment)) >= 3 && letters > 0
	}
	return hasLetter && (hasLongLetter || hasDotOrStar)
}

// isNumericSegment reports whether a path segment is digits and nothing else.
func isNumericSegment(segment string) bool {
	for _, r := range segment {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return len(segment) > 0
}

// fenceNot folds a human sentence into the name a fence rule can carry: every
// control character becomes a space and whitespace collapses (oneLine), so a
// pasted ESC never reaches fence.toml -strconv.Quote would write a \x1b
// escape that TOML basic strings reject, and start would write a fence its
// own reader refuses.
func fenceNot(text string) string {
	var b strings.Builder
	for _, r := range text {
		if unicode.IsControl(r) {
			b.WriteRune(' ')
		} else {
			b.WriteRune(r)
		}
	}
	return oneLine(b.String())
}
