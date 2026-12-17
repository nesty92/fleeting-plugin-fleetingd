package fleetingd

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

// cloud-hypervisor confines each VM's process with Landlock (--landlock):
// it can open only the files the plugin names. From v48 it needs every
// right it asks for, among them Truncate, which came with Landlock ABI 3
// in Linux 6.2, and exits at once on a kernel without them:
//
//	CreateLandlock(... PartiallyCompatible { ... incompatible: Truncate })
//
// A host without them fails Init, saying so, instead of every VM failing
// one by one. vm_landlock = false runs the VMs without Landlock instead.
const landlockABINeeded = 3

// landlockABI is the kernel's Landlock ABI version: 0 when the kernel was
// built without it (ENOSYS) or does not enable it (EOPNOTSUPP).
func landlockABI() (int, error) {
	abi, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, unix.LANDLOCK_CREATE_RULESET_VERSION)
	switch {
	case errno == 0:
		return int(abi), nil
	case errors.Is(errno, unix.ENOSYS), errors.Is(errno, unix.EOPNOTSUPP):
		return 0, nil
	default:
		return 0, errno
	}
}

// landlockProblem says what is wrong with a kernel of Landlock ABI abi for
// cloud-hypervisor's --landlock, or nil.
func landlockProblem(abi int, release string) error {
	if abi >= landlockABINeeded {
		return nil
	}
	have := fmt.Sprintf("has Landlock ABI %d", abi)
	if abi == 0 {
		have = `has no Landlock enabled (is "landlock" in the kernel's lsm= list?)`
	}
	return fmt.Errorf("kernel %s %s; cloud-hypervisor's --landlock needs ABI %d, Linux 6.2 or later. "+
		"Run a newer kernel, or set vm_landlock = false to run VMs without Landlock",
		release, have, landlockABINeeded)
}

// checkLandlock is landlockProblem for this host.
func checkLandlock() error {
	abi, err := landlockABI()
	if err != nil {
		return fmt.Errorf("asking the kernel for its Landlock version: %w", err)
	}
	var u unix.Utsname
	release := "?"
	if unix.Uname(&u) == nil {
		release = unix.ByteSliceToString(u.Release[:])
	}
	return landlockProblem(abi, release)
}

// landlock is vm_landlock: true unless set to false.
func (i *InstanceGroup) landlock() bool {
	return i.VMLandlock == nil || *i.VMLandlock
}
