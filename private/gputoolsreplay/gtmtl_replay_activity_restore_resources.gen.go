// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivityRestoreResources] class.
var (
	_GTMTLReplayActivityRestoreResourcesClass     GTMTLReplayActivityRestoreResourcesClass
	_GTMTLReplayActivityRestoreResourcesClassOnce sync.Once
)

func getGTMTLReplayActivityRestoreResourcesClass() GTMTLReplayActivityRestoreResourcesClass {
	_GTMTLReplayActivityRestoreResourcesClassOnce.Do(func() {
		_GTMTLReplayActivityRestoreResourcesClass = GTMTLReplayActivityRestoreResourcesClass{class: objc.GetClass("GTMTLReplayActivityRestoreResources")}
	})
	return _GTMTLReplayActivityRestoreResourcesClass
}

// GetGTMTLReplayActivityRestoreResourcesClass returns the class object for GTMTLReplayActivityRestoreResources.
func GetGTMTLReplayActivityRestoreResourcesClass() GTMTLReplayActivityRestoreResourcesClass {
	return getGTMTLReplayActivityRestoreResourcesClass()
}

type GTMTLReplayActivityRestoreResourcesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityRestoreResourcesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityRestoreResourcesClass) Alloc() GTMTLReplayActivityRestoreResources {
	rv := objc.SendIfResponds[GTMTLReplayActivityRestoreResources](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayActivityRestoreResources.InitWithRequestsCount]
type GTMTLReplayActivityRestoreResources struct {
	GTMTLReplayActivity
}

// GTMTLReplayActivityRestoreResourcesFromID constructs a [GTMTLReplayActivityRestoreResources] from an objc.ID.
func GTMTLReplayActivityRestoreResourcesFromID(id objc.ID) GTMTLReplayActivityRestoreResources {
	return GTMTLReplayActivityRestoreResources{GTMTLReplayActivity: GTMTLReplayActivityFromID(id)}
}

// Ensure GTMTLReplayActivityRestoreResources implements IGTMTLReplayActivityRestoreResources.
var _ IGTMTLReplayActivityRestoreResources = GTMTLReplayActivityRestoreResources{}

// An interface definition for the [GTMTLReplayActivityRestoreResources] class.
//
// # Methods
//
//   - [IGTMTLReplayActivityRestoreResources.InitWithRequestsCount]
type IGTMTLReplayActivityRestoreResources interface {
	IGTMTLReplayActivity

	// Topic: Methods

	InitWithRequestsCount(requests []GTResourceRestoreRequest, count int32) GTMTLReplayActivityRestoreResources
}

// Init initializes the instance.
func (g GTMTLReplayActivityRestoreResources) Init() GTMTLReplayActivityRestoreResources {
	rv := objc.SendIfResponds[GTMTLReplayActivityRestoreResources](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivityRestoreResources) Autorelease() GTMTLReplayActivityRestoreResources {
	rv := objc.SendIfResponds[GTMTLReplayActivityRestoreResources](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivityRestoreResources creates a new GTMTLReplayActivityRestoreResources instance.
func NewGTMTLReplayActivityRestoreResources() GTMTLReplayActivityRestoreResources {
	class := getGTMTLReplayActivityRestoreResourcesClass()
	rv := objc.SendIfResponds[GTMTLReplayActivityRestoreResources](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityRestoreResourcesWithRequestsCount(requests []GTResourceRestoreRequest, count int32) GTMTLReplayActivityRestoreResources {
	instance := getGTMTLReplayActivityRestoreResourcesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequests:count:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityRestoreResources{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequests:count:"), objc.CArray(requests), count)
	return GTMTLReplayActivityRestoreResourcesFromID(rv)
}

func NewGTMTLReplayActivityRestoreResourcesWithType(type_ objectivec.IObject) GTMTLReplayActivityRestoreResources {
	instance := getGTMTLReplayActivityRestoreResourcesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityRestoreResources{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:"), type_)
	return GTMTLReplayActivityRestoreResourcesFromID(rv)
}

func (g GTMTLReplayActivityRestoreResources) InitWithRequestsCount(requests []GTResourceRestoreRequest, count int32) GTMTLReplayActivityRestoreResources {
	rv := objc.SendIfResponds[GTMTLReplayActivityRestoreResources](g.ID, objc.Sel("initWithRequests:count:"), objc.CArray(requests), count)
	return rv
}
