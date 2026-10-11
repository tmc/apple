// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphObject] class.
var (
	_MLOpGraphObjectClass     MLOpGraphObjectClass
	_MLOpGraphObjectClassOnce sync.Once
)

func getMLOpGraphObjectClass() MLOpGraphObjectClass {
	_MLOpGraphObjectClassOnce.Do(func() {
		_MLOpGraphObjectClass = MLOpGraphObjectClass{class: objc.GetClass("_TtC9MLOpGraph15MLOpGraphObject")}
	})
	return _MLOpGraphObjectClass
}

// GetMLOpGraphObjectClass returns the class object for _TtC9MLOpGraph15MLOpGraphObject.
func GetMLOpGraphObjectClass() MLOpGraphObjectClass {
	return getMLOpGraphObjectClass()
}

type MLOpGraphObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphObjectClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphObjectClass) Alloc() MLOpGraphObject {
	rv := objc.SendIfResponds[MLOpGraphObject](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphObject struct {
	objectivec.Object
}

// MLOpGraphObjectFromID constructs a [MLOpGraphObject] from an objc.ID.
func MLOpGraphObjectFromID(id objc.ID) MLOpGraphObject {
	return MLOpGraphObject{objectivec.Object{ID: id}}
}

// NOTE: MLOpGraphObject struct embeds objectivec.Object (parent type unavailable) but
// IMLOpGraphObject embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpGraphObject] class.
type IMLOpGraphObject interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphObject) Init() MLOpGraphObject {
	rv := objc.SendIfResponds[MLOpGraphObject](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphObject) Autorelease() MLOpGraphObject {
	rv := objc.SendIfResponds[MLOpGraphObject](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphObject creates a new MLOpGraphObject instance.
func NewMLOpGraphObject() MLOpGraphObject {
	class := getMLOpGraphObjectClass()
	rv := objc.SendIfResponds[MLOpGraphObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}
