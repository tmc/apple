// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLRegressor] class.
var (
	_MLRegressorClass     MLRegressorClass
	_MLRegressorClassOnce sync.Once
)

func getMLRegressorClass() MLRegressorClass {
	_MLRegressorClassOnce.Do(func() {
		_MLRegressorClass = MLRegressorClass{class: objc.GetClass("MLRegressor")}
	})
	return _MLRegressorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLRegressorClass returns the class object for MLRegressor.
func GetMLRegressorClass() MLRegressorClass {
	return getMLRegressorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLRegressorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLRegressorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLRegressorClass) Alloc() MLRegressor {
	rv := objc.SendIfResponds[MLRegressor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// A parent class referenced by other CoreML classes. [Full Topic]
type MLRegressor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLRegressorFromID constructs a [MLRegressor] from an objc.ID.
//
// A parent class referenced by other CoreML classes.
func MLRegressorFromID(id objc.ID) MLRegressor {
	return MLRegressor{objectivec.Object{ID: id}}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLRegressorObjectFromID is an alias for [MLRegressorFromID] for class/protocol name collisions.
func MLRegressorObjectFromID(id objc.ID) MLRegressor { return MLRegressorFromID(id) }

// Ensure MLRegressor implements IMLRegressor.
var _ IMLRegressor = MLRegressor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLRegressor] class.
type IMLRegressor interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLRegressor) Init() MLRegressor {
	rv := objc.SendIfResponds[MLRegressor](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLRegressor) Autorelease() MLRegressor {
	rv := objc.SendIfResponds[MLRegressor](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLRegressor creates a new MLRegressor instance.
func NewMLRegressor() MLRegressor {
	class := getMLRegressorClass()
	rv := objc.SendIfResponds[MLRegressor](objc.ID(class.class), objc.Sel("new"))
	return rv
}
