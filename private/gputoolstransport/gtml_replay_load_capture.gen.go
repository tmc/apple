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

// The class instance for the [GTMLReplayLoadCapture] class.
var (
	_GTMLReplayLoadCaptureClass     GTMLReplayLoadCaptureClass
	_GTMLReplayLoadCaptureClassOnce sync.Once
)

func getGTMLReplayLoadCaptureClass() GTMLReplayLoadCaptureClass {
	_GTMLReplayLoadCaptureClassOnce.Do(func() {
		_GTMLReplayLoadCaptureClass = GTMLReplayLoadCaptureClass{class: objc.GetClass("GTMLReplayLoadCapture")}
	})
	return _GTMLReplayLoadCaptureClass
}

// GetGTMLReplayLoadCaptureClass returns the class object for GTMLReplayLoadCapture.
func GetGTMLReplayLoadCaptureClass() GTMLReplayLoadCaptureClass {
	return getGTMLReplayLoadCaptureClass()
}

type GTMLReplayLoadCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayLoadCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayLoadCaptureClass) Alloc() GTMLReplayLoadCapture {
	rv := objc.SendIfResponds[GTMLReplayLoadCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayLoadCapture.AssetURL]
//   - [GTMLReplayLoadCapture.SetAssetURL]
//   - [GTMLReplayLoadCapture.SetCompletionHandler]
type GTMLReplayLoadCapture struct {
	GTMLReplayRequest
}

// GTMLReplayLoadCaptureFromID constructs a [GTMLReplayLoadCapture] from an objc.ID.
func GTMLReplayLoadCaptureFromID(id objc.ID) GTMLReplayLoadCapture {
	return GTMLReplayLoadCapture{GTMLReplayRequest: GTMLReplayRequestFromID(id)}
}

// Ensure GTMLReplayLoadCapture implements IGTMLReplayLoadCapture.
var _ IGTMLReplayLoadCapture = GTMLReplayLoadCapture{}

// An interface definition for the [GTMLReplayLoadCapture] class.
//
// # Methods
//
//   - [IGTMLReplayLoadCapture.AssetURL]
//   - [IGTMLReplayLoadCapture.SetAssetURL]
//   - [IGTMLReplayLoadCapture.SetCompletionHandler]
type IGTMLReplayLoadCapture interface {
	IGTMLReplayRequest

	// Topic: Methods

	AssetURL() foundation.NSURL
	SetAssetURL(value foundation.NSURL)
	SetCompletionHandler(handler ErrorHandler)
}

// Init initializes the instance.
func (g GTMLReplayLoadCapture) Init() GTMLReplayLoadCapture {
	rv := objc.SendIfResponds[GTMLReplayLoadCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayLoadCapture) Autorelease() GTMLReplayLoadCapture {
	rv := objc.SendIfResponds[GTMLReplayLoadCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayLoadCapture creates a new GTMLReplayLoadCapture instance.
func NewGTMLReplayLoadCapture() GTMLReplayLoadCapture {
	class := getGTMLReplayLoadCaptureClass()
	rv := objc.SendIfResponds[GTMLReplayLoadCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayLoadCaptureWithCoder(coder objectivec.IObject) GTMLReplayLoadCapture {
	instance := getGTMLReplayLoadCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayLoadCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayLoadCaptureFromID(rv)
}

func (g GTMLReplayLoadCapture) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}

func (g GTMLReplayLoadCapture) AssetURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("assetURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTMLReplayLoadCapture) SetAssetURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAssetURL:"), value)
}

// Set is a synchronous wrapper around [GTMLReplayLoadCapture.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayLoadCapture) Set(ctx context.Context) error {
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
