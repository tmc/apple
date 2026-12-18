// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTRasterMapLayer] class.
var (
	_GTRasterMapLayerClass     GTRasterMapLayerClass
	_GTRasterMapLayerClassOnce sync.Once
)

func getGTRasterMapLayerClass() GTRasterMapLayerClass {
	_GTRasterMapLayerClassOnce.Do(func() {
		_GTRasterMapLayerClass = GTRasterMapLayerClass{class: objc.GetClass("GTRasterMapLayer")}
	})
	return _GTRasterMapLayerClass
}

// GetGTRasterMapLayerClass returns the class object for GTRasterMapLayer.
func GetGTRasterMapLayerClass() GTRasterMapLayerClass {
	return getGTRasterMapLayerClass()
}

type GTRasterMapLayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTRasterMapLayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTRasterMapLayerClass) Alloc() GTRasterMapLayer {
	rv := objc.SendIfResponds[GTRasterMapLayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTRasterMapLayer.EncodeWithCoder]
//   - [GTRasterMapLayer.HorizontalLogicalCoordinatesAtPhysicalTileBoundaries]
//   - [GTRasterMapLayer.SetHorizontalLogicalCoordinatesAtPhysicalTileBoundaries]
//   - [GTRasterMapLayer.Size]
//   - [GTRasterMapLayer.SetSize]
//   - [GTRasterMapLayer.VerticalLogicalCoordinatesAtPhysicalTileBoundaries]
//   - [GTRasterMapLayer.SetVerticalLogicalCoordinatesAtPhysicalTileBoundaries]
//   - [GTRasterMapLayer.InitWithCoder]
type GTRasterMapLayer struct {
	objectivec.Object
}

// GTRasterMapLayerFromID constructs a [GTRasterMapLayer] from an objc.ID.
func GTRasterMapLayerFromID(id objc.ID) GTRasterMapLayer {
	return GTRasterMapLayer{objectivec.Object{ID: id}}
}

// Ensure GTRasterMapLayer implements IGTRasterMapLayer.
var _ IGTRasterMapLayer = GTRasterMapLayer{}

// An interface definition for the [GTRasterMapLayer] class.
//
// # Methods
//
//   - [IGTRasterMapLayer.EncodeWithCoder]
//   - [IGTRasterMapLayer.HorizontalLogicalCoordinatesAtPhysicalTileBoundaries]
//   - [IGTRasterMapLayer.SetHorizontalLogicalCoordinatesAtPhysicalTileBoundaries]
//   - [IGTRasterMapLayer.Size]
//   - [IGTRasterMapLayer.SetSize]
//   - [IGTRasterMapLayer.VerticalLogicalCoordinatesAtPhysicalTileBoundaries]
//   - [IGTRasterMapLayer.SetVerticalLogicalCoordinatesAtPhysicalTileBoundaries]
//   - [IGTRasterMapLayer.InitWithCoder]
type IGTRasterMapLayer interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	HorizontalLogicalCoordinatesAtPhysicalTileBoundaries() foundation.INSArray
	SetHorizontalLogicalCoordinatesAtPhysicalTileBoundaries(value foundation.INSArray)
	Size() GTSize
	SetSize(value GTSize)
	VerticalLogicalCoordinatesAtPhysicalTileBoundaries() foundation.INSArray
	SetVerticalLogicalCoordinatesAtPhysicalTileBoundaries(value foundation.INSArray)
	InitWithCoder(coder foundation.INSCoder) GTRasterMapLayer
}

// Init initializes the instance.
func (g GTRasterMapLayer) Init() GTRasterMapLayer {
	rv := objc.SendIfResponds[GTRasterMapLayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTRasterMapLayer) Autorelease() GTRasterMapLayer {
	rv := objc.SendIfResponds[GTRasterMapLayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTRasterMapLayer creates a new GTRasterMapLayer instance.
func NewGTRasterMapLayer() GTRasterMapLayer {
	class := getGTRasterMapLayerClass()
	rv := objc.SendIfResponds[GTRasterMapLayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTRasterMapLayerWithCoder(coder objectivec.IObject) GTRasterMapLayer {
	instance := getGTRasterMapLayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTRasterMapLayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTRasterMapLayerFromID(rv)
}

func (g GTRasterMapLayer) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTRasterMapLayer) InitWithCoder(coder foundation.INSCoder) GTRasterMapLayer {
	rv := objc.SendIfResponds[GTRasterMapLayer](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTRasterMapLayerClass GTRasterMapLayerClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTRasterMapLayerClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTRasterMapLayer) HorizontalLogicalCoordinatesAtPhysicalTileBoundaries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("horizontalLogicalCoordinatesAtPhysicalTileBoundaries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTRasterMapLayer) SetHorizontalLogicalCoordinatesAtPhysicalTileBoundaries(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHorizontalLogicalCoordinatesAtPhysicalTileBoundaries:"), value)
}
func (g GTRasterMapLayer) Size() GTSize {
	rv := objc.SendIfResponds[GTSize](g.ID, objc.Sel("size"))
	return GTSize(rv)
}
func (g GTRasterMapLayer) SetSize(value GTSize) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSize:"), value)
}
func (g GTRasterMapLayer) VerticalLogicalCoordinatesAtPhysicalTileBoundaries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("verticalLogicalCoordinatesAtPhysicalTileBoundaries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTRasterMapLayer) SetVerticalLogicalCoordinatesAtPhysicalTileBoundaries(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVerticalLogicalCoordinatesAtPhysicalTileBoundaries:"), value)
}
