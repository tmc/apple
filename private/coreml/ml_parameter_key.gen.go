// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLParameterKey] class.
var (
	_MLParameterKeyClass     MLParameterKeyClass
	_MLParameterKeyClassOnce sync.Once
)

func getMLParameterKeyClass() MLParameterKeyClass {
	_MLParameterKeyClassOnce.Do(func() {
		_MLParameterKeyClass = MLParameterKeyClass{class: objc.GetClass("MLParameterKey")}
	})
	return _MLParameterKeyClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLParameterKeyClass returns the class object for MLParameterKey.
func GetMLParameterKeyClass() MLParameterKeyClass {
	return getMLParameterKeyClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLParameterKeyClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLParameterKeyClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterKeyClass MLParameterKeyClass) MaxDepth() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterKeyClass.class), objc.Sel("maxDepth"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterKeyClass MLParameterKeyClass) MinChildWeight() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterKeyClass.class), objc.Sel("minChildWeight"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterKeyClass MLParameterKeyClass) NumClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterKeyClass.class), objc.Sel("numClasses"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterKeyClass MLParameterKeyClass) NumTrees() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterKeyClass.class), objc.Sel("numTrees"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterKeyClass MLParameterKeyClass) Objective() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterKeyClass.class), objc.Sel("objective"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterKeyClass MLParameterKeyClass) PrecisionRecallCurves() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterKeyClass.class), objc.Sel("precisionRecallCurves"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterKeyClass MLParameterKeyClass) UpdateType() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterKeyClass.class), objc.Sel("updateType"))
	return objectivec.Object{ID: rv}
}
