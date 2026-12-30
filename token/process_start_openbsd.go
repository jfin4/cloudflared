//go:build openbsd

package token

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/shirou/gopsutil/v4/process"
	"golang.org/x/sys/unix"
)

// processStartTime returns the start time of p in milliseconds since the epoch.
// gopsutil does not implement CreateTime on OpenBSD, so read it from sysctl(2).
func processStartTime(p *process.Process) (int64, error) {
	const (
		kernProcPID = 1 // KERN_PROC_PID in <sys/sysctl.h>
		size        = int(unsafe.Sizeof(process.KinfoProc{}))
	)

	// The kernel copies out at most size bytes per entry. struct kinfo_proc only
	// ever grows at the end, so this stays valid across OpenBSD releases.
	buf, err := unix.SysctlRaw("kern.proc", kernProcPID, int(p.Pid), size, 1)
	if err != nil {
		return 0, fmt.Errorf("sysctl kern.proc: %w", err)
	}
	if len(buf) < size {
		return 0, fmt.Errorf("process %d not found", p.Pid)
	}

	var info process.KinfoProc
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&info)), size), buf)
	if info.Uvalid == 0 {
		return 0, errors.New("process start time not available")
	}

	return int64(info.Ustart_sec)*1000 + int64(info.Ustart_usec)/1000, nil // nolint: gosec
}
