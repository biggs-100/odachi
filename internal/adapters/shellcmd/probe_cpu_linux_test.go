//go:build linux

package shellcmd

import "testing"

func TestParseProcStatReadsParentAndTicksAfterACommWithSpaces(t *testing.T) {
	line := "1234 (my (proc) worker) S 42 1 1 0 -1 4194560 100 0 0 0 7 5 0 0 20 0 1 0 99 0 0\n"
	ppid, ticks, ok := parseProcStat(line)
	if !ok {
		t.Fatal("parseProcStat refused a valid stat line")
	}
	if ppid != 42 {
		t.Errorf("ppid = %d, want 42", ppid)
	}
	if ticks != 12 {
		t.Errorf("ticks = %d, want utime 7 + stime 5 = 12", ticks)
	}
}
