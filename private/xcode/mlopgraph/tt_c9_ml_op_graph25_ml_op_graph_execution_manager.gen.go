// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphExecutionManager] class.
var (
	_MLOpGraphExecutionManagerClass     MLOpGraphExecutionManagerClass
	_MLOpGraphExecutionManagerClassOnce sync.Once
)

func getMLOpGraphExecutionManagerClass() MLOpGraphExecutionManagerClass {
	_MLOpGraphExecutionManagerClassOnce.Do(func() {
		_MLOpGraphExecutionManagerClass = MLOpGraphExecutionManagerClass{class: objc.GetClass("_TtC9MLOpGraph25MLOpGraphExecutionManager")}
	})
	return _MLOpGraphExecutionManagerClass
}

// GetMLOpGraphExecutionManagerClass returns the class object for _TtC9MLOpGraph25MLOpGraphExecutionManager.
func GetMLOpGraphExecutionManagerClass() MLOpGraphExecutionManagerClass {
	return getMLOpGraphExecutionManagerClass()
}

type MLOpGraphExecutionManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphExecutionManagerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphExecutionManagerClass) Alloc() MLOpGraphExecutionManager {
	rv := objc.SendIfResponds[MLOpGraphExecutionManager](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphExecutionManager struct {
	objectivec.Object
}

// MLOpGraphExecutionManagerFromID constructs a [MLOpGraphExecutionManager] from an objc.ID.
func MLOpGraphExecutionManagerFromID(id objc.ID) MLOpGraphExecutionManager {
	return MLOpGraphExecutionManager{objectivec.Object{ID: id}}
}

// NOTE: MLOpGraphExecutionManager struct embeds objectivec.Object (parent type unavailable) but
// IMLOpGraphExecutionManager embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpGraphExecutionManager] class.
type IMLOpGraphExecutionManager interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphExecutionManager) Init() MLOpGraphExecutionManager {
	rv := objc.SendIfResponds[MLOpGraphExecutionManager](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphExecutionManager) Autorelease() MLOpGraphExecutionManager {
	rv := objc.SendIfResponds[MLOpGraphExecutionManager](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphExecutionManager creates a new MLOpGraphExecutionManager instance.
func NewMLOpGraphExecutionManager() MLOpGraphExecutionManager {
	class := getMLOpGraphExecutionManagerClass()
	rv := objc.SendIfResponds[MLOpGraphExecutionManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}
