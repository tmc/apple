// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryRecordObject] class.
var (
	_GTTelemetryRecordObjectClass     GTTelemetryRecordObjectClass
	_GTTelemetryRecordObjectClassOnce sync.Once
)

func getGTTelemetryRecordObjectClass() GTTelemetryRecordObjectClass {
	_GTTelemetryRecordObjectClassOnce.Do(func() {
		_GTTelemetryRecordObjectClass = GTTelemetryRecordObjectClass{class: objc.GetClass("GTTelemetryRecordObject")}
	})
	return _GTTelemetryRecordObjectClass
}

// GetGTTelemetryRecordObjectClass returns the class object for GTTelemetryRecordObject.
func GetGTTelemetryRecordObjectClass() GTTelemetryRecordObjectClass {
	return getGTTelemetryRecordObjectClass()
}

type GTTelemetryRecordObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryRecordObjectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryRecordObjectClass) Alloc() GTTelemetryRecordObject {
	rv := objc.SendIfResponds[GTTelemetryRecordObject](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryRecordObject.EncodeWithCoder]
//   - [GTTelemetryRecordObject.InitWithCoder]
//   - [GTTelemetryRecordObject.Min]
//   - [GTTelemetryRecordObject.SetMin]
//   - [GTTelemetryRecordObject.Max]
//   - [GTTelemetryRecordObject.SetMax]
//   - [GTTelemetryRecordObject.Average]
//   - [GTTelemetryRecordObject.SetAverage]
type GTTelemetryRecordObject struct {
	objectivec.Object
}

// GTTelemetryRecordObjectFromID constructs a [GTTelemetryRecordObject] from an objc.ID.
func GTTelemetryRecordObjectFromID(id objc.ID) GTTelemetryRecordObject {
	return GTTelemetryRecordObject{objectivec.Object{ID: id}}
}

// Ensure GTTelemetryRecordObject implements IGTTelemetryRecordObject.
var _ IGTTelemetryRecordObject = GTTelemetryRecordObject{}

// An interface definition for the [GTTelemetryRecordObject] class.
//
// # Methods
//
//   - [IGTTelemetryRecordObject.EncodeWithCoder]
//   - [IGTTelemetryRecordObject.InitWithCoder]
//   - [IGTTelemetryRecordObject.Min]
//   - [IGTTelemetryRecordObject.SetMin]
//   - [IGTTelemetryRecordObject.Max]
//   - [IGTTelemetryRecordObject.SetMax]
//   - [IGTTelemetryRecordObject.Average]
//   - [IGTTelemetryRecordObject.SetAverage]
type IGTTelemetryRecordObject interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) GTTelemetryRecordObject
	Min() float32
	SetMin(value float32)
	Max() float32
	SetMax(value float32)
	Average() float32
	SetAverage(value float32)
}

// Init initializes the instance.
func (g GTTelemetryRecordObject) Init() GTTelemetryRecordObject {
	rv := objc.SendIfResponds[GTTelemetryRecordObject](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryRecordObject) Autorelease() GTTelemetryRecordObject {
	rv := objc.SendIfResponds[GTTelemetryRecordObject](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryRecordObject creates a new GTTelemetryRecordObject instance.
func NewGTTelemetryRecordObject() GTTelemetryRecordObject {
	class := getGTTelemetryRecordObjectClass()
	rv := objc.SendIfResponds[GTTelemetryRecordObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryRecordObjectWithCoder(coder objectivec.IObject) GTTelemetryRecordObject {
	instance := getGTTelemetryRecordObjectClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryRecordObjectFromID(rv)
}

func (g GTTelemetryRecordObject) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTTelemetryRecordObject) InitWithCoder(coder foundation.INSCoder) GTTelemetryRecordObject {
	rv := objc.SendIfResponds[GTTelemetryRecordObject](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTTelemetryRecordObjectClass GTTelemetryRecordObjectClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTTelemetryRecordObjectClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTTelemetryRecordObject) Min() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("min"))
	return rv
}
func (g GTTelemetryRecordObject) SetMin(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMin:"), value)
}
func (g GTTelemetryRecordObject) Max() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("max"))
	return rv
}
func (g GTTelemetryRecordObject) SetMax(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMax:"), value)
}
func (g GTTelemetryRecordObject) Average() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("average"))
	return rv
}
func (g GTTelemetryRecordObject) SetAverage(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAverage:"), value)
}
