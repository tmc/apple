// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayFetchModelInfo] class.
var (
	_GTMLReplayFetchModelInfoClass     GTMLReplayFetchModelInfoClass
	_GTMLReplayFetchModelInfoClassOnce sync.Once
)

func getGTMLReplayFetchModelInfoClass() GTMLReplayFetchModelInfoClass {
	_GTMLReplayFetchModelInfoClassOnce.Do(func() {
		_GTMLReplayFetchModelInfoClass = GTMLReplayFetchModelInfoClass{class: objc.GetClass("GTMLReplayFetchModelInfo")}
	})
	return _GTMLReplayFetchModelInfoClass
}

// GetGTMLReplayFetchModelInfoClass returns the class object for GTMLReplayFetchModelInfo.
func GetGTMLReplayFetchModelInfoClass() GTMLReplayFetchModelInfoClass {
	return getGTMLReplayFetchModelInfoClass()
}

type GTMLReplayFetchModelInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayFetchModelInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayFetchModelInfoClass) Alloc() GTMLReplayFetchModelInfo {
	rv := objc.SendIfResponds[GTMLReplayFetchModelInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayFetchModelInfo.SetCompletionHandler]
type GTMLReplayFetchModelInfo struct {
	GTMLReplayRequest
}

// GTMLReplayFetchModelInfoFromID constructs a [GTMLReplayFetchModelInfo] from an objc.ID.
func GTMLReplayFetchModelInfoFromID(id objc.ID) GTMLReplayFetchModelInfo {
	return GTMLReplayFetchModelInfo{GTMLReplayRequest: GTMLReplayRequestFromID(id)}
}

// Ensure GTMLReplayFetchModelInfo implements IGTMLReplayFetchModelInfo.
var _ IGTMLReplayFetchModelInfo = GTMLReplayFetchModelInfo{}

// An interface definition for the [GTMLReplayFetchModelInfo] class.
//
// # Methods
//
//   - [IGTMLReplayFetchModelInfo.SetCompletionHandler]
type IGTMLReplayFetchModelInfo interface {
	IGTMLReplayRequest

	// Topic: Methods

	SetCompletionHandler(handler ErrorHandler)
}

// Init initializes the instance.
func (g GTMLReplayFetchModelInfo) Init() GTMLReplayFetchModelInfo {
	rv := objc.SendIfResponds[GTMLReplayFetchModelInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayFetchModelInfo) Autorelease() GTMLReplayFetchModelInfo {
	rv := objc.SendIfResponds[GTMLReplayFetchModelInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayFetchModelInfo creates a new GTMLReplayFetchModelInfo instance.
func NewGTMLReplayFetchModelInfo() GTMLReplayFetchModelInfo {
	class := getGTMLReplayFetchModelInfoClass()
	rv := objc.SendIfResponds[GTMLReplayFetchModelInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayFetchModelInfoWithCoder(coder objectivec.IObject) GTMLReplayFetchModelInfo {
	instance := getGTMLReplayFetchModelInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchModelInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayFetchModelInfoFromID(rv)
}

func (g GTMLReplayFetchModelInfo) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}

// Set is a synchronous wrapper around [GTMLReplayFetchModelInfo.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayFetchModelInfo) Set(ctx context.Context) error {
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
