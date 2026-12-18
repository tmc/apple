// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCoreAICaptureInference] class.
var (
	_GTCoreAICaptureInferenceClass     GTCoreAICaptureInferenceClass
	_GTCoreAICaptureInferenceClassOnce sync.Once
)

func getGTCoreAICaptureInferenceClass() GTCoreAICaptureInferenceClass {
	_GTCoreAICaptureInferenceClassOnce.Do(func() {
		_GTCoreAICaptureInferenceClass = GTCoreAICaptureInferenceClass{class: objc.GetClass("GTCoreAICaptureInference")}
	})
	return _GTCoreAICaptureInferenceClass
}

// GetGTCoreAICaptureInferenceClass returns the class object for GTCoreAICaptureInference.
func GetGTCoreAICaptureInferenceClass() GTCoreAICaptureInferenceClass {
	return getGTCoreAICaptureInferenceClass()
}

type GTCoreAICaptureInferenceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCoreAICaptureInferenceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCoreAICaptureInferenceClass) Alloc() GTCoreAICaptureInference {
	rv := objc.SendIfResponds[GTCoreAICaptureInference](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCoreAICaptureInference.EncodeWithCoder]
//   - [GTCoreAICaptureInference.InferenceId]
//   - [GTCoreAICaptureInference.SetInferenceId]
//   - [GTCoreAICaptureInference.SessionId]
//   - [GTCoreAICaptureInference.SetSessionId]
//   - [GTCoreAICaptureInference.ToStashItem]
//   - [GTCoreAICaptureInference.InitWithCoder]
type GTCoreAICaptureInference struct {
	objectivec.Object
}

// GTCoreAICaptureInferenceFromID constructs a [GTCoreAICaptureInference] from an objc.ID.
func GTCoreAICaptureInferenceFromID(id objc.ID) GTCoreAICaptureInference {
	return GTCoreAICaptureInference{objectivec.Object{ID: id}}
}

// Ensure GTCoreAICaptureInference implements IGTCoreAICaptureInference.
var _ IGTCoreAICaptureInference = GTCoreAICaptureInference{}

// An interface definition for the [GTCoreAICaptureInference] class.
//
// # Methods
//
//   - [IGTCoreAICaptureInference.EncodeWithCoder]
//   - [IGTCoreAICaptureInference.InferenceId]
//   - [IGTCoreAICaptureInference.SetInferenceId]
//   - [IGTCoreAICaptureInference.SessionId]
//   - [IGTCoreAICaptureInference.SetSessionId]
//   - [IGTCoreAICaptureInference.ToStashItem]
//   - [IGTCoreAICaptureInference.InitWithCoder]
type IGTCoreAICaptureInference interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InferenceId() uint64
	SetInferenceId(value uint64)
	SessionId() uint64
	SetSessionId(value uint64)
	ToStashItem() objectivec.IObject
	InitWithCoder(coder foundation.INSCoder) GTCoreAICaptureInference
}

// Init initializes the instance.
func (g GTCoreAICaptureInference) Init() GTCoreAICaptureInference {
	rv := objc.SendIfResponds[GTCoreAICaptureInference](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCoreAICaptureInference) Autorelease() GTCoreAICaptureInference {
	rv := objc.SendIfResponds[GTCoreAICaptureInference](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCoreAICaptureInference creates a new GTCoreAICaptureInference instance.
func NewGTCoreAICaptureInference() GTCoreAICaptureInference {
	class := getGTCoreAICaptureInferenceClass()
	rv := objc.SendIfResponds[GTCoreAICaptureInference](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCoreAICaptureInferenceWithCoder(coder objectivec.IObject) GTCoreAICaptureInference {
	instance := getGTCoreAICaptureInferenceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCoreAICaptureInference{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCoreAICaptureInferenceFromID(rv)
}

func (g GTCoreAICaptureInference) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCoreAICaptureInference) ToStashItem() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("toStashItem"))
	return objectivec.Object{ID: rv}
}
func (g GTCoreAICaptureInference) InitWithCoder(coder foundation.INSCoder) GTCoreAICaptureInference {
	rv := objc.SendIfResponds[GTCoreAICaptureInference](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCoreAICaptureInferenceClass GTCoreAICaptureInferenceClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCoreAICaptureInferenceClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTCoreAICaptureInferenceClass GTCoreAICaptureInferenceClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTCoreAICaptureInferenceClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTCoreAICaptureInference) InferenceId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inferenceId"))
	return rv
}
func (g GTCoreAICaptureInference) SetInferenceId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInferenceId:"), value)
}
func (g GTCoreAICaptureInference) SessionId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sessionId"))
	return rv
}
func (g GTCoreAICaptureInference) SetSessionId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionId:"), value)
}
