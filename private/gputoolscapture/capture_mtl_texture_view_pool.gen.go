// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLTextureViewPool] class.
var (
	_CaptureMTLTextureViewPoolClass     CaptureMTLTextureViewPoolClass
	_CaptureMTLTextureViewPoolClassOnce sync.Once
)

func getCaptureMTLTextureViewPoolClass() CaptureMTLTextureViewPoolClass {
	_CaptureMTLTextureViewPoolClassOnce.Do(func() {
		_CaptureMTLTextureViewPoolClass = CaptureMTLTextureViewPoolClass{class: objc.GetClass("CaptureMTLTextureViewPool")}
	})
	return _CaptureMTLTextureViewPoolClass
}

// GetCaptureMTLTextureViewPoolClass returns the class object for CaptureMTLTextureViewPool.
func GetCaptureMTLTextureViewPoolClass() CaptureMTLTextureViewPoolClass {
	return getCaptureMTLTextureViewPoolClass()
}

type CaptureMTLTextureViewPoolClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLTextureViewPoolClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLTextureViewPoolClass) Alloc() CaptureMTLTextureViewPool {
	rv := objc.SendIfResponds[CaptureMTLTextureViewPool](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLTextureViewPool.GetBaseObject]
//   - [CaptureMTLTextureViewPool.BaseResourceID]
//   - [CaptureMTLTextureViewPool.CopyResourceViewsFromPoolSourceRangeDestinationIndex]
//   - [CaptureMTLTextureViewPool.Device]
//   - [CaptureMTLTextureViewPool.Label]
//   - [CaptureMTLTextureViewPool.OriginalObject]
//   - [CaptureMTLTextureViewPool.ResourceViewCount]
//   - [CaptureMTLTextureViewPool.SetTextureViewAtIndex]
//   - [CaptureMTLTextureViewPool.SetTextureViewDescriptorAtIndex]
//   - [CaptureMTLTextureViewPool.SetTextureViewFromBufferDescriptorOffsetBytesPerRowAtIndex]
//   - [CaptureMTLTextureViewPool.StreamReference]
//   - [CaptureMTLTextureViewPool.Touch]
//   - [CaptureMTLTextureViewPool.TraceContext]
//   - [CaptureMTLTextureViewPool.TraceStream]
//   - [CaptureMTLTextureViewPool.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLTextureViewPool.DebugDescription]
//   - [CaptureMTLTextureViewPool.Description]
//   - [CaptureMTLTextureViewPool.Hash]
//   - [CaptureMTLTextureViewPool.Superclass]
type CaptureMTLTextureViewPool struct {
	objectivec.Object
}

// CaptureMTLTextureViewPoolFromID constructs a [CaptureMTLTextureViewPool] from an objc.ID.
func CaptureMTLTextureViewPoolFromID(id objc.ID) CaptureMTLTextureViewPool {
	return CaptureMTLTextureViewPool{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLTextureViewPool implements ICaptureMTLTextureViewPool.
var _ ICaptureMTLTextureViewPool = CaptureMTLTextureViewPool{}

// An interface definition for the [CaptureMTLTextureViewPool] class.
//
// # Methods
//
//   - [ICaptureMTLTextureViewPool.GetBaseObject]
//   - [ICaptureMTLTextureViewPool.BaseResourceID]
//   - [ICaptureMTLTextureViewPool.CopyResourceViewsFromPoolSourceRangeDestinationIndex]
//   - [ICaptureMTLTextureViewPool.Device]
//   - [ICaptureMTLTextureViewPool.Label]
//   - [ICaptureMTLTextureViewPool.OriginalObject]
//   - [ICaptureMTLTextureViewPool.ResourceViewCount]
//   - [ICaptureMTLTextureViewPool.SetTextureViewAtIndex]
//   - [ICaptureMTLTextureViewPool.SetTextureViewDescriptorAtIndex]
//   - [ICaptureMTLTextureViewPool.SetTextureViewFromBufferDescriptorOffsetBytesPerRowAtIndex]
//   - [ICaptureMTLTextureViewPool.StreamReference]
//   - [ICaptureMTLTextureViewPool.Touch]
//   - [ICaptureMTLTextureViewPool.TraceContext]
//   - [ICaptureMTLTextureViewPool.TraceStream]
//   - [ICaptureMTLTextureViewPool.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLTextureViewPool.DebugDescription]
//   - [ICaptureMTLTextureViewPool.Description]
//   - [ICaptureMTLTextureViewPool.Hash]
//   - [ICaptureMTLTextureViewPool.Superclass]
type ICaptureMTLTextureViewPool interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	BaseResourceID() metal.MTLResourceID
	CopyResourceViewsFromPoolSourceRangeDestinationIndex(pool objectivec.IObject, range_ foundation.NSRange, index uint64) metal.MTLResourceID
	Device() unsafe.Pointer
	Label() string
	OriginalObject() objectivec.IObject
	ResourceViewCount() uint64
	SetTextureViewAtIndex(view objectivec.IObject, index uint64) metal.MTLResourceID
	SetTextureViewDescriptorAtIndex(view objectivec.IObject, descriptor objectivec.IObject, index uint64) metal.MTLResourceID
	SetTextureViewFromBufferDescriptorOffsetBytesPerRowAtIndex(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64, index uint64) metal.MTLResourceID
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLTextureViewPool
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLTextureViewPool) Init() CaptureMTLTextureViewPool {
	rv := objc.SendIfResponds[CaptureMTLTextureViewPool](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLTextureViewPool) Autorelease() CaptureMTLTextureViewPool {
	rv := objc.SendIfResponds[CaptureMTLTextureViewPool](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLTextureViewPool creates a new CaptureMTLTextureViewPool instance.
func NewCaptureMTLTextureViewPool() CaptureMTLTextureViewPool {
	class := getCaptureMTLTextureViewPoolClass()
	rv := objc.SendIfResponds[CaptureMTLTextureViewPool](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLTextureViewPoolWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLTextureViewPool {
	instance := getCaptureMTLTextureViewPoolClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTextureViewPool{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLTextureViewPoolFromID(rv)
}

func (c CaptureMTLTextureViewPool) CopyResourceViewsFromPoolSourceRangeDestinationIndex(pool objectivec.IObject, range_ foundation.NSRange, index uint64) metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("copyResourceViewsFromPool:sourceRange:destinationIndex:"), pool, range_, index)
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLTextureViewPool) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTextureViewPool) SetTextureViewAtIndex(view objectivec.IObject, index uint64) metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("setTextureView:atIndex:"), view, index)
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLTextureViewPool) SetTextureViewDescriptorAtIndex(view objectivec.IObject, descriptor objectivec.IObject, index uint64) metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("setTextureView:descriptor:atIndex:"), view, descriptor, index)
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLTextureViewPool) SetTextureViewFromBufferDescriptorOffsetBytesPerRowAtIndex(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64, index uint64) metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("setTextureViewFromBuffer:descriptor:offset:bytesPerRow:atIndex:"), buffer, descriptor, offset, row, index)
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLTextureViewPool) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLTextureViewPool) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLTextureViewPool {
	rv := objc.SendIfResponds[CaptureMTLTextureViewPool](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLTextureViewPool) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLTextureViewPool) BaseResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("baseResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLTextureViewPool) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTextureViewPool) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTextureViewPool) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLTextureViewPool) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLTextureViewPool) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTextureViewPool) ResourceViewCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceViewCount"))
	return rv
}
func (c CaptureMTLTextureViewPool) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLTextureViewPool) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLTextureViewPool) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLTextureViewPool) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
