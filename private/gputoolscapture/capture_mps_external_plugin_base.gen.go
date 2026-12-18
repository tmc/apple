// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalPluginBase] class.
var (
	_CaptureMPSExternalPluginBaseClass     CaptureMPSExternalPluginBaseClass
	_CaptureMPSExternalPluginBaseClassOnce sync.Once
)

func getCaptureMPSExternalPluginBaseClass() CaptureMPSExternalPluginBaseClass {
	_CaptureMPSExternalPluginBaseClassOnce.Do(func() {
		_CaptureMPSExternalPluginBaseClass = CaptureMPSExternalPluginBaseClass{class: objc.GetClass("CaptureMPSExternalPluginBase")}
	})
	return _CaptureMPSExternalPluginBaseClass
}

// GetCaptureMPSExternalPluginBaseClass returns the class object for CaptureMPSExternalPluginBase.
func GetCaptureMPSExternalPluginBaseClass() CaptureMPSExternalPluginBaseClass {
	return getCaptureMPSExternalPluginBaseClass()
}

type CaptureMPSExternalPluginBaseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalPluginBaseClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalPluginBaseClass) Alloc() CaptureMPSExternalPluginBase {
	rv := objc.SendIfResponds[CaptureMPSExternalPluginBase](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalPluginBase.GetBaseObject]
//   - [CaptureMPSExternalPluginBase.Device]
//   - [CaptureMPSExternalPluginBase.StreamReference]
//   - [CaptureMPSExternalPluginBase.TraceContext]
//   - [CaptureMPSExternalPluginBase.TraceStream]
//   - [CaptureMPSExternalPluginBase.InitWithBaseObjectCaptureDevice]
//   - [CaptureMPSExternalPluginBase.DebugDescription]
//   - [CaptureMPSExternalPluginBase.Description]
//   - [CaptureMPSExternalPluginBase.Hash]
//   - [CaptureMPSExternalPluginBase.Superclass]
type CaptureMPSExternalPluginBase struct {
	objectivec.Object
}

// CaptureMPSExternalPluginBaseFromID constructs a [CaptureMPSExternalPluginBase] from an objc.ID.
func CaptureMPSExternalPluginBaseFromID(id objc.ID) CaptureMPSExternalPluginBase {
	return CaptureMPSExternalPluginBase{objectivec.Object{ID: id}}
}

// Ensure CaptureMPSExternalPluginBase implements ICaptureMPSExternalPluginBase.
var _ ICaptureMPSExternalPluginBase = CaptureMPSExternalPluginBase{}

// An interface definition for the [CaptureMPSExternalPluginBase] class.
//
// # Methods
//
//   - [ICaptureMPSExternalPluginBase.GetBaseObject]
//   - [ICaptureMPSExternalPluginBase.Device]
//   - [ICaptureMPSExternalPluginBase.StreamReference]
//   - [ICaptureMPSExternalPluginBase.TraceContext]
//   - [ICaptureMPSExternalPluginBase.TraceStream]
//   - [ICaptureMPSExternalPluginBase.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMPSExternalPluginBase.DebugDescription]
//   - [ICaptureMPSExternalPluginBase.Description]
//   - [ICaptureMPSExternalPluginBase.Hash]
//   - [ICaptureMPSExternalPluginBase.Superclass]
type ICaptureMPSExternalPluginBase interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() objectivec.IObject
	Device() objectivec.IObject
	StreamReference() uint64
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalPluginBase
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMPSExternalPluginBase) Init() CaptureMPSExternalPluginBase {
	rv := objc.SendIfResponds[CaptureMPSExternalPluginBase](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalPluginBase) Autorelease() CaptureMPSExternalPluginBase {
	rv := objc.SendIfResponds[CaptureMPSExternalPluginBase](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalPluginBase creates a new CaptureMPSExternalPluginBase instance.
func NewCaptureMPSExternalPluginBase() CaptureMPSExternalPluginBase {
	class := getCaptureMPSExternalPluginBaseClass()
	rv := objc.SendIfResponds[CaptureMPSExternalPluginBase](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalPluginBaseWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalPluginBase {
	instance := getCaptureMPSExternalPluginBaseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalPluginBase{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalPluginBaseFromID(rv)
}

func (c CaptureMPSExternalPluginBase) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMPSExternalPluginBase) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalPluginBase {
	rv := objc.SendIfResponds[CaptureMPSExternalPluginBase](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMPSExternalPluginBase) GetBaseObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("baseObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMPSExternalPluginBase) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMPSExternalPluginBase) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMPSExternalPluginBase) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMPSExternalPluginBase) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMPSExternalPluginBase) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMPSExternalPluginBase) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMPSExternalPluginBase) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
