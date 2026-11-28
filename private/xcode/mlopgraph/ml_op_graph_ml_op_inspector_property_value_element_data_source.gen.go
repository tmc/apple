// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpInspectorPropertyValueElementDataSource] class.
var (
	_MLOpGraphMLOpInspectorPropertyValueElementDataSourceClass     MLOpGraphMLOpInspectorPropertyValueElementDataSourceClass
	_MLOpGraphMLOpInspectorPropertyValueElementDataSourceClassOnce sync.Once
)

func getMLOpGraphMLOpInspectorPropertyValueElementDataSourceClass() MLOpGraphMLOpInspectorPropertyValueElementDataSourceClass {
	_MLOpGraphMLOpInspectorPropertyValueElementDataSourceClassOnce.Do(func() {
		_MLOpGraphMLOpInspectorPropertyValueElementDataSourceClass = MLOpGraphMLOpInspectorPropertyValueElementDataSourceClass{class: objc.GetClass("MLOpGraph.MLOpInspectorPropertyValueElementDataSource")}
	})
	return _MLOpGraphMLOpInspectorPropertyValueElementDataSourceClass
}

// GetMLOpGraphMLOpInspectorPropertyValueElementDataSourceClass returns the class object for MLOpGraph.MLOpInspectorPropertyValueElementDataSource.
func GetMLOpGraphMLOpInspectorPropertyValueElementDataSourceClass() MLOpGraphMLOpInspectorPropertyValueElementDataSourceClass {
	return getMLOpGraphMLOpInspectorPropertyValueElementDataSourceClass()
}

type MLOpGraphMLOpInspectorPropertyValueElementDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpInspectorPropertyValueElementDataSourceClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpInspectorPropertyValueElementDataSourceClass) Alloc() MLOpGraphMLOpInspectorPropertyValueElementDataSource {
	rv := objc.SendIfResponds[MLOpGraphMLOpInspectorPropertyValueElementDataSource](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpInspectorPropertyValueElementDataSource struct {
	objectivec.Object
}

// MLOpGraphMLOpInspectorPropertyValueElementDataSourceFromID constructs a [MLOpGraphMLOpInspectorPropertyValueElementDataSource] from an objc.ID.
func MLOpGraphMLOpInspectorPropertyValueElementDataSourceFromID(id objc.ID) MLOpGraphMLOpInspectorPropertyValueElementDataSource {
	return MLOpGraphMLOpInspectorPropertyValueElementDataSource{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpInspectorPropertyValueElementDataSource implements IMLOpGraphMLOpInspectorPropertyValueElementDataSource.
var _ IMLOpGraphMLOpInspectorPropertyValueElementDataSource = MLOpGraphMLOpInspectorPropertyValueElementDataSource{}

// An interface definition for the [MLOpGraphMLOpInspectorPropertyValueElementDataSource] class.
type IMLOpGraphMLOpInspectorPropertyValueElementDataSource interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpInspectorPropertyValueElementDataSource) Autorelease() MLOpGraphMLOpInspectorPropertyValueElementDataSource {
	rv := objc.SendIfResponds[MLOpGraphMLOpInspectorPropertyValueElementDataSource](m.ID, objc.Sel("autorelease"))
	return rv
}
