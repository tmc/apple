// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/quartzcore"
)

// GTMetalLayer protocol.
type GTMetalLayer interface {
	objectivec.IObject

	// AnchorPoint protocol.
	AnchorPoint() corefoundation.CGPoint

	// Bounds protocol.
	Bounds() corefoundation.CGRect

	// Colorspace protocol.
	Colorspace() coregraphics.CGColorSpaceRef

	// ContentsScale protocol.
	ContentsScale() float64

	// Device protocol.
	Device() objectivec.IObject

	// DrawableSize protocol.
	DrawableSize() corefoundation.CGSize

	// FramebufferOnly protocol.
	FramebufferOnly() bool

	// NextDrawable protocol.
	NextDrawable(drawable *GTNextDrawableConfig) objectivec.IObject

	// PixelFormat protocol.
	PixelFormat() uint64

	// SetAnchorPoint protocol.
	SetAnchorPoint(point corefoundation.CGPoint)

	// SetBounds protocol.
	SetBounds(bounds corefoundation.CGRect)

	// SetColorspace protocol.
	SetColorspace(colorspace coregraphics.CGColorSpaceRef)

	// SetContentsScale protocol.
	SetContentsScale(scale float64)

	// SetDevice protocol.
	SetDevice(device objectivec.IObject)

	// SetDrawableSize protocol.
	SetDrawableSize(size corefoundation.CGSize)

	// SetFramebufferOnly protocol.
	SetFramebufferOnly(only bool)

	// SetPixelFormat protocol.
	SetPixelFormat(format uint64)

	// SetTransform protocol.
	SetTransform(transform quartzcore.CATransform3D)

	// SetWantsExtendedDynamicRangeContent protocol.
	SetWantsExtendedDynamicRangeContent(content bool)

	// Transform protocol.
	Transform() quartzcore.CATransform3D

	// WantsExtendedDynamicRangeContent protocol.
	WantsExtendedDynamicRangeContent() bool
}

// GTMetalLayerObject wraps an existing Objective-C object that conforms to the GTMetalLayer protocol.
type GTMetalLayerObject struct {
	objectivec.Object
}

func (o GTMetalLayerObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMetalLayerObjectFromID constructs a [GTMetalLayerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMetalLayerObjectFromID(id objc.ID) GTMetalLayerObject {
	return GTMetalLayerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMetalLayerObject) AnchorPoint() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](o.ID, objc.Sel("anchorPoint"))
	return rv
}
func (o GTMetalLayerObject) Bounds() corefoundation.CGRect {
	rv := objc.SendIfResponds[corefoundation.CGRect](o.ID, objc.Sel("bounds"))
	return rv
}
func (o GTMetalLayerObject) Colorspace() coregraphics.CGColorSpaceRef {
	rv := objc.SendIfResponds[coregraphics.CGColorSpaceRef](o.ID, objc.Sel("colorspace"))
	return rv
}
func (o GTMetalLayerObject) ContentsScale() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("contentsScale"))
	return rv
}
func (o GTMetalLayerObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o GTMetalLayerObject) DrawableSize() corefoundation.CGSize {
	rv := objc.SendIfResponds[corefoundation.CGSize](o.ID, objc.Sel("drawableSize"))
	return rv
}
func (o GTMetalLayerObject) FramebufferOnly() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("framebufferOnly"))
	return rv
}
func (o GTMetalLayerObject) NextDrawable(drawable *GTNextDrawableConfig) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("nextDrawable:"), unsafe.Pointer(drawable))
	return objectivec.Object{ID: rv}
}
func (o GTMetalLayerObject) PixelFormat() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("pixelFormat"))
	return rv
}
func (o GTMetalLayerObject) SetAnchorPoint(point corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setAnchorPoint:"), point)
}
func (o GTMetalLayerObject) SetBounds(bounds corefoundation.CGRect) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setBounds:"), bounds)
}
func (o GTMetalLayerObject) SetColorspace(colorspace coregraphics.CGColorSpaceRef) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setColorspace:"), colorspace)
}
func (o GTMetalLayerObject) SetContentsScale(scale float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setContentsScale:"), scale)
}
func (o GTMetalLayerObject) SetDevice(device objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDevice:"), device)
}
func (o GTMetalLayerObject) SetDrawableSize(size corefoundation.CGSize) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDrawableSize:"), size)
}
func (o GTMetalLayerObject) SetFramebufferOnly(only bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFramebufferOnly:"), only)
}
func (o GTMetalLayerObject) SetPixelFormat(format uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPixelFormat:"), format)
}
func (o GTMetalLayerObject) SetTransform(transform quartzcore.CATransform3D) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTransform:"), transform)
}
func (o GTMetalLayerObject) SetWantsExtendedDynamicRangeContent(content bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setWantsExtendedDynamicRangeContent:"), content)
}
func (o GTMetalLayerObject) Transform() quartzcore.CATransform3D {
	rv := objc.SendIfResponds[quartzcore.CATransform3D](o.ID, objc.Sel("transform"))
	return rv
}
func (o GTMetalLayerObject) WantsExtendedDynamicRangeContent() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("wantsExtendedDynamicRangeContent"))
	return rv
}
