// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerValue] class.
var (
	_GanacheTensorViewerValueClass     GanacheTensorViewerValueClass
	_GanacheTensorViewerValueClassOnce sync.Once
)

func getGanacheTensorViewerValueClass() GanacheTensorViewerValueClass {
	_GanacheTensorViewerValueClassOnce.Do(func() {
		_GanacheTensorViewerValueClass = GanacheTensorViewerValueClass{class: objc.GetClass("_TtC19GanacheTensorViewer24GanacheTensorViewerValue")}
	})
	return _GanacheTensorViewerValueClass
}

// GetGanacheTensorViewerValueClass returns the class object for _TtC19GanacheTensorViewer24GanacheTensorViewerValue.
func GetGanacheTensorViewerValueClass() GanacheTensorViewerValueClass {
	return getGanacheTensorViewerValueClass()
}

type GanacheTensorViewerValueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerValueClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerValueClass) Alloc() GanacheTensorViewerValue {
	rv := objc.SendIfResponds[GanacheTensorViewerValue](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheTensorViewerValue.AsyncValueWithCompletion]
//   - [GanacheTensorViewerValue.Number]
//   - [GanacheTensorViewerValue.SetNumber]
//   - [GanacheTensorViewerValue.Imaginary]
//   - [GanacheTensorViewerValue.SetImaginary]
//   - [GanacheTensorViewerValue.Tooltip]
//   - [GanacheTensorViewerValue.SetTooltip]
type GanacheTensorViewerValue struct {
	objectivec.Object
}

// GanacheTensorViewerValueFromID constructs a [GanacheTensorViewerValue] from an objc.ID.
func GanacheTensorViewerValueFromID(id objc.ID) GanacheTensorViewerValue {
	return GanacheTensorViewerValue{objectivec.Object{ID: id}}
}

// NOTE: GanacheTensorViewerValue struct embeds objectivec.Object (parent type unavailable) but
// IGanacheTensorViewerValue embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheTensorViewerValue] class.
//
// # Methods
//
//   - [IGanacheTensorViewerValue.AsyncValueWithCompletion]
//   - [IGanacheTensorViewerValue.Number]
//   - [IGanacheTensorViewerValue.SetNumber]
//   - [IGanacheTensorViewerValue.Imaginary]
//   - [IGanacheTensorViewerValue.SetImaginary]
//   - [IGanacheTensorViewerValue.Tooltip]
//   - [IGanacheTensorViewerValue.SetTooltip]
type IGanacheTensorViewerValue interface {
	objectivec.IObject

	// Topic: Methods

	AsyncValueWithCompletion(completion unsafe.Pointer)
	Number() foundation.NSNumber
	SetNumber(value foundation.NSNumber)
	Imaginary() foundation.NSNumber
	SetImaginary(value foundation.NSNumber)
	Tooltip() string
	SetTooltip(value string)
}

// Init initializes the instance.
func (g GanacheTensorViewerValue) Init() GanacheTensorViewerValue {
	rv := objc.SendIfResponds[GanacheTensorViewerValue](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerValue) Autorelease() GanacheTensorViewerValue {
	rv := objc.SendIfResponds[GanacheTensorViewerValue](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorViewerValue creates a new GanacheTensorViewerValue instance.
func NewGanacheTensorViewerValue() GanacheTensorViewerValue {
	class := getGanacheTensorViewerValueClass()
	rv := objc.SendIfResponds[GanacheTensorViewerValue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GanacheTensorViewerValue) AsyncValueWithCompletion(completion unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("asyncValueWithCompletion:"), completion)
}

func (g GanacheTensorViewerValue) Number() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("number"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GanacheTensorViewerValue) SetNumber(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNumber:"), value)
}
func (g GanacheTensorViewerValue) Imaginary() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("imaginary"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GanacheTensorViewerValue) SetImaginary(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setImaginary:"), value)
}
func (g GanacheTensorViewerValue) Tooltip() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tooltip"))
	return foundation.NSStringFromID(rv).String()
}
func (g GanacheTensorViewerValue) SetTooltip(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTooltip:"), objc.String(value))
}
