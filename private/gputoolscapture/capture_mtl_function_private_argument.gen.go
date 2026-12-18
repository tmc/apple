// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLFunctionPrivateArgument] class.
var (
	_CaptureMTLFunctionPrivateArgumentClass     CaptureMTLFunctionPrivateArgumentClass
	_CaptureMTLFunctionPrivateArgumentClassOnce sync.Once
)

func getCaptureMTLFunctionPrivateArgumentClass() CaptureMTLFunctionPrivateArgumentClass {
	_CaptureMTLFunctionPrivateArgumentClassOnce.Do(func() {
		_CaptureMTLFunctionPrivateArgumentClass = CaptureMTLFunctionPrivateArgumentClass{class: objc.GetClass("CaptureMTLFunctionPrivateArgument")}
	})
	return _CaptureMTLFunctionPrivateArgumentClass
}

// GetCaptureMTLFunctionPrivateArgumentClass returns the class object for CaptureMTLFunctionPrivateArgument.
func GetCaptureMTLFunctionPrivateArgumentClass() CaptureMTLFunctionPrivateArgumentClass {
	return getCaptureMTLFunctionPrivateArgumentClass()
}

type CaptureMTLFunctionPrivateArgumentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLFunctionPrivateArgumentClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLFunctionPrivateArgumentClass) Alloc() CaptureMTLFunctionPrivateArgument {
	rv := objc.SendIfResponds[CaptureMTLFunctionPrivateArgument](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLFunctionPrivateArgument.GetBaseObject]
//   - [CaptureMTLFunctionPrivateArgument.Name]
//   - [CaptureMTLFunctionPrivateArgument.OriginalObject]
//   - [CaptureMTLFunctionPrivateArgument.Qualifier]
//   - [CaptureMTLFunctionPrivateArgument.StreamReference]
//   - [CaptureMTLFunctionPrivateArgument.Touch]
//   - [CaptureMTLFunctionPrivateArgument.TraceContext]
//   - [CaptureMTLFunctionPrivateArgument.TraceStream]
//   - [CaptureMTLFunctionPrivateArgument.TypeName]
//   - [CaptureMTLFunctionPrivateArgument.InitWithBaseObjectCaptureContext]
type CaptureMTLFunctionPrivateArgument struct {
	objectivec.Object
}

// CaptureMTLFunctionPrivateArgumentFromID constructs a [CaptureMTLFunctionPrivateArgument] from an objc.ID.
func CaptureMTLFunctionPrivateArgumentFromID(id objc.ID) CaptureMTLFunctionPrivateArgument {
	return CaptureMTLFunctionPrivateArgument{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLFunctionPrivateArgument implements ICaptureMTLFunctionPrivateArgument.
var _ ICaptureMTLFunctionPrivateArgument = CaptureMTLFunctionPrivateArgument{}

// An interface definition for the [CaptureMTLFunctionPrivateArgument] class.
//
// # Methods
//
//   - [ICaptureMTLFunctionPrivateArgument.GetBaseObject]
//   - [ICaptureMTLFunctionPrivateArgument.Name]
//   - [ICaptureMTLFunctionPrivateArgument.OriginalObject]
//   - [ICaptureMTLFunctionPrivateArgument.Qualifier]
//   - [ICaptureMTLFunctionPrivateArgument.StreamReference]
//   - [ICaptureMTLFunctionPrivateArgument.Touch]
//   - [ICaptureMTLFunctionPrivateArgument.TraceContext]
//   - [ICaptureMTLFunctionPrivateArgument.TraceStream]
//   - [ICaptureMTLFunctionPrivateArgument.TypeName]
//   - [ICaptureMTLFunctionPrivateArgument.InitWithBaseObjectCaptureContext]
type ICaptureMTLFunctionPrivateArgument interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Name() string
	OriginalObject() objectivec.IObject
	Qualifier() string
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	TypeName() string
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLFunctionPrivateArgument
}

// Init initializes the instance.
func (c CaptureMTLFunctionPrivateArgument) Init() CaptureMTLFunctionPrivateArgument {
	rv := objc.SendIfResponds[CaptureMTLFunctionPrivateArgument](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLFunctionPrivateArgument) Autorelease() CaptureMTLFunctionPrivateArgument {
	rv := objc.SendIfResponds[CaptureMTLFunctionPrivateArgument](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLFunctionPrivateArgument creates a new CaptureMTLFunctionPrivateArgument instance.
func NewCaptureMTLFunctionPrivateArgument() CaptureMTLFunctionPrivateArgument {
	class := getCaptureMTLFunctionPrivateArgumentClass()
	rv := objc.SendIfResponds[CaptureMTLFunctionPrivateArgument](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLFunctionPrivateArgumentWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLFunctionPrivateArgument {
	instance := getCaptureMTLFunctionPrivateArgumentClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFunctionPrivateArgument{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLFunctionPrivateArgumentFromID(rv)
}

func (c CaptureMTLFunctionPrivateArgument) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunctionPrivateArgument) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLFunctionPrivateArgument) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLFunctionPrivateArgument {
	rv := objc.SendIfResponds[CaptureMTLFunctionPrivateArgument](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLFunctionPrivateArgument) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLFunctionPrivateArgument) Name() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunctionPrivateArgument) Qualifier() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("qualifier"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunctionPrivateArgument) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLFunctionPrivateArgument) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLFunctionPrivateArgument) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLFunctionPrivateArgument) TypeName() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("typeName"))
	return foundation.NSStringFromID(rv).String()
}
