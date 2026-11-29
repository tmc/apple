// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSNFrameworkHandle] class.
var (
	_MLSNFrameworkHandleClass     MLSNFrameworkHandleClass
	_MLSNFrameworkHandleClassOnce sync.Once
)

func getMLSNFrameworkHandleClass() MLSNFrameworkHandleClass {
	_MLSNFrameworkHandleClassOnce.Do(func() {
		_MLSNFrameworkHandleClass = MLSNFrameworkHandleClass{class: objc.GetClass("_MLSNFrameworkHandle")}
	})
	return _MLSNFrameworkHandleClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSNFrameworkHandleClass returns the class object for _MLSNFrameworkHandle.
func GetMLSNFrameworkHandleClass() MLSNFrameworkHandleClass {
	return getMLSNFrameworkHandleClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSNFrameworkHandleClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSNFrameworkHandleClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSNFrameworkHandleClass) Alloc() MLSNFrameworkHandle {
	rv := objc.SendIfResponds[MLSNFrameworkHandle](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSNFrameworkHandle struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSNFrameworkHandleFromID constructs a [MLSNFrameworkHandle] from an objc.ID.
func MLSNFrameworkHandleFromID(id objc.ID) MLSNFrameworkHandle {
	return MLSNFrameworkHandle{objectivec.Object{ID: id}}
}

// Ensure MLSNFrameworkHandle implements IMLSNFrameworkHandle.
var _ IMLSNFrameworkHandle = MLSNFrameworkHandle{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSNFrameworkHandle] class.
type IMLSNFrameworkHandle interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSNFrameworkHandle) Init() MLSNFrameworkHandle {
	rv := objc.SendIfResponds[MLSNFrameworkHandle](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSNFrameworkHandle) Autorelease() MLSNFrameworkHandle {
	rv := objc.SendIfResponds[MLSNFrameworkHandle](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSNFrameworkHandle creates a new MLSNFrameworkHandle instance.
func NewMLSNFrameworkHandle() MLSNFrameworkHandle {
	class := getMLSNFrameworkHandleClass()
	rv := objc.SendIfResponds[MLSNFrameworkHandle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSNFrameworkHandleClass MLSNFrameworkHandleClass) SharedHandle() MLSNFrameworkHandle {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLSNFrameworkHandleClass.class), objc.Sel("sharedHandle"))
	return MLSNFrameworkHandleFromID(rv)
}
