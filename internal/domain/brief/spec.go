package brief

import (
	"fmt"
	"strconv"
	"strings"
)

// Block is one feature's block in brief.md: the specs its "What must
// exist" bullets name, in the order the human wrote them. S1 is the first
// bullet of the block, S2 the second, and the numbering restarts in every
// block (0496).
type Block struct {
	Number int
	Slug   string
	Specs  []string
}

// ParseBlock returns the block that belongs to one feature, matched by its
// number and, when the header carries one, its slug: "## 0496 ·
// los-pasos-de". The opening block of the brief -written before numbered
// blocks existed- belongs to the feature the title line names, so the
// first feature still resolves. A feature the brief carries no block for
// reports false; the union Parse has always returned is untouched.
func ParseBlock(md string, number int, slug string) (Block, bool) {
	slug = strings.TrimSpace(slug)

	var title string
	var initial, found []string
	var blockSlug string
	foundBlock := false
	inFound, inInitial, numberedSeen := false, true, false
	outcome := false
	var open *[]string

	for _, raw := range strings.Split(md, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" {
			open = nil
			continue
		}

		if strings.HasPrefix(line, "## ") {
			if num, headerSlug, isNumbered := numberedHeader(strings.TrimSpace(strings.TrimPrefix(line, "## "))); isNumbered {
				numberedSeen = true
				if inFound {
					break
				}
				inInitial = false
				outcome = false
				open = nil
				if num == number && (slug == "" || headerSlug == "" || headerSlug == slug) {
					inFound = true
					foundBlock = true
					blockSlug = headerSlug
				}
				continue
			}
			outcome = chapter(line) == "outcome"
			open = nil
			continue
		}
		if strings.HasPrefix(line, headerName) {
			title = strings.TrimSpace(strings.TrimPrefix(line, headerName))
			outcome = false
			open = nil
			continue
		}
		if strings.HasPrefix(line, "#") {
			outcome = false
			open = nil
			continue
		}

		if !strings.HasPrefix(line, "-") {
			if open != nil && len(*open) > 0 {
				(*open)[len(*open)-1] += " " + line
			}
			continue
		}

		item, ok := bullet(line)
		if !ok || !outcome {
			open = nil
			continue
		}
		switch {
		case inFound:
			found = append(found, item)
			open = &found
		case inInitial && !numberedSeen:
			initial = append(initial, item)
			open = &initial
		default:
			open = nil
		}
	}

	if foundBlock {
		if blockSlug == "" {
			blockSlug = slug
		}
		return Block{Number: number, Slug: blockSlug, Specs: found}, true
	}
	if slug != "" && title == slug {
		return Block{Number: number, Slug: slug, Specs: initial}, true
	}
	return Block{}, false
}

// numberedHeader reads a feature block header ("0496 · los-pasos-de") into
// its number and slug. A header whose first token is not a feature number
// -the canonical section headers start with a word- reports false.
func numberedHeader(header string) (int, string, bool) {
	token, rest, _ := strings.Cut(header, " ")
	token = strings.TrimSpace(strings.TrimSuffix(token, "·"))
	if len(token) < 4 {
		return 0, "", false
	}
	for _, r := range token {
		if r < '0' || r > '9' {
			return 0, "", false
		}
	}
	number, err := strconv.Atoi(token)
	if err != nil {
		return 0, "", false
	}
	slug := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest), "·"))
	if cut, _, found := strings.Cut(slug, "·"); found {
		slug = strings.TrimSpace(cut)
	}
	return number, slug, true
}

// Spec resolves one citation to the bullet it names, by order in the
// block. An unknown or malformed citation resolves to nothing.
func (b Block) Spec(id string) (string, bool) {
	return ResolveSpec(b.Specs, id)
}

// ResolveSpec resolves one citation against a list of spec texts held in
// order -the bullets of a block, or a light feature's one line- without
// needing the block that produced the list.
func ResolveSpec(specs []string, id string) (string, bool) {
	n, ok := specNumber(id)
	if !ok || n < 1 || n > len(specs) {
		return "", false
	}
	return specs[n-1], true
}

// specNumber reads the n of an S<n> citation, case aside.
func specNumber(id string) (int, bool) {
	id = strings.ToUpper(strings.TrimSpace(id))
	if len(id) < 2 || id[0] != 'S' {
		return 0, false
	}
	for _, r := range id[1:] {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(id[1:])
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}

// SpecRange names the specs a count of bullets carries, the way a refusal
// reads them: "S1..S3" for three, "S1" for one, "none" for none.
func SpecRange(count int) string {
	switch {
	case count <= 0:
		return "none"
	case count == 1:
		return "S1"
	default:
		return fmt.Sprintf("S1..S%d", count)
	}
}
