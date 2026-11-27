// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMetalAsyncEvent] class.
var (
	_CoreMLMetalAsyncEventClass     CoreMLMetalAsyncEventClass
	_CoreMLMetalAsyncEventClassOnce sync.Once
)

func getCoreMLMetalAsyncEventClass() CoreMLMetalAsyncEventClass {
	_CoreMLMetalAsyncEventClassOnce.Do(func() {
		_CoreMLMetalAsyncEventClass = CoreMLMetalAsyncEventClass{class: objc.GetClass("CoreML.MetalAsyncEvent")}
	})
	return _CoreMLMetalAsyncEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMetalAsyncEventClass returns the class object for CoreML.MetalAsyncEvent.
func GetCoreMLMetalAsyncEventClass() CoreMLMetalAsyncEventClass {
	return getCoreMLMetalAsyncEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMetalAsyncEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMetalAsyncEventClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMetalAsyncEventClass) Alloc() CoreMLMetalAsyncEvent {
	rv := objc.SendIfResponds[CoreMLMetalAsyncEvent](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMetalAsyncEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMetalAsyncEventFromID constructs a [CoreMLMetalAsyncEvent] from an objc.ID.
func CoreMLMetalAsyncEventFromID(id objc.ID) CoreMLMetalAsyncEvent {
	return CoreMLMetalAsyncEvent{objectivec.Object{ID: id}}
}

// Ensure CoreMLMetalAsyncEvent implements ICoreMLMetalAsyncEvent.
var _ ICoreMLMetalAsyncEvent = CoreMLMetalAsyncEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMetalAsyncEvent] class.
type ICoreMLMetalAsyncEvent interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMetalAsyncEvent) Init() CoreMLMetalAsyncEvent {
	rv := objc.SendIfResponds[CoreMLMetalAsyncEvent](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMetalAsyncEvent) Autorelease() CoreMLMetalAsyncEvent {
	rv := objc.SendIfResponds[CoreMLMetalAsyncEvent](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMetalAsyncEvent creates a new CoreMLMetalAsyncEvent instance.
func NewCoreMLMetalAsyncEvent() CoreMLMetalAsyncEvent {
	class := getCoreMLMetalAsyncEventClass()
	rv := objc.SendIfResponds[CoreMLMetalAsyncEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}
