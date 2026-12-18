// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivityLoadArchive] class.
var (
	_GTMTLReplayActivityLoadArchiveClass     GTMTLReplayActivityLoadArchiveClass
	_GTMTLReplayActivityLoadArchiveClassOnce sync.Once
)

func getGTMTLReplayActivityLoadArchiveClass() GTMTLReplayActivityLoadArchiveClass {
	_GTMTLReplayActivityLoadArchiveClassOnce.Do(func() {
		_GTMTLReplayActivityLoadArchiveClass = GTMTLReplayActivityLoadArchiveClass{class: objc.GetClass("GTMTLReplayActivityLoadArchive")}
	})
	return _GTMTLReplayActivityLoadArchiveClass
}

// GetGTMTLReplayActivityLoadArchiveClass returns the class object for GTMTLReplayActivityLoadArchive.
func GetGTMTLReplayActivityLoadArchiveClass() GTMTLReplayActivityLoadArchiveClass {
	return getGTMTLReplayActivityLoadArchiveClass()
}

type GTMTLReplayActivityLoadArchiveClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityLoadArchiveClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityLoadArchiveClass) Alloc() GTMTLReplayActivityLoadArchive {
	rv := objc.SendIfResponds[GTMTLReplayActivityLoadArchive](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayActivityLoadArchive.InitWithPath]
type GTMTLReplayActivityLoadArchive struct {
	GTMTLReplayActivity
}

// GTMTLReplayActivityLoadArchiveFromID constructs a [GTMTLReplayActivityLoadArchive] from an objc.ID.
func GTMTLReplayActivityLoadArchiveFromID(id objc.ID) GTMTLReplayActivityLoadArchive {
	return GTMTLReplayActivityLoadArchive{GTMTLReplayActivity: GTMTLReplayActivityFromID(id)}
}

// Ensure GTMTLReplayActivityLoadArchive implements IGTMTLReplayActivityLoadArchive.
var _ IGTMTLReplayActivityLoadArchive = GTMTLReplayActivityLoadArchive{}

// An interface definition for the [GTMTLReplayActivityLoadArchive] class.
//
// # Methods
//
//   - [IGTMTLReplayActivityLoadArchive.InitWithPath]
type IGTMTLReplayActivityLoadArchive interface {
	IGTMTLReplayActivity

	// Topic: Methods

	InitWithPath(path objectivec.IObject) GTMTLReplayActivityLoadArchive
}

// Init initializes the instance.
func (g GTMTLReplayActivityLoadArchive) Init() GTMTLReplayActivityLoadArchive {
	rv := objc.SendIfResponds[GTMTLReplayActivityLoadArchive](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivityLoadArchive) Autorelease() GTMTLReplayActivityLoadArchive {
	rv := objc.SendIfResponds[GTMTLReplayActivityLoadArchive](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivityLoadArchive creates a new GTMTLReplayActivityLoadArchive instance.
func NewGTMTLReplayActivityLoadArchive() GTMTLReplayActivityLoadArchive {
	class := getGTMTLReplayActivityLoadArchiveClass()
	rv := objc.SendIfResponds[GTMTLReplayActivityLoadArchive](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityLoadArchiveWithPath(path objectivec.IObject) GTMTLReplayActivityLoadArchive {
	instance := getGTMTLReplayActivityLoadArchiveClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityLoadArchive{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPath:"), path)
	return GTMTLReplayActivityLoadArchiveFromID(rv)
}

func NewGTMTLReplayActivityLoadArchiveWithType(type_ objectivec.IObject) GTMTLReplayActivityLoadArchive {
	instance := getGTMTLReplayActivityLoadArchiveClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityLoadArchive{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:"), type_)
	return GTMTLReplayActivityLoadArchiveFromID(rv)
}

func (g GTMTLReplayActivityLoadArchive) InitWithPath(path objectivec.IObject) GTMTLReplayActivityLoadArchive {
	rv := objc.SendIfResponds[GTMTLReplayActivityLoadArchive](g.ID, objc.Sel("initWithPath:"), path)
	return rv
}
