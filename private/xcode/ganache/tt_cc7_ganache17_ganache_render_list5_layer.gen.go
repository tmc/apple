// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Layer] class.
var (
	_LayerClass     LayerClass
	_LayerClassOnce sync.Once
)

func getLayerClass() LayerClass {
	_LayerClassOnce.Do(func() {
		_LayerClass = LayerClass{class: objc.GetClass("_TtCC7Ganache17GanacheRenderList5Layer")}
	})
	return _LayerClass
}

// GetLayerClass returns the class object for _TtCC7Ganache17GanacheRenderList5Layer.
func GetLayerClass() LayerClass {
	return getLayerClass()
}

type LayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (lc LayerClass) Class() objc.Class {
	return lc.class
}

// Alloc allocates memory for a new instance of the class.
func (lc LayerClass) Alloc() Layer {
	rv := objc.SendIfResponds[Layer](objc.ID(lc.class), objc.Sel("alloc"))
	return rv
}

type Layer struct {
	objectivec.Object
}

// LayerFromID constructs a [Layer] from an objc.ID.
func LayerFromID(id objc.ID) Layer {
	return Layer{objectivec.Object{ID: id}}
}

// Ensure Layer implements ILayer.
var _ ILayer = Layer{}

// An interface definition for the [Layer] class.
type ILayer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (l Layer) Autorelease() Layer {
	rv := objc.SendIfResponds[Layer](l.ID, objc.Sel("autorelease"))
	return rv
}
