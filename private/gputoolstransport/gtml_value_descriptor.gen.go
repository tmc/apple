// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLValueDescriptor] class.
var (
	_GTMLValueDescriptorClass     GTMLValueDescriptorClass
	_GTMLValueDescriptorClassOnce sync.Once
)

func getGTMLValueDescriptorClass() GTMLValueDescriptorClass {
	_GTMLValueDescriptorClassOnce.Do(func() {
		_GTMLValueDescriptorClass = GTMLValueDescriptorClass{class: objc.GetClass("GTMLValueDescriptor")}
	})
	return _GTMLValueDescriptorClass
}

// GetGTMLValueDescriptorClass returns the class object for GTMLValueDescriptor.
func GetGTMLValueDescriptorClass() GTMLValueDescriptorClass {
	return getGTMLValueDescriptorClass()
}

type GTMLValueDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLValueDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLValueDescriptorClass) Alloc() GTMLValueDescriptor {
	rv := objc.SendIfResponds[GTMLValueDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLValueDescriptor.DataType]
//   - [GTMLValueDescriptor.SetDataType]
//   - [GTMLValueDescriptor.Dimensions]
//   - [GTMLValueDescriptor.SetDimensions]
//   - [GTMLValueDescriptor.EncodeWithCoder]
//   - [GTMLValueDescriptor.Name]
//   - [GTMLValueDescriptor.SetName]
//   - [GTMLValueDescriptor.PixelFormatType]
//   - [GTMLValueDescriptor.SetPixelFormatType]
//   - [GTMLValueDescriptor.ValueType]
//   - [GTMLValueDescriptor.SetValueType]
//   - [GTMLValueDescriptor.InitWithCoder]
type GTMLValueDescriptor struct {
	objectivec.Object
}

// GTMLValueDescriptorFromID constructs a [GTMLValueDescriptor] from an objc.ID.
func GTMLValueDescriptorFromID(id objc.ID) GTMLValueDescriptor {
	return GTMLValueDescriptor{objectivec.Object{ID: id}}
}

// Ensure GTMLValueDescriptor implements IGTMLValueDescriptor.
var _ IGTMLValueDescriptor = GTMLValueDescriptor{}

// An interface definition for the [GTMLValueDescriptor] class.
//
// # Methods
//
//   - [IGTMLValueDescriptor.DataType]
//   - [IGTMLValueDescriptor.SetDataType]
//   - [IGTMLValueDescriptor.Dimensions]
//   - [IGTMLValueDescriptor.SetDimensions]
//   - [IGTMLValueDescriptor.EncodeWithCoder]
//   - [IGTMLValueDescriptor.Name]
//   - [IGTMLValueDescriptor.SetName]
//   - [IGTMLValueDescriptor.PixelFormatType]
//   - [IGTMLValueDescriptor.SetPixelFormatType]
//   - [IGTMLValueDescriptor.ValueType]
//   - [IGTMLValueDescriptor.SetValueType]
//   - [IGTMLValueDescriptor.InitWithCoder]
type IGTMLValueDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	DataType() int64
	SetDataType(value int64)
	Dimensions() foundation.INSArray
	SetDimensions(value foundation.INSArray)
	EncodeWithCoder(coder foundation.INSCoder)
	Name() string
	SetName(value string)
	PixelFormatType() uint64
	SetPixelFormatType(value uint64)
	ValueType() int64
	SetValueType(value int64)
	InitWithCoder(coder foundation.INSCoder) GTMLValueDescriptor
}

// Init initializes the instance.
func (g GTMLValueDescriptor) Init() GTMLValueDescriptor {
	rv := objc.SendIfResponds[GTMLValueDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLValueDescriptor) Autorelease() GTMLValueDescriptor {
	rv := objc.SendIfResponds[GTMLValueDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLValueDescriptor creates a new GTMLValueDescriptor instance.
func NewGTMLValueDescriptor() GTMLValueDescriptor {
	class := getGTMLValueDescriptorClass()
	rv := objc.SendIfResponds[GTMLValueDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLValueDescriptorWithCoder(coder objectivec.IObject) GTMLValueDescriptor {
	instance := getGTMLValueDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLValueDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLValueDescriptorFromID(rv)
}

func (g GTMLValueDescriptor) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMLValueDescriptor) InitWithCoder(coder foundation.INSCoder) GTMLValueDescriptor {
	rv := objc.SendIfResponds[GTMLValueDescriptor](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTMLValueDescriptorClass GTMLValueDescriptorClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMLValueDescriptorClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTMLValueDescriptorClass GTMLValueDescriptorClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMLValueDescriptorClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTMLValueDescriptor) DataType() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("dataType"))
	return rv
}
func (g GTMLValueDescriptor) SetDataType(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDataType:"), value)
}
func (g GTMLValueDescriptor) Dimensions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dimensions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMLValueDescriptor) SetDimensions(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDimensions:"), value)
}
func (g GTMLValueDescriptor) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLValueDescriptor) SetName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setName:"), objc.String(value))
}
func (g GTMLValueDescriptor) PixelFormatType() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pixelFormatType"))
	return rv
}
func (g GTMLValueDescriptor) SetPixelFormatType(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPixelFormatType:"), value)
}
func (g GTMLValueDescriptor) ValueType() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("valueType"))
	return rv
}
func (g GTMLValueDescriptor) SetValueType(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setValueType:"), value)
}
