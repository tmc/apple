// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLIOSurfaceAsyncEvent] class.
var (
	_CoreMLIOSurfaceAsyncEventClass     CoreMLIOSurfaceAsyncEventClass
	_CoreMLIOSurfaceAsyncEventClassOnce sync.Once
)

func getCoreMLIOSurfaceAsyncEventClass() CoreMLIOSurfaceAsyncEventClass {
	_CoreMLIOSurfaceAsyncEventClassOnce.Do(func() {
		_CoreMLIOSurfaceAsyncEventClass = CoreMLIOSurfaceAsyncEventClass{class: objc.GetClass("CoreML.IOSurfaceAsyncEvent")}
	})
	return _CoreMLIOSurfaceAsyncEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLIOSurfaceAsyncEventClass returns the class object for CoreML.IOSurfaceAsyncEvent.
func GetCoreMLIOSurfaceAsyncEventClass() CoreMLIOSurfaceAsyncEventClass {
	return getCoreMLIOSurfaceAsyncEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLIOSurfaceAsyncEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLIOSurfaceAsyncEventClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLIOSurfaceAsyncEventClass) Alloc() CoreMLIOSurfaceAsyncEvent {
	rv := objc.SendIfResponds[CoreMLIOSurfaceAsyncEvent](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLIOSurfaceAsyncEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLIOSurfaceAsyncEventFromID constructs a [CoreMLIOSurfaceAsyncEvent] from an objc.ID.
func CoreMLIOSurfaceAsyncEventFromID(id objc.ID) CoreMLIOSurfaceAsyncEvent {
	return CoreMLIOSurfaceAsyncEvent{objectivec.Object{ID: id}}
}

// Ensure CoreMLIOSurfaceAsyncEvent implements ICoreMLIOSurfaceAsyncEvent.
var _ ICoreMLIOSurfaceAsyncEvent = CoreMLIOSurfaceAsyncEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLIOSurfaceAsyncEvent] class.
type ICoreMLIOSurfaceAsyncEvent interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLIOSurfaceAsyncEvent) Init() CoreMLIOSurfaceAsyncEvent {
	rv := objc.SendIfResponds[CoreMLIOSurfaceAsyncEvent](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLIOSurfaceAsyncEvent) Autorelease() CoreMLIOSurfaceAsyncEvent {
	rv := objc.SendIfResponds[CoreMLIOSurfaceAsyncEvent](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLIOSurfaceAsyncEvent creates a new CoreMLIOSurfaceAsyncEvent instance.
func NewCoreMLIOSurfaceAsyncEvent() CoreMLIOSurfaceAsyncEvent {
	class := getCoreMLIOSurfaceAsyncEventClass()
	rv := objc.SendIfResponds[CoreMLIOSurfaceAsyncEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}
