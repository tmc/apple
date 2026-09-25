// Copyright 2026 The apple Authors. All rights reserved.

// Deprecated constructor names retained for compatibility with v0.6.19 and
// earlier. Run "go fix ./..." to rewrite callers to the current names.
// These wrappers are removed in v0.7.0.

package diskimages2

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objectivec"
)

// NewDiskImageParamsASIF_XPCWithBackendXPC is the pre-v0.6.20 name of NewDiskImageParamsASIFXPCWithBackendXPC.
//
// Deprecated: use NewDiskImageParamsASIFXPCWithBackendXPC.
//
//go:fix inline
func NewDiskImageParamsASIF_XPCWithBackendXPC(xpc objectivec.IObject) DiskImageParamsASIFXPC {
	return NewDiskImageParamsASIFXPCWithBackendXPC(xpc)
}

// NewDiskImageParamsASIF_XPCWithBackendXPCBlockSize is the pre-v0.6.20 name of NewDiskImageParamsASIFXPCWithBackendXPCBlockSize.
//
// Deprecated: use NewDiskImageParamsASIFXPCWithBackendXPCBlockSize.
//
//go:fix inline
func NewDiskImageParamsASIF_XPCWithBackendXPCBlockSize(xpc objectivec.IObject, size uint64) DiskImageParamsASIFXPC {
	return NewDiskImageParamsASIFXPCWithBackendXPCBlockSize(xpc, size)
}

// NewDiskImageParamsASIF_XPCWithBackendXPCHeader is the pre-v0.6.20 name of NewDiskImageParamsASIFXPCWithBackendXPCHeader.
//
// Deprecated: use NewDiskImageParamsASIFXPCWithBackendXPCHeader.
//
//go:fix inline
func NewDiskImageParamsASIF_XPCWithBackendXPCHeader(xpc objectivec.IObject, header unsafe.Pointer) DiskImageParamsASIFXPC {
	return NewDiskImageParamsASIFXPCWithBackendXPCHeader(xpc, header)
}

// NewDiskImageParamsASIF_XPCWithCoder is the pre-v0.6.20 name of NewDiskImageParamsASIFXPCWithCoder.
//
// Deprecated: use NewDiskImageParamsASIFXPCWithCoder.
//
//go:fix inline
func NewDiskImageParamsASIF_XPCWithCoder(coder objectivec.IObject) DiskImageParamsASIFXPC {
	return NewDiskImageParamsASIFXPCWithCoder(coder)
}

// NewDiskImageParamsLocked_XPCWithBackendXPC is the pre-v0.6.20 name of NewDiskImageParamsLockedXPCWithBackendXPC.
//
// Deprecated: use NewDiskImageParamsLockedXPCWithBackendXPC.
//
//go:fix inline
func NewDiskImageParamsLocked_XPCWithBackendXPC(xpc objectivec.IObject) DiskImageParamsLockedXPC {
	return NewDiskImageParamsLockedXPCWithBackendXPC(xpc)
}

// NewDiskImageParamsLocked_XPCWithBackendXPCBlockSize is the pre-v0.6.20 name of NewDiskImageParamsLockedXPCWithBackendXPCBlockSize.
//
// Deprecated: use NewDiskImageParamsLockedXPCWithBackendXPCBlockSize.
//
//go:fix inline
func NewDiskImageParamsLocked_XPCWithBackendXPCBlockSize(xpc objectivec.IObject, size uint64) DiskImageParamsLockedXPC {
	return NewDiskImageParamsLockedXPCWithBackendXPCBlockSize(xpc, size)
}

// NewDiskImageParamsLocked_XPCWithCoder is the pre-v0.6.20 name of NewDiskImageParamsLockedXPCWithCoder.
//
// Deprecated: use NewDiskImageParamsLockedXPCWithCoder.
//
//go:fix inline
func NewDiskImageParamsLocked_XPCWithCoder(coder objectivec.IObject) DiskImageParamsLockedXPC {
	return NewDiskImageParamsLockedXPCWithCoder(coder)
}

// NewDiskImageParamsPlugin_XPCWithBackendXPC is the pre-v0.6.20 name of NewDiskImageParamsPluginXPCWithBackendXPC.
//
// Deprecated: use NewDiskImageParamsPluginXPCWithBackendXPC.
//
//go:fix inline
func NewDiskImageParamsPlugin_XPCWithBackendXPC(xpc objectivec.IObject) DiskImageParamsPluginXPC {
	return NewDiskImageParamsPluginXPCWithBackendXPC(xpc)
}

// NewDiskImageParamsPlugin_XPCWithBackendXPCBlockSize is the pre-v0.6.20 name of NewDiskImageParamsPluginXPCWithBackendXPCBlockSize.
//
// Deprecated: use NewDiskImageParamsPluginXPCWithBackendXPCBlockSize.
//
//go:fix inline
func NewDiskImageParamsPlugin_XPCWithBackendXPCBlockSize(xpc objectivec.IObject, size uint64) DiskImageParamsPluginXPC {
	return NewDiskImageParamsPluginXPCWithBackendXPCBlockSize(xpc, size)
}

// NewDiskImageParamsPlugin_XPCWithCoder is the pre-v0.6.20 name of NewDiskImageParamsPluginXPCWithCoder.
//
// Deprecated: use NewDiskImageParamsPluginXPCWithCoder.
//
//go:fix inline
func NewDiskImageParamsPlugin_XPCWithCoder(coder objectivec.IObject) DiskImageParamsPluginXPC {
	return NewDiskImageParamsPluginXPCWithCoder(coder)
}

// NewDiskImageParamsRAM_XPCWithBackendXPC is the pre-v0.6.20 name of NewDiskImageParamsRAMXPCWithBackendXPC.
//
// Deprecated: use NewDiskImageParamsRAMXPCWithBackendXPC.
//
//go:fix inline
func NewDiskImageParamsRAM_XPCWithBackendXPC(xpc objectivec.IObject) DiskImageParamsRAMXPC {
	return NewDiskImageParamsRAMXPCWithBackendXPC(xpc)
}

// NewDiskImageParamsRAM_XPCWithBackendXPCBlockSize is the pre-v0.6.20 name of NewDiskImageParamsRAMXPCWithBackendXPCBlockSize.
//
// Deprecated: use NewDiskImageParamsRAMXPCWithBackendXPCBlockSize.
//
//go:fix inline
func NewDiskImageParamsRAM_XPCWithBackendXPCBlockSize(xpc objectivec.IObject, size uint64) DiskImageParamsRAMXPC {
	return NewDiskImageParamsRAMXPCWithBackendXPCBlockSize(xpc, size)
}

// NewDiskImageParamsRAM_XPCWithCoder is the pre-v0.6.20 name of NewDiskImageParamsRAMXPCWithCoder.
//
// Deprecated: use NewDiskImageParamsRAMXPCWithCoder.
//
//go:fix inline
func NewDiskImageParamsRAM_XPCWithCoder(coder objectivec.IObject) DiskImageParamsRAMXPC {
	return NewDiskImageParamsRAMXPCWithCoder(coder)
}

// NewDiskImageParamsRAM_XPCWithURLError is the pre-v0.6.20 name of NewDiskImageParamsRAMXPCWithURLError.
//
// Deprecated: use NewDiskImageParamsRAMXPCWithURLError.
//
//go:fix inline
func NewDiskImageParamsRAM_XPCWithURLError(url foundation.NSURL) (DiskImageParamsRAMXPC, error) {
	return NewDiskImageParamsRAMXPCWithURLError(url)
}

// NewDiskImageParamsRaw_XPCWithBackendXPC is the pre-v0.6.20 name of NewDiskImageParamsRawXPCWithBackendXPC.
//
// Deprecated: use NewDiskImageParamsRawXPCWithBackendXPC.
//
//go:fix inline
func NewDiskImageParamsRaw_XPCWithBackendXPC(xpc objectivec.IObject) DiskImageParamsRawXPC {
	return NewDiskImageParamsRawXPCWithBackendXPC(xpc)
}

// NewDiskImageParamsRaw_XPCWithBackendXPCBlockSize is the pre-v0.6.20 name of NewDiskImageParamsRawXPCWithBackendXPCBlockSize.
//
// Deprecated: use NewDiskImageParamsRawXPCWithBackendXPCBlockSize.
//
//go:fix inline
func NewDiskImageParamsRaw_XPCWithBackendXPCBlockSize(xpc objectivec.IObject, size uint64) DiskImageParamsRawXPC {
	return NewDiskImageParamsRawXPCWithBackendXPCBlockSize(xpc, size)
}

// NewDiskImageParamsRaw_XPCWithCoder is the pre-v0.6.20 name of NewDiskImageParamsRawXPCWithCoder.
//
// Deprecated: use NewDiskImageParamsRawXPCWithCoder.
//
//go:fix inline
func NewDiskImageParamsRaw_XPCWithCoder(coder objectivec.IObject) DiskImageParamsRawXPC {
	return NewDiskImageParamsRawXPCWithCoder(coder)
}

// NewDiskImageParamsSparseBundle_XPCWithBackendXPC is the pre-v0.6.20 name of NewDiskImageParamsSparseBundleXPCWithBackendXPC.
//
// Deprecated: use NewDiskImageParamsSparseBundleXPCWithBackendXPC.
//
//go:fix inline
func NewDiskImageParamsSparseBundle_XPCWithBackendXPC(xpc objectivec.IObject) DiskImageParamsSparseBundleXPC {
	return NewDiskImageParamsSparseBundleXPCWithBackendXPC(xpc)
}

// NewDiskImageParamsSparseBundle_XPCWithBackendXPCBlockSize is the pre-v0.6.20 name of NewDiskImageParamsSparseBundleXPCWithBackendXPCBlockSize.
//
// Deprecated: use NewDiskImageParamsSparseBundleXPCWithBackendXPCBlockSize.
//
//go:fix inline
func NewDiskImageParamsSparseBundle_XPCWithBackendXPCBlockSize(xpc objectivec.IObject, size uint64) DiskImageParamsSparseBundleXPC {
	return NewDiskImageParamsSparseBundleXPCWithBackendXPCBlockSize(xpc, size)
}

// NewDiskImageParamsSparseBundle_XPCWithCoder is the pre-v0.6.20 name of NewDiskImageParamsSparseBundleXPCWithCoder.
//
// Deprecated: use NewDiskImageParamsSparseBundleXPCWithCoder.
//
//go:fix inline
func NewDiskImageParamsSparseBundle_XPCWithCoder(coder objectivec.IObject) DiskImageParamsSparseBundleXPC {
	return NewDiskImageParamsSparseBundleXPCWithCoder(coder)
}

// NewDiskImageParamsUDIF_XPCWithBackendXPC is the pre-v0.6.20 name of NewDiskImageParamsUDIFXPCWithBackendXPC.
//
// Deprecated: use NewDiskImageParamsUDIFXPCWithBackendXPC.
//
//go:fix inline
func NewDiskImageParamsUDIF_XPCWithBackendXPC(xpc objectivec.IObject) DiskImageParamsUDIFXPC {
	return NewDiskImageParamsUDIFXPCWithBackendXPC(xpc)
}

// NewDiskImageParamsUDIF_XPCWithBackendXPCBlockSize is the pre-v0.6.20 name of NewDiskImageParamsUDIFXPCWithBackendXPCBlockSize.
//
// Deprecated: use NewDiskImageParamsUDIFXPCWithBackendXPCBlockSize.
//
//go:fix inline
func NewDiskImageParamsUDIF_XPCWithBackendXPCBlockSize(xpc objectivec.IObject, size uint64) DiskImageParamsUDIFXPC {
	return NewDiskImageParamsUDIFXPCWithBackendXPCBlockSize(xpc, size)
}

// NewDiskImageParamsUDIF_XPCWithBackendXPCHeader is the pre-v0.6.20 name of NewDiskImageParamsUDIFXPCWithBackendXPCHeader.
//
// Deprecated: use NewDiskImageParamsUDIFXPCWithBackendXPCHeader.
//
//go:fix inline
func NewDiskImageParamsUDIF_XPCWithBackendXPCHeader(xpc objectivec.IObject, header unsafe.Pointer) DiskImageParamsUDIFXPC {
	return NewDiskImageParamsUDIFXPCWithBackendXPCHeader(xpc, header)
}

// NewDiskImageParamsUDIF_XPCWithCoder is the pre-v0.6.20 name of NewDiskImageParamsUDIFXPCWithCoder.
//
// Deprecated: use NewDiskImageParamsUDIFXPCWithCoder.
//
//go:fix inline
func NewDiskImageParamsUDIF_XPCWithCoder(coder objectivec.IObject) DiskImageParamsUDIFXPC {
	return NewDiskImageParamsUDIFXPCWithCoder(coder)
}
