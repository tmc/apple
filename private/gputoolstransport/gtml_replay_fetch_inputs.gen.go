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

// The class instance for the [GTMLReplayFetchInputs] class.
var (
	_GTMLReplayFetchInputsClass     GTMLReplayFetchInputsClass
	_GTMLReplayFetchInputsClassOnce sync.Once
)

func getGTMLReplayFetchInputsClass() GTMLReplayFetchInputsClass {
	_GTMLReplayFetchInputsClassOnce.Do(func() {
		_GTMLReplayFetchInputsClass = GTMLReplayFetchInputsClass{class: objc.GetClass("GTMLReplayFetchInputs")}
	})
	return _GTMLReplayFetchInputsClass
}

// GetGTMLReplayFetchInputsClass returns the class object for GTMLReplayFetchInputs.
func GetGTMLReplayFetchInputsClass() GTMLReplayFetchInputsClass {
	return getGTMLReplayFetchInputsClass()
}

type GTMLReplayFetchInputsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayFetchInputsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayFetchInputsClass) Alloc() GTMLReplayFetchInputs {
	rv := objc.SendIfResponds[GTMLReplayFetchInputs](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayFetchInputs.EntryPoint]
//   - [GTMLReplayFetchInputs.SetEntryPoint]
//   - [GTMLReplayFetchInputs.FetchInputContents]
//   - [GTMLReplayFetchInputs.SetFetchInputContents]
//   - [GTMLReplayFetchInputs.SetCompletionHandler]
type GTMLReplayFetchInputs struct {
	GTMLReplayRequest
}

// GTMLReplayFetchInputsFromID constructs a [GTMLReplayFetchInputs] from an objc.ID.
func GTMLReplayFetchInputsFromID(id objc.ID) GTMLReplayFetchInputs {
	return GTMLReplayFetchInputs{GTMLReplayRequest: GTMLReplayRequestFromID(id)}
}

// Ensure GTMLReplayFetchInputs implements IGTMLReplayFetchInputs.
var _ IGTMLReplayFetchInputs = GTMLReplayFetchInputs{}

// An interface definition for the [GTMLReplayFetchInputs] class.
//
// # Methods
//
//   - [IGTMLReplayFetchInputs.EntryPoint]
//   - [IGTMLReplayFetchInputs.SetEntryPoint]
//   - [IGTMLReplayFetchInputs.FetchInputContents]
//   - [IGTMLReplayFetchInputs.SetFetchInputContents]
//   - [IGTMLReplayFetchInputs.SetCompletionHandler]
type IGTMLReplayFetchInputs interface {
	IGTMLReplayRequest

	// Topic: Methods

	EntryPoint() string
	SetEntryPoint(value string)
	FetchInputContents() bool
	SetFetchInputContents(value bool)
	SetCompletionHandler(handler ErrorHandler)
}

// Init initializes the instance.
func (g GTMLReplayFetchInputs) Init() GTMLReplayFetchInputs {
	rv := objc.SendIfResponds[GTMLReplayFetchInputs](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayFetchInputs) Autorelease() GTMLReplayFetchInputs {
	rv := objc.SendIfResponds[GTMLReplayFetchInputs](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayFetchInputs creates a new GTMLReplayFetchInputs instance.
func NewGTMLReplayFetchInputs() GTMLReplayFetchInputs {
	class := getGTMLReplayFetchInputsClass()
	rv := objc.SendIfResponds[GTMLReplayFetchInputs](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayFetchInputsWithCoder(coder objectivec.IObject) GTMLReplayFetchInputs {
	instance := getGTMLReplayFetchInputsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchInputs{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayFetchInputsFromID(rv)
}

func (g GTMLReplayFetchInputs) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}

func (g GTMLReplayFetchInputs) EntryPoint() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("entryPoint"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLReplayFetchInputs) SetEntryPoint(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEntryPoint:"), objc.String(value))
}
func (g GTMLReplayFetchInputs) FetchInputContents() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("fetchInputContents"))
	return rv
}
func (g GTMLReplayFetchInputs) SetFetchInputContents(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFetchInputContents:"), value)
}

// Set is a synchronous wrapper around [GTMLReplayFetchInputs.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayFetchInputs) Set(ctx context.Context) error {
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
