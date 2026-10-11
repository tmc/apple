// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpNodeProperty] class.
var (
	_MLOpNodePropertyClass     MLOpNodePropertyClass
	_MLOpNodePropertyClassOnce sync.Once
)

func getMLOpNodePropertyClass() MLOpNodePropertyClass {
	_MLOpNodePropertyClassOnce.Do(func() {
		_MLOpNodePropertyClass = MLOpNodePropertyClass{class: objc.GetClass("_TtC9MLOpGraph16MLOpNodeProperty")}
	})
	return _MLOpNodePropertyClass
}

// GetMLOpNodePropertyClass returns the class object for _TtC9MLOpGraph16MLOpNodeProperty.
func GetMLOpNodePropertyClass() MLOpNodePropertyClass {
	return getMLOpNodePropertyClass()
}

type MLOpNodePropertyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpNodePropertyClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpNodePropertyClass) Alloc() MLOpNodeProperty {
	rv := objc.SendIfResponds[MLOpNodeProperty](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpNodeProperty struct {
	objectivec.Object
}

// MLOpNodePropertyFromID constructs a [MLOpNodeProperty] from an objc.ID.
func MLOpNodePropertyFromID(id objc.ID) MLOpNodeProperty {
	return MLOpNodeProperty{objectivec.Object{ID: id}}
}

// NOTE: MLOpNodeProperty struct embeds objectivec.Object (parent type unavailable) but
// IMLOpNodeProperty embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpNodeProperty] class.
type IMLOpNodeProperty interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpNodeProperty) Init() MLOpNodeProperty {
	rv := objc.SendIfResponds[MLOpNodeProperty](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpNodeProperty) Autorelease() MLOpNodeProperty {
	rv := objc.SendIfResponds[MLOpNodeProperty](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpNodeProperty creates a new MLOpNodeProperty instance.
func NewMLOpNodeProperty() MLOpNodeProperty {
	class := getMLOpNodePropertyClass()
	rv := objc.SendIfResponds[MLOpNodeProperty](objc.ID(class.class), objc.Sel("new"))
	return rv
}
