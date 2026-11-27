// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLComputeStreams] class.
var (
	_CoreMLComputeStreamsClass     CoreMLComputeStreamsClass
	_CoreMLComputeStreamsClassOnce sync.Once
)

func getCoreMLComputeStreamsClass() CoreMLComputeStreamsClass {
	_CoreMLComputeStreamsClassOnce.Do(func() {
		_CoreMLComputeStreamsClass = CoreMLComputeStreamsClass{class: objc.GetClass("CoreML.ComputeStreams")}
	})
	return _CoreMLComputeStreamsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLComputeStreamsClass returns the class object for CoreML.ComputeStreams.
func GetCoreMLComputeStreamsClass() CoreMLComputeStreamsClass {
	return getCoreMLComputeStreamsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLComputeStreamsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLComputeStreamsClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLComputeStreamsClass) Alloc() CoreMLComputeStreams {
	rv := objc.SendIfResponds[CoreMLComputeStreams](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLComputeStreams struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLComputeStreamsFromID constructs a [CoreMLComputeStreams] from an objc.ID.
func CoreMLComputeStreamsFromID(id objc.ID) CoreMLComputeStreams {
	return CoreMLComputeStreams{objectivec.Object{ID: id}}
}

// Ensure CoreMLComputeStreams implements ICoreMLComputeStreams.
var _ ICoreMLComputeStreams = CoreMLComputeStreams{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLComputeStreams] class.
type ICoreMLComputeStreams interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLComputeStreams) Init() CoreMLComputeStreams {
	rv := objc.SendIfResponds[CoreMLComputeStreams](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLComputeStreams) Autorelease() CoreMLComputeStreams {
	rv := objc.SendIfResponds[CoreMLComputeStreams](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLComputeStreams creates a new CoreMLComputeStreams instance.
func NewCoreMLComputeStreams() CoreMLComputeStreams {
	class := getCoreMLComputeStreamsClass()
	rv := objc.SendIfResponds[CoreMLComputeStreams](objc.ID(class.class), objc.Sel("new"))
	return rv
}
