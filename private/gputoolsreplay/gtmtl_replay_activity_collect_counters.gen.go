// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivityCollectCounters] class.
var (
	_GTMTLReplayActivityCollectCountersClass     GTMTLReplayActivityCollectCountersClass
	_GTMTLReplayActivityCollectCountersClassOnce sync.Once
)

func getGTMTLReplayActivityCollectCountersClass() GTMTLReplayActivityCollectCountersClass {
	_GTMTLReplayActivityCollectCountersClassOnce.Do(func() {
		_GTMTLReplayActivityCollectCountersClass = GTMTLReplayActivityCollectCountersClass{class: objc.GetClass("GTMTLReplayActivityCollectCounters")}
	})
	return _GTMTLReplayActivityCollectCountersClass
}

// GetGTMTLReplayActivityCollectCountersClass returns the class object for GTMTLReplayActivityCollectCounters.
func GetGTMTLReplayActivityCollectCountersClass() GTMTLReplayActivityCollectCountersClass {
	return getGTMTLReplayActivityCollectCountersClass()
}

type GTMTLReplayActivityCollectCountersClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityCollectCountersClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityCollectCountersClass) Alloc() GTMTLReplayActivityCollectCounters {
	rv := objc.SendIfResponds[GTMTLReplayActivityCollectCounters](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayActivityCollectCounters.InitWithCountersStatLocationsIndex]
type GTMTLReplayActivityCollectCounters struct {
	GTMTLReplayActivity
}

// GTMTLReplayActivityCollectCountersFromID constructs a [GTMTLReplayActivityCollectCounters] from an objc.ID.
func GTMTLReplayActivityCollectCountersFromID(id objc.ID) GTMTLReplayActivityCollectCounters {
	return GTMTLReplayActivityCollectCounters{GTMTLReplayActivity: GTMTLReplayActivityFromID(id)}
}

// Ensure GTMTLReplayActivityCollectCounters implements IGTMTLReplayActivityCollectCounters.
var _ IGTMTLReplayActivityCollectCounters = GTMTLReplayActivityCollectCounters{}

// An interface definition for the [GTMTLReplayActivityCollectCounters] class.
//
// # Methods
//
//   - [IGTMTLReplayActivityCollectCounters.InitWithCountersStatLocationsIndex]
type IGTMTLReplayActivityCollectCounters interface {
	IGTMTLReplayActivity

	// Topic: Methods

	InitWithCountersStatLocationsIndex(counters objectivec.IObject, locations uint64, index uint64) GTMTLReplayActivityCollectCounters
}

// Init initializes the instance.
func (g GTMTLReplayActivityCollectCounters) Init() GTMTLReplayActivityCollectCounters {
	rv := objc.SendIfResponds[GTMTLReplayActivityCollectCounters](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivityCollectCounters) Autorelease() GTMTLReplayActivityCollectCounters {
	rv := objc.SendIfResponds[GTMTLReplayActivityCollectCounters](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivityCollectCounters creates a new GTMTLReplayActivityCollectCounters instance.
func NewGTMTLReplayActivityCollectCounters() GTMTLReplayActivityCollectCounters {
	class := getGTMTLReplayActivityCollectCountersClass()
	rv := objc.SendIfResponds[GTMTLReplayActivityCollectCounters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityCollectCountersWithCountersStatLocationsIndex(counters objectivec.IObject, locations uint64, index uint64) GTMTLReplayActivityCollectCounters {
	instance := getGTMTLReplayActivityCollectCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCounters:statLocations:index:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityCollectCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCounters:statLocations:index:"), counters, locations, index)
	return GTMTLReplayActivityCollectCountersFromID(rv)
}

func NewGTMTLReplayActivityCollectCountersWithType(type_ objectivec.IObject) GTMTLReplayActivityCollectCounters {
	instance := getGTMTLReplayActivityCollectCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityCollectCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:"), type_)
	return GTMTLReplayActivityCollectCountersFromID(rv)
}

func (g GTMTLReplayActivityCollectCounters) InitWithCountersStatLocationsIndex(counters objectivec.IObject, locations uint64, index uint64) GTMTLReplayActivityCollectCounters {
	rv := objc.SendIfResponds[GTMTLReplayActivityCollectCounters](g.ID, objc.Sel("initWithCounters:statLocations:index:"), counters, locations, index)
	return rv
}
