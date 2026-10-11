// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryQueueObject] class.
var (
	_GTTelemetryQueueObjectClass     GTTelemetryQueueObjectClass
	_GTTelemetryQueueObjectClassOnce sync.Once
)

func getGTTelemetryQueueObjectClass() GTTelemetryQueueObjectClass {
	_GTTelemetryQueueObjectClassOnce.Do(func() {
		_GTTelemetryQueueObjectClass = GTTelemetryQueueObjectClass{class: objc.GetClass("GTTelemetryQueueObject")}
	})
	return _GTTelemetryQueueObjectClass
}

// GetGTTelemetryQueueObjectClass returns the class object for GTTelemetryQueueObject.
func GetGTTelemetryQueueObjectClass() GTTelemetryQueueObjectClass {
	return getGTTelemetryQueueObjectClass()
}

type GTTelemetryQueueObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryQueueObjectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryQueueObjectClass) Alloc() GTTelemetryQueueObject {
	rv := objc.SendIfResponds[GTTelemetryQueueObject](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryQueueObject.EncodeWithCoder]
//   - [GTTelemetryQueueObject.InitWithCoder]
//   - [GTTelemetryQueueObject.StreamRef]
//   - [GTTelemetryQueueObject.SetStreamRef]
//   - [GTTelemetryQueueObject.Commits]
//   - [GTTelemetryQueueObject.SetCommits]
//   - [GTTelemetryQueueObject.GpuTime]
//   - [GTTelemetryQueueObject.SetGpuTime]
type GTTelemetryQueueObject struct {
	objectivec.Object
}

// GTTelemetryQueueObjectFromID constructs a [GTTelemetryQueueObject] from an objc.ID.
func GTTelemetryQueueObjectFromID(id objc.ID) GTTelemetryQueueObject {
	return GTTelemetryQueueObject{objectivec.Object{ID: id}}
}

// Ensure GTTelemetryQueueObject implements IGTTelemetryQueueObject.
var _ IGTTelemetryQueueObject = GTTelemetryQueueObject{}

// An interface definition for the [GTTelemetryQueueObject] class.
//
// # Methods
//
//   - [IGTTelemetryQueueObject.EncodeWithCoder]
//   - [IGTTelemetryQueueObject.InitWithCoder]
//   - [IGTTelemetryQueueObject.StreamRef]
//   - [IGTTelemetryQueueObject.SetStreamRef]
//   - [IGTTelemetryQueueObject.Commits]
//   - [IGTTelemetryQueueObject.SetCommits]
//   - [IGTTelemetryQueueObject.GpuTime]
//   - [IGTTelemetryQueueObject.SetGpuTime]
type IGTTelemetryQueueObject interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) GTTelemetryQueueObject
	StreamRef() uint64
	SetStreamRef(value uint64)
	Commits() uint64
	SetCommits(value uint64)
	GpuTime() IGTTelemetryRecordObject
	SetGpuTime(value IGTTelemetryRecordObject)
}

// Init initializes the instance.
func (g GTTelemetryQueueObject) Init() GTTelemetryQueueObject {
	rv := objc.SendIfResponds[GTTelemetryQueueObject](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryQueueObject) Autorelease() GTTelemetryQueueObject {
	rv := objc.SendIfResponds[GTTelemetryQueueObject](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryQueueObject creates a new GTTelemetryQueueObject instance.
func NewGTTelemetryQueueObject() GTTelemetryQueueObject {
	class := getGTTelemetryQueueObjectClass()
	rv := objc.SendIfResponds[GTTelemetryQueueObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryQueueObjectWithCoder(coder objectivec.IObject) GTTelemetryQueueObject {
	instance := getGTTelemetryQueueObjectClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryQueueObjectFromID(rv)
}

func (g GTTelemetryQueueObject) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTTelemetryQueueObject) InitWithCoder(coder foundation.INSCoder) GTTelemetryQueueObject {
	rv := objc.SendIfResponds[GTTelemetryQueueObject](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTTelemetryQueueObjectClass GTTelemetryQueueObjectClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTTelemetryQueueObjectClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTTelemetryQueueObject) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTTelemetryQueueObject) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
func (g GTTelemetryQueueObject) Commits() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("commits"))
	return rv
}
func (g GTTelemetryQueueObject) SetCommits(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCommits:"), value)
}
func (g GTTelemetryQueueObject) GpuTime() IGTTelemetryRecordObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("gpuTime"))
	return GTTelemetryRecordObjectFromID(objc.ID(rv))
}
func (g GTTelemetryQueueObject) SetGpuTime(value IGTTelemetryRecordObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGpuTime:"), value)
}
