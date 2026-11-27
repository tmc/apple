// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLBNNSComputeStream] class.
var (
	_CoreMLBNNSComputeStreamClass     CoreMLBNNSComputeStreamClass
	_CoreMLBNNSComputeStreamClassOnce sync.Once
)

func getCoreMLBNNSComputeStreamClass() CoreMLBNNSComputeStreamClass {
	_CoreMLBNNSComputeStreamClassOnce.Do(func() {
		_CoreMLBNNSComputeStreamClass = CoreMLBNNSComputeStreamClass{class: objc.GetClass("CoreML.BNNSComputeStream")}
	})
	return _CoreMLBNNSComputeStreamClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLBNNSComputeStreamClass returns the class object for CoreML.BNNSComputeStream.
func GetCoreMLBNNSComputeStreamClass() CoreMLBNNSComputeStreamClass {
	return getCoreMLBNNSComputeStreamClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLBNNSComputeStreamClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLBNNSComputeStreamClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLBNNSComputeStreamClass) Alloc() CoreMLBNNSComputeStream {
	rv := objc.SendIfResponds[CoreMLBNNSComputeStream](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLBNNSComputeStream struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLBNNSComputeStreamFromID constructs a [CoreMLBNNSComputeStream] from an objc.ID.
func CoreMLBNNSComputeStreamFromID(id objc.ID) CoreMLBNNSComputeStream {
	return CoreMLBNNSComputeStream{objectivec.Object{ID: id}}
}

// Ensure CoreMLBNNSComputeStream implements ICoreMLBNNSComputeStream.
var _ ICoreMLBNNSComputeStream = CoreMLBNNSComputeStream{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLBNNSComputeStream] class.
type ICoreMLBNNSComputeStream interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLBNNSComputeStream) Init() CoreMLBNNSComputeStream {
	rv := objc.SendIfResponds[CoreMLBNNSComputeStream](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLBNNSComputeStream) Autorelease() CoreMLBNNSComputeStream {
	rv := objc.SendIfResponds[CoreMLBNNSComputeStream](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLBNNSComputeStream creates a new CoreMLBNNSComputeStream instance.
func NewCoreMLBNNSComputeStream() CoreMLBNNSComputeStream {
	class := getCoreMLBNNSComputeStreamClass()
	rv := objc.SendIfResponds[CoreMLBNNSComputeStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}
