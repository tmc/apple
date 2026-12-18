// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [GTReplayRequestBatch.Priority]
//   - [GTReplayRequestBatch.SetPriority]
//   - [GTReplayRequestBatch.RequestID]
//   - [GTReplayRequestBatch.SetRequestID]
//   - [GTReplayRequestBatch.Requests]
//   - [GTReplayRequestBatch.SetRequests]
//   - [GTReplayRequestBatch.SetCompletionHandler]
//   - [GTReplayRequestBatch.InitNoRequestID]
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
//   - [IGTReplayRequestBatch.Priority]
//   - [IGTReplayRequestBatch.SetPriority]
//   - [IGTReplayRequestBatch.RequestID]
//   - [IGTReplayRequestBatch.SetRequestID]
//   - [IGTReplayRequestBatch.Requests]
//   - [IGTReplayRequestBatch.SetRequests]
//   - [IGTReplayRequestBatch.SetCompletionHandler]
//   - [IGTReplayRequestBatch.InitNoRequestID]
type IGTReplayRequestBatch interface {
	objectivec.IObject

	// Topic: Methods

	Priority() uint32
	SetPriority(value uint32)
	RequestID() uint64
	SetRequestID(value uint64)
	Requests() foundation.INSArray
	SetRequests(value foundation.INSArray)
	SetCompletionHandler(handler ErrorHandler)
	InitNoRequestID() GTReplayRequestBatch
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayRequestBatch{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayRequestBatchFromID(rv)
}

func (g GTReplayRequestBatch) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}
func (g GTReplayRequestBatch) InitNoRequestID() GTReplayRequestBatch {
	rv := objc.SendIfResponds[GTReplayRequestBatch](g.ID, objc.Sel("initNoRequestID"))
	return rv
}

func (g GTReplayRequestBatch) Priority() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("priority"))
	return rv
}
func (g GTReplayRequestBatch) SetPriority(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPriority:"), value)
}
func (g GTReplayRequestBatch) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTReplayRequestBatch) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
func (g GTReplayRequestBatch) Requests() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("requests"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTReplayRequestBatch) SetRequests(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequests:"), value)
}

// Set is a synchronous wrapper around [GTReplayRequestBatch.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTReplayRequestBatch) Set(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.SetCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
