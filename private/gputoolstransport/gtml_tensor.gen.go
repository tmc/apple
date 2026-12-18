// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLTensor] class.
var (
	_GTMLTensorClass     GTMLTensorClass
	_GTMLTensorClassOnce sync.Once
)

func getGTMLTensorClass() GTMLTensorClass {
	_GTMLTensorClassOnce.Do(func() {
		_GTMLTensorClass = GTMLTensorClass{class: objc.GetClass("GTMLTensor")}
	})
	return _GTMLTensorClass
}

// GetGTMLTensorClass returns the class object for GTMLTensor.
func GetGTMLTensorClass() GTMLTensorClass {
	return getGTMLTensorClass()
}

type GTMLTensorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLTensorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLTensorClass) Alloc() GTMLTensor {
	rv := objc.SendIfResponds[GTMLTensor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLTensor.Data]
//   - [GTMLTensor.SetData]
//   - [GTMLTensor.EncodeWithCoder]
//   - [GTMLTensor.Format]
//   - [GTMLTensor.SetFormat]
//   - [GTMLTensor.InitWithCoder]
type GTMLTensor struct {
	objectivec.Object
}

// GTMLTensorFromID constructs a [GTMLTensor] from an objc.ID.
func GTMLTensorFromID(id objc.ID) GTMLTensor {
	return GTMLTensor{objectivec.Object{ID: id}}
}

// Ensure GTMLTensor implements IGTMLTensor.
var _ IGTMLTensor = GTMLTensor{}

// An interface definition for the [GTMLTensor] class.
//
// # Methods
//
//   - [IGTMLTensor.Data]
//   - [IGTMLTensor.SetData]
//   - [IGTMLTensor.EncodeWithCoder]
//   - [IGTMLTensor.Format]
//   - [IGTMLTensor.SetFormat]
//   - [IGTMLTensor.InitWithCoder]
type IGTMLTensor interface {
	objectivec.IObject

	// Topic: Methods

	Data() foundation.NSData
	SetData(value foundation.NSData)
	EncodeWithCoder(coder foundation.INSCoder)
	Format() int64
	SetFormat(value int64)
	InitWithCoder(coder foundation.INSCoder) GTMLTensor
}

// Init initializes the instance.
func (g GTMLTensor) Init() GTMLTensor {
	rv := objc.SendIfResponds[GTMLTensor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLTensor) Autorelease() GTMLTensor {
	rv := objc.SendIfResponds[GTMLTensor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLTensor creates a new GTMLTensor instance.
func NewGTMLTensor() GTMLTensor {
	class := getGTMLTensorClass()
	rv := objc.SendIfResponds[GTMLTensor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLTensorWithCoder(coder objectivec.IObject) GTMLTensor {
	instance := getGTMLTensorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLTensor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLTensorFromID(rv)
}

func (g GTMLTensor) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMLTensor) InitWithCoder(coder foundation.INSCoder) GTMLTensor {
	rv := objc.SendIfResponds[GTMLTensor](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTMLTensorClass GTMLTensorClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMLTensorClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTMLTensorClass GTMLTensorClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMLTensorClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTMLTensor) Data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTMLTensor) SetData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setData:"), value)
}
func (g GTMLTensor) Format() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("format"))
	return rv
}
func (g GTMLTensor) SetFormat(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFormat:"), value)
}
