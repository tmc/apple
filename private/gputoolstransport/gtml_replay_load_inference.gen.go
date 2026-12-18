// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayLoadInference] class.
var (
	_GTMLReplayLoadInferenceClass     GTMLReplayLoadInferenceClass
	_GTMLReplayLoadInferenceClassOnce sync.Once
)

func getGTMLReplayLoadInferenceClass() GTMLReplayLoadInferenceClass {
	_GTMLReplayLoadInferenceClassOnce.Do(func() {
		_GTMLReplayLoadInferenceClass = GTMLReplayLoadInferenceClass{class: objc.GetClass("GTMLReplayLoadInference")}
	})
	return _GTMLReplayLoadInferenceClass
}

// GetGTMLReplayLoadInferenceClass returns the class object for GTMLReplayLoadInference.
func GetGTMLReplayLoadInferenceClass() GTMLReplayLoadInferenceClass {
	return getGTMLReplayLoadInferenceClass()
}

type GTMLReplayLoadInferenceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayLoadInferenceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayLoadInferenceClass) Alloc() GTMLReplayLoadInference {
	rv := objc.SendIfResponds[GTMLReplayLoadInference](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayLoadInference.InferenceId]
//   - [GTMLReplayLoadInference.SetInferenceId]
//   - [GTMLReplayLoadInference.SessionId]
//   - [GTMLReplayLoadInference.SetSessionId]
//   - [GTMLReplayLoadInference.SetCompletionHandler]
type GTMLReplayLoadInference struct {
	GTMLReplayRequest
}

// GTMLReplayLoadInferenceFromID constructs a [GTMLReplayLoadInference] from an objc.ID.
func GTMLReplayLoadInferenceFromID(id objc.ID) GTMLReplayLoadInference {
	return GTMLReplayLoadInference{GTMLReplayRequest: GTMLReplayRequestFromID(id)}
}

// Ensure GTMLReplayLoadInference implements IGTMLReplayLoadInference.
var _ IGTMLReplayLoadInference = GTMLReplayLoadInference{}

// An interface definition for the [GTMLReplayLoadInference] class.
//
// # Methods
//
//   - [IGTMLReplayLoadInference.InferenceId]
//   - [IGTMLReplayLoadInference.SetInferenceId]
//   - [IGTMLReplayLoadInference.SessionId]
//   - [IGTMLReplayLoadInference.SetSessionId]
//   - [IGTMLReplayLoadInference.SetCompletionHandler]
type IGTMLReplayLoadInference interface {
	IGTMLReplayRequest

	// Topic: Methods

	InferenceId() uint64
	SetInferenceId(value uint64)
	SessionId() uint64
	SetSessionId(value uint64)
	SetCompletionHandler(handler ErrorHandler)
}

// Init initializes the instance.
func (g GTMLReplayLoadInference) Init() GTMLReplayLoadInference {
	rv := objc.SendIfResponds[GTMLReplayLoadInference](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayLoadInference) Autorelease() GTMLReplayLoadInference {
	rv := objc.SendIfResponds[GTMLReplayLoadInference](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayLoadInference creates a new GTMLReplayLoadInference instance.
func NewGTMLReplayLoadInference() GTMLReplayLoadInference {
	class := getGTMLReplayLoadInferenceClass()
	rv := objc.SendIfResponds[GTMLReplayLoadInference](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayLoadInferenceWithCoder(coder objectivec.IObject) GTMLReplayLoadInference {
	instance := getGTMLReplayLoadInferenceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayLoadInference{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayLoadInferenceFromID(rv)
}

func (g GTMLReplayLoadInference) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}

func (g GTMLReplayLoadInference) InferenceId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inferenceId"))
	return rv
}
func (g GTMLReplayLoadInference) SetInferenceId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInferenceId:"), value)
}
func (g GTMLReplayLoadInference) SessionId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sessionId"))
	return rv
}
func (g GTMLReplayLoadInference) SetSessionId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionId:"), value)
}

// Set is a synchronous wrapper around [GTMLReplayLoadInference.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayLoadInference) Set(ctx context.Context) error {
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
