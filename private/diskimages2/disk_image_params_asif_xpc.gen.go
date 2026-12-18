// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DiskImageParamsASIFXPC] class.
var (
	_DiskImageParamsASIFXPCClass     DiskImageParamsASIFXPCClass
	_DiskImageParamsASIFXPCClassOnce sync.Once
)

func getDiskImageParamsASIFXPCClass() DiskImageParamsASIFXPCClass {
	_DiskImageParamsASIFXPCClassOnce.Do(func() {
		_DiskImageParamsASIFXPCClass = DiskImageParamsASIFXPCClass{class: objc.GetClass("DiskImageParamsASIF_XPC")}
	})
	return _DiskImageParamsASIFXPCClass
}

// GetDiskImageParamsASIFXPCClass returns the class object for DiskImageParamsASIF_XPC.
func GetDiskImageParamsASIFXPCClass() DiskImageParamsASIFXPCClass {
	return getDiskImageParamsASIFXPCClass()
}

type DiskImageParamsASIFXPCClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DiskImageParamsASIFXPCClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DiskImageParamsASIFXPCClass) Alloc() DiskImageParamsASIFXPC {
	rv := objc.SendIfResponds[DiskImageParamsASIFXPC](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DiskImageParamsASIFXPC.CacheImage]
//   - [DiskImageParamsASIFXPC.SetCacheImage]
//   - [DiskImageParamsASIFXPC.ParentUUID]
//   - [DiskImageParamsASIFXPC.SetParentUUID]
type DiskImageParamsASIFXPC struct {
	DiskImageParamsXPC
}

// DiskImageParamsASIFXPCFromID constructs a [DiskImageParamsASIFXPC] from an objc.ID.
func DiskImageParamsASIFXPCFromID(id objc.ID) DiskImageParamsASIFXPC {
	return DiskImageParamsASIFXPC{DiskImageParamsXPC: DiskImageParamsXPCFromID(id)}
}

// DiskImageParamsASIF_XPCFromID is an alias for [DiskImageParamsASIFXPCFromID] for cross-framework compatibility.
func DiskImageParamsASIF_XPCFromID(id objc.ID) DiskImageParamsASIFXPC {
	return DiskImageParamsASIFXPCFromID(id)
}

// Ensure DiskImageParamsASIFXPC implements IDiskImageParamsASIFXPC.
var _ IDiskImageParamsASIFXPC = DiskImageParamsASIFXPC{}

// An interface definition for the [DiskImageParamsASIFXPC] class.
//
// # Methods
//
//   - [IDiskImageParamsASIFXPC.CacheImage]
//   - [IDiskImageParamsASIFXPC.SetCacheImage]
//   - [IDiskImageParamsASIFXPC.ParentUUID]
//   - [IDiskImageParamsASIFXPC.SetParentUUID]
type IDiskImageParamsASIFXPC interface {
	IDiskImageParamsXPC

	// Topic: Methods

	CacheImage() bool
	SetCacheImage(value bool)
	ParentUUID() foundation.NSUUID
	SetParentUUID(value foundation.NSUUID)
}

// Init initializes the instance.
func (d DiskImageParamsASIFXPC) Init() DiskImageParamsASIFXPC {
	rv := objc.SendIfResponds[DiskImageParamsASIFXPC](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DiskImageParamsASIFXPC) Autorelease() DiskImageParamsASIFXPC {
	rv := objc.SendIfResponds[DiskImageParamsASIFXPC](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDiskImageParamsASIFXPC creates a new DiskImageParamsASIFXPC instance.
func NewDiskImageParamsASIFXPC() DiskImageParamsASIFXPC {
	class := getDiskImageParamsASIFXPCClass()
	rv := objc.SendIfResponds[DiskImageParamsASIFXPC](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDiskImageParamsASIFXPCWithBackendXPC(xpc objectivec.IObject) DiskImageParamsASIFXPC {
	instance := getDiskImageParamsASIFXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBackendXPC:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DiskImageParamsASIFXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBackendXPC:"), xpc)
	return DiskImageParamsASIFXPCFromID(rv)
}

func NewDiskImageParamsASIFXPCWithBackendXPCBlockSize(xpc objectivec.IObject, size uint64) DiskImageParamsASIFXPC {
	instance := getDiskImageParamsASIFXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBackendXPC:blockSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DiskImageParamsASIFXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBackendXPC:blockSize:"), xpc, size)
	return DiskImageParamsASIFXPCFromID(rv)
}

func NewDiskImageParamsASIFXPCWithCoder(coder objectivec.IObject) DiskImageParamsASIFXPC {
	instance := getDiskImageParamsASIFXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DiskImageParamsASIFXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DiskImageParamsASIFXPCFromID(rv)
}

func (d DiskImageParamsASIFXPC) CacheImage() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("cacheImage"))
	return rv
}
func (d DiskImageParamsASIFXPC) SetCacheImage(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCacheImage:"), value)
}
func (d DiskImageParamsASIFXPC) ParentUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parentUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (d DiskImageParamsASIFXPC) SetParentUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParentUUID:"), value)
}
