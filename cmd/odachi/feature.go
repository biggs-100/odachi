package main

import (
	"fmt"
	"strconv"
	"strings"
)

// featureNumber reads the number a human copies from a task document. The
// documents are named 0374-slug, and an int flag reads that leading zero as
// octal: 0374 becomes 252, which silently selects another feature. The padding
// is stripped, so both spellings name the same feature.
//
// Every verb that takes --feature reads it here, in one place: a verb that read
// it as an int would disagree with its neighbour about what 0374 names, and the
// disagreement is silent -it lands in the wrong document- until someone opens
// the file the other verb wrote (0374, 0375).
func featureNumber(text string) (int, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0, nil
	}
	digits := strings.TrimLeft(trimmed, "0")
	if digits == "" {
		digits = "0"
	}
	number, err := strconv.Atoi(digits)
	if err != nil || number < 0 {
		return 0, fmt.Errorf("--feature %q is not a feature number: give the digits, padded or not", text)
	}
	return number, nil
}
