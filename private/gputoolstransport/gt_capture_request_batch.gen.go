// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureRequestBatch] class.
var (
	_GTCaptureRequestBatchClass     GTCaptureRequestBatchClass
	_GTCaptureRequestBatchClassOnce sync.Once
)

func getGTCaptureRequestBatchClass() GTCaptureRequestBatchClass {
	_GTCaptureRequestBatchClassOnce.Do(func() {
		_GTCaptureRequestBatchClass = GTCaptureRequestBatchClass{class: objc.GetClass("GTCaptureRequestBatch")}
	})
	return _GTCaptureRequestBatchClass
}

// GetGTCaptureRequestBatchClass returns the class object for GTCaptureRequestBatch.
func GetGTCaptureRequestBatchClass() GTCaptureRequestBatchClass {
	return getGTCaptureRequestBatchClass()
}

type GTCaptureRequestBatchClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureRequestBatchClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureRequestBatchClass) Alloc() GTCaptureRequestBatch {
	rv := objc.SendIfResponds[GTCaptureRequestBatch](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureRequestBatch.EncodeWithCoder]
//   - [GTCaptureRequestBatch.InitWithRequestID]
//   - [GTCaptureRequestBatch.InitWithCoder]
//   - [GTCaptureRequestBatch.RequestID]
//   - [GTCaptureRequestBatch.SetRequestID]
//   - [GTCaptureRequestBatch.Requests]
//   - [GTCaptureRequestBatch.SetRequests]
//   - [GTCaptureRequestBatch.CompletionHandler]
//   - [GTCaptureRequestBatch.SetCompletionHandler]
type GTCaptureRequestBatch struct {
	objectivec.Object
}

// GTCaptureRequestBatchFromID constructs a [GTCaptureRequestBatch] from an objc.ID.
func GTCaptureRequestBatchFromID(id objc.ID) GTCaptureRequestBatch {
	return GTCaptureRequestBatch{objectivec.Object{ID: id}}
}

// Ensure GTCaptureRequestBatch implements IGTCaptureRequestBatch.
var _ IGTCaptureRequestBatch = GTCaptureRequestBatch{}

// An interface definition for the [GTCaptureRequestBatch] class.
//
// # Methods
//
//   - [IGTCaptureRequestBatch.EncodeWithCoder]
//   - [IGTCaptureRequestBatch.InitWithRequestID]
//   - [IGTCaptureRequestBatch.InitWithCoder]
//   - [IGTCaptureRequestBatch.RequestID]
//   - [IGTCaptureRequestBatch.SetRequestID]
//   - [IGTCaptureRequestBatch.Requests]
//   - [IGTCaptureRequestBatch.SetRequests]
//   - [IGTCaptureRequestBatch.CompletionHandler]
//   - [IGTCaptureRequestBatch.SetCompletionHandler]
type IGTCaptureRequestBatch interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithRequestID(id uint64) GTCaptureRequestBatch
	InitWithCoder(coder foundation.INSCoder) GTCaptureRequestBatch
	RequestID() uint64
	SetRequestID(value uint64)
	Requests() foundation.INSArray
	SetRequests(value foundation.INSArray)
	CompletionHandler() unsafe.Pointer
	SetCompletionHandler(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GTCaptureRequestBatch) Init() GTCaptureRequestBatch {
	rv := objc.SendIfResponds[GTCaptureRequestBatch](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureRequestBatch) Autorelease() GTCaptureRequestBatch {
	rv := objc.SendIfResponds[GTCaptureRequestBatch](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureRequestBatch creates a new GTCaptureRequestBatch instance.
func NewGTCaptureRequestBatch() GTCaptureRequestBatch {
	class := getGTCaptureRequestBatchClass()
	rv := objc.SendIfResponds[GTCaptureRequestBatch](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureRequestBatchWithCoder(coder objectivec.IObject) GTCaptureRequestBatch {
	instance := getGTCaptureRequestBatchClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureRequestBatchFromID(rv)
}

func NewGTCaptureRequestBatchWithRequestID(id uint64) GTCaptureRequestBatch {
	instance := getGTCaptureRequestBatchClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequestID:"), id)
	return GTCaptureRequestBatchFromID(rv)
}

func (g GTCaptureRequestBatch) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureRequestBatch) InitWithRequestID(id uint64) GTCaptureRequestBatch {
	rv := objc.SendIfResponds[GTCaptureRequestBatch](g.ID, objc.Sel("initWithRequestID:"), id)
	return rv
}
func (g GTCaptureRequestBatch) InitWithCoder(coder foundation.INSCoder) GTCaptureRequestBatch {
	rv := objc.SendIfResponds[GTCaptureRequestBatch](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (g GTCaptureRequestBatch) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTCaptureRequestBatch) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
func (g GTCaptureRequestBatch) Requests() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("requests"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTCaptureRequestBatch) SetRequests(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequests:"), value)
}
func (g GTCaptureRequestBatch) CompletionHandler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("completionHandler"))
	return rv
}
func (g GTCaptureRequestBatch) SetCompletionHandler(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), value)
}
