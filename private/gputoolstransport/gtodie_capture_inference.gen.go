// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTODIECaptureInference] class.
var (
	_GTODIECaptureInferenceClass     GTODIECaptureInferenceClass
	_GTODIECaptureInferenceClassOnce sync.Once
)

func getGTODIECaptureInferenceClass() GTODIECaptureInferenceClass {
	_GTODIECaptureInferenceClassOnce.Do(func() {
		_GTODIECaptureInferenceClass = GTODIECaptureInferenceClass{class: objc.GetClass("GTODIECaptureInference")}
	})
	return _GTODIECaptureInferenceClass
}

// GetGTODIECaptureInferenceClass returns the class object for GTODIECaptureInference.
func GetGTODIECaptureInferenceClass() GTODIECaptureInferenceClass {
	return getGTODIECaptureInferenceClass()
}

type GTODIECaptureInferenceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTODIECaptureInferenceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTODIECaptureInferenceClass) Alloc() GTODIECaptureInference {
	rv := objc.SendIfResponds[GTODIECaptureInference](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTODIECaptureInference.EncodeWithCoder]
//   - [GTODIECaptureInference.InferenceId]
//   - [GTODIECaptureInference.SetInferenceId]
//   - [GTODIECaptureInference.SessionId]
//   - [GTODIECaptureInference.SetSessionId]
//   - [GTODIECaptureInference.ToStashItem]
//   - [GTODIECaptureInference.InitWithCoder]
type GTODIECaptureInference struct {
	objectivec.Object
}

// GTODIECaptureInferenceFromID constructs a [GTODIECaptureInference] from an objc.ID.
func GTODIECaptureInferenceFromID(id objc.ID) GTODIECaptureInference {
	return GTODIECaptureInference{objectivec.Object{ID: id}}
}

// Ensure GTODIECaptureInference implements IGTODIECaptureInference.
var _ IGTODIECaptureInference = GTODIECaptureInference{}

// An interface definition for the [GTODIECaptureInference] class.
//
// # Methods
//
//   - [IGTODIECaptureInference.EncodeWithCoder]
//   - [IGTODIECaptureInference.InferenceId]
//   - [IGTODIECaptureInference.SetInferenceId]
//   - [IGTODIECaptureInference.SessionId]
//   - [IGTODIECaptureInference.SetSessionId]
//   - [IGTODIECaptureInference.ToStashItem]
//   - [IGTODIECaptureInference.InitWithCoder]
type IGTODIECaptureInference interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InferenceId() uint64
	SetInferenceId(value uint64)
	SessionId() uint64
	SetSessionId(value uint64)
	ToStashItem() objectivec.IObject
	InitWithCoder(coder foundation.INSCoder) GTODIECaptureInference
}

// Init initializes the instance.
func (g GTODIECaptureInference) Init() GTODIECaptureInference {
	rv := objc.SendIfResponds[GTODIECaptureInference](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTODIECaptureInference) Autorelease() GTODIECaptureInference {
	rv := objc.SendIfResponds[GTODIECaptureInference](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTODIECaptureInference creates a new GTODIECaptureInference instance.
func NewGTODIECaptureInference() GTODIECaptureInference {
	class := getGTODIECaptureInferenceClass()
	rv := objc.SendIfResponds[GTODIECaptureInference](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTODIECaptureInferenceWithCoder(coder objectivec.IObject) GTODIECaptureInference {
	instance := getGTODIECaptureInferenceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTODIECaptureInference{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTODIECaptureInferenceFromID(rv)
}

func (g GTODIECaptureInference) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTODIECaptureInference) ToStashItem() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("toStashItem"))
	return objectivec.Object{ID: rv}
}
func (g GTODIECaptureInference) InitWithCoder(coder foundation.INSCoder) GTODIECaptureInference {
	rv := objc.SendIfResponds[GTODIECaptureInference](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTODIECaptureInferenceClass GTODIECaptureInferenceClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTODIECaptureInferenceClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTODIECaptureInferenceClass GTODIECaptureInferenceClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTODIECaptureInferenceClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTODIECaptureInference) InferenceId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inferenceId"))
	return rv
}
func (g GTODIECaptureInference) SetInferenceId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInferenceId:"), value)
}
func (g GTODIECaptureInference) SessionId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sessionId"))
	return rv
}
func (g GTODIECaptureInference) SetSessionId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionId:"), value)
}
