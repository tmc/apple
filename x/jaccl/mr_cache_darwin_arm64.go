//go:build darwin && arm64

package jaccl

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/tmc/apple/rdma"
)

var (
	dynamicMROnce      sync.Once
	dynamicMRSupported bool
)

// supportsDynamicMR reports whether the running macOS kernel supports posting
// sends from memory regions registered after a QP has transitioned to RTS.
// macOS 26.x (Darwin 25.x) IOUserRDMA silently stalls ibv_post_send on MRs
// registered post-RTS; macOS 27.2+ (Darwin 27.x) handles them cleanly.
func supportsDynamicMR() bool {
	dynamicMROnce.Do(func() {
		switch os.Getenv("JACCL_DYNAMIC_MR") {
		case "0":
			dynamicMRSupported = false
			return
		case "1":
			dynamicMRSupported = true
			return
		}
		rel, err := syscall.Sysctl("kern.osrelease")
		if err != nil {
			return
		}
		majorStr, _, _ := strings.Cut(strings.TrimSpace(rel), ".")
		major, err := strconv.Atoi(majorStr)
		if err != nil {
			return
		}
		dynamicMRSupported = major >= 27
	})
	return dynamicMRSupported
}

func newNativeMRCache(capacity int) (*mrCache, error) {
	return newMRCache(capacity, 0, registerNativeMRHandle, deregisterNativeMRHandle)
}

func registerNativeMRHandle(pd, addr, length uintptr) (mrHandle, error) {
	mr, err := rdma.IbvRegMr(rdma.RDMAPD(pd), addr, length, rdma.IBV_ACCESS_LOCAL_WRITE)
	if err != nil {
		return mrHandle{}, err
	}
	if mr == 0 {
		return mrHandle{}, fmt.Errorf("provider returned zero memory region: %w", ErrUnsupported)
	}
	return mrHandle{mr: uintptr(mr), lkey: rdma.Ibv_mr_lkey(mr)}, nil
}

func deregisterNativeMRHandle(mr uintptr) error {
	rc, err := rdma.IbvDeregMr(rdma.RDMAMR(mr))
	return nativeProviderRC("ibv_dereg_mr", int(rc), err)
}
