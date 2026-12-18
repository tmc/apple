// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchTensor] class.
var (
	_GTReplayFetchTensorClass     GTReplayFetchTensorClass
	_GTReplayFetchTensorClassOnce sync.Once
)

func getGTReplayFetchTensorClass() GTReplayFetchTensorClass {
	_GTReplayFetchTensorClassOnce.Do(func() {
		_GTReplayFetchTensorClass = GTReplayFetchTensorClass{class: objc.GetClass("GTReplayFetchTensor")}
	})
	return _GTReplayFetchTensorClass
}

// GetGTReplayFetchTensorClass returns the class object for GTReplayFetchTensor.
func GetGTReplayFetchTensorClass() GTReplayFetchTensorClass {
	return getGTReplayFetchTensorClass()
}

type GTReplayFetchTensorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchTensorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchTensorClass) Alloc() GTReplayFetchTensor {
	rv := objc.SendIfResponds[GTReplayFetchTensor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchTensor.Slice]
//   - [GTReplayFetchTensor.SetSlice]
//   - [GTReplayFetchTensor.StreamRef]
//   - [GTReplayFetchTensor.SetStreamRef]
type GTReplayFetchTensor struct {
	GTReplayRequest
}

// GTReplayFetchTensorFromID constructs a [GTReplayFetchTensor] from an objc.ID.
func GTReplayFetchTensorFromID(id objc.ID) GTReplayFetchTensor {
	return GTReplayFetchTensor{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchTensor implements IGTReplayFetchTensor.
var _ IGTReplayFetchTensor = GTReplayFetchTensor{}

// An interface definition for the [GTReplayFetchTensor] class.
//
// # Methods
//
//   - [IGTReplayFetchTensor.Slice]
//   - [IGTReplayFetchTensor.SetSlice]
//   - [IGTReplayFetchTensor.StreamRef]
//   - [IGTReplayFetchTensor.SetStreamRef]
type IGTReplayFetchTensor interface {
	IGTReplayRequest

	// Topic: Methods

	Slice() GTMTLTensorSlice
	SetSlice(value GTMTLTensorSlice)
	StreamRef() uint64
	SetStreamRef(value uint64)
}

// Init initializes the instance.
func (g GTReplayFetchTensor) Init() GTReplayFetchTensor {
	rv := objc.SendIfResponds[GTReplayFetchTensor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchTensor) Autorelease() GTReplayFetchTensor {
	rv := objc.SendIfResponds[GTReplayFetchTensor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchTensor creates a new GTReplayFetchTensor instance.
func NewGTReplayFetchTensor() GTReplayFetchTensor {
	class := getGTReplayFetchTensorClass()
	rv := objc.SendIfResponds[GTReplayFetchTensor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchTensorNoRequestID() GTReplayFetchTensor {
	instance := getGTReplayFetchTensorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchTensor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchTensorFromID(rv)
}

func NewGTReplayFetchTensorWithCoder(coder objectivec.IObject) GTReplayFetchTensor {
	instance := getGTReplayFetchTensorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchTensor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchTensorFromID(rv)
}

func (g GTReplayFetchTensor) Slice() GTMTLTensorSlice {
	rv := objc.SendIfResponds[GTMTLTensorSlice](g.ID, objc.Sel("slice"))
	return GTMTLTensorSlice(rv)
}
func (g GTReplayFetchTensor) SetSlice(value GTMTLTensorSlice) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSlice:"), value)
}
func (g GTReplayFetchTensor) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayFetchTensor) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
