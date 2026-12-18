// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayProfileBatchFilteredCounters] class.
var (
	_GTReplayProfileBatchFilteredCountersClass     GTReplayProfileBatchFilteredCountersClass
	_GTReplayProfileBatchFilteredCountersClassOnce sync.Once
)

func getGTReplayProfileBatchFilteredCountersClass() GTReplayProfileBatchFilteredCountersClass {
	_GTReplayProfileBatchFilteredCountersClassOnce.Do(func() {
		_GTReplayProfileBatchFilteredCountersClass = GTReplayProfileBatchFilteredCountersClass{class: objc.GetClass("GTReplayProfileBatchFilteredCounters")}
	})
	return _GTReplayProfileBatchFilteredCountersClass
}

// GetGTReplayProfileBatchFilteredCountersClass returns the class object for GTReplayProfileBatchFilteredCounters.
func GetGTReplayProfileBatchFilteredCountersClass() GTReplayProfileBatchFilteredCountersClass {
	return getGTReplayProfileBatchFilteredCountersClass()
}

type GTReplayProfileBatchFilteredCountersClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayProfileBatchFilteredCountersClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayProfileBatchFilteredCountersClass) Alloc() GTReplayProfileBatchFilteredCounters {
	rv := objc.SendIfResponds[GTReplayProfileBatchFilteredCounters](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayProfileBatchFilteredCounters.SaveProfilerRaw]
//   - [GTReplayProfileBatchFilteredCounters.SetSaveProfilerRaw]
type GTReplayProfileBatchFilteredCounters struct {
	GTReplayProfileRequest
}

// GTReplayProfileBatchFilteredCountersFromID constructs a [GTReplayProfileBatchFilteredCounters] from an objc.ID.
func GTReplayProfileBatchFilteredCountersFromID(id objc.ID) GTReplayProfileBatchFilteredCounters {
	return GTReplayProfileBatchFilteredCounters{GTReplayProfileRequest: GTReplayProfileRequestFromID(id)}
}

// Ensure GTReplayProfileBatchFilteredCounters implements IGTReplayProfileBatchFilteredCounters.
var _ IGTReplayProfileBatchFilteredCounters = GTReplayProfileBatchFilteredCounters{}

// An interface definition for the [GTReplayProfileBatchFilteredCounters] class.
//
// # Methods
//
//   - [IGTReplayProfileBatchFilteredCounters.SaveProfilerRaw]
//   - [IGTReplayProfileBatchFilteredCounters.SetSaveProfilerRaw]
type IGTReplayProfileBatchFilteredCounters interface {
	IGTReplayProfileRequest

	// Topic: Methods

	SaveProfilerRaw() bool
	SetSaveProfilerRaw(value bool)
}

// Init initializes the instance.
func (g GTReplayProfileBatchFilteredCounters) Init() GTReplayProfileBatchFilteredCounters {
	rv := objc.SendIfResponds[GTReplayProfileBatchFilteredCounters](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayProfileBatchFilteredCounters) Autorelease() GTReplayProfileBatchFilteredCounters {
	rv := objc.SendIfResponds[GTReplayProfileBatchFilteredCounters](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayProfileBatchFilteredCounters creates a new GTReplayProfileBatchFilteredCounters instance.
func NewGTReplayProfileBatchFilteredCounters() GTReplayProfileBatchFilteredCounters {
	class := getGTReplayProfileBatchFilteredCountersClass()
	rv := objc.SendIfResponds[GTReplayProfileBatchFilteredCounters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayProfileBatchFilteredCountersNoRequestID() GTReplayProfileBatchFilteredCounters {
	instance := getGTReplayProfileBatchFilteredCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayProfileBatchFilteredCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayProfileBatchFilteredCountersFromID(rv)
}

func NewGTReplayProfileBatchFilteredCountersWithCoder(coder objectivec.IObject) GTReplayProfileBatchFilteredCounters {
	instance := getGTReplayProfileBatchFilteredCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayProfileBatchFilteredCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayProfileBatchFilteredCountersFromID(rv)
}

func (g GTReplayProfileBatchFilteredCounters) SaveProfilerRaw() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("saveProfilerRaw"))
	return rv
}
func (g GTReplayProfileBatchFilteredCounters) SetSaveProfilerRaw(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSaveProfilerRaw:"), value)
}
