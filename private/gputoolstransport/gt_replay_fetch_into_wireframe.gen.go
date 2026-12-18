// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchIntoWireframe] class.
var (
	_GTReplayFetchIntoWireframeClass     GTReplayFetchIntoWireframeClass
	_GTReplayFetchIntoWireframeClassOnce sync.Once
)

func getGTReplayFetchIntoWireframeClass() GTReplayFetchIntoWireframeClass {
	_GTReplayFetchIntoWireframeClassOnce.Do(func() {
		_GTReplayFetchIntoWireframeClass = GTReplayFetchIntoWireframeClass{class: objc.GetClass("GTReplayFetchIntoWireframe")}
	})
	return _GTReplayFetchIntoWireframeClass
}

// GetGTReplayFetchIntoWireframeClass returns the class object for GTReplayFetchIntoWireframe.
func GetGTReplayFetchIntoWireframeClass() GTReplayFetchIntoWireframeClass {
	return getGTReplayFetchIntoWireframeClass()
}

type GTReplayFetchIntoWireframeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchIntoWireframeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchIntoWireframeClass) Alloc() GTReplayFetchIntoWireframe {
	rv := objc.SendIfResponds[GTReplayFetchIntoWireframe](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTReplayFetchIntoWireframe struct {
	GTReplayFetchInto
}

// GTReplayFetchIntoWireframeFromID constructs a [GTReplayFetchIntoWireframe] from an objc.ID.
func GTReplayFetchIntoWireframeFromID(id objc.ID) GTReplayFetchIntoWireframe {
	return GTReplayFetchIntoWireframe{GTReplayFetchInto: GTReplayFetchIntoFromID(id)}
}

// Ensure GTReplayFetchIntoWireframe implements IGTReplayFetchIntoWireframe.
var _ IGTReplayFetchIntoWireframe = GTReplayFetchIntoWireframe{}

// An interface definition for the [GTReplayFetchIntoWireframe] class.
type IGTReplayFetchIntoWireframe interface {
	IGTReplayFetchInto
}

// Init initializes the instance.
func (g GTReplayFetchIntoWireframe) Init() GTReplayFetchIntoWireframe {
	rv := objc.SendIfResponds[GTReplayFetchIntoWireframe](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchIntoWireframe) Autorelease() GTReplayFetchIntoWireframe {
	rv := objc.SendIfResponds[GTReplayFetchIntoWireframe](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchIntoWireframe creates a new GTReplayFetchIntoWireframe instance.
func NewGTReplayFetchIntoWireframe() GTReplayFetchIntoWireframe {
	class := getGTReplayFetchIntoWireframeClass()
	rv := objc.SendIfResponds[GTReplayFetchIntoWireframe](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchIntoWireframeNoRequestID() GTReplayFetchIntoWireframe {
	instance := getGTReplayFetchIntoWireframeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchIntoWireframe{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchIntoWireframeFromID(rv)
}

func NewGTReplayFetchIntoWireframeWithCoder(coder objectivec.IObject) GTReplayFetchIntoWireframe {
	instance := getGTReplayFetchIntoWireframeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchIntoWireframe{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchIntoWireframeFromID(rv)
}
