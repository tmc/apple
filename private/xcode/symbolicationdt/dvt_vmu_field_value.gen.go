// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUFieldValue] class.
var (
	_DvtVMUFieldValueClass     DvtVMUFieldValueClass
	_DvtVMUFieldValueClassOnce sync.Once
)

func getDvtVMUFieldValueClass() DvtVMUFieldValueClass {
	_DvtVMUFieldValueClassOnce.Do(func() {
		_DvtVMUFieldValueClass = DvtVMUFieldValueClass{class: objc.GetClass("DVT_VMUFieldValue")}
	})
	return _DvtVMUFieldValueClass
}

// GetDvtVMUFieldValueClass returns the class object for DVT_VMUFieldValue.
func GetDvtVMUFieldValueClass() DvtVMUFieldValueClass {
	return getDvtVMUFieldValueClass()
}

type DvtVMUFieldValueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUFieldValueClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUFieldValueClass) Alloc() DvtVMUFieldValue {
	rv := objc.SendIfResponds[DvtVMUFieldValue](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUFieldValue.Field]
//   - [DvtVMUFieldValue.Value]
//   - [DvtVMUFieldValue.InitWithFieldValue]
type DvtVMUFieldValue struct {
	objectivec.Object
}

// DvtVMUFieldValueFromID constructs a [DvtVMUFieldValue] from an objc.ID.
func DvtVMUFieldValueFromID(id objc.ID) DvtVMUFieldValue {
	return DvtVMUFieldValue{objectivec.Object{ID: id}}
}

// DVT_VMUFieldValueFromID is an alias for [DvtVMUFieldValueFromID] for cross-framework compatibility.
func DVT_VMUFieldValueFromID(id objc.ID) DvtVMUFieldValue { return DvtVMUFieldValueFromID(id) }

// Ensure DvtVMUFieldValue implements IDvtVMUFieldValue.
var _ IDvtVMUFieldValue = DvtVMUFieldValue{}

// An interface definition for the [DvtVMUFieldValue] class.
//
// # Methods
//
//   - [IDvtVMUFieldValue.Field]
//   - [IDvtVMUFieldValue.Value]
//   - [IDvtVMUFieldValue.InitWithFieldValue]
type IDvtVMUFieldValue interface {
	objectivec.IObject

	// Topic: Methods

	Field() IDvtVMUFieldInfo
	Value() uint64
	InitWithFieldValue(field objectivec.IObject, value uint64) DvtVMUFieldValue
}

// Init initializes the instance.
func (d DvtVMUFieldValue) Init() DvtVMUFieldValue {
	rv := objc.SendIfResponds[DvtVMUFieldValue](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUFieldValue) Autorelease() DvtVMUFieldValue {
	rv := objc.SendIfResponds[DvtVMUFieldValue](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUFieldValue creates a new DvtVMUFieldValue instance.
func NewDvtVMUFieldValue() DvtVMUFieldValue {
	class := getDvtVMUFieldValueClass()
	rv := objc.SendIfResponds[DvtVMUFieldValue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUFieldValueWithFieldValue(field objectivec.IObject, value uint64) DvtVMUFieldValue {
	instance := getDvtVMUFieldValueClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithField:value:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFieldValue{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithField:value:"), field, value)
	return DvtVMUFieldValueFromID(rv)
}

func (d DvtVMUFieldValue) InitWithFieldValue(field objectivec.IObject, value uint64) DvtVMUFieldValue {
	rv := objc.SendIfResponds[DvtVMUFieldValue](d.ID, objc.Sel("initWithField:value:"), field, value)
	return rv
}

func (d DvtVMUFieldValue) Field() IDvtVMUFieldInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("field"))
	return DvtVMUFieldInfoFromID(objc.ID(rv))
}
func (d DvtVMUFieldValue) Value() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("value"))
	return rv
}
