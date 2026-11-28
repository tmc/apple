// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/quartzcore"
)

// The class instance for the [GTMetalLayerReplay] class.
var (
	_GTMetalLayerReplayClass     GTMetalLayerReplayClass
	_GTMetalLayerReplayClassOnce sync.Once
)

func getGTMetalLayerReplayClass() GTMetalLayerReplayClass {
	_GTMetalLayerReplayClassOnce.Do(func() {
		_GTMetalLayerReplayClass = GTMetalLayerReplayClass{class: objc.GetClass("GTMetalLayerReplay")}
	})
	return _GTMetalLayerReplayClass
}

// GetGTMetalLayerReplayClass returns the class object for GTMetalLayerReplay.
func GetGTMetalLayerReplayClass() GTMetalLayerReplayClass {
	return getGTMetalLayerReplayClass()
}

type GTMetalLayerReplayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMetalLayerReplayClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMetalLayerReplayClass) Alloc() GTMetalLayerReplay {
	rv := objc.SendIfResponds[GTMetalLayerReplay](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMetalLayerReplay.AnchorPoint]
//   - [GTMetalLayerReplay.SetAnchorPoint]
//   - [GTMetalLayerReplay.Bounds]
//   - [GTMetalLayerReplay.SetBounds]
//   - [GTMetalLayerReplay.Colorspace]
//   - [GTMetalLayerReplay.SetColorspace]
//   - [GTMetalLayerReplay.ContentsScale]
//   - [GTMetalLayerReplay.SetContentsScale]
//   - [GTMetalLayerReplay.Device]
//   - [GTMetalLayerReplay.SetDevice]
//   - [GTMetalLayerReplay.DrawableSize]
//   - [GTMetalLayerReplay.SetDrawableSize]
//   - [GTMetalLayerReplay.FramebufferOnly]
//   - [GTMetalLayerReplay.SetFramebufferOnly]
//   - [GTMetalLayerReplay.NextDrawable]
//   - [GTMetalLayerReplay.PixelFormat]
//   - [GTMetalLayerReplay.SetPixelFormat]
//   - [GTMetalLayerReplay.Transform]
//   - [GTMetalLayerReplay.SetTransform]
//   - [GTMetalLayerReplay.WantsExtendedDynamicRangeContent]
//   - [GTMetalLayerReplay.SetWantsExtendedDynamicRangeContent]
type GTMetalLayerReplay struct {
	objectivec.Object
}

// GTMetalLayerReplayFromID constructs a [GTMetalLayerReplay] from an objc.ID.
func GTMetalLayerReplayFromID(id objc.ID) GTMetalLayerReplay {
	return GTMetalLayerReplay{objectivec.Object{ID: id}}
}

// Ensure GTMetalLayerReplay implements IGTMetalLayerReplay.
var _ IGTMetalLayerReplay = GTMetalLayerReplay{}

// An interface definition for the [GTMetalLayerReplay] class.
//
// # Methods
//
//   - [IGTMetalLayerReplay.AnchorPoint]
//   - [IGTMetalLayerReplay.SetAnchorPoint]
//   - [IGTMetalLayerReplay.Bounds]
//   - [IGTMetalLayerReplay.SetBounds]
//   - [IGTMetalLayerReplay.Colorspace]
//   - [IGTMetalLayerReplay.SetColorspace]
//   - [IGTMetalLayerReplay.ContentsScale]
//   - [IGTMetalLayerReplay.SetContentsScale]
//   - [IGTMetalLayerReplay.Device]
//   - [IGTMetalLayerReplay.SetDevice]
//   - [IGTMetalLayerReplay.DrawableSize]
//   - [IGTMetalLayerReplay.SetDrawableSize]
//   - [IGTMetalLayerReplay.FramebufferOnly]
//   - [IGTMetalLayerReplay.SetFramebufferOnly]
//   - [IGTMetalLayerReplay.NextDrawable]
//   - [IGTMetalLayerReplay.PixelFormat]
//   - [IGTMetalLayerReplay.SetPixelFormat]
//   - [IGTMetalLayerReplay.Transform]
//   - [IGTMetalLayerReplay.SetTransform]
//   - [IGTMetalLayerReplay.WantsExtendedDynamicRangeContent]
//   - [IGTMetalLayerReplay.SetWantsExtendedDynamicRangeContent]
type IGTMetalLayerReplay interface {
	objectivec.IObject

	// Topic: Methods

	AnchorPoint() corefoundation.CGPoint
	SetAnchorPoint(value corefoundation.CGPoint)
	Bounds() corefoundation.CGRect
	SetBounds(value corefoundation.CGRect)
	Colorspace() coregraphics.CGColorSpaceRef
	SetColorspace(value coregraphics.CGColorSpaceRef)
	ContentsScale() float64
	SetContentsScale(value float64)
	Device() unsafe.Pointer
	SetDevice(value unsafe.Pointer)
	DrawableSize() corefoundation.CGSize
	SetDrawableSize(value corefoundation.CGSize)
	FramebufferOnly() bool
	SetFramebufferOnly(value bool)
	NextDrawable(drawable *GTNextDrawableConfig) objectivec.IObject
	PixelFormat() uint64
	SetPixelFormat(value uint64)
	Transform() quartzcore.CATransform3D
	SetTransform(value quartzcore.CATransform3D)
	WantsExtendedDynamicRangeContent() bool
	SetWantsExtendedDynamicRangeContent(value bool)
}

// Init initializes the instance.
func (g GTMetalLayerReplay) Init() GTMetalLayerReplay {
	rv := objc.SendIfResponds[GTMetalLayerReplay](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMetalLayerReplay) Autorelease() GTMetalLayerReplay {
	rv := objc.SendIfResponds[GTMetalLayerReplay](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMetalLayerReplay creates a new GTMetalLayerReplay instance.
func NewGTMetalLayerReplay() GTMetalLayerReplay {
	class := getGTMetalLayerReplayClass()
	rv := objc.SendIfResponds[GTMetalLayerReplay](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMetalLayerReplay) NextDrawable(drawable *GTNextDrawableConfig) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("nextDrawable:"), unsafe.Pointer(drawable))
	return objectivec.Object{ID: rv}
}

func (g GTMetalLayerReplay) AnchorPoint() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](g.ID, objc.Sel("anchorPoint"))
	return corefoundation.CGPoint(rv)
}
func (g GTMetalLayerReplay) SetAnchorPoint(value corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAnchorPoint:"), value)
}
func (g GTMetalLayerReplay) Bounds() corefoundation.CGRect {
	rv := objc.SendIfResponds[corefoundation.CGRect](g.ID, objc.Sel("bounds"))
	return corefoundation.CGRect(rv)
}
func (g GTMetalLayerReplay) SetBounds(value corefoundation.CGRect) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBounds:"), value)
}
func (g GTMetalLayerReplay) Colorspace() coregraphics.CGColorSpaceRef {
	rv := objc.SendIfResponds[coregraphics.CGColorSpaceRef](g.ID, objc.Sel("colorspace"))
	return coregraphics.CGColorSpaceRef(rv)
}
func (g GTMetalLayerReplay) SetColorspace(value coregraphics.CGColorSpaceRef) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorspace:"), value)
}
func (g GTMetalLayerReplay) ContentsScale() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("contentsScale"))
	return rv
}
func (g GTMetalLayerReplay) SetContentsScale(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setContentsScale:"), value)
}
func (g GTMetalLayerReplay) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("device"))
	return rv
}
func (g GTMetalLayerReplay) SetDevice(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDevice:"), value)
}
func (g GTMetalLayerReplay) DrawableSize() corefoundation.CGSize {
	rv := objc.SendIfResponds[corefoundation.CGSize](g.ID, objc.Sel("drawableSize"))
	return corefoundation.CGSize(rv)
}
func (g GTMetalLayerReplay) SetDrawableSize(value corefoundation.CGSize) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDrawableSize:"), value)
}
func (g GTMetalLayerReplay) FramebufferOnly() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("framebufferOnly"))
	return rv
}
func (g GTMetalLayerReplay) SetFramebufferOnly(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFramebufferOnly:"), value)
}
func (g GTMetalLayerReplay) PixelFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pixelFormat"))
	return rv
}
func (g GTMetalLayerReplay) SetPixelFormat(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPixelFormat:"), value)
}
func (g GTMetalLayerReplay) Transform() quartzcore.CATransform3D {
	rv := objc.SendIfResponds[quartzcore.CATransform3D](g.ID, objc.Sel("transform"))
	return quartzcore.CATransform3D(rv)
}
func (g GTMetalLayerReplay) SetTransform(value quartzcore.CATransform3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTransform:"), value)
}
func (g GTMetalLayerReplay) WantsExtendedDynamicRangeContent() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsExtendedDynamicRangeContent"))
	return rv
}
func (g GTMetalLayerReplay) SetWantsExtendedDynamicRangeContent(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsExtendedDynamicRangeContent:"), value)
}
