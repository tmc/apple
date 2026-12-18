// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryLayerObject] class.
var (
	_GTTelemetryLayerObjectClass     GTTelemetryLayerObjectClass
	_GTTelemetryLayerObjectClassOnce sync.Once
)

func getGTTelemetryLayerObjectClass() GTTelemetryLayerObjectClass {
	_GTTelemetryLayerObjectClassOnce.Do(func() {
		_GTTelemetryLayerObjectClass = GTTelemetryLayerObjectClass{class: objc.GetClass("GTTelemetryLayerObject")}
	})
	return _GTTelemetryLayerObjectClass
}

// GetGTTelemetryLayerObjectClass returns the class object for GTTelemetryLayerObject.
func GetGTTelemetryLayerObjectClass() GTTelemetryLayerObjectClass {
	return getGTTelemetryLayerObjectClass()
}

type GTTelemetryLayerObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryLayerObjectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryLayerObjectClass) Alloc() GTTelemetryLayerObject {
	rv := objc.SendIfResponds[GTTelemetryLayerObject](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryLayerObject.EncodeWithCoder]
//   - [GTTelemetryLayerObject.Fps]
//   - [GTTelemetryLayerObject.SetFps]
//   - [GTTelemetryLayerObject.Frames]
//   - [GTTelemetryLayerObject.SetFrames]
//   - [GTTelemetryLayerObject.StreamRef]
//   - [GTTelemetryLayerObject.SetStreamRef]
//   - [GTTelemetryLayerObject.InitWithCoder]
type GTTelemetryLayerObject struct {
	objectivec.Object
}

// GTTelemetryLayerObjectFromID constructs a [GTTelemetryLayerObject] from an objc.ID.
func GTTelemetryLayerObjectFromID(id objc.ID) GTTelemetryLayerObject {
	return GTTelemetryLayerObject{objectivec.Object{ID: id}}
}

// Ensure GTTelemetryLayerObject implements IGTTelemetryLayerObject.
var _ IGTTelemetryLayerObject = GTTelemetryLayerObject{}

// An interface definition for the [GTTelemetryLayerObject] class.
//
// # Methods
//
//   - [IGTTelemetryLayerObject.EncodeWithCoder]
//   - [IGTTelemetryLayerObject.Fps]
//   - [IGTTelemetryLayerObject.SetFps]
//   - [IGTTelemetryLayerObject.Frames]
//   - [IGTTelemetryLayerObject.SetFrames]
//   - [IGTTelemetryLayerObject.StreamRef]
//   - [IGTTelemetryLayerObject.SetStreamRef]
//   - [IGTTelemetryLayerObject.InitWithCoder]
type IGTTelemetryLayerObject interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Fps() IGTTelemetryRecordObject
	SetFps(value IGTTelemetryRecordObject)
	Frames() uint64
	SetFrames(value uint64)
	StreamRef() uint64
	SetStreamRef(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTTelemetryLayerObject
}

// Init initializes the instance.
func (g GTTelemetryLayerObject) Init() GTTelemetryLayerObject {
	rv := objc.SendIfResponds[GTTelemetryLayerObject](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryLayerObject) Autorelease() GTTelemetryLayerObject {
	rv := objc.SendIfResponds[GTTelemetryLayerObject](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryLayerObject creates a new GTTelemetryLayerObject instance.
func NewGTTelemetryLayerObject() GTTelemetryLayerObject {
	class := getGTTelemetryLayerObjectClass()
	rv := objc.SendIfResponds[GTTelemetryLayerObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryLayerObjectWithCoder(coder objectivec.IObject) GTTelemetryLayerObject {
	instance := getGTTelemetryLayerObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryLayerObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryLayerObjectFromID(rv)
}

func (g GTTelemetryLayerObject) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTTelemetryLayerObject) InitWithCoder(coder foundation.INSCoder) GTTelemetryLayerObject {
	rv := objc.SendIfResponds[GTTelemetryLayerObject](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTTelemetryLayerObjectClass GTTelemetryLayerObjectClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTTelemetryLayerObjectClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTTelemetryLayerObject) Fps() IGTTelemetryRecordObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fps"))
	return GTTelemetryRecordObjectFromID(objc.ID(rv))
}
func (g GTTelemetryLayerObject) SetFps(value IGTTelemetryRecordObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFps:"), value)
}
func (g GTTelemetryLayerObject) Frames() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("frames"))
	return rv
}
func (g GTTelemetryLayerObject) SetFrames(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFrames:"), value)
}
func (g GTTelemetryLayerObject) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTTelemetryLayerObject) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
