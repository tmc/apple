// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphSessionModel] class.
var (
	_MLOpGraphMLOpGraphSessionModelClass     MLOpGraphMLOpGraphSessionModelClass
	_MLOpGraphMLOpGraphSessionModelClassOnce sync.Once
)

func getMLOpGraphMLOpGraphSessionModelClass() MLOpGraphMLOpGraphSessionModelClass {
	_MLOpGraphMLOpGraphSessionModelClassOnce.Do(func() {
		_MLOpGraphMLOpGraphSessionModelClass = MLOpGraphMLOpGraphSessionModelClass{class: objc.GetClass("MLOpGraph.MLOpGraphSessionModel")}
	})
	return _MLOpGraphMLOpGraphSessionModelClass
}

// GetMLOpGraphMLOpGraphSessionModelClass returns the class object for MLOpGraph.MLOpGraphSessionModel.
func GetMLOpGraphMLOpGraphSessionModelClass() MLOpGraphMLOpGraphSessionModelClass {
	return getMLOpGraphMLOpGraphSessionModelClass()
}

type MLOpGraphMLOpGraphSessionModelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphSessionModelClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphSessionModelClass) Alloc() MLOpGraphMLOpGraphSessionModel {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphSessionModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphSessionModel struct {
	objectivec.Object
}

// MLOpGraphMLOpGraphSessionModelFromID constructs a [MLOpGraphMLOpGraphSessionModel] from an objc.ID.
func MLOpGraphMLOpGraphSessionModelFromID(id objc.ID) MLOpGraphMLOpGraphSessionModel {
	return MLOpGraphMLOpGraphSessionModel{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpGraphSessionModel implements IMLOpGraphMLOpGraphSessionModel.
var _ IMLOpGraphMLOpGraphSessionModel = MLOpGraphMLOpGraphSessionModel{}

// An interface definition for the [MLOpGraphMLOpGraphSessionModel] class.
type IMLOpGraphMLOpGraphSessionModel interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphSessionModel) Autorelease() MLOpGraphMLOpGraphSessionModel {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphSessionModel](m.ID, objc.Sel("autorelease"))
	return rv
}
