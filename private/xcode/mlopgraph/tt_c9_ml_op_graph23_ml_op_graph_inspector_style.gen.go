// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphInspectorStyle] class.
var (
	_MLOpGraphInspectorStyleClass     MLOpGraphInspectorStyleClass
	_MLOpGraphInspectorStyleClassOnce sync.Once
)

func getMLOpGraphInspectorStyleClass() MLOpGraphInspectorStyleClass {
	_MLOpGraphInspectorStyleClassOnce.Do(func() {
		_MLOpGraphInspectorStyleClass = MLOpGraphInspectorStyleClass{class: objc.GetClass("_TtC9MLOpGraph23MLOpGraphInspectorStyle")}
	})
	return _MLOpGraphInspectorStyleClass
}

// GetMLOpGraphInspectorStyleClass returns the class object for _TtC9MLOpGraph23MLOpGraphInspectorStyle.
func GetMLOpGraphInspectorStyleClass() MLOpGraphInspectorStyleClass {
	return getMLOpGraphInspectorStyleClass()
}

type MLOpGraphInspectorStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphInspectorStyleClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphInspectorStyleClass) Alloc() MLOpGraphInspectorStyle {
	rv := objc.SendIfResponds[MLOpGraphInspectorStyle](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphInspectorStyle struct {
	objectivec.Object
}

// MLOpGraphInspectorStyleFromID constructs a [MLOpGraphInspectorStyle] from an objc.ID.
func MLOpGraphInspectorStyleFromID(id objc.ID) MLOpGraphInspectorStyle {
	return MLOpGraphInspectorStyle{objectivec.Object{ID: id}}
}

// NOTE: MLOpGraphInspectorStyle struct embeds objectivec.Object (parent type unavailable) but
// IMLOpGraphInspectorStyle embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpGraphInspectorStyle] class.
type IMLOpGraphInspectorStyle interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphInspectorStyle) Init() MLOpGraphInspectorStyle {
	rv := objc.SendIfResponds[MLOpGraphInspectorStyle](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphInspectorStyle) Autorelease() MLOpGraphInspectorStyle {
	rv := objc.SendIfResponds[MLOpGraphInspectorStyle](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphInspectorStyle creates a new MLOpGraphInspectorStyle instance.
func NewMLOpGraphInspectorStyle() MLOpGraphInspectorStyle {
	class := getMLOpGraphInspectorStyleClass()
	rv := objc.SendIfResponds[MLOpGraphInspectorStyle](objc.ID(class.class), objc.Sel("new"))
	return rv
}
