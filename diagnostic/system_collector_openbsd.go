//go:build openbsd

package diagnostic

import (
	"context"
	"fmt"
	"runtime"

	"golang.org/x/sys/unix"
)

type SystemCollectorImpl struct {
	version string
}

func NewSystemCollectorImpl(
	version string,
) *SystemCollectorImpl {
	return &SystemCollectorImpl{
		version,
	}
}

func (collector *SystemCollectorImpl) Collect(ctx context.Context) (*SystemInformation, error) {
	memoryInfo, memoryInfoRaw, memoryInfoErr := collectMemoryInformation()
	fdInfo, fdInfoRaw, fdInfoErr := collectFileDescriptorInformation()
	disks, disksRaw, diskErr := collectDiskVolumeInformationUnix(ctx)
	osInfo, osInfoRaw, osInfoErr := collectOSInformationUnix(ctx)

	var memoryMaximum, memoryCurrent, fileDescriptorMaximum, fileDescriptorCurrent uint64
	var osSystem, name, osVersion, osRelease, architecture string

	err := SystemInformationGeneralError{
		OperatingSystemInformationError: nil,
		MemoryInformationError:          nil,
		FileDescriptorsInformationError: nil,
		DiskVolumeInformationError:      nil,
	}

	if memoryInfoErr != nil {
		err.MemoryInformationError = SystemInformationError{
			Err:     memoryInfoErr,
			RawInfo: memoryInfoRaw,
		}
	} else {
		memoryMaximum = memoryInfo.MemoryMaximum
		memoryCurrent = memoryInfo.MemoryCurrent
	}

	if fdInfoErr != nil {
		err.FileDescriptorsInformationError = SystemInformationError{
			Err:     fdInfoErr,
			RawInfo: fdInfoRaw,
		}
	} else {
		fileDescriptorMaximum = fdInfo.FileDescriptorMaximum
		fileDescriptorCurrent = fdInfo.FileDescriptorCurrent
	}

	if diskErr != nil {
		err.DiskVolumeInformationError = SystemInformationError{
			Err:     diskErr,
			RawInfo: disksRaw,
		}
	}

	if osInfoErr != nil {
		err.OperatingSystemInformationError = SystemInformationError{
			Err:     osInfoErr,
			RawInfo: osInfoRaw,
		}
	} else {
		osSystem = osInfo.OsSystem
		name = osInfo.Name
		osVersion = osInfo.OsVersion
		osRelease = osInfo.OsRelease
		architecture = osInfo.Architecture
	}

	info := NewSystemInformation(
		memoryMaximum,
		memoryCurrent,
		fileDescriptorMaximum,
		fileDescriptorCurrent,
		osSystem,
		name,
		osVersion,
		osRelease,
		architecture,
		collector.version,
		runtime.Version(),
		runtime.GOARCH,
		disks,
	)

	return info, err
}

// The kernel is queried through sysctl(2) instead of parsing sysctl(8), which
// separates keys and values with '=' on OpenBSD and cannot print vm.uvmexp.

func collectFileDescriptorInformation() (*FileDescriptorInformation, string, error) {
	maxFiles, err := unix.SysctlUint32("kern.maxfiles")
	if err != nil {
		return nil, "", fmt.Errorf("error reading sysctl kern.maxfiles: %w", err)
	}

	openFiles, err := unix.SysctlUint32("kern.nfiles")
	if err != nil {
		return nil, "", fmt.Errorf("error reading sysctl kern.nfiles: %w", err)
	}

	raw := fmt.Sprintf("kern.maxfiles=%d\nkern.nfiles=%d", maxFiles, openFiles)

	return &FileDescriptorInformation{uint64(maxFiles), uint64(openFiles)}, raw, nil
}

func collectMemoryInformation() (*MemoryInformation, string, error) {
	const kiloBytes = 1024

	physmem, err := unix.SysctlUint64("hw.physmem")
	if err != nil {
		return nil, "", fmt.Errorf("error reading sysctl hw.physmem: %w", err)
	}

	uvm, err := unix.SysctlUvmexp("vm.uvmexp")
	if err != nil {
		return nil, "", fmt.Errorf("error reading sysctl vm.uvmexp: %w", err)
	}

	free := uint64(uvm.Free) * uint64(uvm.Pagesize) // nolint: gosec
	raw := fmt.Sprintf("hw.physmem=%d\nvm.uvmexp.free=%d\nvm.uvmexp.pagesize=%d", physmem, uvm.Free, uvm.Pagesize)

	return &MemoryInformation{
		MemoryMaximum: physmem / kiloBytes,
		MemoryCurrent: (physmem - min(free, physmem)) / kiloBytes,
	}, raw, nil
}
