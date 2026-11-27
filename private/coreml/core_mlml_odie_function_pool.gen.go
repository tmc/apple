// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMLOdieFunctionPool] class.
var (
	_CoreMLMLOdieFunctionPoolClass     CoreMLMLOdieFunctionPoolClass
	_CoreMLMLOdieFunctionPoolClassOnce sync.Once
)

func getCoreMLMLOdieFunctionPoolClass() CoreMLMLOdieFunctionPoolClass {
	_CoreMLMLOdieFunctionPoolClassOnce.Do(func() {
		_CoreMLMLOdieFunctionPoolClass = CoreMLMLOdieFunctionPoolClass{class: objc.GetClass("CoreML.MLOdieFunctionPool")}
	})
	return _CoreMLMLOdieFunctionPoolClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMLOdieFunctionPoolClass returns the class object for CoreML.MLOdieFunctionPool.
func GetCoreMLMLOdieFunctionPoolClass() CoreMLMLOdieFunctionPoolClass {
	return getCoreMLMLOdieFunctionPoolClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLOdieFunctionPoolClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMLOdieFunctionPoolClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMLOdieFunctionPoolClass) Alloc() CoreMLMLOdieFunctionPool {
	rv := objc.SendIfResponds[CoreMLMLOdieFunctionPool](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLOdieFunctionPool struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMLOdieFunctionPoolFromID constructs a [CoreMLMLOdieFunctionPool] from an objc.ID.
func CoreMLMLOdieFunctionPoolFromID(id objc.ID) CoreMLMLOdieFunctionPool {
	return CoreMLMLOdieFunctionPool{objectivec.Object{ID: id}}
}

// Ensure CoreMLMLOdieFunctionPool implements ICoreMLMLOdieFunctionPool.
var _ ICoreMLMLOdieFunctionPool = CoreMLMLOdieFunctionPool{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMLOdieFunctionPool] class.
type ICoreMLMLOdieFunctionPool interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMLOdieFunctionPool) Init() CoreMLMLOdieFunctionPool {
	rv := objc.SendIfResponds[CoreMLMLOdieFunctionPool](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMLOdieFunctionPool) Autorelease() CoreMLMLOdieFunctionPool {
	rv := objc.SendIfResponds[CoreMLMLOdieFunctionPool](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMLOdieFunctionPool creates a new CoreMLMLOdieFunctionPool instance.
func NewCoreMLMLOdieFunctionPool() CoreMLMLOdieFunctionPool {
	class := getCoreMLMLOdieFunctionPoolClass()
	rv := objc.SendIfResponds[CoreMLMLOdieFunctionPool](objc.ID(class.class), objc.Sel("new"))
	return rv
}
