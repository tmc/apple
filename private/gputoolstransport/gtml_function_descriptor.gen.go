// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLFunctionDescriptor] class.
var (
	_GTMLFunctionDescriptorClass     GTMLFunctionDescriptorClass
	_GTMLFunctionDescriptorClassOnce sync.Once
)

func getGTMLFunctionDescriptorClass() GTMLFunctionDescriptorClass {
	_GTMLFunctionDescriptorClassOnce.Do(func() {
		_GTMLFunctionDescriptorClass = GTMLFunctionDescriptorClass{class: objc.GetClass("GTMLFunctionDescriptor")}
	})
	return _GTMLFunctionDescriptorClass
}

// GetGTMLFunctionDescriptorClass returns the class object for GTMLFunctionDescriptor.
func GetGTMLFunctionDescriptorClass() GTMLFunctionDescriptorClass {
	return getGTMLFunctionDescriptorClass()
}

type GTMLFunctionDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLFunctionDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLFunctionDescriptorClass) Alloc() GTMLFunctionDescriptor {
	rv := objc.SendIfResponds[GTMLFunctionDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLFunctionDescriptor.EncodeWithCoder]
//   - [GTMLFunctionDescriptor.Input]
//   - [GTMLFunctionDescriptor.SetInput]
//   - [GTMLFunctionDescriptor.Name]
//   - [GTMLFunctionDescriptor.SetName]
//   - [GTMLFunctionDescriptor.Output]
//   - [GTMLFunctionDescriptor.SetOutput]
//   - [GTMLFunctionDescriptor.State]
//   - [GTMLFunctionDescriptor.SetState]
//   - [GTMLFunctionDescriptor.InitWithCoder]
type GTMLFunctionDescriptor struct {
	objectivec.Object
}

// GTMLFunctionDescriptorFromID constructs a [GTMLFunctionDescriptor] from an objc.ID.
func GTMLFunctionDescriptorFromID(id objc.ID) GTMLFunctionDescriptor {
	return GTMLFunctionDescriptor{objectivec.Object{ID: id}}
}

// Ensure GTMLFunctionDescriptor implements IGTMLFunctionDescriptor.
var _ IGTMLFunctionDescriptor = GTMLFunctionDescriptor{}

// An interface definition for the [GTMLFunctionDescriptor] class.
//
// # Methods
//
//   - [IGTMLFunctionDescriptor.EncodeWithCoder]
//   - [IGTMLFunctionDescriptor.Input]
//   - [IGTMLFunctionDescriptor.SetInput]
//   - [IGTMLFunctionDescriptor.Name]
//   - [IGTMLFunctionDescriptor.SetName]
//   - [IGTMLFunctionDescriptor.Output]
//   - [IGTMLFunctionDescriptor.SetOutput]
//   - [IGTMLFunctionDescriptor.State]
//   - [IGTMLFunctionDescriptor.SetState]
//   - [IGTMLFunctionDescriptor.InitWithCoder]
type IGTMLFunctionDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Input() foundation.INSArray
	SetInput(value foundation.INSArray)
	Name() string
	SetName(value string)
	Output() foundation.INSArray
	SetOutput(value foundation.INSArray)
	State() foundation.INSArray
	SetState(value foundation.INSArray)
	InitWithCoder(coder foundation.INSCoder) GTMLFunctionDescriptor
}

// Init initializes the instance.
func (g GTMLFunctionDescriptor) Init() GTMLFunctionDescriptor {
	rv := objc.SendIfResponds[GTMLFunctionDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLFunctionDescriptor) Autorelease() GTMLFunctionDescriptor {
	rv := objc.SendIfResponds[GTMLFunctionDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLFunctionDescriptor creates a new GTMLFunctionDescriptor instance.
func NewGTMLFunctionDescriptor() GTMLFunctionDescriptor {
	class := getGTMLFunctionDescriptorClass()
	rv := objc.SendIfResponds[GTMLFunctionDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLFunctionDescriptorWithCoder(coder objectivec.IObject) GTMLFunctionDescriptor {
	instance := getGTMLFunctionDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLFunctionDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLFunctionDescriptorFromID(rv)
}

func (g GTMLFunctionDescriptor) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMLFunctionDescriptor) InitWithCoder(coder foundation.INSCoder) GTMLFunctionDescriptor {
	rv := objc.SendIfResponds[GTMLFunctionDescriptor](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTMLFunctionDescriptorClass GTMLFunctionDescriptorClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMLFunctionDescriptorClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTMLFunctionDescriptorClass GTMLFunctionDescriptorClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMLFunctionDescriptorClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTMLFunctionDescriptor) Input() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("input"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMLFunctionDescriptor) SetInput(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInput:"), value)
}
func (g GTMLFunctionDescriptor) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLFunctionDescriptor) SetName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setName:"), objc.String(value))
}
func (g GTMLFunctionDescriptor) Output() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("output"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMLFunctionDescriptor) SetOutput(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutput:"), value)
}
func (g GTMLFunctionDescriptor) State() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("state"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMLFunctionDescriptor) SetState(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setState:"), value)
}
