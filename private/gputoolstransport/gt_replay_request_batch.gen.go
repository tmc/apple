// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayRequestBatch] class.
var (
	_GTReplayRequestBatchClass     GTReplayRequestBatchClass
	_GTReplayRequestBatchClassOnce sync.Once
)

func getGTReplayRequestBatchClass() GTReplayRequestBatchClass {
	_GTReplayRequestBatchClassOnce.Do(func() {
		_GTReplayRequestBatchClass = GTReplayRequestBatchClass{class: objc.GetClass("GTReplayRequestBatch")}
	})
	return _GTReplayRequestBatchClass
}

// GetGTReplayRequestBatchClass returns the class object for GTReplayRequestBatch.
func GetGTReplayRequestBatchClass() GTReplayRequestBatchClass {
	return getGTReplayRequestBatchClass()
}

type GTReplayRequestBatchClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayRequestBatchClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayRequestBatchClass) Alloc() GTReplayRequestBatch {
	rv := objc.SendIfResponds[GTReplayRequestBatch](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayRequestBatch.InitNoRequestID]
//   - [GTReplayRequestBatch.RequestID]
//   - [GTReplayRequestBatch.SetRequestID]
//   - [GTReplayRequestBatch.Priority]
//   - [GTReplayRequestBatch.SetPriority]
//   - [GTReplayRequestBatch.Requests]
//   - [GTReplayRequestBatch.SetRequests]
//   - [GTReplayRequestBatch.CompletionHandler]
//   - [GTReplayRequestBatch.SetCompletionHandler]
type GTReplayRequestBatch struct {
	objectivec.Object
}

// GTReplayRequestBatchFromID constructs a [GTReplayRequestBatch] from an objc.ID.
func GTReplayRequestBatchFromID(id objc.ID) GTReplayRequestBatch {
	return GTReplayRequestBatch{objectivec.Object{ID: id}}
}

// Ensure GTReplayRequestBatch implements IGTReplayRequestBatch.
var _ IGTReplayRequestBatch = GTReplayRequestBatch{}

// An interface definition for the [GTReplayRequestBatch] class.
//
// # Methods
//
//   - [IGTReplayRequestBatch.InitNoRequestID]
//   - [IGTReplayRequestBatch.RequestID]
//   - [IGTReplayRequestBatch.SetRequestID]
//   - [IGTReplayRequestBatch.Priority]
//   - [IGTReplayRequestBatch.SetPriority]
//   - [IGTReplayRequestBatch.Requests]
//   - [IGTReplayRequestBatch.SetRequests]
//   - [IGTReplayRequestBatch.CompletionHandler]
//   - [IGTReplayRequestBatch.SetCompletionHandler]
type IGTReplayRequestBatch interface {
	objectivec.IObject

	// Topic: Methods

	InitNoRequestID() GTReplayRequestBatch
	RequestID() uint64
	SetRequestID(value uint64)
	Priority() uint32
	SetPriority(value uint32)
	Requests() foundation.INSArray
	SetRequests(value foundation.INSArray)
	CompletionHandler() unsafe.Pointer
	SetCompletionHandler(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GTReplayRequestBatch) Init() GTReplayRequestBatch {
	rv := objc.SendIfResponds[GTReplayRequestBatch](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayRequestBatch) Autorelease() GTReplayRequestBatch {
	rv := objc.SendIfResponds[GTReplayRequestBatch](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayRequestBatch creates a new GTReplayRequestBatch instance.
func NewGTReplayRequestBatch() GTReplayRequestBatch {
	class := getGTReplayRequestBatchClass()
	rv := objc.SendIfResponds[GTReplayRequestBatch](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayRequestBatchNoRequestID() GTReplayRequestBatch {
	instance := getGTReplayRequestBatchClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayRequestBatchFromID(rv)
}

func (g GTReplayRequestBatch) InitNoRequestID() GTReplayRequestBatch {
	rv := objc.SendIfResponds[GTReplayRequestBatch](g.ID, objc.Sel("initNoRequestID"))
	return rv
}

func (g GTReplayRequestBatch) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTReplayRequestBatch) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
func (g GTReplayRequestBatch) Priority() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("priority"))
	return rv
}
func (g GTReplayRequestBatch) SetPriority(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPriority:"), value)
}
func (g GTReplayRequestBatch) Requests() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("requests"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTReplayRequestBatch) SetRequests(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequests:"), value)
}
func (g GTReplayRequestBatch) CompletionHandler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("completionHandler"))
	return rv
}
func (g GTReplayRequestBatch) SetCompletionHandler(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), value)
}
