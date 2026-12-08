package cli

import "strings"

// StringList is a repeatable string flag: --done a --done b.
type StringList []string

func (l *StringList) String() string {
	return strings.Join(*l, ", ")
}

func (l *StringList) Set(value string) error {
	*l = append(*l, value)
	return nil
}
