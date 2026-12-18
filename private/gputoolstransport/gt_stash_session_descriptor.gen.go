// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTStashSessionDescriptor] class.
var (
	_GTStashSessionDescriptorClass     GTStashSessionDescriptorClass
	_GTStashSessionDescriptorClassOnce sync.Once
)

func getGTStashSessionDescriptorClass() GTStashSessionDescriptorClass {
	_GTStashSessionDescriptorClassOnce.Do(func() {
		_GTStashSessionDescriptorClass = GTStashSessionDescriptorClass{class: objc.GetClass("GTStashSessionDescriptor")}
	})
	return _GTStashSessionDescriptorClass
}

// GetGTStashSessionDescriptorClass returns the class object for GTStashSessionDescriptor.
func GetGTStashSessionDescriptorClass() GTStashSessionDescriptorClass {
	return getGTStashSessionDescriptorClass()
}

type GTStashSessionDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTStashSessionDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTStashSessionDescriptorClass) Alloc() GTStashSessionDescriptor {
	rv := objc.SendIfResponds[GTStashSessionDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTStashSessionDescriptor.EncodeWithCoder]
//   - [GTStashSessionDescriptor.WindowSize]
//   - [GTStashSessionDescriptor.SetWindowSize]
//   - [GTStashSessionDescriptor.InitWithCoder]
type GTStashSessionDescriptor struct {
	objectivec.Object
}

// GTStashSessionDescriptorFromID constructs a [GTStashSessionDescriptor] from an objc.ID.
func GTStashSessionDescriptorFromID(id objc.ID) GTStashSessionDescriptor {
	return GTStashSessionDescriptor{objectivec.Object{ID: id}}
}

// Ensure GTStashSessionDescriptor implements IGTStashSessionDescriptor.
var _ IGTStashSessionDescriptor = GTStashSessionDescriptor{}

// An interface definition for the [GTStashSessionDescriptor] class.
//
// # Methods
//
//   - [IGTStashSessionDescriptor.EncodeWithCoder]
//   - [IGTStashSessionDescriptor.WindowSize]
//   - [IGTStashSessionDescriptor.SetWindowSize]
//   - [IGTStashSessionDescriptor.InitWithCoder]
type IGTStashSessionDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	WindowSize() uint64
	SetWindowSize(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTStashSessionDescriptor
}

// Init initializes the instance.
func (g GTStashSessionDescriptor) Init() GTStashSessionDescriptor {
	rv := objc.SendIfResponds[GTStashSessionDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTStashSessionDescriptor) Autorelease() GTStashSessionDescriptor {
	rv := objc.SendIfResponds[GTStashSessionDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTStashSessionDescriptor creates a new GTStashSessionDescriptor instance.
func NewGTStashSessionDescriptor() GTStashSessionDescriptor {
	class := getGTStashSessionDescriptorClass()
	rv := objc.SendIfResponds[GTStashSessionDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTStashSessionDescriptorWithCoder(coder objectivec.IObject) GTStashSessionDescriptor {
	instance := getGTStashSessionDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTStashSessionDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTStashSessionDescriptorFromID(rv)
}

func (g GTStashSessionDescriptor) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTStashSessionDescriptor) InitWithCoder(coder foundation.INSCoder) GTStashSessionDescriptor {
	rv := objc.SendIfResponds[GTStashSessionDescriptor](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTStashSessionDescriptorClass GTStashSessionDescriptorClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTStashSessionDescriptorClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTStashSessionDescriptorClass GTStashSessionDescriptorClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTStashSessionDescriptorClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTStashSessionDescriptor) WindowSize() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("windowSize"))
	return rv
}
func (g GTStashSessionDescriptor) SetWindowSize(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWindowSize:"), value)
}
