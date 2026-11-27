// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMLTensorStorageView] class.
var (
	_CoreMLMLTensorStorageViewClass     CoreMLMLTensorStorageViewClass
	_CoreMLMLTensorStorageViewClassOnce sync.Once
)

func getCoreMLMLTensorStorageViewClass() CoreMLMLTensorStorageViewClass {
	_CoreMLMLTensorStorageViewClassOnce.Do(func() {
		_CoreMLMLTensorStorageViewClass = CoreMLMLTensorStorageViewClass{class: objc.GetClass("CoreML.MLTensorStorageView")}
	})
	return _CoreMLMLTensorStorageViewClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMLTensorStorageViewClass returns the class object for CoreML.MLTensorStorageView.
func GetCoreMLMLTensorStorageViewClass() CoreMLMLTensorStorageViewClass {
	return getCoreMLMLTensorStorageViewClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLTensorStorageViewClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMLTensorStorageViewClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMLTensorStorageViewClass) Alloc() CoreMLMLTensorStorageView {
	rv := objc.SendIfResponds[CoreMLMLTensorStorageView](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLTensorStorageView struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMLTensorStorageViewFromID constructs a [CoreMLMLTensorStorageView] from an objc.ID.
func CoreMLMLTensorStorageViewFromID(id objc.ID) CoreMLMLTensorStorageView {
	return CoreMLMLTensorStorageView{objectivec.Object{ID: id}}
}

// Ensure CoreMLMLTensorStorageView implements ICoreMLMLTensorStorageView.
var _ ICoreMLMLTensorStorageView = CoreMLMLTensorStorageView{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMLTensorStorageView] class.
type ICoreMLMLTensorStorageView interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMLTensorStorageView) Init() CoreMLMLTensorStorageView {
	rv := objc.SendIfResponds[CoreMLMLTensorStorageView](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMLTensorStorageView) Autorelease() CoreMLMLTensorStorageView {
	rv := objc.SendIfResponds[CoreMLMLTensorStorageView](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMLTensorStorageView creates a new CoreMLMLTensorStorageView instance.
func NewCoreMLMLTensorStorageView() CoreMLMLTensorStorageView {
	class := getCoreMLMLTensorStorageViewClass()
	rv := objc.SendIfResponds[CoreMLMLTensorStorageView](objc.ID(class.class), objc.Sel("new"))
	return rv
}
