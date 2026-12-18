// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLProbabilityDictionaryMultiArrayStorage] class.
var (
	_MLProbabilityDictionaryMultiArrayStorageClass     MLProbabilityDictionaryMultiArrayStorageClass
	_MLProbabilityDictionaryMultiArrayStorageClassOnce sync.Once
)

func getMLProbabilityDictionaryMultiArrayStorageClass() MLProbabilityDictionaryMultiArrayStorageClass {
	_MLProbabilityDictionaryMultiArrayStorageClassOnce.Do(func() {
		_MLProbabilityDictionaryMultiArrayStorageClass = MLProbabilityDictionaryMultiArrayStorageClass{class: objc.GetClass("MLProbabilityDictionaryMultiArrayStorage")}
	})
	return _MLProbabilityDictionaryMultiArrayStorageClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLProbabilityDictionaryMultiArrayStorageClass returns the class object for MLProbabilityDictionaryMultiArrayStorage.
func GetMLProbabilityDictionaryMultiArrayStorageClass() MLProbabilityDictionaryMultiArrayStorageClass {
	return getMLProbabilityDictionaryMultiArrayStorageClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProbabilityDictionaryMultiArrayStorageClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLProbabilityDictionaryMultiArrayStorageClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLProbabilityDictionaryMultiArrayStorageClass) Alloc() MLProbabilityDictionaryMultiArrayStorage {
	rv := objc.SendIfResponds[MLProbabilityDictionaryMultiArrayStorage](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLProbabilityDictionaryMultiArrayStorage.Count]
//   - [MLProbabilityDictionaryMultiArrayStorage.MaxElementIndex]
//   - [MLProbabilityDictionaryMultiArrayStorage.ProbabilityAtIndex]
//   - [MLProbabilityDictionaryMultiArrayStorage.InitWithMultiArray]
type MLProbabilityDictionaryMultiArrayStorage struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProbabilityDictionaryMultiArrayStorageFromID constructs a [MLProbabilityDictionaryMultiArrayStorage] from an objc.ID.
func MLProbabilityDictionaryMultiArrayStorageFromID(id objc.ID) MLProbabilityDictionaryMultiArrayStorage {
	return MLProbabilityDictionaryMultiArrayStorage{objectivec.Object{ID: id}}
}

// Ensure MLProbabilityDictionaryMultiArrayStorage implements IMLProbabilityDictionaryMultiArrayStorage.
var _ IMLProbabilityDictionaryMultiArrayStorage = MLProbabilityDictionaryMultiArrayStorage{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLProbabilityDictionaryMultiArrayStorage] class.
//
// # Methods
//
//   - [IMLProbabilityDictionaryMultiArrayStorage.Count]
//   - [IMLProbabilityDictionaryMultiArrayStorage.MaxElementIndex]
//   - [IMLProbabilityDictionaryMultiArrayStorage.ProbabilityAtIndex]
//   - [IMLProbabilityDictionaryMultiArrayStorage.InitWithMultiArray]
type IMLProbabilityDictionaryMultiArrayStorage interface {
	objectivec.IObject

	// Topic: Methods

	Count() uint64
	MaxElementIndex() uint64
	ProbabilityAtIndex(index uint64) objectivec.IObject
	InitWithMultiArray(array objectivec.IObject) MLProbabilityDictionaryMultiArrayStorage
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLProbabilityDictionaryMultiArrayStorage) Init() MLProbabilityDictionaryMultiArrayStorage {
	rv := objc.SendIfResponds[MLProbabilityDictionaryMultiArrayStorage](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLProbabilityDictionaryMultiArrayStorage) Autorelease() MLProbabilityDictionaryMultiArrayStorage {
	rv := objc.SendIfResponds[MLProbabilityDictionaryMultiArrayStorage](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLProbabilityDictionaryMultiArrayStorage creates a new MLProbabilityDictionaryMultiArrayStorage instance.
func NewMLProbabilityDictionaryMultiArrayStorage() MLProbabilityDictionaryMultiArrayStorage {
	class := getMLProbabilityDictionaryMultiArrayStorageClass()
	rv := objc.SendIfResponds[MLProbabilityDictionaryMultiArrayStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProbabilityDictionaryMultiArrayStorageWithMultiArray(array objectivec.IObject) MLProbabilityDictionaryMultiArrayStorage {
	instance := getMLProbabilityDictionaryMultiArrayStorageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMultiArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProbabilityDictionaryMultiArrayStorage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMultiArray:"), array)
	return MLProbabilityDictionaryMultiArrayStorageFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionaryMultiArrayStorage) Count() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("count"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionaryMultiArrayStorage) MaxElementIndex() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("maxElementIndex"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionaryMultiArrayStorage) ProbabilityAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("probabilityAtIndex:"), index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionaryMultiArrayStorage) InitWithMultiArray(array objectivec.IObject) MLProbabilityDictionaryMultiArrayStorage {
	rv := objc.SendIfResponds[MLProbabilityDictionaryMultiArrayStorage](m.ID, objc.Sel("initWithMultiArray:"), array)
	return rv
}
