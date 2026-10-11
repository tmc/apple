// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [EmptyValueNumber] class.
var (
	_EmptyValueNumberClass     EmptyValueNumberClass
	_EmptyValueNumberClassOnce sync.Once
)

func getEmptyValueNumberClass() EmptyValueNumberClass {
	_EmptyValueNumberClassOnce.Do(func() {
		_EmptyValueNumberClass = EmptyValueNumberClass{class: objc.GetClass("_TtCC19GanacheBufferViewer42GanacheBufferViewerTableColumnElementField16EmptyValueNumber")}
	})
	return _EmptyValueNumberClass
}

// GetEmptyValueNumberClass returns the class object for _TtCC19GanacheBufferViewer42GanacheBufferViewerTableColumnElementField16EmptyValueNumber.
func GetEmptyValueNumberClass() EmptyValueNumberClass {
	return getEmptyValueNumberClass()
}

type EmptyValueNumberClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec EmptyValueNumberClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec EmptyValueNumberClass) Alloc() EmptyValueNumber {
	rv := objc.SendIfResponds[EmptyValueNumber](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [EmptyValueNumber.Number]
//   - [EmptyValueNumber.SetNumber]
//   - [EmptyValueNumber.Imaginary]
//   - [EmptyValueNumber.SetImaginary]
//   - [EmptyValueNumber.Tooltip]
//   - [EmptyValueNumber.SetTooltip]
type EmptyValueNumber struct {
	objectivec.Object
}

// EmptyValueNumberFromID constructs a [EmptyValueNumber] from an objc.ID.
func EmptyValueNumberFromID(id objc.ID) EmptyValueNumber {
	return EmptyValueNumber{objectivec.Object{ID: id}}
}

// NOTE: EmptyValueNumber struct embeds objectivec.Object (parent type unavailable) but
// IEmptyValueNumber embeds the parent interface; skip compile-time assertion.

// An interface definition for the [EmptyValueNumber] class.
//
// # Methods
//
//   - [IEmptyValueNumber.Number]
//   - [IEmptyValueNumber.SetNumber]
//   - [IEmptyValueNumber.Imaginary]
//   - [IEmptyValueNumber.SetImaginary]
//   - [IEmptyValueNumber.Tooltip]
//   - [IEmptyValueNumber.SetTooltip]
type IEmptyValueNumber interface {
	objectivec.IObject

	// Topic: Methods

	Number() foundation.NSNumber
	SetNumber(value foundation.NSNumber)
	Imaginary() foundation.NSNumber
	SetImaginary(value foundation.NSNumber)
	Tooltip() string
	SetTooltip(value string)
}

// Init initializes the instance.
func (e EmptyValueNumber) Init() EmptyValueNumber {
	rv := objc.SendIfResponds[EmptyValueNumber](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e EmptyValueNumber) Autorelease() EmptyValueNumber {
	rv := objc.SendIfResponds[EmptyValueNumber](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewEmptyValueNumber creates a new EmptyValueNumber instance.
func NewEmptyValueNumber() EmptyValueNumber {
	class := getEmptyValueNumberClass()
	rv := objc.SendIfResponds[EmptyValueNumber](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (e EmptyValueNumber) Number() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("number"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (e EmptyValueNumber) SetNumber(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setNumber:"), value)
}
func (e EmptyValueNumber) Imaginary() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("imaginary"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (e EmptyValueNumber) SetImaginary(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setImaginary:"), value)
}
func (e EmptyValueNumber) Tooltip() string {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("tooltip"))
	return foundation.NSStringFromID(rv).String()
}
func (e EmptyValueNumber) SetTooltip(value string) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setTooltip:"), objc.String(value))
}
