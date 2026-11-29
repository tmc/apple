// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLClassifier] class.
var (
	_MLClassifierClass     MLClassifierClass
	_MLClassifierClassOnce sync.Once
)

func getMLClassifierClass() MLClassifierClass {
	_MLClassifierClassOnce.Do(func() {
		_MLClassifierClass = MLClassifierClass{class: objc.GetClass("MLClassifier")}
	})
	return _MLClassifierClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLClassifierClass returns the class object for MLClassifier.
func GetMLClassifierClass() MLClassifierClass {
	return getMLClassifierClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLClassifierClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLClassifierClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLClassifierClass) Alloc() MLClassifier {
	rv := objc.SendIfResponds[MLClassifier](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// A parent class referenced by other CoreML classes. [Full Topic]
type MLClassifier struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLClassifierFromID constructs a [MLClassifier] from an objc.ID.
//
// A parent class referenced by other CoreML classes.
func MLClassifierFromID(id objc.ID) MLClassifier {
	return MLClassifier{objectivec.Object{ID: id}}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLClassifierObjectFromID is an alias for [MLClassifierFromID] for class/protocol name collisions.
func MLClassifierObjectFromID(id objc.ID) MLClassifier { return MLClassifierFromID(id) }

// Ensure MLClassifier implements IMLClassifier.
var _ IMLClassifier = MLClassifier{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLClassifier] class.
type IMLClassifier interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLClassifier) Init() MLClassifier {
	rv := objc.SendIfResponds[MLClassifier](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLClassifier) Autorelease() MLClassifier {
	rv := objc.SendIfResponds[MLClassifier](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLClassifier creates a new MLClassifier instance.
func NewMLClassifier() MLClassifier {
	class := getMLClassifierClass()
	rv := objc.SendIfResponds[MLClassifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}
