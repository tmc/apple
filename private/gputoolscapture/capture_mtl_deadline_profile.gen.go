// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLDeadlineProfile] class.
var (
	_CaptureMTLDeadlineProfileClass     CaptureMTLDeadlineProfileClass
	_CaptureMTLDeadlineProfileClassOnce sync.Once
)

func getCaptureMTLDeadlineProfileClass() CaptureMTLDeadlineProfileClass {
	_CaptureMTLDeadlineProfileClassOnce.Do(func() {
		_CaptureMTLDeadlineProfileClass = CaptureMTLDeadlineProfileClass{class: objc.GetClass("CaptureMTLDeadlineProfile")}
	})
	return _CaptureMTLDeadlineProfileClass
}

// GetCaptureMTLDeadlineProfileClass returns the class object for CaptureMTLDeadlineProfile.
func GetCaptureMTLDeadlineProfileClass() CaptureMTLDeadlineProfileClass {
	return getCaptureMTLDeadlineProfileClass()
}

type CaptureMTLDeadlineProfileClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLDeadlineProfileClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLDeadlineProfileClass) Alloc() CaptureMTLDeadlineProfile {
	rv := objc.SendIfResponds[CaptureMTLDeadlineProfile](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLDeadlineProfile.GetBaseObject]
//   - [CaptureMTLDeadlineProfile.OriginalObject]
//   - [CaptureMTLDeadlineProfile.StreamReference]
//   - [CaptureMTLDeadlineProfile.Touch]
//   - [CaptureMTLDeadlineProfile.TraceContext]
//   - [CaptureMTLDeadlineProfile.TraceStream]
//   - [CaptureMTLDeadlineProfile.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLDeadlineProfile.DebugDescription]
//   - [CaptureMTLDeadlineProfile.Description]
//   - [CaptureMTLDeadlineProfile.Hash]
//   - [CaptureMTLDeadlineProfile.Superclass]
type CaptureMTLDeadlineProfile struct {
	objectivec.Object
}

// CaptureMTLDeadlineProfileFromID constructs a [CaptureMTLDeadlineProfile] from an objc.ID.
func CaptureMTLDeadlineProfileFromID(id objc.ID) CaptureMTLDeadlineProfile {
	return CaptureMTLDeadlineProfile{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLDeadlineProfile implements ICaptureMTLDeadlineProfile.
var _ ICaptureMTLDeadlineProfile = CaptureMTLDeadlineProfile{}

// An interface definition for the [CaptureMTLDeadlineProfile] class.
//
// # Methods
//
//   - [ICaptureMTLDeadlineProfile.GetBaseObject]
//   - [ICaptureMTLDeadlineProfile.OriginalObject]
//   - [ICaptureMTLDeadlineProfile.StreamReference]
//   - [ICaptureMTLDeadlineProfile.Touch]
//   - [ICaptureMTLDeadlineProfile.TraceContext]
//   - [ICaptureMTLDeadlineProfile.TraceStream]
//   - [ICaptureMTLDeadlineProfile.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLDeadlineProfile.DebugDescription]
//   - [ICaptureMTLDeadlineProfile.Description]
//   - [ICaptureMTLDeadlineProfile.Hash]
//   - [ICaptureMTLDeadlineProfile.Superclass]
type ICaptureMTLDeadlineProfile interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLDeadlineProfile
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLDeadlineProfile) Init() CaptureMTLDeadlineProfile {
	rv := objc.SendIfResponds[CaptureMTLDeadlineProfile](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLDeadlineProfile) Autorelease() CaptureMTLDeadlineProfile {
	rv := objc.SendIfResponds[CaptureMTLDeadlineProfile](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLDeadlineProfile creates a new CaptureMTLDeadlineProfile instance.
func NewCaptureMTLDeadlineProfile() CaptureMTLDeadlineProfile {
	class := getCaptureMTLDeadlineProfileClass()
	rv := objc.SendIfResponds[CaptureMTLDeadlineProfile](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLDeadlineProfileWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLDeadlineProfile {
	instance := getCaptureMTLDeadlineProfileClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLDeadlineProfile{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLDeadlineProfileFromID(rv)
}

func (c CaptureMTLDeadlineProfile) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDeadlineProfile) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLDeadlineProfile) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLDeadlineProfile {
	rv := objc.SendIfResponds[CaptureMTLDeadlineProfile](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLDeadlineProfile) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLDeadlineProfile) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDeadlineProfile) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDeadlineProfile) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLDeadlineProfile) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLDeadlineProfile) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLDeadlineProfile) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLDeadlineProfile) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
