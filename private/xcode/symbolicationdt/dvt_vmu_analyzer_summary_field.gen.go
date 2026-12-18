// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUAnalyzerSummaryField] class.
var (
	_DvtVMUAnalyzerSummaryFieldClass     DvtVMUAnalyzerSummaryFieldClass
	_DvtVMUAnalyzerSummaryFieldClassOnce sync.Once
)

func getDvtVMUAnalyzerSummaryFieldClass() DvtVMUAnalyzerSummaryFieldClass {
	_DvtVMUAnalyzerSummaryFieldClassOnce.Do(func() {
		_DvtVMUAnalyzerSummaryFieldClass = DvtVMUAnalyzerSummaryFieldClass{class: objc.GetClass("DVT_VMUAnalyzerSummaryField")}
	})
	return _DvtVMUAnalyzerSummaryFieldClass
}

// GetDvtVMUAnalyzerSummaryFieldClass returns the class object for DVT_VMUAnalyzerSummaryField.
func GetDvtVMUAnalyzerSummaryFieldClass() DvtVMUAnalyzerSummaryFieldClass {
	return getDvtVMUAnalyzerSummaryFieldClass()
}

type DvtVMUAnalyzerSummaryFieldClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUAnalyzerSummaryFieldClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUAnalyzerSummaryFieldClass) Alloc() DvtVMUAnalyzerSummaryField {
	rv := objc.SendIfResponds[DvtVMUAnalyzerSummaryField](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUAnalyzerSummaryField.FieldType]
//   - [DvtVMUAnalyzerSummaryField.SetFieldType]
//   - [DvtVMUAnalyzerSummaryField.FormattedValue]
//   - [DvtVMUAnalyzerSummaryField.SetFormattedValue]
//   - [DvtVMUAnalyzerSummaryField.Key]
//   - [DvtVMUAnalyzerSummaryField.SetKey]
//   - [DvtVMUAnalyzerSummaryField.NumericalValue]
//   - [DvtVMUAnalyzerSummaryField.SetNumericalValue]
//   - [DvtVMUAnalyzerSummaryField.ObjectValue]
//   - [DvtVMUAnalyzerSummaryField.SetObjectValue]
//   - [DvtVMUAnalyzerSummaryField.InitWithKeyNumericalValueObjectValueFieldType]
type DvtVMUAnalyzerSummaryField struct {
	objectivec.Object
}

// DvtVMUAnalyzerSummaryFieldFromID constructs a [DvtVMUAnalyzerSummaryField] from an objc.ID.
func DvtVMUAnalyzerSummaryFieldFromID(id objc.ID) DvtVMUAnalyzerSummaryField {
	return DvtVMUAnalyzerSummaryField{objectivec.Object{ID: id}}
}

// DVT_VMUAnalyzerSummaryFieldFromID is an alias for [DvtVMUAnalyzerSummaryFieldFromID] for cross-framework compatibility.
func DVT_VMUAnalyzerSummaryFieldFromID(id objc.ID) DvtVMUAnalyzerSummaryField {
	return DvtVMUAnalyzerSummaryFieldFromID(id)
}

// Ensure DvtVMUAnalyzerSummaryField implements IDvtVMUAnalyzerSummaryField.
var _ IDvtVMUAnalyzerSummaryField = DvtVMUAnalyzerSummaryField{}

// An interface definition for the [DvtVMUAnalyzerSummaryField] class.
//
// # Methods
//
//   - [IDvtVMUAnalyzerSummaryField.FieldType]
//   - [IDvtVMUAnalyzerSummaryField.SetFieldType]
//   - [IDvtVMUAnalyzerSummaryField.FormattedValue]
//   - [IDvtVMUAnalyzerSummaryField.SetFormattedValue]
//   - [IDvtVMUAnalyzerSummaryField.Key]
//   - [IDvtVMUAnalyzerSummaryField.SetKey]
//   - [IDvtVMUAnalyzerSummaryField.NumericalValue]
//   - [IDvtVMUAnalyzerSummaryField.SetNumericalValue]
//   - [IDvtVMUAnalyzerSummaryField.ObjectValue]
//   - [IDvtVMUAnalyzerSummaryField.SetObjectValue]
//   - [IDvtVMUAnalyzerSummaryField.InitWithKeyNumericalValueObjectValueFieldType]
type IDvtVMUAnalyzerSummaryField interface {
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
	InitWithKeyNumericalValueObjectValueFieldType(key objectivec.IObject, value uint64, value2 objectivec.IObject, type_ int32) DvtVMUAnalyzerSummaryField
}

// Init initializes the instance.
func (d DvtVMUAnalyzerSummaryField) Init() DvtVMUAnalyzerSummaryField {
	rv := objc.SendIfResponds[DvtVMUAnalyzerSummaryField](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUAnalyzerSummaryField) Autorelease() DvtVMUAnalyzerSummaryField {
	rv := objc.SendIfResponds[DvtVMUAnalyzerSummaryField](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUAnalyzerSummaryField creates a new DvtVMUAnalyzerSummaryField instance.
func NewDvtVMUAnalyzerSummaryField() DvtVMUAnalyzerSummaryField {
	class := getDvtVMUAnalyzerSummaryFieldClass()
	rv := objc.SendIfResponds[DvtVMUAnalyzerSummaryField](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUAnalyzerSummaryFieldWithKeyNumericalValueObjectValueFieldType(key objectivec.IObject, value uint64, value2 objectivec.IObject, type_ int32) DvtVMUAnalyzerSummaryField {
	instance := getDvtVMUAnalyzerSummaryFieldClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKey:numericalValue:objectValue:fieldType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUAnalyzerSummaryField{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKey:numericalValue:objectValue:fieldType:"), key, value, value2, type_)
	return DvtVMUAnalyzerSummaryFieldFromID(rv)
}

func (d DvtVMUAnalyzerSummaryField) InitWithKeyNumericalValueObjectValueFieldType(key objectivec.IObject, value uint64, value2 objectivec.IObject, type_ int32) DvtVMUAnalyzerSummaryField {
	rv := objc.SendIfResponds[DvtVMUAnalyzerSummaryField](d.ID, objc.Sel("initWithKey:numericalValue:objectValue:fieldType:"), key, value, value2, type_)
	return rv
}

func (d DvtVMUAnalyzerSummaryField) FieldType() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("fieldType"))
	return rv
}
func (d DvtVMUAnalyzerSummaryField) SetFieldType(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFieldType:"), value)
}
func (d DvtVMUAnalyzerSummaryField) FormattedValue() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("formattedValue"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUAnalyzerSummaryField) SetFormattedValue(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFormattedValue:"), objc.String(value))
}
func (d DvtVMUAnalyzerSummaryField) Key() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("key"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUAnalyzerSummaryField) SetKey(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setKey:"), objc.String(value))
}
func (d DvtVMUAnalyzerSummaryField) NumericalValue() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("numericalValue"))
	return rv
}
func (d DvtVMUAnalyzerSummaryField) SetNumericalValue(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNumericalValue:"), value)
}
func (d DvtVMUAnalyzerSummaryField) ObjectValue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("objectValue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DvtVMUAnalyzerSummaryField) SetObjectValue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectValue:"), value)
}
