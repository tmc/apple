// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayQueryDerivedCounters] class.
var (
	_GTReplayQueryDerivedCountersClass     GTReplayQueryDerivedCountersClass
	_GTReplayQueryDerivedCountersClassOnce sync.Once
)

func getGTReplayQueryDerivedCountersClass() GTReplayQueryDerivedCountersClass {
	_GTReplayQueryDerivedCountersClassOnce.Do(func() {
		_GTReplayQueryDerivedCountersClass = GTReplayQueryDerivedCountersClass{class: objc.GetClass("GTReplayQueryDerivedCounters")}
	})
	return _GTReplayQueryDerivedCountersClass
}

// GetGTReplayQueryDerivedCountersClass returns the class object for GTReplayQueryDerivedCounters.
func GetGTReplayQueryDerivedCountersClass() GTReplayQueryDerivedCountersClass {
	return getGTReplayQueryDerivedCountersClass()
}

type GTReplayQueryDerivedCountersClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayQueryDerivedCountersClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayQueryDerivedCountersClass) Alloc() GTReplayQueryDerivedCounters {
	rv := objc.SendIfResponds[GTReplayQueryDerivedCounters](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTReplayQueryDerivedCounters struct {
	GTReplayRequest
}

// GTReplayQueryDerivedCountersFromID constructs a [GTReplayQueryDerivedCounters] from an objc.ID.
func GTReplayQueryDerivedCountersFromID(id objc.ID) GTReplayQueryDerivedCounters {
	return GTReplayQueryDerivedCounters{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayQueryDerivedCounters implements IGTReplayQueryDerivedCounters.
var _ IGTReplayQueryDerivedCounters = GTReplayQueryDerivedCounters{}

// An interface definition for the [GTReplayQueryDerivedCounters] class.
type IGTReplayQueryDerivedCounters interface {
	IGTReplayRequest
}

// Init initializes the instance.
func (g GTReplayQueryDerivedCounters) Init() GTReplayQueryDerivedCounters {
	rv := objc.SendIfResponds[GTReplayQueryDerivedCounters](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayQueryDerivedCounters) Autorelease() GTReplayQueryDerivedCounters {
	rv := objc.SendIfResponds[GTReplayQueryDerivedCounters](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayQueryDerivedCounters creates a new GTReplayQueryDerivedCounters instance.
func NewGTReplayQueryDerivedCounters() GTReplayQueryDerivedCounters {
	class := getGTReplayQueryDerivedCountersClass()
	rv := objc.SendIfResponds[GTReplayQueryDerivedCounters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayQueryDerivedCountersNoRequestID() GTReplayQueryDerivedCounters {
	instance := getGTReplayQueryDerivedCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQueryDerivedCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayQueryDerivedCountersFromID(rv)
}

func NewGTReplayQueryDerivedCountersWithCoder(coder objectivec.IObject) GTReplayQueryDerivedCounters {
	instance := getGTReplayQueryDerivedCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQueryDerivedCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayQueryDerivedCountersFromID(rv)
}
