// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMetalComputeStream] class.
var (
	_CoreMLMetalComputeStreamClass     CoreMLMetalComputeStreamClass
	_CoreMLMetalComputeStreamClassOnce sync.Once
)

func getCoreMLMetalComputeStreamClass() CoreMLMetalComputeStreamClass {
	_CoreMLMetalComputeStreamClassOnce.Do(func() {
		_CoreMLMetalComputeStreamClass = CoreMLMetalComputeStreamClass{class: objc.GetClass("CoreML.MetalComputeStream")}
	})
	return _CoreMLMetalComputeStreamClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMetalComputeStreamClass returns the class object for CoreML.MetalComputeStream.
func GetCoreMLMetalComputeStreamClass() CoreMLMetalComputeStreamClass {
	return getCoreMLMetalComputeStreamClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMetalComputeStreamClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMetalComputeStreamClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMetalComputeStreamClass) Alloc() CoreMLMetalComputeStream {
	rv := objc.SendIfResponds[CoreMLMetalComputeStream](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMetalComputeStream struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMetalComputeStreamFromID constructs a [CoreMLMetalComputeStream] from an objc.ID.
func CoreMLMetalComputeStreamFromID(id objc.ID) CoreMLMetalComputeStream {
	return CoreMLMetalComputeStream{objectivec.Object{ID: id}}
}

// Ensure CoreMLMetalComputeStream implements ICoreMLMetalComputeStream.
var _ ICoreMLMetalComputeStream = CoreMLMetalComputeStream{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMetalComputeStream] class.
type ICoreMLMetalComputeStream interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMetalComputeStream) Init() CoreMLMetalComputeStream {
	rv := objc.SendIfResponds[CoreMLMetalComputeStream](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMetalComputeStream) Autorelease() CoreMLMetalComputeStream {
	rv := objc.SendIfResponds[CoreMLMetalComputeStream](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMetalComputeStream creates a new CoreMLMetalComputeStream instance.
func NewCoreMLMetalComputeStream() CoreMLMetalComputeStream {
	class := getCoreMLMetalComputeStreamClass()
	rv := objc.SendIfResponds[CoreMLMetalComputeStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}
