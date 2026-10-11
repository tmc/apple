// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryRequestBatch] class.
var (
	_GTTelemetryRequestBatchClass     GTTelemetryRequestBatchClass
	_GTTelemetryRequestBatchClassOnce sync.Once
)

func getGTTelemetryRequestBatchClass() GTTelemetryRequestBatchClass {
	_GTTelemetryRequestBatchClassOnce.Do(func() {
		_GTTelemetryRequestBatchClass = GTTelemetryRequestBatchClass{class: objc.GetClass("GTTelemetryRequestBatch")}
	})
	return _GTTelemetryRequestBatchClass
}

// GetGTTelemetryRequestBatchClass returns the class object for GTTelemetryRequestBatch.
func GetGTTelemetryRequestBatchClass() GTTelemetryRequestBatchClass {
	return getGTTelemetryRequestBatchClass()
}

type GTTelemetryRequestBatchClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryRequestBatchClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryRequestBatchClass) Alloc() GTTelemetryRequestBatch {
	rv := objc.SendIfResponds[GTTelemetryRequestBatch](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryRequestBatch.InitNoRequestID]
//   - [GTTelemetryRequestBatch.RequestID]
//   - [GTTelemetryRequestBatch.SetRequestID]
//   - [GTTelemetryRequestBatch.Requests]
//   - [GTTelemetryRequestBatch.SetRequests]
//   - [GTTelemetryRequestBatch.CompletionHandler]
//   - [GTTelemetryRequestBatch.SetCompletionHandler]
type GTTelemetryRequestBatch struct {
	objectivec.Object
}

// GTTelemetryRequestBatchFromID constructs a [GTTelemetryRequestBatch] from an objc.ID.
func GTTelemetryRequestBatchFromID(id objc.ID) GTTelemetryRequestBatch {
	return GTTelemetryRequestBatch{objectivec.Object{ID: id}}
}

// Ensure GTTelemetryRequestBatch implements IGTTelemetryRequestBatch.
var _ IGTTelemetryRequestBatch = GTTelemetryRequestBatch{}

// An interface definition for the [GTTelemetryRequestBatch] class.
//
// # Methods
//
//   - [IGTTelemetryRequestBatch.InitNoRequestID]
//   - [IGTTelemetryRequestBatch.RequestID]
//   - [IGTTelemetryRequestBatch.SetRequestID]
//   - [IGTTelemetryRequestBatch.Requests]
//   - [IGTTelemetryRequestBatch.SetRequests]
//   - [IGTTelemetryRequestBatch.CompletionHandler]
//   - [IGTTelemetryRequestBatch.SetCompletionHandler]
type IGTTelemetryRequestBatch interface {
	objectivec.IObject

	// Topic: Methods

	InitNoRequestID() GTTelemetryRequestBatch
	RequestID() uint64
	SetRequestID(value uint64)
	Requests() foundation.INSArray
	SetRequests(value foundation.INSArray)
	CompletionHandler() unsafe.Pointer
	SetCompletionHandler(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GTTelemetryRequestBatch) Init() GTTelemetryRequestBatch {
	rv := objc.SendIfResponds[GTTelemetryRequestBatch](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryRequestBatch) Autorelease() GTTelemetryRequestBatch {
	rv := objc.SendIfResponds[GTTelemetryRequestBatch](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryRequestBatch creates a new GTTelemetryRequestBatch instance.
func NewGTTelemetryRequestBatch() GTTelemetryRequestBatch {
	class := getGTTelemetryRequestBatchClass()
	rv := objc.SendIfResponds[GTTelemetryRequestBatch](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryRequestBatchNoRequestID() GTTelemetryRequestBatch {
	instance := getGTTelemetryRequestBatchClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTTelemetryRequestBatchFromID(rv)
}

func (g GTTelemetryRequestBatch) InitNoRequestID() GTTelemetryRequestBatch {
	rv := objc.SendIfResponds[GTTelemetryRequestBatch](g.ID, objc.Sel("initNoRequestID"))
	return rv
}

func (g GTTelemetryRequestBatch) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTTelemetryRequestBatch) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
func (g GTTelemetryRequestBatch) Requests() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("requests"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTTelemetryRequestBatch) SetRequests(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequests:"), value)
}
func (g GTTelemetryRequestBatch) CompletionHandler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("completionHandler"))
	return rv
}
func (g GTTelemetryRequestBatch) SetCompletionHandler(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), value)
}
