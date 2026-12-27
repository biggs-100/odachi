//go:build linux

package shellcmd

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// processTreeCPU returns the cumulative CPU ticks of pid and its descendants
// from /proc. The unit is internal to progress comparison; utime+stime carry
// clock-tick resolution instead of the whole seconds ps prints on Linux.
func processTreeCPU(pid int) uint64 {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	children := map[int][]int{}
	cpu := map[int]uint64{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		p, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "stat"))
		if err != nil {
			continue
		}
		ppid, ticks, ok := parseProcStat(string(data))
		if !ok {
			continue
		}
		children[ppid] = append(children[ppid], p)
		cpu[p] = ticks
	}
	var sum func(int, map[int]bool) uint64
	sum = func(p int, seen map[int]bool) uint64 {
		if seen[p] {
			return 0
		}
		seen[p] = true
		total := cpu[p]
		for _, child := range children[p] {
			total += sum(child, seen)
		}
		return total
	}
	return sum(pid, map[int]bool{})
}

// parseProcStat reads the parent pid and utime+stime from /proc/<pid>/stat.
// The comm field is enclosed in parentheses and may contain spaces, so fields
// are counted after the last closing parenthesis.
func parseProcStat(line string) (ppid int, ticks uint64, ok bool) {
	end := strings.LastIndexByte(line, ')')
	if end < 0 {
		return 0, 0, false
	}
	fields := strings.Fields(line[end+1:])
	if len(fields) < 13 {
		return 0, 0, false
	}
	parent, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, 0, false
	}
	utime, err1 := strconv.ParseUint(fields[11], 10, 64)
	stime, err2 := strconv.ParseUint(fields[12], 10, 64)
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return parent, utime + stime, true
}
