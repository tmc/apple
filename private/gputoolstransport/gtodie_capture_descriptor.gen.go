// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTODIECaptureDescriptor] class.
var (
	_GTODIECaptureDescriptorClass     GTODIECaptureDescriptorClass
	_GTODIECaptureDescriptorClassOnce sync.Once
)

func getGTODIECaptureDescriptorClass() GTODIECaptureDescriptorClass {
	_GTODIECaptureDescriptorClassOnce.Do(func() {
		_GTODIECaptureDescriptorClass = GTODIECaptureDescriptorClass{class: objc.GetClass("GTODIECaptureDescriptor")}
	})
	return _GTODIECaptureDescriptorClass
}

// GetGTODIECaptureDescriptorClass returns the class object for GTODIECaptureDescriptor.
func GetGTODIECaptureDescriptorClass() GTODIECaptureDescriptorClass {
	return getGTODIECaptureDescriptorClass()
}

type GTODIECaptureDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTODIECaptureDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTODIECaptureDescriptorClass) Alloc() GTODIECaptureDescriptor {
	rv := objc.SendIfResponds[GTODIECaptureDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTODIECaptureDescriptor.EncodeWithCoder]
//   - [GTODIECaptureDescriptor.InferenceWindowSize]
//   - [GTODIECaptureDescriptor.SetInferenceWindowSize]
//   - [GTODIECaptureDescriptor.InitWithCoder]
type GTODIECaptureDescriptor struct {
	objectivec.Object
}

// GTODIECaptureDescriptorFromID constructs a [GTODIECaptureDescriptor] from an objc.ID.
func GTODIECaptureDescriptorFromID(id objc.ID) GTODIECaptureDescriptor {
	return GTODIECaptureDescriptor{objectivec.Object{ID: id}}
}

// Ensure GTODIECaptureDescriptor implements IGTODIECaptureDescriptor.
var _ IGTODIECaptureDescriptor = GTODIECaptureDescriptor{}

// An interface definition for the [GTODIECaptureDescriptor] class.
//
// # Methods
//
//   - [IGTODIECaptureDescriptor.EncodeWithCoder]
//   - [IGTODIECaptureDescriptor.InferenceWindowSize]
//   - [IGTODIECaptureDescriptor.SetInferenceWindowSize]
//   - [IGTODIECaptureDescriptor.InitWithCoder]
type IGTODIECaptureDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InferenceWindowSize() uint64
	SetInferenceWindowSize(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTODIECaptureDescriptor
}

// Init initializes the instance.
func (g GTODIECaptureDescriptor) Init() GTODIECaptureDescriptor {
	rv := objc.SendIfResponds[GTODIECaptureDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTODIECaptureDescriptor) Autorelease() GTODIECaptureDescriptor {
	rv := objc.SendIfResponds[GTODIECaptureDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTODIECaptureDescriptor creates a new GTODIECaptureDescriptor instance.
func NewGTODIECaptureDescriptor() GTODIECaptureDescriptor {
	class := getGTODIECaptureDescriptorClass()
	rv := objc.SendIfResponds[GTODIECaptureDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTODIECaptureDescriptorWithCoder(coder objectivec.IObject) GTODIECaptureDescriptor {
	instance := getGTODIECaptureDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTODIECaptureDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTODIECaptureDescriptorFromID(rv)
}

func (g GTODIECaptureDescriptor) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTODIECaptureDescriptor) InitWithCoder(coder foundation.INSCoder) GTODIECaptureDescriptor {
	rv := objc.SendIfResponds[GTODIECaptureDescriptor](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTODIECaptureDescriptorClass GTODIECaptureDescriptorClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTODIECaptureDescriptorClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTODIECaptureDescriptorClass GTODIECaptureDescriptorClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTODIECaptureDescriptorClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTODIECaptureDescriptor) InferenceWindowSize() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inferenceWindowSize"))
	return rv
}
func (g GTODIECaptureDescriptor) SetInferenceWindowSize(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInferenceWindowSize:"), value)
}
