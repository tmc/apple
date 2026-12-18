// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLProbabilityDictionarySharedKeySet] class.
var (
	_MLProbabilityDictionarySharedKeySetClass     MLProbabilityDictionarySharedKeySetClass
	_MLProbabilityDictionarySharedKeySetClassOnce sync.Once
)

func getMLProbabilityDictionarySharedKeySetClass() MLProbabilityDictionarySharedKeySetClass {
	_MLProbabilityDictionarySharedKeySetClassOnce.Do(func() {
		_MLProbabilityDictionarySharedKeySetClass = MLProbabilityDictionarySharedKeySetClass{class: objc.GetClass("MLProbabilityDictionarySharedKeySet")}
	})
	return _MLProbabilityDictionarySharedKeySetClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLProbabilityDictionarySharedKeySetClass returns the class object for MLProbabilityDictionarySharedKeySet.
func GetMLProbabilityDictionarySharedKeySetClass() MLProbabilityDictionarySharedKeySetClass {
	return getMLProbabilityDictionarySharedKeySetClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProbabilityDictionarySharedKeySetClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLProbabilityDictionarySharedKeySetClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLProbabilityDictionarySharedKeySetClass) Alloc() MLProbabilityDictionarySharedKeySet {
	rv := objc.SendIfResponds[MLProbabilityDictionarySharedKeySet](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLProbabilityDictionarySharedKeySet.Count]
//   - [MLProbabilityDictionarySharedKeySet.IndexOfLabel]
//   - [MLProbabilityDictionarySharedKeySet.LabelAtIndex]
//   - [MLProbabilityDictionarySharedKeySet.LabelEnumerator]
//   - [MLProbabilityDictionarySharedKeySet.UniqueLabelCount]
//   - [MLProbabilityDictionarySharedKeySet.InitWithLabels]
type MLProbabilityDictionarySharedKeySet struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProbabilityDictionarySharedKeySetFromID constructs a [MLProbabilityDictionarySharedKeySet] from an objc.ID.
func MLProbabilityDictionarySharedKeySetFromID(id objc.ID) MLProbabilityDictionarySharedKeySet {
	return MLProbabilityDictionarySharedKeySet{objectivec.Object{ID: id}}
}

// Ensure MLProbabilityDictionarySharedKeySet implements IMLProbabilityDictionarySharedKeySet.
var _ IMLProbabilityDictionarySharedKeySet = MLProbabilityDictionarySharedKeySet{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLProbabilityDictionarySharedKeySet] class.
//
// # Methods
//
//   - [IMLProbabilityDictionarySharedKeySet.Count]
//   - [IMLProbabilityDictionarySharedKeySet.IndexOfLabel]
//   - [IMLProbabilityDictionarySharedKeySet.LabelAtIndex]
//   - [IMLProbabilityDictionarySharedKeySet.LabelEnumerator]
//   - [IMLProbabilityDictionarySharedKeySet.UniqueLabelCount]
//   - [IMLProbabilityDictionarySharedKeySet.InitWithLabels]
type IMLProbabilityDictionarySharedKeySet interface {
	objectivec.IObject

	// Topic: Methods

	Count() uint64
	IndexOfLabel(label objectivec.IObject) uint64
	LabelAtIndex(index uint64) objectivec.IObject
	LabelEnumerator() foundation.NSEnumerator
	UniqueLabelCount() uint64
	InitWithLabels(labels objectivec.IObject) MLProbabilityDictionarySharedKeySet
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLProbabilityDictionarySharedKeySet) Init() MLProbabilityDictionarySharedKeySet {
	rv := objc.SendIfResponds[MLProbabilityDictionarySharedKeySet](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLProbabilityDictionarySharedKeySet) Autorelease() MLProbabilityDictionarySharedKeySet {
	rv := objc.SendIfResponds[MLProbabilityDictionarySharedKeySet](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLProbabilityDictionarySharedKeySet creates a new MLProbabilityDictionarySharedKeySet instance.
func NewMLProbabilityDictionarySharedKeySet() MLProbabilityDictionarySharedKeySet {
	class := getMLProbabilityDictionarySharedKeySetClass()
	rv := objc.SendIfResponds[MLProbabilityDictionarySharedKeySet](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProbabilityDictionarySharedKeySetWithLabels(labels objectivec.IObject) MLProbabilityDictionarySharedKeySet {
	instance := getMLProbabilityDictionarySharedKeySetClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLabels:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProbabilityDictionarySharedKeySet{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLabels:"), labels)
	return MLProbabilityDictionarySharedKeySetFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionarySharedKeySet) IndexOfLabel(label objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("indexOfLabel:"), label)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionarySharedKeySet) LabelAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("labelAtIndex:"), index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionarySharedKeySet) InitWithLabels(labels objectivec.IObject) MLProbabilityDictionarySharedKeySet {
	rv := objc.SendIfResponds[MLProbabilityDictionarySharedKeySet](m.ID, objc.Sel("initWithLabels:"), labels)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionarySharedKeySet) Count() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("count"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionarySharedKeySet) LabelEnumerator() foundation.NSEnumerator {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("labelEnumerator"))
	return foundation.NSEnumeratorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProbabilityDictionarySharedKeySet) UniqueLabelCount() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("uniqueLabelCount"))
	return rv
}
