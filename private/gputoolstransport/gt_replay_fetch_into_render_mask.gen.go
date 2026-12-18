// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchIntoRenderMask] class.
var (
	_GTReplayFetchIntoRenderMaskClass     GTReplayFetchIntoRenderMaskClass
	_GTReplayFetchIntoRenderMaskClassOnce sync.Once
)

func getGTReplayFetchIntoRenderMaskClass() GTReplayFetchIntoRenderMaskClass {
	_GTReplayFetchIntoRenderMaskClassOnce.Do(func() {
		_GTReplayFetchIntoRenderMaskClass = GTReplayFetchIntoRenderMaskClass{class: objc.GetClass("GTReplayFetchIntoRenderMask")}
	})
	return _GTReplayFetchIntoRenderMaskClass
}

// GetGTReplayFetchIntoRenderMaskClass returns the class object for GTReplayFetchIntoRenderMask.
func GetGTReplayFetchIntoRenderMaskClass() GTReplayFetchIntoRenderMaskClass {
	return getGTReplayFetchIntoRenderMaskClass()
}

type GTReplayFetchIntoRenderMaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchIntoRenderMaskClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchIntoRenderMaskClass) Alloc() GTReplayFetchIntoRenderMask {
	rv := objc.SendIfResponds[GTReplayFetchIntoRenderMask](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTReplayFetchIntoRenderMask struct {
	GTReplayFetchInto
}

// GTReplayFetchIntoRenderMaskFromID constructs a [GTReplayFetchIntoRenderMask] from an objc.ID.
func GTReplayFetchIntoRenderMaskFromID(id objc.ID) GTReplayFetchIntoRenderMask {
	return GTReplayFetchIntoRenderMask{GTReplayFetchInto: GTReplayFetchIntoFromID(id)}
}

// Ensure GTReplayFetchIntoRenderMask implements IGTReplayFetchIntoRenderMask.
var _ IGTReplayFetchIntoRenderMask = GTReplayFetchIntoRenderMask{}

// An interface definition for the [GTReplayFetchIntoRenderMask] class.
type IGTReplayFetchIntoRenderMask interface {
	IGTReplayFetchInto
}

// Init initializes the instance.
func (g GTReplayFetchIntoRenderMask) Init() GTReplayFetchIntoRenderMask {
	rv := objc.SendIfResponds[GTReplayFetchIntoRenderMask](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchIntoRenderMask) Autorelease() GTReplayFetchIntoRenderMask {
	rv := objc.SendIfResponds[GTReplayFetchIntoRenderMask](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchIntoRenderMask creates a new GTReplayFetchIntoRenderMask instance.
func NewGTReplayFetchIntoRenderMask() GTReplayFetchIntoRenderMask {
	class := getGTReplayFetchIntoRenderMaskClass()
	rv := objc.SendIfResponds[GTReplayFetchIntoRenderMask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchIntoRenderMaskNoRequestID() GTReplayFetchIntoRenderMask {
	instance := getGTReplayFetchIntoRenderMaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchIntoRenderMask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchIntoRenderMaskFromID(rv)
}

func NewGTReplayFetchIntoRenderMaskWithCoder(coder objectivec.IObject) GTReplayFetchIntoRenderMask {
	instance := getGTReplayFetchIntoRenderMaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchIntoRenderMask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchIntoRenderMaskFromID(rv)
}
