// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryDeviceObject] class.
var (
	_GTTelemetryDeviceObjectClass     GTTelemetryDeviceObjectClass
	_GTTelemetryDeviceObjectClassOnce sync.Once
)

func getGTTelemetryDeviceObjectClass() GTTelemetryDeviceObjectClass {
	_GTTelemetryDeviceObjectClassOnce.Do(func() {
		_GTTelemetryDeviceObjectClass = GTTelemetryDeviceObjectClass{class: objc.GetClass("GTTelemetryDeviceObject")}
	})
	return _GTTelemetryDeviceObjectClass
}

// GetGTTelemetryDeviceObjectClass returns the class object for GTTelemetryDeviceObject.
func GetGTTelemetryDeviceObjectClass() GTTelemetryDeviceObjectClass {
	return getGTTelemetryDeviceObjectClass()
}

type GTTelemetryDeviceObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryDeviceObjectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryDeviceObjectClass) Alloc() GTTelemetryDeviceObject {
	rv := objc.SendIfResponds[GTTelemetryDeviceObject](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryDeviceObject.Commits]
//   - [GTTelemetryDeviceObject.SetCommits]
//   - [GTTelemetryDeviceObject.EncodeWithCoder]
//   - [GTTelemetryDeviceObject.GpuTime]
//   - [GTTelemetryDeviceObject.SetGpuTime]
//   - [GTTelemetryDeviceObject.StreamRef]
//   - [GTTelemetryDeviceObject.SetStreamRef]
//   - [GTTelemetryDeviceObject.InitWithCoder]
type GTTelemetryDeviceObject struct {
	objectivec.Object
}

// GTTelemetryDeviceObjectFromID constructs a [GTTelemetryDeviceObject] from an objc.ID.
func GTTelemetryDeviceObjectFromID(id objc.ID) GTTelemetryDeviceObject {
	return GTTelemetryDeviceObject{objectivec.Object{ID: id}}
}

// Ensure GTTelemetryDeviceObject implements IGTTelemetryDeviceObject.
var _ IGTTelemetryDeviceObject = GTTelemetryDeviceObject{}

// An interface definition for the [GTTelemetryDeviceObject] class.
//
// # Methods
//
//   - [IGTTelemetryDeviceObject.Commits]
//   - [IGTTelemetryDeviceObject.SetCommits]
//   - [IGTTelemetryDeviceObject.EncodeWithCoder]
//   - [IGTTelemetryDeviceObject.GpuTime]
//   - [IGTTelemetryDeviceObject.SetGpuTime]
//   - [IGTTelemetryDeviceObject.StreamRef]
//   - [IGTTelemetryDeviceObject.SetStreamRef]
//   - [IGTTelemetryDeviceObject.InitWithCoder]
type IGTTelemetryDeviceObject interface {
	objectivec.IObject

	// Topic: Methods

	Commits() uint64
	SetCommits(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	GpuTime() IGTTelemetryRecordObject
	SetGpuTime(value IGTTelemetryRecordObject)
	StreamRef() uint64
	SetStreamRef(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTTelemetryDeviceObject
}

// Init initializes the instance.
func (g GTTelemetryDeviceObject) Init() GTTelemetryDeviceObject {
	rv := objc.SendIfResponds[GTTelemetryDeviceObject](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryDeviceObject) Autorelease() GTTelemetryDeviceObject {
	rv := objc.SendIfResponds[GTTelemetryDeviceObject](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryDeviceObject creates a new GTTelemetryDeviceObject instance.
func NewGTTelemetryDeviceObject() GTTelemetryDeviceObject {
	class := getGTTelemetryDeviceObjectClass()
	rv := objc.SendIfResponds[GTTelemetryDeviceObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryDeviceObjectWithCoder(coder objectivec.IObject) GTTelemetryDeviceObject {
	instance := getGTTelemetryDeviceObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryDeviceObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryDeviceObjectFromID(rv)
}

func (g GTTelemetryDeviceObject) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTTelemetryDeviceObject) InitWithCoder(coder foundation.INSCoder) GTTelemetryDeviceObject {
	rv := objc.SendIfResponds[GTTelemetryDeviceObject](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTTelemetryDeviceObjectClass GTTelemetryDeviceObjectClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTTelemetryDeviceObjectClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTTelemetryDeviceObject) Commits() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("commits"))
	return rv
}
func (g GTTelemetryDeviceObject) SetCommits(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCommits:"), value)
}
func (g GTTelemetryDeviceObject) GpuTime() IGTTelemetryRecordObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("gpuTime"))
	return GTTelemetryRecordObjectFromID(objc.ID(rv))
}
func (g GTTelemetryDeviceObject) SetGpuTime(value IGTTelemetryRecordObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGpuTime:"), value)
}
func (g GTTelemetryDeviceObject) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTTelemetryDeviceObject) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
