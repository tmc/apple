//go:build darwin && arm64

package hvfkit

import (
	"unsafe"

	"github.com/tmc/apple/hypervisor"
)

func osRelease(object unsafe.Pointer) error {
	if object == nil {
		return nil
	}
	hypervisor.OSRelease(object)
	return nil
}
