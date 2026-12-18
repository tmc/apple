// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTSecureSocketProxyBufferPool] class.
var (
	_DVTSecureSocketProxyBufferPoolClass     DVTSecureSocketProxyBufferPoolClass
	_DVTSecureSocketProxyBufferPoolClassOnce sync.Once
)

func getDVTSecureSocketProxyBufferPoolClass() DVTSecureSocketProxyBufferPoolClass {
	_DVTSecureSocketProxyBufferPoolClassOnce.Do(func() {
		_DVTSecureSocketProxyBufferPoolClass = DVTSecureSocketProxyBufferPoolClass{class: objc.GetClass("DVTSecureSocketProxyBufferPool")}
	})
	return _DVTSecureSocketProxyBufferPoolClass
}

// GetDVTSecureSocketProxyBufferPoolClass returns the class object for DVTSecureSocketProxyBufferPool.
func GetDVTSecureSocketProxyBufferPoolClass() DVTSecureSocketProxyBufferPoolClass {
	return getDVTSecureSocketProxyBufferPoolClass()
}

type DVTSecureSocketProxyBufferPoolClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTSecureSocketProxyBufferPoolClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTSecureSocketProxyBufferPoolClass) Alloc() DVTSecureSocketProxyBufferPool {
	rv := objc.SendIfResponds[DVTSecureSocketProxyBufferPool](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTSecureSocketProxyBufferPool.BlockingAcquireBuffer]
//   - [DVTSecureSocketProxyBufferPool.BufferAvailable]
//   - [DVTSecureSocketProxyBufferPool.SetBufferAvailable]
//   - [DVTSecureSocketProxyBufferPool.DataBuffers]
//   - [DVTSecureSocketProxyBufferPool.SetDataBuffers]
//   - [DVTSecureSocketProxyBufferPool.ReleaseBuffer]
//   - [DVTSecureSocketProxyBufferPool.InitWithCountBufferSize]
type DVTSecureSocketProxyBufferPool struct {
	objectivec.Object
}

// DVTSecureSocketProxyBufferPoolFromID constructs a [DVTSecureSocketProxyBufferPool] from an objc.ID.
func DVTSecureSocketProxyBufferPoolFromID(id objc.ID) DVTSecureSocketProxyBufferPool {
	return DVTSecureSocketProxyBufferPool{objectivec.Object{ID: id}}
}

// Ensure DVTSecureSocketProxyBufferPool implements IDVTSecureSocketProxyBufferPool.
var _ IDVTSecureSocketProxyBufferPool = DVTSecureSocketProxyBufferPool{}

// An interface definition for the [DVTSecureSocketProxyBufferPool] class.
//
// # Methods
//
//   - [IDVTSecureSocketProxyBufferPool.BlockingAcquireBuffer]
//   - [IDVTSecureSocketProxyBufferPool.BufferAvailable]
//   - [IDVTSecureSocketProxyBufferPool.SetBufferAvailable]
//   - [IDVTSecureSocketProxyBufferPool.DataBuffers]
//   - [IDVTSecureSocketProxyBufferPool.SetDataBuffers]
//   - [IDVTSecureSocketProxyBufferPool.ReleaseBuffer]
//   - [IDVTSecureSocketProxyBufferPool.InitWithCountBufferSize]
type IDVTSecureSocketProxyBufferPool interface {
	objectivec.IObject

	// Topic: Methods

	BlockingAcquireBuffer() objectivec.IObject
	BufferAvailable() objectivec.Object
	SetBufferAvailable(value objectivec.Object)
	DataBuffers() foundation.INSArray
	SetDataBuffers(value foundation.INSArray)
	ReleaseBuffer(buffer objectivec.IObject)
	InitWithCountBufferSize(count int32, size uint64) DVTSecureSocketProxyBufferPool
}

// Init initializes the instance.
func (d DVTSecureSocketProxyBufferPool) Init() DVTSecureSocketProxyBufferPool {
	rv := objc.SendIfResponds[DVTSecureSocketProxyBufferPool](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTSecureSocketProxyBufferPool) Autorelease() DVTSecureSocketProxyBufferPool {
	rv := objc.SendIfResponds[DVTSecureSocketProxyBufferPool](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTSecureSocketProxyBufferPool creates a new DVTSecureSocketProxyBufferPool instance.
func NewDVTSecureSocketProxyBufferPool() DVTSecureSocketProxyBufferPool {
	class := getDVTSecureSocketProxyBufferPoolClass()
	rv := objc.SendIfResponds[DVTSecureSocketProxyBufferPool](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVTSecureSocketProxyBufferPoolWithCountBufferSize(count int32, size uint64) DVTSecureSocketProxyBufferPool {
	instance := getDVTSecureSocketProxyBufferPoolClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCount:bufferSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DVTSecureSocketProxyBufferPool{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCount:bufferSize:"), count, size)
	return DVTSecureSocketProxyBufferPoolFromID(rv)
}

func (d DVTSecureSocketProxyBufferPool) BlockingAcquireBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("blockingAcquireBuffer"))
	return objectivec.Object{ID: rv}
}
func (d DVTSecureSocketProxyBufferPool) ReleaseBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("releaseBuffer:"), buffer)
}
func (d DVTSecureSocketProxyBufferPool) InitWithCountBufferSize(count int32, size uint64) DVTSecureSocketProxyBufferPool {
	rv := objc.SendIfResponds[DVTSecureSocketProxyBufferPool](d.ID, objc.Sel("initWithCount:bufferSize:"), count, size)
	return rv
}

func (d DVTSecureSocketProxyBufferPool) BufferAvailable() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("bufferAvailable"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DVTSecureSocketProxyBufferPool) SetBufferAvailable(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBufferAvailable:"), value)
}
func (d DVTSecureSocketProxyBufferPool) DataBuffers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dataBuffers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DVTSecureSocketProxyBufferPool) SetDataBuffers(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDataBuffers:"), value)
}
