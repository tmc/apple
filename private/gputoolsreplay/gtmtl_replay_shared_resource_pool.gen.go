// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplaySharedResourcePool] class.
var (
	_GTMTLReplaySharedResourcePoolClass     GTMTLReplaySharedResourcePoolClass
	_GTMTLReplaySharedResourcePoolClassOnce sync.Once
)

func getGTMTLReplaySharedResourcePoolClass() GTMTLReplaySharedResourcePoolClass {
	_GTMTLReplaySharedResourcePoolClassOnce.Do(func() {
		_GTMTLReplaySharedResourcePoolClass = GTMTLReplaySharedResourcePoolClass{class: objc.GetClass("GTMTLReplaySharedResourcePool")}
	})
	return _GTMTLReplaySharedResourcePoolClass
}

// GetGTMTLReplaySharedResourcePoolClass returns the class object for GTMTLReplaySharedResourcePool.
func GetGTMTLReplaySharedResourcePoolClass() GTMTLReplaySharedResourcePoolClass {
	return getGTMTLReplaySharedResourcePoolClass()
}

type GTMTLReplaySharedResourcePoolClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplaySharedResourcePoolClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplaySharedResourcePoolClass) Alloc() GTMTLReplaySharedResourcePool {
	rv := objc.SendIfResponds[GTMTLReplaySharedResourcePool](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplaySharedResourcePool.DefaultBufferCapacity]
//   - [GTMTLReplaySharedResourcePool.Device]
//   - [GTMTLReplaySharedResourcePool.NewBufferHeapWithLength]
//   - [GTMTLReplaySharedResourcePool.NewTextureWithDescriptorError]
//   - [GTMTLReplaySharedResourcePool.ReclaimAllocatedSize]
//   - [GTMTLReplaySharedResourcePool.ReclaimBuffer]
//   - [GTMTLReplaySharedResourcePool.ReleasePooledBuffers]
//   - [GTMTLReplaySharedResourcePool.SetMaxPooledBuffers]
//   - [GTMTLReplaySharedResourcePool.WaitUntilCapacity]
//   - [GTMTLReplaySharedResourcePool.InitWithDeviceBufferCapacity]
type GTMTLReplaySharedResourcePool struct {
	objectivec.Object
}

// GTMTLReplaySharedResourcePoolFromID constructs a [GTMTLReplaySharedResourcePool] from an objc.ID.
func GTMTLReplaySharedResourcePoolFromID(id objc.ID) GTMTLReplaySharedResourcePool {
	return GTMTLReplaySharedResourcePool{objectivec.Object{ID: id}}
}

// Ensure GTMTLReplaySharedResourcePool implements IGTMTLReplaySharedResourcePool.
var _ IGTMTLReplaySharedResourcePool = GTMTLReplaySharedResourcePool{}

// An interface definition for the [GTMTLReplaySharedResourcePool] class.
//
// # Methods
//
//   - [IGTMTLReplaySharedResourcePool.DefaultBufferCapacity]
//   - [IGTMTLReplaySharedResourcePool.Device]
//   - [IGTMTLReplaySharedResourcePool.NewBufferHeapWithLength]
//   - [IGTMTLReplaySharedResourcePool.NewTextureWithDescriptorError]
//   - [IGTMTLReplaySharedResourcePool.ReclaimAllocatedSize]
//   - [IGTMTLReplaySharedResourcePool.ReclaimBuffer]
//   - [IGTMTLReplaySharedResourcePool.ReleasePooledBuffers]
//   - [IGTMTLReplaySharedResourcePool.SetMaxPooledBuffers]
//   - [IGTMTLReplaySharedResourcePool.WaitUntilCapacity]
//   - [IGTMTLReplaySharedResourcePool.InitWithDeviceBufferCapacity]
type IGTMTLReplaySharedResourcePool interface {
	objectivec.IObject

	// Topic: Methods

	DefaultBufferCapacity() uint64
	Device() unsafe.Pointer
	NewBufferHeapWithLength(length uint64) objectivec.IObject
	NewTextureWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	ReclaimAllocatedSize(size uint64)
	ReclaimBuffer(buffer objectivec.IObject)
	ReleasePooledBuffers()
	SetMaxPooledBuffers(buffers uint64)
	WaitUntilCapacity()
	InitWithDeviceBufferCapacity(device objectivec.IObject, capacity uint64) GTMTLReplaySharedResourcePool
}

// Init initializes the instance.
func (g GTMTLReplaySharedResourcePool) Init() GTMTLReplaySharedResourcePool {
	rv := objc.SendIfResponds[GTMTLReplaySharedResourcePool](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplaySharedResourcePool) Autorelease() GTMTLReplaySharedResourcePool {
	rv := objc.SendIfResponds[GTMTLReplaySharedResourcePool](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplaySharedResourcePool creates a new GTMTLReplaySharedResourcePool instance.
func NewGTMTLReplaySharedResourcePool() GTMTLReplaySharedResourcePool {
	class := getGTMTLReplaySharedResourcePoolClass()
	rv := objc.SendIfResponds[GTMTLReplaySharedResourcePool](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplaySharedResourcePoolWithDeviceBufferCapacity(device objectivec.IObject, capacity uint64) GTMTLReplaySharedResourcePool {
	instance := getGTMTLReplaySharedResourcePoolClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:bufferCapacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplaySharedResourcePool{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:bufferCapacity:"), device, capacity)
	return GTMTLReplaySharedResourcePoolFromID(rv)
}

func (g GTMTLReplaySharedResourcePool) NewBufferHeapWithLength(length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("newBufferHeapWithLength:"), length)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedResourcePool) NewTextureWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("newTextureWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTMTLReplaySharedResourcePool) ReclaimAllocatedSize(size uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("reclaimAllocatedSize:"), size)
}
func (g GTMTLReplaySharedResourcePool) ReclaimBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("reclaimBuffer:"), buffer)
}
func (g GTMTLReplaySharedResourcePool) ReleasePooledBuffers() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("releasePooledBuffers"))
}
func (g GTMTLReplaySharedResourcePool) SetMaxPooledBuffers(buffers uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxPooledBuffers:"), buffers)
}
func (g GTMTLReplaySharedResourcePool) WaitUntilCapacity() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("waitUntilCapacity"))
}
func (g GTMTLReplaySharedResourcePool) InitWithDeviceBufferCapacity(device objectivec.IObject, capacity uint64) GTMTLReplaySharedResourcePool {
	rv := objc.SendIfResponds[GTMTLReplaySharedResourcePool](g.ID, objc.Sel("initWithDevice:bufferCapacity:"), device, capacity)
	return rv
}

func (g GTMTLReplaySharedResourcePool) DefaultBufferCapacity() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("defaultBufferCapacity"))
	return rv
}
func (g GTMTLReplaySharedResourcePool) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("device"))
	return rv
}
