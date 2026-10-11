// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTXPCDispatcher] class.
var (
	_GTXPCDispatcherClass     GTXPCDispatcherClass
	_GTXPCDispatcherClassOnce sync.Once
)

func getGTXPCDispatcherClass() GTXPCDispatcherClass {
	_GTXPCDispatcherClassOnce.Do(func() {
		_GTXPCDispatcherClass = GTXPCDispatcherClass{class: objc.GetClass("GTXPCDispatcher")}
	})
	return _GTXPCDispatcherClass
}

// GetGTXPCDispatcherClass returns the class object for GTXPCDispatcher.
func GetGTXPCDispatcherClass() GTXPCDispatcherClass {
	return getGTXPCDispatcherClass()
}

type GTXPCDispatcherClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTXPCDispatcherClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTXPCDispatcherClass) Alloc() GTXPCDispatcher {
	rv := objc.SendIfResponds[GTXPCDispatcher](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other gputoolstransport classes. [Full Topic]
type GTXPCDispatcher struct {
	objectivec.Object
}

// GTXPCDispatcherFromID constructs a [GTXPCDispatcher] from an objc.ID.
//
// A parent class referenced by other gputoolstransport classes.
func GTXPCDispatcherFromID(id objc.ID) GTXPCDispatcher {
	return GTXPCDispatcher{objectivec.Object{ID: id}}
}

// GTXPCDispatcherObjectFromID is an alias for [GTXPCDispatcherFromID] for class/protocol name collisions.
func GTXPCDispatcherObjectFromID(id objc.ID) GTXPCDispatcher { return GTXPCDispatcherFromID(id) }

// Ensure GTXPCDispatcher implements IGTXPCDispatcher.
var _ IGTXPCDispatcher = GTXPCDispatcher{}

// An interface definition for the [GTXPCDispatcher] class.
type IGTXPCDispatcher interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTXPCDispatcher) Init() GTXPCDispatcher {
	rv := objc.SendIfResponds[GTXPCDispatcher](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTXPCDispatcher) Autorelease() GTXPCDispatcher {
	rv := objc.SendIfResponds[GTXPCDispatcher](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTXPCDispatcher creates a new GTXPCDispatcher instance.
func NewGTXPCDispatcher() GTXPCDispatcher {
	class := getGTXPCDispatcherClass()
	rv := objc.SendIfResponds[GTXPCDispatcher](objc.ID(class.class), objc.Sel("new"))
	return rv
}
