// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLCompilerResult] class.
var (
	_MLCompilerResultClass     MLCompilerResultClass
	_MLCompilerResultClassOnce sync.Once
)

func getMLCompilerResultClass() MLCompilerResultClass {
	_MLCompilerResultClassOnce.Do(func() {
		_MLCompilerResultClass = MLCompilerResultClass{class: objc.GetClass("MLCompilerResult")}
	})
	return _MLCompilerResultClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCompilerResultClass returns the class object for MLCompilerResult.
func GetMLCompilerResultClass() MLCompilerResultClass {
	return getMLCompilerResultClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCompilerResultClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCompilerResultClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLCompilerResultClass) Alloc() MLCompilerResult {
	rv := objc.SendIfResponds[MLCompilerResult](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLCompilerResult.OutputFiles]
//   - [MLCompilerResult.SetOutputFiles]
type MLCompilerResult struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCompilerResultFromID constructs a [MLCompilerResult] from an objc.ID.
func MLCompilerResultFromID(id objc.ID) MLCompilerResult {
	return MLCompilerResult{objectivec.Object{ID: id}}
}

// Ensure MLCompilerResult implements IMLCompilerResult.
var _ IMLCompilerResult = MLCompilerResult{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLCompilerResult] class.
//
// # Methods
//
//   - [IMLCompilerResult.OutputFiles]
//   - [IMLCompilerResult.SetOutputFiles]
type IMLCompilerResult interface {
	objectivec.IObject

	// Topic: Methods

	OutputFiles() foundation.INSArray
	SetOutputFiles(value foundation.INSArray)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLCompilerResult) Init() MLCompilerResult {
	rv := objc.SendIfResponds[MLCompilerResult](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLCompilerResult) Autorelease() MLCompilerResult {
	rv := objc.SendIfResponds[MLCompilerResult](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLCompilerResult creates a new MLCompilerResult instance.
func NewMLCompilerResult() MLCompilerResult {
	class := getMLCompilerResultClass()
	rv := objc.SendIfResponds[MLCompilerResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerResultClass MLCompilerResultClass) ResultWithArchive(archive unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerResultClass.class), objc.Sel("resultWithArchive:"), archive)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerResultClass MLCompilerResultClass) ResultWithOutputFiles(files objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerResultClass.class), objc.Sel("resultWithOutputFiles:"), files)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCompilerResult) OutputFiles() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputFiles"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCompilerResult) SetOutputFiles(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setOutputFiles:"), value)
}
