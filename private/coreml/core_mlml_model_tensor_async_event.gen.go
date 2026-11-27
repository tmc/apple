// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMLModelTensorAsyncEvent] class.
var (
	_CoreMLMLModelTensorAsyncEventClass     CoreMLMLModelTensorAsyncEventClass
	_CoreMLMLModelTensorAsyncEventClassOnce sync.Once
)

func getCoreMLMLModelTensorAsyncEventClass() CoreMLMLModelTensorAsyncEventClass {
	_CoreMLMLModelTensorAsyncEventClassOnce.Do(func() {
		_CoreMLMLModelTensorAsyncEventClass = CoreMLMLModelTensorAsyncEventClass{class: objc.GetClass("CoreML.MLModelTensorAsyncEvent")}
	})
	return _CoreMLMLModelTensorAsyncEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMLModelTensorAsyncEventClass returns the class object for CoreML.MLModelTensorAsyncEvent.
func GetCoreMLMLModelTensorAsyncEventClass() CoreMLMLModelTensorAsyncEventClass {
	return getCoreMLMLModelTensorAsyncEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLModelTensorAsyncEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMLModelTensorAsyncEventClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMLModelTensorAsyncEventClass) Alloc() CoreMLMLModelTensorAsyncEvent {
	rv := objc.SendIfResponds[CoreMLMLModelTensorAsyncEvent](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLModelTensorAsyncEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMLModelTensorAsyncEventFromID constructs a [CoreMLMLModelTensorAsyncEvent] from an objc.ID.
func CoreMLMLModelTensorAsyncEventFromID(id objc.ID) CoreMLMLModelTensorAsyncEvent {
	return CoreMLMLModelTensorAsyncEvent{objectivec.Object{ID: id}}
}

// Ensure CoreMLMLModelTensorAsyncEvent implements ICoreMLMLModelTensorAsyncEvent.
var _ ICoreMLMLModelTensorAsyncEvent = CoreMLMLModelTensorAsyncEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMLModelTensorAsyncEvent] class.
type ICoreMLMLModelTensorAsyncEvent interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMLModelTensorAsyncEvent) Init() CoreMLMLModelTensorAsyncEvent {
	rv := objc.SendIfResponds[CoreMLMLModelTensorAsyncEvent](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMLModelTensorAsyncEvent) Autorelease() CoreMLMLModelTensorAsyncEvent {
	rv := objc.SendIfResponds[CoreMLMLModelTensorAsyncEvent](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMLModelTensorAsyncEvent creates a new CoreMLMLModelTensorAsyncEvent instance.
func NewCoreMLMLModelTensorAsyncEvent() CoreMLMLModelTensorAsyncEvent {
	class := getCoreMLMLModelTensorAsyncEventClass()
	rv := objc.SendIfResponds[CoreMLMLModelTensorAsyncEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}
