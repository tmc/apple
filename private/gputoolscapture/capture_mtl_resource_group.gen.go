// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLResourceGroup] class.
var (
	_CaptureMTLResourceGroupClass     CaptureMTLResourceGroupClass
	_CaptureMTLResourceGroupClassOnce sync.Once
)

func getCaptureMTLResourceGroupClass() CaptureMTLResourceGroupClass {
	_CaptureMTLResourceGroupClassOnce.Do(func() {
		_CaptureMTLResourceGroupClass = CaptureMTLResourceGroupClass{class: objc.GetClass("CaptureMTLResourceGroup")}
	})
	return _CaptureMTLResourceGroupClass
}

// GetCaptureMTLResourceGroupClass returns the class object for CaptureMTLResourceGroup.
func GetCaptureMTLResourceGroupClass() CaptureMTLResourceGroupClass {
	return getCaptureMTLResourceGroupClass()
}

type CaptureMTLResourceGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLResourceGroupClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLResourceGroupClass) Alloc() CaptureMTLResourceGroup {
	rv := objc.SendIfResponds[CaptureMTLResourceGroup](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLResourceGroup.GetBaseObject]
//   - [CaptureMTLResourceGroup.ContainsResource]
//   - [CaptureMTLResourceGroup.OriginalObject]
//   - [CaptureMTLResourceGroup.StreamReference]
//   - [CaptureMTLResourceGroup.Touch]
//   - [CaptureMTLResourceGroup.TraceContext]
//   - [CaptureMTLResourceGroup.TraceStream]
//   - [CaptureMTLResourceGroup.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLResourceGroup.DebugDescription]
//   - [CaptureMTLResourceGroup.Description]
//   - [CaptureMTLResourceGroup.Hash]
//   - [CaptureMTLResourceGroup.Superclass]
type CaptureMTLResourceGroup struct {
	objectivec.Object
}

// CaptureMTLResourceGroupFromID constructs a [CaptureMTLResourceGroup] from an objc.ID.
func CaptureMTLResourceGroupFromID(id objc.ID) CaptureMTLResourceGroup {
	return CaptureMTLResourceGroup{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLResourceGroup implements ICaptureMTLResourceGroup.
var _ ICaptureMTLResourceGroup = CaptureMTLResourceGroup{}

// An interface definition for the [CaptureMTLResourceGroup] class.
//
// # Methods
//
//   - [ICaptureMTLResourceGroup.GetBaseObject]
//   - [ICaptureMTLResourceGroup.ContainsResource]
//   - [ICaptureMTLResourceGroup.OriginalObject]
//   - [ICaptureMTLResourceGroup.StreamReference]
//   - [ICaptureMTLResourceGroup.Touch]
//   - [ICaptureMTLResourceGroup.TraceContext]
//   - [ICaptureMTLResourceGroup.TraceStream]
//   - [ICaptureMTLResourceGroup.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLResourceGroup.DebugDescription]
//   - [ICaptureMTLResourceGroup.Description]
//   - [ICaptureMTLResourceGroup.Hash]
//   - [ICaptureMTLResourceGroup.Superclass]
type ICaptureMTLResourceGroup interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	ContainsResource(resource objectivec.IObject) bool
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLResourceGroup
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLResourceGroup) Init() CaptureMTLResourceGroup {
	rv := objc.SendIfResponds[CaptureMTLResourceGroup](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLResourceGroup) Autorelease() CaptureMTLResourceGroup {
	rv := objc.SendIfResponds[CaptureMTLResourceGroup](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLResourceGroup creates a new CaptureMTLResourceGroup instance.
func NewCaptureMTLResourceGroup() CaptureMTLResourceGroup {
	class := getCaptureMTLResourceGroupClass()
	rv := objc.SendIfResponds[CaptureMTLResourceGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLResourceGroupWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLResourceGroup {
	instance := getCaptureMTLResourceGroupClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLResourceGroup{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLResourceGroupFromID(rv)
}

func (c CaptureMTLResourceGroup) ContainsResource(resource objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("containsResource:"), resource)
	return rv
}
func (c CaptureMTLResourceGroup) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLResourceGroup) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLResourceGroup) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLResourceGroup {
	rv := objc.SendIfResponds[CaptureMTLResourceGroup](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLResourceGroup) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLResourceGroup) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLResourceGroup) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLResourceGroup) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLResourceGroup) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLResourceGroup) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLResourceGroup) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLResourceGroup) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
