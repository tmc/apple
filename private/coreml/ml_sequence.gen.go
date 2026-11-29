// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSequence] class.
var (
	_MLSequenceClass     MLSequenceClass
	_MLSequenceClassOnce sync.Once
)

func getMLSequenceClass() MLSequenceClass {
	_MLSequenceClassOnce.Do(func() {
		_MLSequenceClass = MLSequenceClass{class: objc.GetClass("MLSequence")}
	})
	return _MLSequenceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSequenceClass returns the class object for MLSequence.
func GetMLSequenceClass() MLSequenceClass {
	return getMLSequenceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSequenceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSequenceClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSequence extends [publicapi.MLSequence] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLSequence{MLSequence: x}
//
// # Methods
//
//   - [MLSequence.InitWithArrayType]
//   - [MLSequence.FeatureValues]
//   - [MLSequence.Values]
type MLSequence struct {
	publicapi.MLSequence
}

var _ publicapi.IMLSequence = MLSequence{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSequence) InitWithArrayType(array objectivec.IObject, type_ int64) publicapi.MLSequence {
	rv := objc.SendIfResponds[publicapi.MLSequence](m.ID, objc.Sel("initWithArray:type:"), array, type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSequenceClass MLSequenceClass) EmptySequenceWithType(type_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLSequenceClass.class), objc.Sel("emptySequenceWithType:"), type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSequenceClass MLSequenceClass) SequenceFromArrayError(array objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLSequenceClass.class), objc.Sel("sequenceFromArray:error:"), array, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSequenceClass MLSequenceClass) SequenceWithInt64Array(int64Array objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLSequenceClass.class), objc.Sel("sequenceWithInt64Array:"), int64Array)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSequenceClass MLSequenceClass) SequenceWithStringArray(array objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLSequenceClass.class), objc.Sel("sequenceWithStringArray:"), array)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSequenceClass MLSequenceClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLSequenceClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSequence) FeatureValues() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureValues"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSequence) Values() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("values"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
