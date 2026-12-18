// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLBatchedTensorsHolder] class.
var (
	_MLBatchedTensorsHolderClass     MLBatchedTensorsHolderClass
	_MLBatchedTensorsHolderClassOnce sync.Once
)

func getMLBatchedTensorsHolderClass() MLBatchedTensorsHolderClass {
	_MLBatchedTensorsHolderClassOnce.Do(func() {
		_MLBatchedTensorsHolderClass = MLBatchedTensorsHolderClass{class: objc.GetClass("MLBatchedTensorsHolder")}
	})
	return _MLBatchedTensorsHolderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLBatchedTensorsHolderClass returns the class object for MLBatchedTensorsHolder.
func GetMLBatchedTensorsHolderClass() MLBatchedTensorsHolderClass {
	return getMLBatchedTensorsHolderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLBatchedTensorsHolderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLBatchedTensorsHolderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLBatchedTensorsHolderClass) Alloc() MLBatchedTensorsHolder {
	rv := objc.SendIfResponds[MLBatchedTensorsHolder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLBatchedTensorsHolder.BatchedTensors]
//   - [MLBatchedTensorsHolder.NumberOfTensors]
//   - [MLBatchedTensorsHolder.InitWithBatchedTensorsNumberOfTensors]
type MLBatchedTensorsHolder struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLBatchedTensorsHolderFromID constructs a [MLBatchedTensorsHolder] from an objc.ID.
func MLBatchedTensorsHolderFromID(id objc.ID) MLBatchedTensorsHolder {
	return MLBatchedTensorsHolder{objectivec.Object{ID: id}}
}

// Ensure MLBatchedTensorsHolder implements IMLBatchedTensorsHolder.
var _ IMLBatchedTensorsHolder = MLBatchedTensorsHolder{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLBatchedTensorsHolder] class.
//
// # Methods
//
//   - [IMLBatchedTensorsHolder.BatchedTensors]
//   - [IMLBatchedTensorsHolder.NumberOfTensors]
//   - [IMLBatchedTensorsHolder.InitWithBatchedTensorsNumberOfTensors]
type IMLBatchedTensorsHolder interface {
	objectivec.IObject

	// Topic: Methods

	BatchedTensors() foundation.INSDictionary
	NumberOfTensors() uint64
	InitWithBatchedTensorsNumberOfTensors(tensors objectivec.IObject, tensors2 uint64) MLBatchedTensorsHolder
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLBatchedTensorsHolder) Init() MLBatchedTensorsHolder {
	rv := objc.SendIfResponds[MLBatchedTensorsHolder](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLBatchedTensorsHolder) Autorelease() MLBatchedTensorsHolder {
	rv := objc.SendIfResponds[MLBatchedTensorsHolder](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLBatchedTensorsHolder creates a new MLBatchedTensorsHolder instance.
func NewMLBatchedTensorsHolder() MLBatchedTensorsHolder {
	class := getMLBatchedTensorsHolderClass()
	rv := objc.SendIfResponds[MLBatchedTensorsHolder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLBatchedTensorsHolderWithBatchedTensorsNumberOfTensors(tensors objectivec.IObject, tensors2 uint64) MLBatchedTensorsHolder {
	instance := getMLBatchedTensorsHolderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBatchedTensors:numberOfTensors:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLBatchedTensorsHolder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBatchedTensors:numberOfTensors:"), tensors, tensors2)
	return MLBatchedTensorsHolderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBatchedTensorsHolder) InitWithBatchedTensorsNumberOfTensors(tensors objectivec.IObject, tensors2 uint64) MLBatchedTensorsHolder {
	rv := objc.SendIfResponds[MLBatchedTensorsHolder](m.ID, objc.Sel("initWithBatchedTensors:numberOfTensors:"), tensors, tensors2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBatchedTensorsHolder) BatchedTensors() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("batchedTensors"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBatchedTensorsHolder) NumberOfTensors() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("numberOfTensors"))
	return rv
}
