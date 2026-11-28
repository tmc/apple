// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphObject] class.
var (
	_MLOpGraphMLOpGraphObjectClass     MLOpGraphMLOpGraphObjectClass
	_MLOpGraphMLOpGraphObjectClassOnce sync.Once
)

func getMLOpGraphMLOpGraphObjectClass() MLOpGraphMLOpGraphObjectClass {
	_MLOpGraphMLOpGraphObjectClassOnce.Do(func() {
		_MLOpGraphMLOpGraphObjectClass = MLOpGraphMLOpGraphObjectClass{class: objc.GetClass("MLOpGraph.MLOpGraphObject")}
	})
	return _MLOpGraphMLOpGraphObjectClass
}

// GetMLOpGraphMLOpGraphObjectClass returns the class object for MLOpGraph.MLOpGraphObject.
func GetMLOpGraphMLOpGraphObjectClass() MLOpGraphMLOpGraphObjectClass {
	return getMLOpGraphMLOpGraphObjectClass()
}

type MLOpGraphMLOpGraphObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphObjectClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphObjectClass) Alloc() MLOpGraphMLOpGraphObject {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphObject](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphObject struct {
	objectivec.Object
}

// MLOpGraphMLOpGraphObjectFromID constructs a [MLOpGraphMLOpGraphObject] from an objc.ID.
func MLOpGraphMLOpGraphObjectFromID(id objc.ID) MLOpGraphMLOpGraphObject {
	return MLOpGraphMLOpGraphObject{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpGraphObject implements IMLOpGraphMLOpGraphObject.
var _ IMLOpGraphMLOpGraphObject = MLOpGraphMLOpGraphObject{}

// An interface definition for the [MLOpGraphMLOpGraphObject] class.
type IMLOpGraphMLOpGraphObject interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphObject) Autorelease() MLOpGraphMLOpGraphObject {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphObject](m.ID, objc.Sel("autorelease"))
	return rv
}
