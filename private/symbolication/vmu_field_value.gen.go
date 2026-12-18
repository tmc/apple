// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUFieldValue] class.
var (
	_VMUFieldValueClass     VMUFieldValueClass
	_VMUFieldValueClassOnce sync.Once
)

func getVMUFieldValueClass() VMUFieldValueClass {
	_VMUFieldValueClassOnce.Do(func() {
		_VMUFieldValueClass = VMUFieldValueClass{class: objc.GetClass("VMUFieldValue")}
	})
	return _VMUFieldValueClass
}

// GetVMUFieldValueClass returns the class object for VMUFieldValue.
func GetVMUFieldValueClass() VMUFieldValueClass {
	return getVMUFieldValueClass()
}

type VMUFieldValueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUFieldValueClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUFieldValueClass) Alloc() VMUFieldValue {
	rv := objc.SendIfResponds[VMUFieldValue](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUFieldValue.Field]
//   - [VMUFieldValue.Value]
//   - [VMUFieldValue.InitWithFieldValue]
type VMUFieldValue struct {
	objectivec.Object
}

// VMUFieldValueFromID constructs a [VMUFieldValue] from an objc.ID.
func VMUFieldValueFromID(id objc.ID) VMUFieldValue {
	return VMUFieldValue{objectivec.Object{ID: id}}
}

// Ensure VMUFieldValue implements IVMUFieldValue.
var _ IVMUFieldValue = VMUFieldValue{}

// An interface definition for the [VMUFieldValue] class.
//
// # Methods
//
//   - [IVMUFieldValue.Field]
//   - [IVMUFieldValue.Value]
//   - [IVMUFieldValue.InitWithFieldValue]
type IVMUFieldValue interface {
	objectivec.IObject

	// Topic: Methods

	Field() IVMUFieldInfo
	Value() uint64
	InitWithFieldValue(field objectivec.IObject, value uint64) VMUFieldValue
}

// Init initializes the instance.
func (v VMUFieldValue) Init() VMUFieldValue {
	rv := objc.SendIfResponds[VMUFieldValue](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUFieldValue) Autorelease() VMUFieldValue {
	rv := objc.SendIfResponds[VMUFieldValue](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUFieldValue creates a new VMUFieldValue instance.
func NewVMUFieldValue() VMUFieldValue {
	class := getVMUFieldValueClass()
	rv := objc.SendIfResponds[VMUFieldValue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUFieldValueWithFieldValue(field objectivec.IObject, value uint64) VMUFieldValue {
	instance := getVMUFieldValueClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithField:value:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFieldValue{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithField:value:"), field, value)
	return VMUFieldValueFromID(rv)
}

func (v VMUFieldValue) InitWithFieldValue(field objectivec.IObject, value uint64) VMUFieldValue {
	rv := objc.SendIfResponds[VMUFieldValue](v.ID, objc.Sel("initWithField:value:"), field, value)
	return rv
}

func (v VMUFieldValue) Field() IVMUFieldInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("field"))
	return VMUFieldInfoFromID(objc.ID(rv))
}
func (v VMUFieldValue) Value() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("value"))
	return rv
}
