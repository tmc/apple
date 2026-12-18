// Code generated from Apple documentation for gputoolsdiagnostics. DO NOT EDIT.

package gputoolsdiagnostics

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTSwizzleMTLTrackerLibraryWrapper] class.
var (
	_GTSwizzleMTLTrackerLibraryWrapperClass     GTSwizzleMTLTrackerLibraryWrapperClass
	_GTSwizzleMTLTrackerLibraryWrapperClassOnce sync.Once
)

func getGTSwizzleMTLTrackerLibraryWrapperClass() GTSwizzleMTLTrackerLibraryWrapperClass {
	_GTSwizzleMTLTrackerLibraryWrapperClassOnce.Do(func() {
		_GTSwizzleMTLTrackerLibraryWrapperClass = GTSwizzleMTLTrackerLibraryWrapperClass{class: objc.GetClass("GTSwizzleMTLTrackerLibraryWrapper")}
	})
	return _GTSwizzleMTLTrackerLibraryWrapperClass
}

// GetGTSwizzleMTLTrackerLibraryWrapperClass returns the class object for GTSwizzleMTLTrackerLibraryWrapper.
func GetGTSwizzleMTLTrackerLibraryWrapperClass() GTSwizzleMTLTrackerLibraryWrapperClass {
	return getGTSwizzleMTLTrackerLibraryWrapperClass()
}

type GTSwizzleMTLTrackerLibraryWrapperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTSwizzleMTLTrackerLibraryWrapperClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTSwizzleMTLTrackerLibraryWrapperClass) Alloc() GTSwizzleMTLTrackerLibraryWrapper {
	rv := objc.SendIfResponds[GTSwizzleMTLTrackerLibraryWrapper](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTSwizzleMTLTrackerLibraryWrapper.Library]
//   - [GTSwizzleMTLTrackerLibraryWrapper.SetLibrary]
//   - [GTSwizzleMTLTrackerLibraryWrapper.InitWithLibrary]
type GTSwizzleMTLTrackerLibraryWrapper struct {
	objectivec.Object
}

// GTSwizzleMTLTrackerLibraryWrapperFromID constructs a [GTSwizzleMTLTrackerLibraryWrapper] from an objc.ID.
func GTSwizzleMTLTrackerLibraryWrapperFromID(id objc.ID) GTSwizzleMTLTrackerLibraryWrapper {
	return GTSwizzleMTLTrackerLibraryWrapper{objectivec.Object{ID: id}}
}

// Ensure GTSwizzleMTLTrackerLibraryWrapper implements IGTSwizzleMTLTrackerLibraryWrapper.
var _ IGTSwizzleMTLTrackerLibraryWrapper = GTSwizzleMTLTrackerLibraryWrapper{}

// An interface definition for the [GTSwizzleMTLTrackerLibraryWrapper] class.
//
// # Methods
//
//   - [IGTSwizzleMTLTrackerLibraryWrapper.Library]
//   - [IGTSwizzleMTLTrackerLibraryWrapper.SetLibrary]
//   - [IGTSwizzleMTLTrackerLibraryWrapper.InitWithLibrary]
type IGTSwizzleMTLTrackerLibraryWrapper interface {
	objectivec.IObject

	// Topic: Methods

	Library() Library
	SetLibrary(value Library)
	InitWithLibrary(library Library) GTSwizzleMTLTrackerLibraryWrapper
}

// Init initializes the instance.
func (g GTSwizzleMTLTrackerLibraryWrapper) Init() GTSwizzleMTLTrackerLibraryWrapper {
	rv := objc.SendIfResponds[GTSwizzleMTLTrackerLibraryWrapper](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTSwizzleMTLTrackerLibraryWrapper) Autorelease() GTSwizzleMTLTrackerLibraryWrapper {
	rv := objc.SendIfResponds[GTSwizzleMTLTrackerLibraryWrapper](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTSwizzleMTLTrackerLibraryWrapper creates a new GTSwizzleMTLTrackerLibraryWrapper instance.
func NewGTSwizzleMTLTrackerLibraryWrapper() GTSwizzleMTLTrackerLibraryWrapper {
	class := getGTSwizzleMTLTrackerLibraryWrapperClass()
	rv := objc.SendIfResponds[GTSwizzleMTLTrackerLibraryWrapper](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTSwizzleMTLTrackerLibraryWrapperWithLibrary(library Library) GTSwizzleMTLTrackerLibraryWrapper {
	instance := getGTSwizzleMTLTrackerLibraryWrapperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLibrary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTSwizzleMTLTrackerLibraryWrapper{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLibrary:"), library)
	return GTSwizzleMTLTrackerLibraryWrapperFromID(rv)
}

func (g GTSwizzleMTLTrackerLibraryWrapper) InitWithLibrary(library Library) GTSwizzleMTLTrackerLibraryWrapper {
	rv := objc.SendIfResponds[GTSwizzleMTLTrackerLibraryWrapper](g.ID, objc.Sel("initWithLibrary:"), library)
	return rv
}

func (_GTSwizzleMTLTrackerLibraryWrapperClass GTSwizzleMTLTrackerLibraryWrapperClass) LibraryWrapperWithLibrary(library Library) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTSwizzleMTLTrackerLibraryWrapperClass.class), objc.Sel("libraryWrapperWithLibrary:"), library)
	return objectivec.Object{ID: rv}
}

func (g GTSwizzleMTLTrackerLibraryWrapper) Library() Library {
	rv := objc.SendIfResponds[Library](g.ID, objc.Sel("library"))
	return Library(rv)
}
func (g GTSwizzleMTLTrackerLibraryWrapper) SetLibrary(value Library) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLibrary:"), value)
}
