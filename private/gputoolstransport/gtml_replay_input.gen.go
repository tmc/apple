// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayInput] class.
var (
	_GTMLReplayInputClass     GTMLReplayInputClass
	_GTMLReplayInputClassOnce sync.Once
)

func getGTMLReplayInputClass() GTMLReplayInputClass {
	_GTMLReplayInputClassOnce.Do(func() {
		_GTMLReplayInputClass = GTMLReplayInputClass{class: objc.GetClass("GTMLReplayInput")}
	})
	return _GTMLReplayInputClass
}

// GetGTMLReplayInputClass returns the class object for GTMLReplayInput.
func GetGTMLReplayInputClass() GTMLReplayInputClass {
	return getGTMLReplayInputClass()
}

type GTMLReplayInputClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayInputClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayInputClass) Alloc() GTMLReplayInput {
	rv := objc.SendIfResponds[GTMLReplayInput](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayInput.EncodeWithCoder]
//   - [GTMLReplayInput.Name]
//   - [GTMLReplayInput.SetName]
//   - [GTMLReplayInput.Tensor]
//   - [GTMLReplayInput.SetTensor]
//   - [GTMLReplayInput.InitWithCoder]
type GTMLReplayInput struct {
	objectivec.Object
}

// GTMLReplayInputFromID constructs a [GTMLReplayInput] from an objc.ID.
func GTMLReplayInputFromID(id objc.ID) GTMLReplayInput {
	return GTMLReplayInput{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayInput implements IGTMLReplayInput.
var _ IGTMLReplayInput = GTMLReplayInput{}

// An interface definition for the [GTMLReplayInput] class.
//
// # Methods
//
//   - [IGTMLReplayInput.EncodeWithCoder]
//   - [IGTMLReplayInput.Name]
//   - [IGTMLReplayInput.SetName]
//   - [IGTMLReplayInput.Tensor]
//   - [IGTMLReplayInput.SetTensor]
//   - [IGTMLReplayInput.InitWithCoder]
type IGTMLReplayInput interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Name() string
	SetName(value string)
	Tensor() IGTMLTensor
	SetTensor(value IGTMLTensor)
	InitWithCoder(coder foundation.INSCoder) GTMLReplayInput
}

// Init initializes the instance.
func (g GTMLReplayInput) Init() GTMLReplayInput {
	rv := objc.SendIfResponds[GTMLReplayInput](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayInput) Autorelease() GTMLReplayInput {
	rv := objc.SendIfResponds[GTMLReplayInput](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayInput creates a new GTMLReplayInput instance.
func NewGTMLReplayInput() GTMLReplayInput {
	class := getGTMLReplayInputClass()
	rv := objc.SendIfResponds[GTMLReplayInput](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayInputWithCoder(coder objectivec.IObject) GTMLReplayInput {
	instance := getGTMLReplayInputClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayInput{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayInputFromID(rv)
}

func (g GTMLReplayInput) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMLReplayInput) InitWithCoder(coder foundation.INSCoder) GTMLReplayInput {
	rv := objc.SendIfResponds[GTMLReplayInput](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTMLReplayInputClass GTMLReplayInputClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMLReplayInputClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTMLReplayInputClass GTMLReplayInputClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMLReplayInputClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTMLReplayInput) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLReplayInput) SetName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setName:"), objc.String(value))
}
func (g GTMLReplayInput) Tensor() IGTMLTensor {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tensor"))
	return GTMLTensorFromID(objc.ID(rv))
}
func (g GTMLReplayInput) SetTensor(value IGTMLTensor) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTensor:"), value)
}
