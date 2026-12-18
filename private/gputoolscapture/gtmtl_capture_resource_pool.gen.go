// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLCaptureResourcePool] class.
var (
	_GTMTLCaptureResourcePoolClass     GTMTLCaptureResourcePoolClass
	_GTMTLCaptureResourcePoolClassOnce sync.Once
)

func getGTMTLCaptureResourcePoolClass() GTMTLCaptureResourcePoolClass {
	_GTMTLCaptureResourcePoolClassOnce.Do(func() {
		_GTMTLCaptureResourcePoolClass = GTMTLCaptureResourcePoolClass{class: objc.GetClass("GTMTLCaptureResourcePool")}
	})
	return _GTMTLCaptureResourcePoolClass
}

// GetGTMTLCaptureResourcePoolClass returns the class object for GTMTLCaptureResourcePool.
func GetGTMTLCaptureResourcePoolClass() GTMTLCaptureResourcePoolClass {
	return getGTMTLCaptureResourcePoolClass()
}

type GTMTLCaptureResourcePoolClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLCaptureResourcePoolClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLCaptureResourcePoolClass) Alloc() GTMTLCaptureResourcePool {
	rv := objc.SendIfResponds[GTMTLCaptureResourcePool](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLCaptureResourcePool.AcquireBufferWithByteCount]
//   - [GTMTLCaptureResourcePool.AcquireCommandAllocator]
//   - [GTMTLCaptureResourcePool.AcquireResidencySet]
//   - [GTMTLCaptureResourcePool.ReleaseBuffer]
//   - [GTMTLCaptureResourcePool.ReleaseCommandAllocator]
//   - [GTMTLCaptureResourcePool.ReleaseResidencySet]
//   - [GTMTLCaptureResourcePool.InitWithDevice]
type GTMTLCaptureResourcePool struct {
	objectivec.Object
}

// GTMTLCaptureResourcePoolFromID constructs a [GTMTLCaptureResourcePool] from an objc.ID.
func GTMTLCaptureResourcePoolFromID(id objc.ID) GTMTLCaptureResourcePool {
	return GTMTLCaptureResourcePool{objectivec.Object{ID: id}}
}

// Ensure GTMTLCaptureResourcePool implements IGTMTLCaptureResourcePool.
var _ IGTMTLCaptureResourcePool = GTMTLCaptureResourcePool{}

// An interface definition for the [GTMTLCaptureResourcePool] class.
//
// # Methods
//
//   - [IGTMTLCaptureResourcePool.AcquireBufferWithByteCount]
//   - [IGTMTLCaptureResourcePool.AcquireCommandAllocator]
//   - [IGTMTLCaptureResourcePool.AcquireResidencySet]
//   - [IGTMTLCaptureResourcePool.ReleaseBuffer]
//   - [IGTMTLCaptureResourcePool.ReleaseCommandAllocator]
//   - [IGTMTLCaptureResourcePool.ReleaseResidencySet]
//   - [IGTMTLCaptureResourcePool.InitWithDevice]
type IGTMTLCaptureResourcePool interface {
	objectivec.IObject

	// Topic: Methods

	AcquireBufferWithByteCount(count uint64) objectivec.IObject
	AcquireCommandAllocator() objectivec.IObject
	AcquireResidencySet() objectivec.IObject
	ReleaseBuffer(buffer objectivec.IObject)
	ReleaseCommandAllocator(allocator objectivec.IObject)
	ReleaseResidencySet(set objectivec.IObject)
	InitWithDevice(device objectivec.IObject) GTMTLCaptureResourcePool
}

// Init initializes the instance.
func (g GTMTLCaptureResourcePool) Init() GTMTLCaptureResourcePool {
	rv := objc.SendIfResponds[GTMTLCaptureResourcePool](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLCaptureResourcePool) Autorelease() GTMTLCaptureResourcePool {
	rv := objc.SendIfResponds[GTMTLCaptureResourcePool](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLCaptureResourcePool creates a new GTMTLCaptureResourcePool instance.
func NewGTMTLCaptureResourcePool() GTMTLCaptureResourcePool {
	class := getGTMTLCaptureResourcePoolClass()
	rv := objc.SendIfResponds[GTMTLCaptureResourcePool](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLCaptureResourcePoolWithDevice(device objectivec.IObject) GTMTLCaptureResourcePool {
	instance := getGTMTLCaptureResourcePoolClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLCaptureResourcePool{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return GTMTLCaptureResourcePoolFromID(rv)
}

func (g GTMTLCaptureResourcePool) AcquireBufferWithByteCount(count uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("acquireBufferWithByteCount:"), count)
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureResourcePool) AcquireCommandAllocator() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("acquireCommandAllocator"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureResourcePool) AcquireResidencySet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("acquireResidencySet"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureResourcePool) ReleaseBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("releaseBuffer:"), buffer)
}
func (g GTMTLCaptureResourcePool) ReleaseCommandAllocator(allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("releaseCommandAllocator:"), allocator)
}
func (g GTMTLCaptureResourcePool) ReleaseResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("releaseResidencySet:"), set)
}
func (g GTMTLCaptureResourcePool) InitWithDevice(device objectivec.IObject) GTMTLCaptureResourcePool {
	rv := objc.SendIfResponds[GTMTLCaptureResourcePool](g.ID, objc.Sel("initWithDevice:"), device)
	return rv
}
