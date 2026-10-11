// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpInspectorPropertyValueElementDataSource] class.
var (
	_MLOpInspectorPropertyValueElementDataSourceClass     MLOpInspectorPropertyValueElementDataSourceClass
	_MLOpInspectorPropertyValueElementDataSourceClassOnce sync.Once
)

func getMLOpInspectorPropertyValueElementDataSourceClass() MLOpInspectorPropertyValueElementDataSourceClass {
	_MLOpInspectorPropertyValueElementDataSourceClassOnce.Do(func() {
		_MLOpInspectorPropertyValueElementDataSourceClass = MLOpInspectorPropertyValueElementDataSourceClass{class: objc.GetClass("_TtC9MLOpGraph43MLOpInspectorPropertyValueElementDataSource")}
	})
	return _MLOpInspectorPropertyValueElementDataSourceClass
}

// GetMLOpInspectorPropertyValueElementDataSourceClass returns the class object for _TtC9MLOpGraph43MLOpInspectorPropertyValueElementDataSource.
func GetMLOpInspectorPropertyValueElementDataSourceClass() MLOpInspectorPropertyValueElementDataSourceClass {
	return getMLOpInspectorPropertyValueElementDataSourceClass()
}

type MLOpInspectorPropertyValueElementDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpInspectorPropertyValueElementDataSourceClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpInspectorPropertyValueElementDataSourceClass) Alloc() MLOpInspectorPropertyValueElementDataSource {
	rv := objc.SendIfResponds[MLOpInspectorPropertyValueElementDataSource](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpInspectorPropertyValueElementDataSource struct {
	objectivec.Object
}

// MLOpInspectorPropertyValueElementDataSourceFromID constructs a [MLOpInspectorPropertyValueElementDataSource] from an objc.ID.
func MLOpInspectorPropertyValueElementDataSourceFromID(id objc.ID) MLOpInspectorPropertyValueElementDataSource {
	return MLOpInspectorPropertyValueElementDataSource{objectivec.Object{ID: id}}
}

// NOTE: MLOpInspectorPropertyValueElementDataSource struct embeds objectivec.Object (parent type unavailable) but
// IMLOpInspectorPropertyValueElementDataSource embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpInspectorPropertyValueElementDataSource] class.
type IMLOpInspectorPropertyValueElementDataSource interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpInspectorPropertyValueElementDataSource) Init() MLOpInspectorPropertyValueElementDataSource {
	rv := objc.SendIfResponds[MLOpInspectorPropertyValueElementDataSource](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpInspectorPropertyValueElementDataSource) Autorelease() MLOpInspectorPropertyValueElementDataSource {
	rv := objc.SendIfResponds[MLOpInspectorPropertyValueElementDataSource](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpInspectorPropertyValueElementDataSource creates a new MLOpInspectorPropertyValueElementDataSource instance.
func NewMLOpInspectorPropertyValueElementDataSource() MLOpInspectorPropertyValueElementDataSource {
	class := getMLOpInspectorPropertyValueElementDataSourceClass()
	rv := objc.SendIfResponds[MLOpInspectorPropertyValueElementDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}
