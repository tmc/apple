// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLRasterizationRateMap] class.
var (
	_CaptureMTLRasterizationRateMapClass     CaptureMTLRasterizationRateMapClass
	_CaptureMTLRasterizationRateMapClassOnce sync.Once
)

func getCaptureMTLRasterizationRateMapClass() CaptureMTLRasterizationRateMapClass {
	_CaptureMTLRasterizationRateMapClassOnce.Do(func() {
		_CaptureMTLRasterizationRateMapClass = CaptureMTLRasterizationRateMapClass{class: objc.GetClass("CaptureMTLRasterizationRateMap")}
	})
	return _CaptureMTLRasterizationRateMapClass
}

// GetCaptureMTLRasterizationRateMapClass returns the class object for CaptureMTLRasterizationRateMap.
func GetCaptureMTLRasterizationRateMapClass() CaptureMTLRasterizationRateMapClass {
	return getCaptureMTLRasterizationRateMapClass()
}

type CaptureMTLRasterizationRateMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLRasterizationRateMapClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLRasterizationRateMapClass) Alloc() CaptureMTLRasterizationRateMap {
	rv := objc.SendIfResponds[CaptureMTLRasterizationRateMap](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLRasterizationRateMap.GetBaseObject]
//   - [CaptureMTLRasterizationRateMap.CopyParameterDataToBufferOffset]
//   - [CaptureMTLRasterizationRateMap.Device]
//   - [CaptureMTLRasterizationRateMap.FormattedDescription]
//   - [CaptureMTLRasterizationRateMap.Label]
//   - [CaptureMTLRasterizationRateMap.LayerCount]
//   - [CaptureMTLRasterizationRateMap.MinFactor]
//   - [CaptureMTLRasterizationRateMap.Mutability]
//   - [CaptureMTLRasterizationRateMap.OriginalObject]
//   - [CaptureMTLRasterizationRateMap.ResetUsingDescriptor]
//   - [CaptureMTLRasterizationRateMap.StreamReference]
//   - [CaptureMTLRasterizationRateMap.Touch]
//   - [CaptureMTLRasterizationRateMap.TraceContext]
//   - [CaptureMTLRasterizationRateMap.TraceStream]
//   - [CaptureMTLRasterizationRateMap.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLRasterizationRateMap.DebugDescription]
//   - [CaptureMTLRasterizationRateMap.Description]
//   - [CaptureMTLRasterizationRateMap.Hash]
//   - [CaptureMTLRasterizationRateMap.Superclass]
type CaptureMTLRasterizationRateMap struct {
	objectivec.Object
}

// CaptureMTLRasterizationRateMapFromID constructs a [CaptureMTLRasterizationRateMap] from an objc.ID.
func CaptureMTLRasterizationRateMapFromID(id objc.ID) CaptureMTLRasterizationRateMap {
	return CaptureMTLRasterizationRateMap{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLRasterizationRateMap implements ICaptureMTLRasterizationRateMap.
var _ ICaptureMTLRasterizationRateMap = CaptureMTLRasterizationRateMap{}

// An interface definition for the [CaptureMTLRasterizationRateMap] class.
//
// # Methods
//
//   - [ICaptureMTLRasterizationRateMap.GetBaseObject]
//   - [ICaptureMTLRasterizationRateMap.CopyParameterDataToBufferOffset]
//   - [ICaptureMTLRasterizationRateMap.Device]
//   - [ICaptureMTLRasterizationRateMap.FormattedDescription]
//   - [ICaptureMTLRasterizationRateMap.Label]
//   - [ICaptureMTLRasterizationRateMap.LayerCount]
//   - [ICaptureMTLRasterizationRateMap.MinFactor]
//   - [ICaptureMTLRasterizationRateMap.Mutability]
//   - [ICaptureMTLRasterizationRateMap.OriginalObject]
//   - [ICaptureMTLRasterizationRateMap.ResetUsingDescriptor]
//   - [ICaptureMTLRasterizationRateMap.StreamReference]
//   - [ICaptureMTLRasterizationRateMap.Touch]
//   - [ICaptureMTLRasterizationRateMap.TraceContext]
//   - [ICaptureMTLRasterizationRateMap.TraceStream]
//   - [ICaptureMTLRasterizationRateMap.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLRasterizationRateMap.DebugDescription]
//   - [ICaptureMTLRasterizationRateMap.Description]
//   - [ICaptureMTLRasterizationRateMap.Hash]
//   - [ICaptureMTLRasterizationRateMap.Superclass]
type ICaptureMTLRasterizationRateMap interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	CopyParameterDataToBufferOffset(buffer objectivec.IObject, offset uint64)
	Device() unsafe.Pointer
	FormattedDescription(description uint64) objectivec.IObject
	Label() string
	LayerCount() uint64
	MinFactor() float32
	Mutability() uint64
	OriginalObject() objectivec.IObject
	ResetUsingDescriptor(descriptor objectivec.IObject)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLRasterizationRateMap
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLRasterizationRateMap) Init() CaptureMTLRasterizationRateMap {
	rv := objc.SendIfResponds[CaptureMTLRasterizationRateMap](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLRasterizationRateMap) Autorelease() CaptureMTLRasterizationRateMap {
	rv := objc.SendIfResponds[CaptureMTLRasterizationRateMap](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLRasterizationRateMap creates a new CaptureMTLRasterizationRateMap instance.
func NewCaptureMTLRasterizationRateMap() CaptureMTLRasterizationRateMap {
	class := getCaptureMTLRasterizationRateMapClass()
	rv := objc.SendIfResponds[CaptureMTLRasterizationRateMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLRasterizationRateMapWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLRasterizationRateMap {
	instance := getCaptureMTLRasterizationRateMapClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLRasterizationRateMap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLRasterizationRateMapFromID(rv)
}

func (c CaptureMTLRasterizationRateMap) CopyParameterDataToBufferOffset(buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyParameterDataToBuffer:offset:"), buffer, offset)
}
func (c CaptureMTLRasterizationRateMap) FormattedDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("formattedDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRasterizationRateMap) MinFactor() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("minFactor"))
	return rv
}
func (c CaptureMTLRasterizationRateMap) Mutability() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("mutability"))
	return rv
}
func (c CaptureMTLRasterizationRateMap) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRasterizationRateMap) ResetUsingDescriptor(descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("resetUsingDescriptor:"), descriptor)
}
func (c CaptureMTLRasterizationRateMap) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLRasterizationRateMap) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLRasterizationRateMap {
	rv := objc.SendIfResponds[CaptureMTLRasterizationRateMap](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLRasterizationRateMap) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLRasterizationRateMap) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLRasterizationRateMap) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLRasterizationRateMap) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLRasterizationRateMap) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLRasterizationRateMap) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLRasterizationRateMap) LayerCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("layerCount"))
	return rv
}
func (c CaptureMTLRasterizationRateMap) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLRasterizationRateMap) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLRasterizationRateMap) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLRasterizationRateMap) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
