//go:build windows

package shellcmd

import (
	"syscall"
	"unsafe"
)

// processTreeCPU returns cumulative kernel+user 100ns units for pid and its
// descendants from a Toolhelp snapshot plus GetProcessTimes. Any failure
// degrades to zero, disabling only the CPU half of the progress clock.
func processTreeCPU(pid int) uint64 {
	const th32csSnapProcess = 0x00000002
	snapshot, err := syscall.CreateToolhelp32Snapshot(th32csSnapProcess, 0)
	if err != nil {
		return 0
	}
	defer func() { _ = syscall.CloseHandle(snapshot) }()
	children := map[int][]int{}
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := syscall.Process32First(snapshot, &entry); err != nil {
		return 0
	}
	for {
		children[int(entry.ParentProcessID)] = append(children[int(entry.ParentProcessID)], int(entry.ProcessID))
		if err := syscall.Process32Next(snapshot, &entry); err != nil {
			break
		}
	}
	var sum func(int, map[int]bool) uint64
	sum = func(p int, seen map[int]bool) uint64 {
		if seen[p] {
			return 0
		}
		seen[p] = true
		total := processTime(p)
		for _, child := range children[p] {
			total += sum(child, seen)
		}
		return total
	}
	return sum(pid, map[int]bool{})
}

func processTime(pid int) uint64 {
	handle, err := syscall.OpenProcess(0x1000, false, uint32(pid))
	if err != nil {
		return 0
	}
	defer func() { _ = syscall.CloseHandle(handle) }()
	var creation, exit, kernel, user syscall.Filetime
	if err := syscall.GetProcessTimes(handle, &creation, &exit, &kernel, &user); err != nil {
		return 0
	}
	return filetimeTicks(kernel) + filetimeTicks(user)
}

func filetimeTicks(t syscall.Filetime) uint64 {
	return uint64(t.HighDateTime)<<32 | uint64(t.LowDateTime)
}
