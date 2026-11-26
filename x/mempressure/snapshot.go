//go:build darwin

package mempressure

import (
	"encoding/binary"
	"fmt"
	"syscall"
	"unsafe"

	"github.com/tmc/apple/kernel"
)

const (
	// Verified against <mach/task_info.h> on darwin/arm64:
	// TASK_VM_INFO = 22, sizeof(task_vm_info_data_t) = 372 (count = 93).
	taskVMInfo       = 22
	taskVMInfoCount  = 93
	virtualSizeOff   = 0
	residentSizeOff  = 16
	physFootprintOff = 144
)

// Stats holds kernel-reported memory accounting for the current process.
type Stats struct {
	PhysFootprint uint64 // task_info(TASK_VM_INFO).phys_footprint (jetsam ledger)
	ResidentSize  uint64 // task_info(TASK_VM_INFO).resident_size
	VirtualSize   uint64 // task_info(TASK_VM_INFO).virtual_size
	MaxRSS        uint64 // getrusage(RUSAGE_SELF).ru_maxrss (bytes on macOS)
}

// Snapshot reads the current process's Mach VM accounting and rusage max RSS.
func Snapshot() (Stats, error) {
	var st Stats

	var info kernel.Task_vm_info_data_t
	count := kernel.Mach_msg_type_number_t(taskVMInfoCount)
	kr := kernel.Task_info(
		kernel.Mach_task_self(),
		taskVMInfo,
		kernel.Task_info_t(unsafe.Pointer(&info)),
		&count,
	)
	if kr != kernel.KERN_SUCCESS {
		return Stats{}, fmt.Errorf("mempressure: task_info(TASK_VM_INFO): kern_return %d", kr)
	}
	raw := (*[4 * taskVMInfoCount]byte)(unsafe.Pointer(&info))
	st.VirtualSize = binary.LittleEndian.Uint64(raw[virtualSizeOff : virtualSizeOff+8])
	st.ResidentSize = binary.LittleEndian.Uint64(raw[residentSizeOff : residentSizeOff+8])
	st.PhysFootprint = binary.LittleEndian.Uint64(raw[physFootprintOff : physFootprintOff+8])

	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return st, fmt.Errorf("mempressure: getrusage: %w", err)
	}
	if ru.Maxrss > 0 {
		st.MaxRSS = uint64(ru.Maxrss)
	}
	return st, nil
}
