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

// The class instance for the [GTMLReplayFetchIntermediates] class.
var (
	_GTMLReplayFetchIntermediatesClass     GTMLReplayFetchIntermediatesClass
	_GTMLReplayFetchIntermediatesClassOnce sync.Once
)

func getGTMLReplayFetchIntermediatesClass() GTMLReplayFetchIntermediatesClass {
	_GTMLReplayFetchIntermediatesClassOnce.Do(func() {
		_GTMLReplayFetchIntermediatesClass = GTMLReplayFetchIntermediatesClass{class: objc.GetClass("GTMLReplayFetchIntermediates")}
	})
	return _GTMLReplayFetchIntermediatesClass
}

// GetGTMLReplayFetchIntermediatesClass returns the class object for GTMLReplayFetchIntermediates.
func GetGTMLReplayFetchIntermediatesClass() GTMLReplayFetchIntermediatesClass {
	return getGTMLReplayFetchIntermediatesClass()
}

type GTMLReplayFetchIntermediatesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayFetchIntermediatesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayFetchIntermediatesClass) Alloc() GTMLReplayFetchIntermediates {
	rv := objc.SendIfResponds[GTMLReplayFetchIntermediates](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayFetchIntermediates.CompileIdentifiers]
//   - [GTMLReplayFetchIntermediates.SetCompileIdentifiers]
//   - [GTMLReplayFetchIntermediates.EntryPoint]
//   - [GTMLReplayFetchIntermediates.SetEntryPoint]
//   - [GTMLReplayFetchIntermediates.SetCompletionHandler]
//   - [GTMLReplayFetchIntermediates.SetIntermediateHandler]
type GTMLReplayFetchIntermediates struct {
	GTMLReplayRequest
}

// GTMLReplayFetchIntermediatesFromID constructs a [GTMLReplayFetchIntermediates] from an objc.ID.
func GTMLReplayFetchIntermediatesFromID(id objc.ID) GTMLReplayFetchIntermediates {
	return GTMLReplayFetchIntermediates{GTMLReplayRequest: GTMLReplayRequestFromID(id)}
}

// Ensure GTMLReplayFetchIntermediates implements IGTMLReplayFetchIntermediates.
var _ IGTMLReplayFetchIntermediates = GTMLReplayFetchIntermediates{}

// An interface definition for the [GTMLReplayFetchIntermediates] class.
//
// # Methods
//
//   - [IGTMLReplayFetchIntermediates.CompileIdentifiers]
//   - [IGTMLReplayFetchIntermediates.SetCompileIdentifiers]
//   - [IGTMLReplayFetchIntermediates.EntryPoint]
//   - [IGTMLReplayFetchIntermediates.SetEntryPoint]
//   - [IGTMLReplayFetchIntermediates.SetCompletionHandler]
//   - [IGTMLReplayFetchIntermediates.SetIntermediateHandler]
type IGTMLReplayFetchIntermediates interface {
	IGTMLReplayRequest

	// Topic: Methods

	CompileIdentifiers() foundation.INSArray
	SetCompileIdentifiers(value foundation.INSArray)
	EntryPoint() string
	SetEntryPoint(value string)
	SetCompletionHandler(handler ErrorHandler)
	SetIntermediateHandler(handler VoidHandler)
}

// Init initializes the instance.
func (g GTMLReplayFetchIntermediates) Init() GTMLReplayFetchIntermediates {
	rv := objc.SendIfResponds[GTMLReplayFetchIntermediates](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayFetchIntermediates) Autorelease() GTMLReplayFetchIntermediates {
	rv := objc.SendIfResponds[GTMLReplayFetchIntermediates](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayFetchIntermediates creates a new GTMLReplayFetchIntermediates instance.
func NewGTMLReplayFetchIntermediates() GTMLReplayFetchIntermediates {
	class := getGTMLReplayFetchIntermediatesClass()
	rv := objc.SendIfResponds[GTMLReplayFetchIntermediates](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayFetchIntermediatesWithCoder(coder objectivec.IObject) GTMLReplayFetchIntermediates {
	instance := getGTMLReplayFetchIntermediatesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchIntermediates{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayFetchIntermediatesFromID(rv)
}

func (g GTMLReplayFetchIntermediates) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}
func (g GTMLReplayFetchIntermediates) SetIntermediateHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIntermediateHandler:"), _block0)
}

func (g GTMLReplayFetchIntermediates) CompileIdentifiers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("compileIdentifiers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMLReplayFetchIntermediates) SetCompileIdentifiers(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompileIdentifiers:"), value)
}
func (g GTMLReplayFetchIntermediates) EntryPoint() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("entryPoint"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLReplayFetchIntermediates) SetEntryPoint(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEntryPoint:"), objc.String(value))
}

// Set is a synchronous wrapper around [GTMLReplayFetchIntermediates.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayFetchIntermediates) Set(ctx context.Context) error {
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

// SetIntermediateHandlerSync is a synchronous wrapper around [GTMLReplayFetchIntermediates.SetIntermediateHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayFetchIntermediates) SetIntermediateHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetIntermediateHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
