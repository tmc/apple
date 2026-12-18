// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLProbabilityDictionaryArrayStorage] class.
var (
	_MLProbabilityDictionaryArrayStorageClass     MLProbabilityDictionaryArrayStorageClass
	_MLProbabilityDictionaryArrayStorageClassOnce sync.Once
)

func getMLProbabilityDictionaryArrayStorageClass() MLProbabilityDictionaryArrayStorageClass {
	_MLProbabilityDictionaryArrayStorageClassOnce.Do(func() {
		_MLProbabilityDictionaryArrayStorageClass = MLProbabilityDictionaryArrayStorageClass{class: objc.GetClass("MLProbabilityDictionaryArrayStorage")}
	})
	return _MLProbabilityDictionaryArrayStorageClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLProbabilityDictionaryArrayStorageClass returns the class object for MLProbabilityDictionaryArrayStorage.
func GetMLProbabilityDictionaryArrayStorageClass() MLProbabilityDictionaryArrayStorageClass {
	return getMLProbabilityDictionaryArrayStorageClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProbabilityDictionaryArrayStorageClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLProbabilityDictionaryArrayStorageClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLProbabilityDictionaryArrayStorageClass) Alloc() MLProbabilityDictionaryArrayStorage {
	rv := objc.SendIfResponds[MLProbabilityDictionaryArrayStorage](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLProbabilityDictionaryArrayStorage.Count]
//   - [MLProbabilityDictionaryArrayStorage.MaxElementIndex]
//   - [MLProbabilityDictionaryArrayStorage.ProbabilityAtIndex]
//   - [MLProbabilityDictionaryArrayStorage.InitWithArray]
type MLProbabilityDictionaryArrayStorage struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProbabilityDictionaryArrayStorageFromID constructs a [MLProbabilityDictionaryArrayStorage] from an objc.ID.
func MLProbabilityDictionaryArrayStorageFromID(id objc.ID) MLProbabilityDictionaryArrayStorage {
	return MLProbabilityDictionaryArrayStorage{objectivec.Object{ID: id}}
}

// Ensure MLProbabilityDictionaryArrayStorage implements IMLProbabilityDictionaryArrayStorage.
var _ IMLProbabilityDictionaryArrayStorage = MLProbabilityDictionaryArrayStorage{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLProbabilityDictionaryArrayStorage] class.
//
// # Methods
//
//   - [IMLProbabilityDictionaryArrayStorage.Count]
//   - [IMLProbabilityDictionaryArrayStorage.MaxElementIndex]
//   - [IMLProbabilityDictionaryArrayStorage.ProbabilityAtIndex]
//   - [IMLProbabilityDictionaryArrayStorage.InitWithArray]
type IMLProbabilityDictionaryArrayStorage interface {
	objectivec.IObject

	// Topic: Methods

	Count() uint64
	MaxElementIndex() uint64
	ProbabilityAtIndex(index uint64) objectivec.IObject
	InitWithArray(array objectivec.IObject) MLProbabilityDictionaryArrayStorage
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLProbabilityDictionaryArrayStorage) Init() MLProbabilityDictionaryArrayStorage {
	rv := objc.SendIfResponds[MLProbabilityDictionaryArrayStorage](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLProbabilityDictionaryArrayStorage) Autorelease() MLProbabilityDictionaryArrayStorage {
	rv := objc.SendIfResponds[MLProbabilityDictionaryArrayStorage](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLProbabilityDictionaryArrayStorage creates a new MLProbabilityDictionaryArrayStorage instance.
func NewMLProbabilityDictionaryArrayStorage() MLProbabilityDictionaryArrayStorage {
	class := getMLProbabilityDictionaryArrayStorageClass()
	rv := objc.SendIfResponds[MLProbabilityDictionaryArrayStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProbabilityDictionaryArrayStorageWithArray(array objectivec.IObject) MLProbabilityDictionaryArrayStorage {
	instance := getMLProbabilityDictionaryArrayStorageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProbabilityDictionaryArrayStorage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArray:"), array)
	return MLProbabilityDictionaryArrayStorageFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionaryArrayStorage) Count() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("count"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionaryArrayStorage) MaxElementIndex() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("maxElementIndex"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionaryArrayStorage) ProbabilityAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("probabilityAtIndex:"), index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionaryArrayStorage) InitWithArray(array objectivec.IObject) MLProbabilityDictionaryArrayStorage {
	rv := objc.SendIfResponds[MLProbabilityDictionaryArrayStorage](m.ID, objc.Sel("initWithArray:"), array)
	return rv
}
