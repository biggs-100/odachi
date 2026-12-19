//go:build !windows

package shellcmd

import (
	"os/exec"
	"strconv"
	"strings"
)

// processTreeCPU returns the cumulative CPU time (100ns units) of pid and its
// descendants. It reads one ps snapshot; an unavailable ps degrades to zero,
// which only disables the CPU half of the progress clock, never hangs a probe.
func processTreeCPU(pid int) uint64 {
	out, err := exec.Command("ps", "-A", "-o", "pid=,ppid=,time=").Output()
	if err != nil {
		return 0
	}
	children := map[int][]int{}
	cpu := map[int]uint64{}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		p, err1 := strconv.Atoi(fields[0])
		pp, err2 := strconv.Atoi(fields[1])
		if err1 != nil || err2 != nil {
			continue
		}
		children[pp] = append(children[pp], p)
		cpu[p] = parseCPUTime(fields[2])
	}
	var sum func(int) uint64
	seen := map[int]bool{}
	sum = func(p int) uint64 {
		if seen[p] {
			return 0
		}
		seen[p] = true
		total := cpu[p]
		for _, child := range children[p] {
			total += sum(child)
		}
		return total
	}
	return sum(pid)
}

// parseCPUTime reads ps time forms: [dd-]hh:mm:ss or mm:ss, in 100ns units.
func parseCPUTime(value string) uint64 {
	days := uint64(0)
	if head, tail, ok := strings.Cut(value, "-"); ok {
		days, _ = strconv.ParseUint(head, 10, 64)
		value = tail
	}
	parts := strings.Split(value, ":")
	var seconds uint64
	for _, part := range parts {
		n, _ := strconv.ParseUint(part, 10, 64)
		seconds = seconds*60 + n
	}
	return (days*24*60*60 + seconds) * 10_000_000
}
