// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUAnalyzerSummaryField] class.
var (
	_VMUAnalyzerSummaryFieldClass     VMUAnalyzerSummaryFieldClass
	_VMUAnalyzerSummaryFieldClassOnce sync.Once
)

func getVMUAnalyzerSummaryFieldClass() VMUAnalyzerSummaryFieldClass {
	_VMUAnalyzerSummaryFieldClassOnce.Do(func() {
		_VMUAnalyzerSummaryFieldClass = VMUAnalyzerSummaryFieldClass{class: objc.GetClass("VMUAnalyzerSummaryField")}
	})
	return _VMUAnalyzerSummaryFieldClass
}

// GetVMUAnalyzerSummaryFieldClass returns the class object for VMUAnalyzerSummaryField.
func GetVMUAnalyzerSummaryFieldClass() VMUAnalyzerSummaryFieldClass {
	return getVMUAnalyzerSummaryFieldClass()
}

type VMUAnalyzerSummaryFieldClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUAnalyzerSummaryFieldClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUAnalyzerSummaryFieldClass) Alloc() VMUAnalyzerSummaryField {
	rv := objc.SendIfResponds[VMUAnalyzerSummaryField](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUAnalyzerSummaryField.FieldType]
//   - [VMUAnalyzerSummaryField.SetFieldType]
//   - [VMUAnalyzerSummaryField.FormattedValue]
//   - [VMUAnalyzerSummaryField.SetFormattedValue]
//   - [VMUAnalyzerSummaryField.Key]
//   - [VMUAnalyzerSummaryField.SetKey]
//   - [VMUAnalyzerSummaryField.NumericalValue]
//   - [VMUAnalyzerSummaryField.SetNumericalValue]
//   - [VMUAnalyzerSummaryField.ObjectValue]
//   - [VMUAnalyzerSummaryField.SetObjectValue]
//   - [VMUAnalyzerSummaryField.InitWithKeyNumericalValueObjectValueFieldType]
type VMUAnalyzerSummaryField struct {
	objectivec.Object
}

// VMUAnalyzerSummaryFieldFromID constructs a [VMUAnalyzerSummaryField] from an objc.ID.
func VMUAnalyzerSummaryFieldFromID(id objc.ID) VMUAnalyzerSummaryField {
	return VMUAnalyzerSummaryField{objectivec.Object{ID: id}}
}

// Ensure VMUAnalyzerSummaryField implements IVMUAnalyzerSummaryField.
var _ IVMUAnalyzerSummaryField = VMUAnalyzerSummaryField{}

// An interface definition for the [VMUAnalyzerSummaryField] class.
//
// # Methods
//
//   - [IVMUAnalyzerSummaryField.FieldType]
//   - [IVMUAnalyzerSummaryField.SetFieldType]
//   - [IVMUAnalyzerSummaryField.FormattedValue]
//   - [IVMUAnalyzerSummaryField.SetFormattedValue]
//   - [IVMUAnalyzerSummaryField.Key]
//   - [IVMUAnalyzerSummaryField.SetKey]
//   - [IVMUAnalyzerSummaryField.NumericalValue]
//   - [IVMUAnalyzerSummaryField.SetNumericalValue]
//   - [IVMUAnalyzerSummaryField.ObjectValue]
//   - [IVMUAnalyzerSummaryField.SetObjectValue]
//   - [IVMUAnalyzerSummaryField.InitWithKeyNumericalValueObjectValueFieldType]
type IVMUAnalyzerSummaryField interface {
	objectivec.IObject

	// Topic: Methods

	FieldType() int32
	SetFieldType(value int32)
	FormattedValue() string
	SetFormattedValue(value string)
	Key() string
	SetKey(value string)
	NumericalValue() uint64
	SetNumericalValue(value uint64)
	ObjectValue() objectivec.Object
	SetObjectValue(value objectivec.Object)
	InitWithKeyNumericalValueObjectValueFieldType(key objectivec.IObject, value uint64, value2 objectivec.IObject, type_ int32) VMUAnalyzerSummaryField
}

// Init initializes the instance.
func (v VMUAnalyzerSummaryField) Init() VMUAnalyzerSummaryField {
	rv := objc.SendIfResponds[VMUAnalyzerSummaryField](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUAnalyzerSummaryField) Autorelease() VMUAnalyzerSummaryField {
	rv := objc.SendIfResponds[VMUAnalyzerSummaryField](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUAnalyzerSummaryField creates a new VMUAnalyzerSummaryField instance.
func NewVMUAnalyzerSummaryField() VMUAnalyzerSummaryField {
	class := getVMUAnalyzerSummaryFieldClass()
	rv := objc.SendIfResponds[VMUAnalyzerSummaryField](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUAnalyzerSummaryFieldWithKeyNumericalValueObjectValueFieldType(key objectivec.IObject, value uint64, value2 objectivec.IObject, type_ int32) VMUAnalyzerSummaryField {
	instance := getVMUAnalyzerSummaryFieldClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKey:numericalValue:objectValue:fieldType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUAnalyzerSummaryField{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKey:numericalValue:objectValue:fieldType:"), key, value, value2, type_)
	return VMUAnalyzerSummaryFieldFromID(rv)
}

func (v VMUAnalyzerSummaryField) InitWithKeyNumericalValueObjectValueFieldType(key objectivec.IObject, value uint64, value2 objectivec.IObject, type_ int32) VMUAnalyzerSummaryField {
	rv := objc.SendIfResponds[VMUAnalyzerSummaryField](v.ID, objc.Sel("initWithKey:numericalValue:objectValue:fieldType:"), key, value, value2, type_)
	return rv
}

func (v VMUAnalyzerSummaryField) FieldType() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("fieldType"))
	return rv
}
func (v VMUAnalyzerSummaryField) SetFieldType(value int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFieldType:"), value)
}
func (v VMUAnalyzerSummaryField) FormattedValue() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("formattedValue"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUAnalyzerSummaryField) SetFormattedValue(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFormattedValue:"), objc.String(value))
}
func (v VMUAnalyzerSummaryField) Key() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("key"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUAnalyzerSummaryField) SetKey(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setKey:"), objc.String(value))
}
func (v VMUAnalyzerSummaryField) NumericalValue() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("numericalValue"))
	return rv
}
func (v VMUAnalyzerSummaryField) SetNumericalValue(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setNumericalValue:"), value)
}
func (v VMUAnalyzerSummaryField) ObjectValue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("objectValue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (v VMUAnalyzerSummaryField) SetObjectValue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectValue:"), value)
}
