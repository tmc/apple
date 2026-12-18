// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLProbabilityDictionary] class.
var (
	_MLProbabilityDictionaryClass     MLProbabilityDictionaryClass
	_MLProbabilityDictionaryClassOnce sync.Once
)

func getMLProbabilityDictionaryClass() MLProbabilityDictionaryClass {
	_MLProbabilityDictionaryClassOnce.Do(func() {
		_MLProbabilityDictionaryClass = MLProbabilityDictionaryClass{class: objc.GetClass("MLProbabilityDictionary")}
	})
	return _MLProbabilityDictionaryClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLProbabilityDictionaryClass returns the class object for MLProbabilityDictionary.
func GetMLProbabilityDictionaryClass() MLProbabilityDictionaryClass {
	return getMLProbabilityDictionaryClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProbabilityDictionaryClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLProbabilityDictionaryClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLProbabilityDictionaryClass) Alloc() MLProbabilityDictionary {
	rv := objc.SendIfResponds[MLProbabilityDictionary](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLProbabilityDictionary.ClassLabelOfMaxProbability]
//   - [MLProbabilityDictionary.LabelIndexMap]
//   - [MLProbabilityDictionary.Storage]
//   - [MLProbabilityDictionary.InitWithLabelIndexMapStorage]
//   - [MLProbabilityDictionary.InitWithLabelsProbabilities]
//   - [MLProbabilityDictionary.InitWithLabelsProbabilityArray]
//   - [MLProbabilityDictionary.InitWithObjectsForKeysCount]
//   - [MLProbabilityDictionary.InitWithSharedKeySetProbabilities]
//   - [MLProbabilityDictionary.InitWithSharedKeySetProbabilityArray]
//   - [MLProbabilityDictionary.InitWithSharedKeySetProbabilityMultiArray]
type MLProbabilityDictionary struct {
	foundation.NSDictionary
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProbabilityDictionaryFromID constructs a [MLProbabilityDictionary] from an objc.ID.
func MLProbabilityDictionaryFromID(id objc.ID) MLProbabilityDictionary {
	return MLProbabilityDictionary{NSDictionary: foundation.NSDictionaryFromID(id)}
}

// Ensure MLProbabilityDictionary implements IMLProbabilityDictionary.
var _ IMLProbabilityDictionary = MLProbabilityDictionary{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLProbabilityDictionary] class.
//
// # Methods
//
//   - [IMLProbabilityDictionary.ClassLabelOfMaxProbability]
//   - [IMLProbabilityDictionary.LabelIndexMap]
//   - [IMLProbabilityDictionary.Storage]
//   - [IMLProbabilityDictionary.InitWithLabelIndexMapStorage]
//   - [IMLProbabilityDictionary.InitWithLabelsProbabilities]
//   - [IMLProbabilityDictionary.InitWithLabelsProbabilityArray]
//   - [IMLProbabilityDictionary.InitWithObjectsForKeysCount]
//   - [IMLProbabilityDictionary.InitWithSharedKeySetProbabilities]
//   - [IMLProbabilityDictionary.InitWithSharedKeySetProbabilityArray]
//   - [IMLProbabilityDictionary.InitWithSharedKeySetProbabilityMultiArray]
type IMLProbabilityDictionary interface {
	foundation.INSDictionary

	// Topic: Methods

	ClassLabelOfMaxProbability() objectivec.IObject
	LabelIndexMap() IMLProbabilityDictionarySharedKeySet
	Storage() unsafe.Pointer
	InitWithLabelIndexMapStorage(map_ objectivec.IObject, storage objectivec.IObject) MLProbabilityDictionary
	InitWithLabelsProbabilities(labels objectivec.IObject, probabilities []float64) MLProbabilityDictionary
	InitWithLabelsProbabilityArray(labels objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary
	InitWithObjectsForKeysCount(objects []objectivec.IObject, keys []objectivec.IObject, count uint64) MLProbabilityDictionary
	InitWithSharedKeySetProbabilities(set objectivec.IObject, probabilities []float64) MLProbabilityDictionary
	InitWithSharedKeySetProbabilityArray(set objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary
	InitWithSharedKeySetProbabilityMultiArray(set objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLProbabilityDictionary) Init() MLProbabilityDictionary {
	rv := objc.SendIfResponds[MLProbabilityDictionary](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLProbabilityDictionary) Autorelease() MLProbabilityDictionary {
	rv := objc.SendIfResponds[MLProbabilityDictionary](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLProbabilityDictionary creates a new MLProbabilityDictionary instance.
func NewMLProbabilityDictionary() MLProbabilityDictionary {
	class := getMLProbabilityDictionaryClass()
	rv := objc.SendIfResponds[MLProbabilityDictionary](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProbabilityDictionaryWithLabelIndexMapStorage(map_ objectivec.IObject, storage objectivec.IObject) MLProbabilityDictionary {
	instance := getMLProbabilityDictionaryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLabelIndexMap:storage:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProbabilityDictionary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLabelIndexMap:storage:"), map_, storage)
	return MLProbabilityDictionaryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProbabilityDictionaryWithLabelsProbabilities(labels objectivec.IObject, probabilities []float64) MLProbabilityDictionary {
	instance := getMLProbabilityDictionaryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLabels:probabilities:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProbabilityDictionary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLabels:probabilities:"), labels, probabilities)
	return MLProbabilityDictionaryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProbabilityDictionaryWithLabelsProbabilityArray(labels objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary {
	instance := getMLProbabilityDictionaryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLabels:probabilityArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProbabilityDictionary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLabels:probabilityArray:"), labels, array)
	return MLProbabilityDictionaryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProbabilityDictionaryWithSharedKeySetProbabilities(set objectivec.IObject, probabilities []float64) MLProbabilityDictionary {
	instance := getMLProbabilityDictionaryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSharedKeySet:probabilities:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProbabilityDictionary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSharedKeySet:probabilities:"), set, probabilities)
	return MLProbabilityDictionaryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProbabilityDictionaryWithSharedKeySetProbabilityArray(set objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary {
	instance := getMLProbabilityDictionaryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSharedKeySet:probabilityArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProbabilityDictionary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSharedKeySet:probabilityArray:"), set, array)
	return MLProbabilityDictionaryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProbabilityDictionaryWithSharedKeySetProbabilityMultiArray(set objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary {
	instance := getMLProbabilityDictionaryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSharedKeySet:probabilityMultiArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProbabilityDictionary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSharedKeySet:probabilityMultiArray:"), set, array)
	return MLProbabilityDictionaryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionary) ClassLabelOfMaxProbability() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classLabelOfMaxProbability"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionary) InitWithLabelIndexMapStorage(map_ objectivec.IObject, storage objectivec.IObject) MLProbabilityDictionary {
	rv := objc.SendIfResponds[MLProbabilityDictionary](m.ID, objc.Sel("initWithLabelIndexMap:storage:"), map_, storage)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionary) InitWithLabelsProbabilities(labels objectivec.IObject, probabilities []float64) MLProbabilityDictionary {
	rv := objc.SendIfResponds[MLProbabilityDictionary](m.ID, objc.Sel("initWithLabels:probabilities:"), labels, probabilities)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionary) InitWithLabelsProbabilityArray(labels objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary {
	rv := objc.SendIfResponds[MLProbabilityDictionary](m.ID, objc.Sel("initWithLabels:probabilityArray:"), labels, array)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionary) InitWithObjectsForKeysCount(objects []objectivec.IObject, keys []objectivec.IObject, count uint64) MLProbabilityDictionary {
	rv := objc.SendIfResponds[MLProbabilityDictionary](m.ID, objc.Sel("initWithObjects:forKeys:count:"), objc.CArray(objects), objc.CArray(keys), count)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionary) InitWithSharedKeySetProbabilities(set objectivec.IObject, probabilities []float64) MLProbabilityDictionary {
	rv := objc.SendIfResponds[MLProbabilityDictionary](m.ID, objc.Sel("initWithSharedKeySet:probabilities:"), set, probabilities)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionary) InitWithSharedKeySetProbabilityArray(set objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary {
	rv := objc.SendIfResponds[MLProbabilityDictionary](m.ID, objc.Sel("initWithSharedKeySet:probabilityArray:"), set, array)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionary) InitWithSharedKeySetProbabilityMultiArray(set objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary {
	rv := objc.SendIfResponds[MLProbabilityDictionary](m.ID, objc.Sel("initWithSharedKeySet:probabilityMultiArray:"), set, array)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLProbabilityDictionaryClass MLProbabilityDictionaryClass) SharedKeySetForLabels(labels objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLProbabilityDictionaryClass.class), objc.Sel("sharedKeySetForLabels:"), labels)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionary) LabelIndexMap() IMLProbabilityDictionarySharedKeySet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("labelIndexMap"))
	return MLProbabilityDictionarySharedKeySetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionary) Storage() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("storage"))
	return rv
}
