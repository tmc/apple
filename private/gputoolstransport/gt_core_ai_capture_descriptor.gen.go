// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCoreAICaptureDescriptor] class.
var (
	_GTCoreAICaptureDescriptorClass     GTCoreAICaptureDescriptorClass
	_GTCoreAICaptureDescriptorClassOnce sync.Once
)

func getGTCoreAICaptureDescriptorClass() GTCoreAICaptureDescriptorClass {
	_GTCoreAICaptureDescriptorClassOnce.Do(func() {
		_GTCoreAICaptureDescriptorClass = GTCoreAICaptureDescriptorClass{class: objc.GetClass("GTCoreAICaptureDescriptor")}
	})
	return _GTCoreAICaptureDescriptorClass
}

// GetGTCoreAICaptureDescriptorClass returns the class object for GTCoreAICaptureDescriptor.
func GetGTCoreAICaptureDescriptorClass() GTCoreAICaptureDescriptorClass {
	return getGTCoreAICaptureDescriptorClass()
}

type GTCoreAICaptureDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCoreAICaptureDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCoreAICaptureDescriptorClass) Alloc() GTCoreAICaptureDescriptor {
	rv := objc.SendIfResponds[GTCoreAICaptureDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCoreAICaptureDescriptor.EncodeWithCoder]
//   - [GTCoreAICaptureDescriptor.InferenceWindowSize]
//   - [GTCoreAICaptureDescriptor.SetInferenceWindowSize]
//   - [GTCoreAICaptureDescriptor.InitWithCoder]
type GTCoreAICaptureDescriptor struct {
	objectivec.Object
}

// GTCoreAICaptureDescriptorFromID constructs a [GTCoreAICaptureDescriptor] from an objc.ID.
func GTCoreAICaptureDescriptorFromID(id objc.ID) GTCoreAICaptureDescriptor {
	return GTCoreAICaptureDescriptor{objectivec.Object{ID: id}}
}

// Ensure GTCoreAICaptureDescriptor implements IGTCoreAICaptureDescriptor.
var _ IGTCoreAICaptureDescriptor = GTCoreAICaptureDescriptor{}

// An interface definition for the [GTCoreAICaptureDescriptor] class.
//
// # Methods
//
//   - [IGTCoreAICaptureDescriptor.EncodeWithCoder]
//   - [IGTCoreAICaptureDescriptor.InferenceWindowSize]
//   - [IGTCoreAICaptureDescriptor.SetInferenceWindowSize]
//   - [IGTCoreAICaptureDescriptor.InitWithCoder]
type IGTCoreAICaptureDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InferenceWindowSize() uint64
	SetInferenceWindowSize(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTCoreAICaptureDescriptor
}

// Init initializes the instance.
func (g GTCoreAICaptureDescriptor) Init() GTCoreAICaptureDescriptor {
	rv := objc.SendIfResponds[GTCoreAICaptureDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCoreAICaptureDescriptor) Autorelease() GTCoreAICaptureDescriptor {
	rv := objc.SendIfResponds[GTCoreAICaptureDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCoreAICaptureDescriptor creates a new GTCoreAICaptureDescriptor instance.
func NewGTCoreAICaptureDescriptor() GTCoreAICaptureDescriptor {
	class := getGTCoreAICaptureDescriptorClass()
	rv := objc.SendIfResponds[GTCoreAICaptureDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCoreAICaptureDescriptorWithCoder(coder objectivec.IObject) GTCoreAICaptureDescriptor {
	instance := getGTCoreAICaptureDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCoreAICaptureDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCoreAICaptureDescriptorFromID(rv)
}

func (g GTCoreAICaptureDescriptor) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCoreAICaptureDescriptor) InitWithCoder(coder foundation.INSCoder) GTCoreAICaptureDescriptor {
	rv := objc.SendIfResponds[GTCoreAICaptureDescriptor](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCoreAICaptureDescriptorClass GTCoreAICaptureDescriptorClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCoreAICaptureDescriptorClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTCoreAICaptureDescriptorClass GTCoreAICaptureDescriptorClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTCoreAICaptureDescriptorClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTCoreAICaptureDescriptor) InferenceWindowSize() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inferenceWindowSize"))
	return rv
}
func (g GTCoreAICaptureDescriptor) SetInferenceWindowSize(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInferenceWindowSize:"), value)
}
