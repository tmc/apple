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

// The class instance for the [CaptureMTL4ArgumentTable] class.
var (
	_CaptureMTL4ArgumentTableClass     CaptureMTL4ArgumentTableClass
	_CaptureMTL4ArgumentTableClassOnce sync.Once
)

func getCaptureMTL4ArgumentTableClass() CaptureMTL4ArgumentTableClass {
	_CaptureMTL4ArgumentTableClassOnce.Do(func() {
		_CaptureMTL4ArgumentTableClass = CaptureMTL4ArgumentTableClass{class: objc.GetClass("CaptureMTL4ArgumentTable")}
	})
	return _CaptureMTL4ArgumentTableClass
}

// GetCaptureMTL4ArgumentTableClass returns the class object for CaptureMTL4ArgumentTable.
func GetCaptureMTL4ArgumentTableClass() CaptureMTL4ArgumentTableClass {
	return getCaptureMTL4ArgumentTableClass()
}

type CaptureMTL4ArgumentTableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4ArgumentTableClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4ArgumentTableClass) Alloc() CaptureMTL4ArgumentTable {
	rv := objc.SendIfResponds[CaptureMTL4ArgumentTable](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4ArgumentTable.GetBaseObject]
//   - [CaptureMTL4ArgumentTable.Device]
//   - [CaptureMTL4ArgumentTable.Label]
//   - [CaptureMTL4ArgumentTable.OriginalObject]
//   - [CaptureMTL4ArgumentTable.SetAddressAtIndex]
//   - [CaptureMTL4ArgumentTable.SetAddressAttributeStrideAtIndex]
//   - [CaptureMTL4ArgumentTable.SetResourceAtBufferIndex]
//   - [CaptureMTL4ArgumentTable.SetSamplerStateAtIndex]
//   - [CaptureMTL4ArgumentTable.SetTextureAtIndex]
//   - [CaptureMTL4ArgumentTable.StreamReference]
//   - [CaptureMTL4ArgumentTable.Touch]
//   - [CaptureMTL4ArgumentTable.TraceContext]
//   - [CaptureMTL4ArgumentTable.TraceStream]
//   - [CaptureMTL4ArgumentTable.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTL4ArgumentTable.DebugDescription]
//   - [CaptureMTL4ArgumentTable.Description]
//   - [CaptureMTL4ArgumentTable.Hash]
//   - [CaptureMTL4ArgumentTable.Superclass]
type CaptureMTL4ArgumentTable struct {
	objectivec.Object
}

// CaptureMTL4ArgumentTableFromID constructs a [CaptureMTL4ArgumentTable] from an objc.ID.
func CaptureMTL4ArgumentTableFromID(id objc.ID) CaptureMTL4ArgumentTable {
	return CaptureMTL4ArgumentTable{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4ArgumentTable implements ICaptureMTL4ArgumentTable.
var _ ICaptureMTL4ArgumentTable = CaptureMTL4ArgumentTable{}

// An interface definition for the [CaptureMTL4ArgumentTable] class.
//
// # Methods
//
//   - [ICaptureMTL4ArgumentTable.GetBaseObject]
//   - [ICaptureMTL4ArgumentTable.Device]
//   - [ICaptureMTL4ArgumentTable.Label]
//   - [ICaptureMTL4ArgumentTable.OriginalObject]
//   - [ICaptureMTL4ArgumentTable.SetAddressAtIndex]
//   - [ICaptureMTL4ArgumentTable.SetAddressAttributeStrideAtIndex]
//   - [ICaptureMTL4ArgumentTable.SetResourceAtBufferIndex]
//   - [ICaptureMTL4ArgumentTable.SetSamplerStateAtIndex]
//   - [ICaptureMTL4ArgumentTable.SetTextureAtIndex]
//   - [ICaptureMTL4ArgumentTable.StreamReference]
//   - [ICaptureMTL4ArgumentTable.Touch]
//   - [ICaptureMTL4ArgumentTable.TraceContext]
//   - [ICaptureMTL4ArgumentTable.TraceStream]
//   - [ICaptureMTL4ArgumentTable.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTL4ArgumentTable.DebugDescription]
//   - [ICaptureMTL4ArgumentTable.Description]
//   - [ICaptureMTL4ArgumentTable.Hash]
//   - [ICaptureMTL4ArgumentTable.Superclass]
type ICaptureMTL4ArgumentTable interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	Label() string
	OriginalObject() objectivec.IObject
	SetAddressAtIndex(address uint64, index uint64)
	SetAddressAttributeStrideAtIndex(address uint64, stride uint64, index uint64)
	SetResourceAtBufferIndex(resource metal.MTLResourceID, index uint64)
	SetSamplerStateAtIndex(state metal.MTLResourceID, index uint64)
	SetTextureAtIndex(texture metal.MTLResourceID, index uint64)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4ArgumentTable
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4ArgumentTable) Init() CaptureMTL4ArgumentTable {
	rv := objc.SendIfResponds[CaptureMTL4ArgumentTable](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4ArgumentTable) Autorelease() CaptureMTL4ArgumentTable {
	rv := objc.SendIfResponds[CaptureMTL4ArgumentTable](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4ArgumentTable creates a new CaptureMTL4ArgumentTable instance.
func NewCaptureMTL4ArgumentTable() CaptureMTL4ArgumentTable {
	class := getCaptureMTL4ArgumentTableClass()
	rv := objc.SendIfResponds[CaptureMTL4ArgumentTable](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4ArgumentTableWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4ArgumentTable {
	instance := getCaptureMTL4ArgumentTableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4ArgumentTable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTL4ArgumentTableFromID(rv)
}

func (c CaptureMTL4ArgumentTable) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4ArgumentTable) SetAddressAtIndex(address uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setAddress:atIndex:"), address, index)
}
func (c CaptureMTL4ArgumentTable) SetAddressAttributeStrideAtIndex(address uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setAddress:attributeStride:atIndex:"), address, stride, index)
}
func (c CaptureMTL4ArgumentTable) SetResourceAtBufferIndex(resource metal.MTLResourceID, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setResource:atBufferIndex:"), resource, index)
}
func (c CaptureMTL4ArgumentTable) SetSamplerStateAtIndex(state metal.MTLResourceID, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSamplerState:atIndex:"), state, index)
}
func (c CaptureMTL4ArgumentTable) SetTextureAtIndex(texture metal.MTLResourceID, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setTexture:atIndex:"), texture, index)
}
func (c CaptureMTL4ArgumentTable) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4ArgumentTable) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4ArgumentTable {
	rv := objc.SendIfResponds[CaptureMTL4ArgumentTable](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTL4ArgumentTable) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4ArgumentTable) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4ArgumentTable) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4ArgumentTable) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTL4ArgumentTable) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4ArgumentTable) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4ArgumentTable) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4ArgumentTable) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4ArgumentTable) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4ArgumentTable) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
