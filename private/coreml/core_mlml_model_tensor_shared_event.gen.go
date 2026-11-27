// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMLModelTensorSharedEvent] class.
var (
	_CoreMLMLModelTensorSharedEventClass     CoreMLMLModelTensorSharedEventClass
	_CoreMLMLModelTensorSharedEventClassOnce sync.Once
)

func getCoreMLMLModelTensorSharedEventClass() CoreMLMLModelTensorSharedEventClass {
	_CoreMLMLModelTensorSharedEventClassOnce.Do(func() {
		_CoreMLMLModelTensorSharedEventClass = CoreMLMLModelTensorSharedEventClass{class: objc.GetClass("CoreML.MLModelTensorSharedEvent")}
	})
	return _CoreMLMLModelTensorSharedEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMLModelTensorSharedEventClass returns the class object for CoreML.MLModelTensorSharedEvent.
func GetCoreMLMLModelTensorSharedEventClass() CoreMLMLModelTensorSharedEventClass {
	return getCoreMLMLModelTensorSharedEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLModelTensorSharedEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMLModelTensorSharedEventClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMLModelTensorSharedEventClass) Alloc() CoreMLMLModelTensorSharedEvent {
	rv := objc.SendIfResponds[CoreMLMLModelTensorSharedEvent](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLModelTensorSharedEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMLModelTensorSharedEventFromID constructs a [CoreMLMLModelTensorSharedEvent] from an objc.ID.
func CoreMLMLModelTensorSharedEventFromID(id objc.ID) CoreMLMLModelTensorSharedEvent {
	return CoreMLMLModelTensorSharedEvent{objectivec.Object{ID: id}}
}

// Ensure CoreMLMLModelTensorSharedEvent implements ICoreMLMLModelTensorSharedEvent.
var _ ICoreMLMLModelTensorSharedEvent = CoreMLMLModelTensorSharedEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMLModelTensorSharedEvent] class.
type ICoreMLMLModelTensorSharedEvent interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMLModelTensorSharedEvent) Init() CoreMLMLModelTensorSharedEvent {
	rv := objc.SendIfResponds[CoreMLMLModelTensorSharedEvent](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMLModelTensorSharedEvent) Autorelease() CoreMLMLModelTensorSharedEvent {
	rv := objc.SendIfResponds[CoreMLMLModelTensorSharedEvent](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMLModelTensorSharedEvent creates a new CoreMLMLModelTensorSharedEvent instance.
func NewCoreMLMLModelTensorSharedEvent() CoreMLMLModelTensorSharedEvent {
	class := getCoreMLMLModelTensorSharedEventClass()
	rv := objc.SendIfResponds[CoreMLMLModelTensorSharedEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}
