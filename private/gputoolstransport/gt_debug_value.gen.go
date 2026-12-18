// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugValue] class.
var (
	_GTDebugValueClass     GTDebugValueClass
	_GTDebugValueClassOnce sync.Once
)

func getGTDebugValueClass() GTDebugValueClass {
	_GTDebugValueClassOnce.Do(func() {
		_GTDebugValueClass = GTDebugValueClass{class: objc.GetClass("GTDebugValue")}
	})
	return _GTDebugValueClass
}

// GetGTDebugValueClass returns the class object for GTDebugValue.
func GetGTDebugValueClass() GTDebugValueClass {
	return getGTDebugValueClass()
}

type GTDebugValueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugValueClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugValueClass) Alloc() GTDebugValue {
	rv := objc.SendIfResponds[GTDebugValue](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugValue.EncodeWithCoder]
//   - [GTDebugValue.Type]
//   - [GTDebugValue.SetType]
//   - [GTDebugValue.Value]
//   - [GTDebugValue.SetValue]
//   - [GTDebugValue.InitWithCoder]
type GTDebugValue struct {
	objectivec.Object
}

// GTDebugValueFromID constructs a [GTDebugValue] from an objc.ID.
func GTDebugValueFromID(id objc.ID) GTDebugValue {
	return GTDebugValue{objectivec.Object{ID: id}}
}

// Ensure GTDebugValue implements IGTDebugValue.
var _ IGTDebugValue = GTDebugValue{}

// An interface definition for the [GTDebugValue] class.
//
// # Methods
//
//   - [IGTDebugValue.EncodeWithCoder]
//   - [IGTDebugValue.Type]
//   - [IGTDebugValue.SetType]
//   - [IGTDebugValue.Value]
//   - [IGTDebugValue.SetValue]
//   - [IGTDebugValue.InitWithCoder]
type IGTDebugValue interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Type() int32
	SetType(value int32)
	Value() objectivec.IObject
	SetValue(value objectivec.IObject)
	InitWithCoder(coder foundation.INSCoder) GTDebugValue
}

// Init initializes the instance.
func (g GTDebugValue) Init() GTDebugValue {
	rv := objc.SendIfResponds[GTDebugValue](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugValue) Autorelease() GTDebugValue {
	rv := objc.SendIfResponds[GTDebugValue](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugValue creates a new GTDebugValue instance.
func NewGTDebugValue() GTDebugValue {
	class := getGTDebugValueClass()
	rv := objc.SendIfResponds[GTDebugValue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugValueWithCoder(coder objectivec.IObject) GTDebugValue {
	instance := getGTDebugValueClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugValue{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugValueFromID(rv)
}

func (g GTDebugValue) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugValue) InitWithCoder(coder foundation.INSCoder) GTDebugValue {
	rv := objc.SendIfResponds[GTDebugValue](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugValueClass GTDebugValueClass) Bytes(bytes uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugValueClass.class), objc.Sel("bytes:"), bytes)
	return objectivec.Object{ID: rv}
}
func (_GTDebugValueClass GTDebugValueClass) Count(count uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugValueClass.class), objc.Sel("count:"), count)
	return objectivec.Object{ID: rv}
}
func (_GTDebugValueClass GTDebugValueClass) Duration(duration uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugValueClass.class), objc.Sel("duration:"), duration)
	return objectivec.Object{ID: rv}
}
func (_GTDebugValueClass GTDebugValueClass) Integer(integer int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugValueClass.class), objc.Sel("integer:"), integer)
	return objectivec.Object{ID: rv}
}
func (_GTDebugValueClass GTDebugValueClass) None() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugValueClass.class), objc.Sel("none"))
	return objectivec.Object{ID: rv}
}
func (_GTDebugValueClass GTDebugValueClass) Percentage(percentage float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugValueClass.class), objc.Sel("percentage:"), percentage)
	return objectivec.Object{ID: rv}
}
func (_GTDebugValueClass GTDebugValueClass) String(string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugValueClass.class), objc.Sel("string:"), string_)
	return objectivec.Object{ID: rv}
}
func (_GTDebugValueClass GTDebugValueClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugValueClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugValue) Type() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("type"))
	return rv
}
func (g GTDebugValue) SetType(value int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setType:"), value)
}
func (g GTDebugValue) Value() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("value"))
	return objectivec.Object{ID: rv}
}
func (g GTDebugValue) SetValue(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setValue:"), value)
}
