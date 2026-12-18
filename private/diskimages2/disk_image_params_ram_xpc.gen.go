// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DiskImageParamsRAMXPC] class.
var (
	_DiskImageParamsRAMXPCClass     DiskImageParamsRAMXPCClass
	_DiskImageParamsRAMXPCClassOnce sync.Once
)

func getDiskImageParamsRAMXPCClass() DiskImageParamsRAMXPCClass {
	_DiskImageParamsRAMXPCClassOnce.Do(func() {
		_DiskImageParamsRAMXPCClass = DiskImageParamsRAMXPCClass{class: objc.GetClass("DiskImageParamsRAM_XPC")}
	})
	return _DiskImageParamsRAMXPCClass
}

// GetDiskImageParamsRAMXPCClass returns the class object for DiskImageParamsRAM_XPC.
func GetDiskImageParamsRAMXPCClass() DiskImageParamsRAMXPCClass {
	return getDiskImageParamsRAMXPCClass()
}

type DiskImageParamsRAMXPCClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DiskImageParamsRAMXPCClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DiskImageParamsRAMXPCClass) Alloc() DiskImageParamsRAMXPC {
	rv := objc.SendIfResponds[DiskImageParamsRAMXPC](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DiskImageParamsRAMXPC.RamSizeStr]
//   - [DiskImageParamsRAMXPC.InitWithURLError]
type DiskImageParamsRAMXPC struct {
	DiskImageParamsRawXPC
}

// DiskImageParamsRAMXPCFromID constructs a [DiskImageParamsRAMXPC] from an objc.ID.
func DiskImageParamsRAMXPCFromID(id objc.ID) DiskImageParamsRAMXPC {
	return DiskImageParamsRAMXPC{DiskImageParamsRawXPC: DiskImageParamsRawXPCFromID(id)}
}

// DiskImageParamsRAM_XPCFromID is an alias for [DiskImageParamsRAMXPCFromID] for cross-framework compatibility.
func DiskImageParamsRAM_XPCFromID(id objc.ID) DiskImageParamsRAMXPC {
	return DiskImageParamsRAMXPCFromID(id)
}

// Ensure DiskImageParamsRAMXPC implements IDiskImageParamsRAMXPC.
var _ IDiskImageParamsRAMXPC = DiskImageParamsRAMXPC{}

// An interface definition for the [DiskImageParamsRAMXPC] class.
//
// # Methods
//
//   - [IDiskImageParamsRAMXPC.RamSizeStr]
//   - [IDiskImageParamsRAMXPC.InitWithURLError]
type IDiskImageParamsRAMXPC interface {
	IDiskImageParamsRawXPC

	// Topic: Methods

	RamSizeStr() string
	InitWithURLError(url foundation.NSURL) (DiskImageParamsRAMXPC, error)
}

// Init initializes the instance.
func (d DiskImageParamsRAMXPC) Init() DiskImageParamsRAMXPC {
	rv := objc.SendIfResponds[DiskImageParamsRAMXPC](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DiskImageParamsRAMXPC) Autorelease() DiskImageParamsRAMXPC {
	rv := objc.SendIfResponds[DiskImageParamsRAMXPC](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDiskImageParamsRAMXPC creates a new DiskImageParamsRAMXPC instance.
func NewDiskImageParamsRAMXPC() DiskImageParamsRAMXPC {
	class := getDiskImageParamsRAMXPCClass()
	rv := objc.SendIfResponds[DiskImageParamsRAMXPC](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDiskImageParamsRAMXPCWithBackendXPC(xpc objectivec.IObject) DiskImageParamsRAMXPC {
	instance := getDiskImageParamsRAMXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBackendXPC:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DiskImageParamsRAMXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBackendXPC:"), xpc)
	return DiskImageParamsRAMXPCFromID(rv)
}

func NewDiskImageParamsRAMXPCWithBackendXPCBlockSize(xpc objectivec.IObject, size uint64) DiskImageParamsRAMXPC {
	instance := getDiskImageParamsRAMXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBackendXPC:blockSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DiskImageParamsRAMXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBackendXPC:blockSize:"), xpc, size)
	return DiskImageParamsRAMXPCFromID(rv)
}

func NewDiskImageParamsRAMXPCWithCoder(coder objectivec.IObject) DiskImageParamsRAMXPC {
	instance := getDiskImageParamsRAMXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DiskImageParamsRAMXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DiskImageParamsRAMXPCFromID(rv)
}

func NewDiskImageParamsRAMXPCWithURLError(url foundation.NSURL) (DiskImageParamsRAMXPC, error) {
	var errorPtr objc.ID
	instance := getDiskImageParamsRAMXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DiskImageParamsRAMXPC{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DiskImageParamsRAMXPC{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DiskImageParamsRAMXPC{}, objc.ErrInitFailed
	}
	return DiskImageParamsRAMXPCFromID(rv), nil
}

func (d DiskImageParamsRAMXPC) InitWithURLError(url foundation.NSURL) (DiskImageParamsRAMXPC, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DiskImageParamsRAMXPC), foundation.NSErrorFrom(errorPtr)
	}
	return DiskImageParamsRAMXPCFromID(rv), nil

}

func (d DiskImageParamsRAMXPC) RamSizeStr() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ramSizeStr"))
	return foundation.NSStringFromID(rv).String()
}
