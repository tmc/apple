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

// The class instance for the [GTMLReplayLoadInputs] class.
var (
	_GTMLReplayLoadInputsClass     GTMLReplayLoadInputsClass
	_GTMLReplayLoadInputsClassOnce sync.Once
)

func getGTMLReplayLoadInputsClass() GTMLReplayLoadInputsClass {
	_GTMLReplayLoadInputsClassOnce.Do(func() {
		_GTMLReplayLoadInputsClass = GTMLReplayLoadInputsClass{class: objc.GetClass("GTMLReplayLoadInputs")}
	})
	return _GTMLReplayLoadInputsClass
}

// GetGTMLReplayLoadInputsClass returns the class object for GTMLReplayLoadInputs.
func GetGTMLReplayLoadInputsClass() GTMLReplayLoadInputsClass {
	return getGTMLReplayLoadInputsClass()
}

type GTMLReplayLoadInputsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayLoadInputsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayLoadInputsClass) Alloc() GTMLReplayLoadInputs {
	rv := objc.SendIfResponds[GTMLReplayLoadInputs](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayLoadInputs.EntryPoint]
//   - [GTMLReplayLoadInputs.SetEntryPoint]
//   - [GTMLReplayLoadInputs.Inputs]
//   - [GTMLReplayLoadInputs.SetInputs]
//   - [GTMLReplayLoadInputs.SetCompletionHandler]
type GTMLReplayLoadInputs struct {
	GTMLReplayRequest
}

// GTMLReplayLoadInputsFromID constructs a [GTMLReplayLoadInputs] from an objc.ID.
func GTMLReplayLoadInputsFromID(id objc.ID) GTMLReplayLoadInputs {
	return GTMLReplayLoadInputs{GTMLReplayRequest: GTMLReplayRequestFromID(id)}
}

// Ensure GTMLReplayLoadInputs implements IGTMLReplayLoadInputs.
var _ IGTMLReplayLoadInputs = GTMLReplayLoadInputs{}

// An interface definition for the [GTMLReplayLoadInputs] class.
//
// # Methods
//
//   - [IGTMLReplayLoadInputs.EntryPoint]
//   - [IGTMLReplayLoadInputs.SetEntryPoint]
//   - [IGTMLReplayLoadInputs.Inputs]
//   - [IGTMLReplayLoadInputs.SetInputs]
//   - [IGTMLReplayLoadInputs.SetCompletionHandler]
type IGTMLReplayLoadInputs interface {
	IGTMLReplayRequest

	// Topic: Methods

	EntryPoint() string
	SetEntryPoint(value string)
	Inputs() foundation.INSArray
	SetInputs(value foundation.INSArray)
	SetCompletionHandler(handler ErrorHandler)
}

// Init initializes the instance.
func (g GTMLReplayLoadInputs) Init() GTMLReplayLoadInputs {
	rv := objc.SendIfResponds[GTMLReplayLoadInputs](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayLoadInputs) Autorelease() GTMLReplayLoadInputs {
	rv := objc.SendIfResponds[GTMLReplayLoadInputs](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayLoadInputs creates a new GTMLReplayLoadInputs instance.
func NewGTMLReplayLoadInputs() GTMLReplayLoadInputs {
	class := getGTMLReplayLoadInputsClass()
	rv := objc.SendIfResponds[GTMLReplayLoadInputs](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayLoadInputsWithCoder(coder objectivec.IObject) GTMLReplayLoadInputs {
	instance := getGTMLReplayLoadInputsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayLoadInputs{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayLoadInputsFromID(rv)
}

func (g GTMLReplayLoadInputs) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}

func (g GTMLReplayLoadInputs) EntryPoint() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("entryPoint"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLReplayLoadInputs) SetEntryPoint(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEntryPoint:"), objc.String(value))
}
func (g GTMLReplayLoadInputs) Inputs() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("inputs"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMLReplayLoadInputs) SetInputs(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputs:"), value)
}

// Set is a synchronous wrapper around [GTMLReplayLoadInputs.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayLoadInputs) Set(ctx context.Context) error {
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
