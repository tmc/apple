// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphExecutionManager] class.
var (
	_MLOpGraphMLOpGraphExecutionManagerClass     MLOpGraphMLOpGraphExecutionManagerClass
	_MLOpGraphMLOpGraphExecutionManagerClassOnce sync.Once
)

func getMLOpGraphMLOpGraphExecutionManagerClass() MLOpGraphMLOpGraphExecutionManagerClass {
	_MLOpGraphMLOpGraphExecutionManagerClassOnce.Do(func() {
		_MLOpGraphMLOpGraphExecutionManagerClass = MLOpGraphMLOpGraphExecutionManagerClass{class: objc.GetClass("MLOpGraph.MLOpGraphExecutionManager")}
	})
	return _MLOpGraphMLOpGraphExecutionManagerClass
}

// GetMLOpGraphMLOpGraphExecutionManagerClass returns the class object for MLOpGraph.MLOpGraphExecutionManager.
func GetMLOpGraphMLOpGraphExecutionManagerClass() MLOpGraphMLOpGraphExecutionManagerClass {
	return getMLOpGraphMLOpGraphExecutionManagerClass()
}

type MLOpGraphMLOpGraphExecutionManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphExecutionManagerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphExecutionManagerClass) Alloc() MLOpGraphMLOpGraphExecutionManager {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphExecutionManager](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphExecutionManager struct {
	objectivec.Object
}

// MLOpGraphMLOpGraphExecutionManagerFromID constructs a [MLOpGraphMLOpGraphExecutionManager] from an objc.ID.
func MLOpGraphMLOpGraphExecutionManagerFromID(id objc.ID) MLOpGraphMLOpGraphExecutionManager {
	return MLOpGraphMLOpGraphExecutionManager{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpGraphExecutionManager implements IMLOpGraphMLOpGraphExecutionManager.
var _ IMLOpGraphMLOpGraphExecutionManager = MLOpGraphMLOpGraphExecutionManager{}

// An interface definition for the [MLOpGraphMLOpGraphExecutionManager] class.
type IMLOpGraphMLOpGraphExecutionManager interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphExecutionManager) Autorelease() MLOpGraphMLOpGraphExecutionManager {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphExecutionManager](m.ID, objc.Sel("autorelease"))
	return rv
}
