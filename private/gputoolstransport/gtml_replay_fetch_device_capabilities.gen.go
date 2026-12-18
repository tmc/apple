// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayFetchDeviceCapabilities] class.
var (
	_GTMLReplayFetchDeviceCapabilitiesClass     GTMLReplayFetchDeviceCapabilitiesClass
	_GTMLReplayFetchDeviceCapabilitiesClassOnce sync.Once
)

func getGTMLReplayFetchDeviceCapabilitiesClass() GTMLReplayFetchDeviceCapabilitiesClass {
	_GTMLReplayFetchDeviceCapabilitiesClassOnce.Do(func() {
		_GTMLReplayFetchDeviceCapabilitiesClass = GTMLReplayFetchDeviceCapabilitiesClass{class: objc.GetClass("GTMLReplayFetchDeviceCapabilities")}
	})
	return _GTMLReplayFetchDeviceCapabilitiesClass
}

// GetGTMLReplayFetchDeviceCapabilitiesClass returns the class object for GTMLReplayFetchDeviceCapabilities.
func GetGTMLReplayFetchDeviceCapabilitiesClass() GTMLReplayFetchDeviceCapabilitiesClass {
	return getGTMLReplayFetchDeviceCapabilitiesClass()
}

type GTMLReplayFetchDeviceCapabilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayFetchDeviceCapabilitiesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayFetchDeviceCapabilitiesClass) Alloc() GTMLReplayFetchDeviceCapabilities {
	rv := objc.SendIfResponds[GTMLReplayFetchDeviceCapabilities](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayFetchDeviceCapabilities.SetCompletionHandler]
type GTMLReplayFetchDeviceCapabilities struct {
	GTMLReplayRequest
}

// GTMLReplayFetchDeviceCapabilitiesFromID constructs a [GTMLReplayFetchDeviceCapabilities] from an objc.ID.
func GTMLReplayFetchDeviceCapabilitiesFromID(id objc.ID) GTMLReplayFetchDeviceCapabilities {
	return GTMLReplayFetchDeviceCapabilities{GTMLReplayRequest: GTMLReplayRequestFromID(id)}
}

// Ensure GTMLReplayFetchDeviceCapabilities implements IGTMLReplayFetchDeviceCapabilities.
var _ IGTMLReplayFetchDeviceCapabilities = GTMLReplayFetchDeviceCapabilities{}

// An interface definition for the [GTMLReplayFetchDeviceCapabilities] class.
//
// # Methods
//
//   - [IGTMLReplayFetchDeviceCapabilities.SetCompletionHandler]
type IGTMLReplayFetchDeviceCapabilities interface {
	IGTMLReplayRequest

	// Topic: Methods

	SetCompletionHandler(handler ErrorHandler)
}

// Init initializes the instance.
func (g GTMLReplayFetchDeviceCapabilities) Init() GTMLReplayFetchDeviceCapabilities {
	rv := objc.SendIfResponds[GTMLReplayFetchDeviceCapabilities](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayFetchDeviceCapabilities) Autorelease() GTMLReplayFetchDeviceCapabilities {
	rv := objc.SendIfResponds[GTMLReplayFetchDeviceCapabilities](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayFetchDeviceCapabilities creates a new GTMLReplayFetchDeviceCapabilities instance.
func NewGTMLReplayFetchDeviceCapabilities() GTMLReplayFetchDeviceCapabilities {
	class := getGTMLReplayFetchDeviceCapabilitiesClass()
	rv := objc.SendIfResponds[GTMLReplayFetchDeviceCapabilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayFetchDeviceCapabilitiesWithCoder(coder objectivec.IObject) GTMLReplayFetchDeviceCapabilities {
	instance := getGTMLReplayFetchDeviceCapabilitiesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchDeviceCapabilities{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayFetchDeviceCapabilitiesFromID(rv)
}

func (g GTMLReplayFetchDeviceCapabilities) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}

// Set is a synchronous wrapper around [GTMLReplayFetchDeviceCapabilities.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayFetchDeviceCapabilities) Set(ctx context.Context) error {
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
