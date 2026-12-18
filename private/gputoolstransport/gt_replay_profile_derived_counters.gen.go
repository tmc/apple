// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayProfileDerivedCounters] class.
var (
	_GTReplayProfileDerivedCountersClass     GTReplayProfileDerivedCountersClass
	_GTReplayProfileDerivedCountersClassOnce sync.Once
)

func getGTReplayProfileDerivedCountersClass() GTReplayProfileDerivedCountersClass {
	_GTReplayProfileDerivedCountersClassOnce.Do(func() {
		_GTReplayProfileDerivedCountersClass = GTReplayProfileDerivedCountersClass{class: objc.GetClass("GTReplayProfileDerivedCounters")}
	})
	return _GTReplayProfileDerivedCountersClass
}

// GetGTReplayProfileDerivedCountersClass returns the class object for GTReplayProfileDerivedCounters.
func GetGTReplayProfileDerivedCountersClass() GTReplayProfileDerivedCountersClass {
	return getGTReplayProfileDerivedCountersClass()
}

type GTReplayProfileDerivedCountersClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayProfileDerivedCountersClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayProfileDerivedCountersClass) Alloc() GTReplayProfileDerivedCounters {
	rv := objc.SendIfResponds[GTReplayProfileDerivedCounters](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTReplayProfileDerivedCounters struct {
	GTReplayProfileRequest
}

// GTReplayProfileDerivedCountersFromID constructs a [GTReplayProfileDerivedCounters] from an objc.ID.
func GTReplayProfileDerivedCountersFromID(id objc.ID) GTReplayProfileDerivedCounters {
	return GTReplayProfileDerivedCounters{GTReplayProfileRequest: GTReplayProfileRequestFromID(id)}
}

// Ensure GTReplayProfileDerivedCounters implements IGTReplayProfileDerivedCounters.
var _ IGTReplayProfileDerivedCounters = GTReplayProfileDerivedCounters{}

// An interface definition for the [GTReplayProfileDerivedCounters] class.
type IGTReplayProfileDerivedCounters interface {
	IGTReplayProfileRequest
}

// Init initializes the instance.
func (g GTReplayProfileDerivedCounters) Init() GTReplayProfileDerivedCounters {
	rv := objc.SendIfResponds[GTReplayProfileDerivedCounters](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayProfileDerivedCounters) Autorelease() GTReplayProfileDerivedCounters {
	rv := objc.SendIfResponds[GTReplayProfileDerivedCounters](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayProfileDerivedCounters creates a new GTReplayProfileDerivedCounters instance.
func NewGTReplayProfileDerivedCounters() GTReplayProfileDerivedCounters {
	class := getGTReplayProfileDerivedCountersClass()
	rv := objc.SendIfResponds[GTReplayProfileDerivedCounters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayProfileDerivedCountersNoRequestID() GTReplayProfileDerivedCounters {
	instance := getGTReplayProfileDerivedCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayProfileDerivedCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayProfileDerivedCountersFromID(rv)
}

func NewGTReplayProfileDerivedCountersWithCoder(coder objectivec.IObject) GTReplayProfileDerivedCounters {
	instance := getGTReplayProfileDerivedCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayProfileDerivedCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayProfileDerivedCountersFromID(rv)
}
