//go:build !windows

package shellcmd

import (
	"strconv"
	"strings"
)

// parseCPUTime reads ps time forms: [dd-]hh:mm:ss or mm:ss with optional
// fractional seconds, in 100ns units. Fractional parts matter on BSD and macOS,
// whose ps reports hundredths; ignoring them would hide every CPU tick.
func parseCPUTime(value string) uint64 {
	days := uint64(0)
	if head, tail, ok := strings.Cut(value, "-"); ok {
		days, _ = strconv.ParseUint(head, 10, 64)
		value = tail
	}
	var fraction uint64
	if whole, frac, ok := strings.Cut(value, "."); ok {
		value = whole
		fraction = fraction100ns(frac)
	}
	parts := strings.Split(value, ":")
	var seconds uint64
	for _, part := range parts {
		n, _ := strconv.ParseUint(part, 10, 64)
		seconds = seconds*60 + n
	}
	return (days*24*60*60+seconds)*10_000_000 + fraction
}

// fraction100ns reads up to seven fractional digits as 100ns units.
func fraction100ns(frac string) uint64 {
	if len(frac) > 7 {
		frac = frac[:7]
	}
	for len(frac) < 7 {
		frac += "0"
	}
	n, _ := strconv.ParseUint(frac, 10, 64)
	return n
}
