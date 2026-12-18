// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/quartzcore"
)

// The class instance for the [VZDRMLayer] class.
var (
	_VZDRMLayerClass     VZDRMLayerClass
	_VZDRMLayerClassOnce sync.Once
)

func getVZDRMLayerClass() VZDRMLayerClass {
	_VZDRMLayerClassOnce.Do(func() {
		_VZDRMLayerClass = VZDRMLayerClass{class: objc.GetClass("_VZDRMLayer")}
	})
	return _VZDRMLayerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZDRMLayerClass returns the class object for _VZDRMLayer.
func GetVZDRMLayerClass() VZDRMLayerClass {
	return getVZDRMLayerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZDRMLayerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZDRMLayerClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZDRMLayerClass) Alloc() VZDRMLayer {
	rv := objc.SendIfResponds[VZDRMLayer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZDRMLayer.LayerDidResize]
//   - [VZDRMLayer.InitForTestingContent]
//   - [VZDRMLayer.InitWithParentLayer]
type VZDRMLayer struct {
	quartzcore.CALayer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZDRMLayerFromID constructs a [VZDRMLayer] from an objc.ID.
func VZDRMLayerFromID(id objc.ID) VZDRMLayer {
	return VZDRMLayer{CALayer: quartzcore.CALayerFromID(id)}
}

// Ensure VZDRMLayer implements IVZDRMLayer.
var _ IVZDRMLayer = VZDRMLayer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZDRMLayer] class.
//
// # Methods
//
//   - [IVZDRMLayer.LayerDidResize]
//   - [IVZDRMLayer.InitForTestingContent]
//   - [IVZDRMLayer.InitWithParentLayer]
type IVZDRMLayer interface {
	quartzcore.ICALayer

	// Topic: Methods

	LayerDidResize(resize corefoundation.CGSize)
	InitForTestingContent(testing objectivec.IObject, content objectivec.IObject) VZDRMLayer
	InitWithParentLayer(layer objectivec.IObject) VZDRMLayer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZDRMLayer) Init() VZDRMLayer {
	rv := objc.SendIfResponds[VZDRMLayer](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZDRMLayer) Autorelease() VZDRMLayer {
	rv := objc.SendIfResponds[VZDRMLayer](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZDRMLayer creates a new VZDRMLayer instance.
func NewVZDRMLayer() VZDRMLayer {
	class := getVZDRMLayerClass()
	rv := objc.SendIfResponds[VZDRMLayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZDRMLayerForTestingContent(testing objectivec.IObject, content objectivec.IObject) VZDRMLayer {
	instance := getVZDRMLayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForTesting:content:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZDRMLayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForTesting:content:"), testing, content)
	return VZDRMLayerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZDRMLayerWithParentLayer(layer objectivec.IObject) VZDRMLayer {
	instance := getVZDRMLayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParentLayer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZDRMLayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParentLayer:"), layer)
	return VZDRMLayerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDRMLayer) LayerDidResize(resize corefoundation.CGSize) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("layerDidResize:"), resize)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDRMLayer) InitForTestingContent(testing objectivec.IObject, content objectivec.IObject) VZDRMLayer {
	rv := objc.SendIfResponds[VZDRMLayer](v.ID, objc.Sel("initForTesting:content:"), testing, content)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDRMLayer) InitWithParentLayer(layer objectivec.IObject) VZDRMLayer {
	rv := objc.SendIfResponds[VZDRMLayer](v.ID, objc.Sel("initWithParentLayer:"), layer)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_VZDRMLayerClass VZDRMLayerClass) IsSupported() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VZDRMLayerClass.class), objc.Sel("isSupported"))
	return rv
}
