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
//   - [GTTelemetryRequestBatch.RequestID]
//   - [GTTelemetryRequestBatch.SetRequestID]
//   - [GTTelemetryRequestBatch.Requests]
//   - [GTTelemetryRequestBatch.SetRequests]
//   - [GTTelemetryRequestBatch.SetCompletionHandler]
//   - [GTTelemetryRequestBatch.InitNoRequestID]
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
//   - [IGTTelemetryRequestBatch.RequestID]
//   - [IGTTelemetryRequestBatch.SetRequestID]
//   - [IGTTelemetryRequestBatch.Requests]
//   - [IGTTelemetryRequestBatch.SetRequests]
//   - [IGTTelemetryRequestBatch.SetCompletionHandler]
//   - [IGTTelemetryRequestBatch.InitNoRequestID]
type IGTTelemetryRequestBatch interface {
	objectivec.IObject

	// Topic: Methods

	RequestID() uint64
	SetRequestID(value uint64)
	Requests() foundation.INSArray
	SetRequests(value foundation.INSArray)
	SetCompletionHandler(handler ErrorHandler)
	InitNoRequestID() GTTelemetryRequestBatch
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryRequestBatch{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTTelemetryRequestBatchFromID(rv)
}

func (g GTTelemetryRequestBatch) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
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

// Set is a synchronous wrapper around [GTTelemetryRequestBatch.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTelemetryRequestBatch) Set(ctx context.Context) error {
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
