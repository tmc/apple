// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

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
//   - [GTReplayFetchTensor.DispatchUID]
//   - [GTReplayFetchTensor.SetDispatchUID]
//   - [GTReplayFetchTensor.StreamRef]
//   - [GTReplayFetchTensor.SetStreamRef]
//   - [GTReplayFetchTensor.Slice]
//   - [GTReplayFetchTensor.SetSlice]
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
//   - [IGTReplayFetchTensor.DispatchUID]
//   - [IGTReplayFetchTensor.SetDispatchUID]
//   - [IGTReplayFetchTensor.StreamRef]
//   - [IGTReplayFetchTensor.SetStreamRef]
//   - [IGTReplayFetchTensor.Slice]
//   - [IGTReplayFetchTensor.SetSlice]
type IGTReplayFetchTensor interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
	Slice() unsafe.Pointer
	SetSlice(value unsafe.Pointer)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchTensorFromID(rv)
}

func NewGTReplayFetchTensorWithCoder(coder objectivec.IObject) GTReplayFetchTensor {
	instance := getGTReplayFetchTensorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchTensorFromID(rv)
}

func (g GTReplayFetchTensor) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayFetchTensor) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayFetchTensor) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayFetchTensor) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
func (g GTReplayFetchTensor) Slice() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("slice"))
	return rv
}
func (g GTReplayFetchTensor) SetSlice(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSlice:"), value)
}
