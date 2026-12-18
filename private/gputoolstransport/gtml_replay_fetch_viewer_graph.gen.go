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

// The class instance for the [GTMLReplayFetchViewerGraph] class.
var (
	_GTMLReplayFetchViewerGraphClass     GTMLReplayFetchViewerGraphClass
	_GTMLReplayFetchViewerGraphClassOnce sync.Once
)

func getGTMLReplayFetchViewerGraphClass() GTMLReplayFetchViewerGraphClass {
	_GTMLReplayFetchViewerGraphClassOnce.Do(func() {
		_GTMLReplayFetchViewerGraphClass = GTMLReplayFetchViewerGraphClass{class: objc.GetClass("GTMLReplayFetchViewerGraph")}
	})
	return _GTMLReplayFetchViewerGraphClass
}

// GetGTMLReplayFetchViewerGraphClass returns the class object for GTMLReplayFetchViewerGraph.
func GetGTMLReplayFetchViewerGraphClass() GTMLReplayFetchViewerGraphClass {
	return getGTMLReplayFetchViewerGraphClass()
}

type GTMLReplayFetchViewerGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayFetchViewerGraphClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayFetchViewerGraphClass) Alloc() GTMLReplayFetchViewerGraph {
	rv := objc.SendIfResponds[GTMLReplayFetchViewerGraph](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayFetchViewerGraph.EntryPoint]
//   - [GTMLReplayFetchViewerGraph.SetEntryPoint]
//   - [GTMLReplayFetchViewerGraph.SetCompletionHandler]
type GTMLReplayFetchViewerGraph struct {
	GTMLReplayRequest
}

// GTMLReplayFetchViewerGraphFromID constructs a [GTMLReplayFetchViewerGraph] from an objc.ID.
func GTMLReplayFetchViewerGraphFromID(id objc.ID) GTMLReplayFetchViewerGraph {
	return GTMLReplayFetchViewerGraph{GTMLReplayRequest: GTMLReplayRequestFromID(id)}
}

// Ensure GTMLReplayFetchViewerGraph implements IGTMLReplayFetchViewerGraph.
var _ IGTMLReplayFetchViewerGraph = GTMLReplayFetchViewerGraph{}

// An interface definition for the [GTMLReplayFetchViewerGraph] class.
//
// # Methods
//
//   - [IGTMLReplayFetchViewerGraph.EntryPoint]
//   - [IGTMLReplayFetchViewerGraph.SetEntryPoint]
//   - [IGTMLReplayFetchViewerGraph.SetCompletionHandler]
type IGTMLReplayFetchViewerGraph interface {
	IGTMLReplayRequest

	// Topic: Methods

	EntryPoint() string
	SetEntryPoint(value string)
	SetCompletionHandler(handler ErrorHandler)
}

// Init initializes the instance.
func (g GTMLReplayFetchViewerGraph) Init() GTMLReplayFetchViewerGraph {
	rv := objc.SendIfResponds[GTMLReplayFetchViewerGraph](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayFetchViewerGraph) Autorelease() GTMLReplayFetchViewerGraph {
	rv := objc.SendIfResponds[GTMLReplayFetchViewerGraph](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayFetchViewerGraph creates a new GTMLReplayFetchViewerGraph instance.
func NewGTMLReplayFetchViewerGraph() GTMLReplayFetchViewerGraph {
	class := getGTMLReplayFetchViewerGraphClass()
	rv := objc.SendIfResponds[GTMLReplayFetchViewerGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayFetchViewerGraphWithCoder(coder objectivec.IObject) GTMLReplayFetchViewerGraph {
	instance := getGTMLReplayFetchViewerGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchViewerGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayFetchViewerGraphFromID(rv)
}

func (g GTMLReplayFetchViewerGraph) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}

func (g GTMLReplayFetchViewerGraph) EntryPoint() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("entryPoint"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLReplayFetchViewerGraph) SetEntryPoint(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEntryPoint:"), objc.String(value))
}

// Set is a synchronous wrapper around [GTMLReplayFetchViewerGraph.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayFetchViewerGraph) Set(ctx context.Context) error {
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
