// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivityHarvestResourceObject] class.
var (
	_GTMTLReplayActivityHarvestResourceObjectClass     GTMTLReplayActivityHarvestResourceObjectClass
	_GTMTLReplayActivityHarvestResourceObjectClassOnce sync.Once
)

func getGTMTLReplayActivityHarvestResourceObjectClass() GTMTLReplayActivityHarvestResourceObjectClass {
	_GTMTLReplayActivityHarvestResourceObjectClassOnce.Do(func() {
		_GTMTLReplayActivityHarvestResourceObjectClass = GTMTLReplayActivityHarvestResourceObjectClass{class: objc.GetClass("GTMTLReplayActivityHarvestResourceObject")}
	})
	return _GTMTLReplayActivityHarvestResourceObjectClass
}

// GetGTMTLReplayActivityHarvestResourceObjectClass returns the class object for GTMTLReplayActivityHarvestResourceObject.
func GetGTMTLReplayActivityHarvestResourceObjectClass() GTMTLReplayActivityHarvestResourceObjectClass {
	return getGTMTLReplayActivityHarvestResourceObjectClass()
}

type GTMTLReplayActivityHarvestResourceObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityHarvestResourceObjectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityHarvestResourceObjectClass) Alloc() GTMTLReplayActivityHarvestResourceObject {
	rv := objc.SendIfResponds[GTMTLReplayActivityHarvestResourceObject](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayActivityHarvestResourceObject.InitWithAttributes]
type GTMTLReplayActivityHarvestResourceObject struct {
	GTMTLReplayActivity
}

// GTMTLReplayActivityHarvestResourceObjectFromID constructs a [GTMTLReplayActivityHarvestResourceObject] from an objc.ID.
func GTMTLReplayActivityHarvestResourceObjectFromID(id objc.ID) GTMTLReplayActivityHarvestResourceObject {
	return GTMTLReplayActivityHarvestResourceObject{GTMTLReplayActivity: GTMTLReplayActivityFromID(id)}
}

// Ensure GTMTLReplayActivityHarvestResourceObject implements IGTMTLReplayActivityHarvestResourceObject.
var _ IGTMTLReplayActivityHarvestResourceObject = GTMTLReplayActivityHarvestResourceObject{}

// An interface definition for the [GTMTLReplayActivityHarvestResourceObject] class.
//
// # Methods
//
//   - [IGTMTLReplayActivityHarvestResourceObject.InitWithAttributes]
type IGTMTLReplayActivityHarvestResourceObject interface {
	IGTMTLReplayActivity

	// Topic: Methods

	InitWithAttributes(attributes objectivec.IObject) GTMTLReplayActivityHarvestResourceObject
}

// Init initializes the instance.
func (g GTMTLReplayActivityHarvestResourceObject) Init() GTMTLReplayActivityHarvestResourceObject {
	rv := objc.SendIfResponds[GTMTLReplayActivityHarvestResourceObject](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivityHarvestResourceObject) Autorelease() GTMTLReplayActivityHarvestResourceObject {
	rv := objc.SendIfResponds[GTMTLReplayActivityHarvestResourceObject](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivityHarvestResourceObject creates a new GTMTLReplayActivityHarvestResourceObject instance.
func NewGTMTLReplayActivityHarvestResourceObject() GTMTLReplayActivityHarvestResourceObject {
	class := getGTMTLReplayActivityHarvestResourceObjectClass()
	rv := objc.SendIfResponds[GTMTLReplayActivityHarvestResourceObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityHarvestResourceObjectWithAttributes(attributes objectivec.IObject) GTMTLReplayActivityHarvestResourceObject {
	instance := getGTMTLReplayActivityHarvestResourceObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAttributes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityHarvestResourceObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAttributes:"), attributes)
	return GTMTLReplayActivityHarvestResourceObjectFromID(rv)
}

func NewGTMTLReplayActivityHarvestResourceObjectWithType(type_ objectivec.IObject) GTMTLReplayActivityHarvestResourceObject {
	instance := getGTMTLReplayActivityHarvestResourceObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityHarvestResourceObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:"), type_)
	return GTMTLReplayActivityHarvestResourceObjectFromID(rv)
}

func (g GTMTLReplayActivityHarvestResourceObject) InitWithAttributes(attributes objectivec.IObject) GTMTLReplayActivityHarvestResourceObject {
	rv := objc.SendIfResponds[GTMTLReplayActivityHarvestResourceObject](g.ID, objc.Sel("initWithAttributes:"), attributes)
	return rv
}
