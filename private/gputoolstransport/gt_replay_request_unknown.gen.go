// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayRequestUnknown] class.
var (
	_GTReplayRequestUnknownClass     GTReplayRequestUnknownClass
	_GTReplayRequestUnknownClassOnce sync.Once
)

func getGTReplayRequestUnknownClass() GTReplayRequestUnknownClass {
	_GTReplayRequestUnknownClassOnce.Do(func() {
		_GTReplayRequestUnknownClass = GTReplayRequestUnknownClass{class: objc.GetClass("GTReplayRequestUnknown")}
	})
	return _GTReplayRequestUnknownClass
}

// GetGTReplayRequestUnknownClass returns the class object for GTReplayRequestUnknown.
func GetGTReplayRequestUnknownClass() GTReplayRequestUnknownClass {
	return getGTReplayRequestUnknownClass()
}

type GTReplayRequestUnknownClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayRequestUnknownClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayRequestUnknownClass) Alloc() GTReplayRequestUnknown {
	rv := objc.SendIfResponds[GTReplayRequestUnknown](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTReplayRequestUnknown struct {
	GTReplayRequest
}

// GTReplayRequestUnknownFromID constructs a [GTReplayRequestUnknown] from an objc.ID.
func GTReplayRequestUnknownFromID(id objc.ID) GTReplayRequestUnknown {
	return GTReplayRequestUnknown{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayRequestUnknown implements IGTReplayRequestUnknown.
var _ IGTReplayRequestUnknown = GTReplayRequestUnknown{}

// An interface definition for the [GTReplayRequestUnknown] class.
type IGTReplayRequestUnknown interface {
	IGTReplayRequest
}

// Init initializes the instance.
func (g GTReplayRequestUnknown) Init() GTReplayRequestUnknown {
	rv := objc.SendIfResponds[GTReplayRequestUnknown](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayRequestUnknown) Autorelease() GTReplayRequestUnknown {
	rv := objc.SendIfResponds[GTReplayRequestUnknown](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayRequestUnknown creates a new GTReplayRequestUnknown instance.
func NewGTReplayRequestUnknown() GTReplayRequestUnknown {
	class := getGTReplayRequestUnknownClass()
	rv := objc.SendIfResponds[GTReplayRequestUnknown](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayRequestUnknownNoRequestID() GTReplayRequestUnknown {
	instance := getGTReplayRequestUnknownClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayRequestUnknown{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayRequestUnknownFromID(rv)
}

func NewGTReplayRequestUnknownWithCoder(coder objectivec.IObject) GTReplayRequestUnknown {
	instance := getGTReplayRequestUnknownClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayRequestUnknown{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayRequestUnknownFromID(rv)
}
