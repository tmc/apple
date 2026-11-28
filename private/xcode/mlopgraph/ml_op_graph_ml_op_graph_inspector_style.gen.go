// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphInspectorStyle] class.
var (
	_MLOpGraphMLOpGraphInspectorStyleClass     MLOpGraphMLOpGraphInspectorStyleClass
	_MLOpGraphMLOpGraphInspectorStyleClassOnce sync.Once
)

func getMLOpGraphMLOpGraphInspectorStyleClass() MLOpGraphMLOpGraphInspectorStyleClass {
	_MLOpGraphMLOpGraphInspectorStyleClassOnce.Do(func() {
		_MLOpGraphMLOpGraphInspectorStyleClass = MLOpGraphMLOpGraphInspectorStyleClass{class: objc.GetClass("MLOpGraph.MLOpGraphInspectorStyle")}
	})
	return _MLOpGraphMLOpGraphInspectorStyleClass
}

// GetMLOpGraphMLOpGraphInspectorStyleClass returns the class object for MLOpGraph.MLOpGraphInspectorStyle.
func GetMLOpGraphMLOpGraphInspectorStyleClass() MLOpGraphMLOpGraphInspectorStyleClass {
	return getMLOpGraphMLOpGraphInspectorStyleClass()
}

type MLOpGraphMLOpGraphInspectorStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphInspectorStyleClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphInspectorStyleClass) Alloc() MLOpGraphMLOpGraphInspectorStyle {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphInspectorStyle](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphInspectorStyle struct {
	objectivec.Object
}

// MLOpGraphMLOpGraphInspectorStyleFromID constructs a [MLOpGraphMLOpGraphInspectorStyle] from an objc.ID.
func MLOpGraphMLOpGraphInspectorStyleFromID(id objc.ID) MLOpGraphMLOpGraphInspectorStyle {
	return MLOpGraphMLOpGraphInspectorStyle{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpGraphInspectorStyle implements IMLOpGraphMLOpGraphInspectorStyle.
var _ IMLOpGraphMLOpGraphInspectorStyle = MLOpGraphMLOpGraphInspectorStyle{}

// An interface definition for the [MLOpGraphMLOpGraphInspectorStyle] class.
type IMLOpGraphMLOpGraphInspectorStyle interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphInspectorStyle) Autorelease() MLOpGraphMLOpGraphInspectorStyle {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphInspectorStyle](m.ID, objc.Sel("autorelease"))
	return rv
}
