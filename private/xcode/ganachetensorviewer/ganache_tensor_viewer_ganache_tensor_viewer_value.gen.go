// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerGanacheTensorViewerValue] class.
var (
	_GanacheTensorViewerGanacheTensorViewerValueClass     GanacheTensorViewerGanacheTensorViewerValueClass
	_GanacheTensorViewerGanacheTensorViewerValueClassOnce sync.Once
)

func getGanacheTensorViewerGanacheTensorViewerValueClass() GanacheTensorViewerGanacheTensorViewerValueClass {
	_GanacheTensorViewerGanacheTensorViewerValueClassOnce.Do(func() {
		_GanacheTensorViewerGanacheTensorViewerValueClass = GanacheTensorViewerGanacheTensorViewerValueClass{class: objc.GetClass("GanacheTensorViewer.GanacheTensorViewerValue")}
	})
	return _GanacheTensorViewerGanacheTensorViewerValueClass
}

// GetGanacheTensorViewerGanacheTensorViewerValueClass returns the class object for GanacheTensorViewer.GanacheTensorViewerValue.
func GetGanacheTensorViewerGanacheTensorViewerValueClass() GanacheTensorViewerGanacheTensorViewerValueClass {
	return getGanacheTensorViewerGanacheTensorViewerValueClass()
}

type GanacheTensorViewerGanacheTensorViewerValueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerGanacheTensorViewerValueClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerGanacheTensorViewerValueClass) Alloc() GanacheTensorViewerGanacheTensorViewerValue {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerValue](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheTensorViewerGanacheTensorViewerValue.AsyncValueWithCompletion]
//   - [GanacheTensorViewerGanacheTensorViewerValue.Imaginary]
//   - [GanacheTensorViewerGanacheTensorViewerValue.SetImaginary]
//   - [GanacheTensorViewerGanacheTensorViewerValue.Number]
//   - [GanacheTensorViewerGanacheTensorViewerValue.SetNumber]
//   - [GanacheTensorViewerGanacheTensorViewerValue.Tooltip]
//   - [GanacheTensorViewerGanacheTensorViewerValue.SetTooltip]
type GanacheTensorViewerGanacheTensorViewerValue struct {
	objectivec.Object
}

// GanacheTensorViewerGanacheTensorViewerValueFromID constructs a [GanacheTensorViewerGanacheTensorViewerValue] from an objc.ID.
func GanacheTensorViewerGanacheTensorViewerValueFromID(id objc.ID) GanacheTensorViewerGanacheTensorViewerValue {
	return GanacheTensorViewerGanacheTensorViewerValue{objectivec.Object{ID: id}}
}

// Ensure GanacheTensorViewerGanacheTensorViewerValue implements IGanacheTensorViewerGanacheTensorViewerValue.
var _ IGanacheTensorViewerGanacheTensorViewerValue = GanacheTensorViewerGanacheTensorViewerValue{}

// An interface definition for the [GanacheTensorViewerGanacheTensorViewerValue] class.
//
// # Methods
//
//   - [IGanacheTensorViewerGanacheTensorViewerValue.AsyncValueWithCompletion]
//   - [IGanacheTensorViewerGanacheTensorViewerValue.Imaginary]
//   - [IGanacheTensorViewerGanacheTensorViewerValue.SetImaginary]
//   - [IGanacheTensorViewerGanacheTensorViewerValue.Number]
//   - [IGanacheTensorViewerGanacheTensorViewerValue.SetNumber]
//   - [IGanacheTensorViewerGanacheTensorViewerValue.Tooltip]
//   - [IGanacheTensorViewerGanacheTensorViewerValue.SetTooltip]
type IGanacheTensorViewerGanacheTensorViewerValue interface {
	objectivec.IObject

	// Topic: Methods

	AsyncValueWithCompletion(completion VoidHandler)
	Imaginary() foundation.NSNumber
	SetImaginary(value foundation.NSNumber)
	Number() foundation.NSNumber
	SetNumber(value foundation.NSNumber)
	Tooltip() string
	SetTooltip(value string)
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerGanacheTensorViewerValue) Autorelease() GanacheTensorViewerGanacheTensorViewerValue {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerValue](g.ID, objc.Sel("autorelease"))
	return rv
}

func (g GanacheTensorViewerGanacheTensorViewerValue) AsyncValueWithCompletion(completion VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(completion)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("asyncValueWithCompletion:"), _block0)
}

func (g GanacheTensorViewerGanacheTensorViewerValue) Imaginary() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("imaginary"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GanacheTensorViewerGanacheTensorViewerValue) SetImaginary(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setImaginary:"), value)
}
func (g GanacheTensorViewerGanacheTensorViewerValue) Number() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("number"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GanacheTensorViewerGanacheTensorViewerValue) SetNumber(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNumber:"), value)
}
func (g GanacheTensorViewerGanacheTensorViewerValue) Tooltip() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tooltip"))
	return foundation.NSStringFromID(rv).String()
}
func (g GanacheTensorViewerGanacheTensorViewerValue) SetTooltip(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTooltip:"), objc.String(value))
}

// AsyncValue is a synchronous wrapper around [GanacheTensorViewerGanacheTensorViewerValue.AsyncValueWithCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (g GanacheTensorViewerGanacheTensorViewerValue) AsyncValue(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.AsyncValueWithCompletion(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
