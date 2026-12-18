// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/quartzcore"
)

// The class instance for the [GTMTLTextureRenderer] class.
var (
	_GTMTLTextureRendererClass     GTMTLTextureRendererClass
	_GTMTLTextureRendererClassOnce sync.Once
)

func getGTMTLTextureRendererClass() GTMTLTextureRendererClass {
	_GTMTLTextureRendererClassOnce.Do(func() {
		_GTMTLTextureRendererClass = GTMTLTextureRendererClass{class: objc.GetClass("GTMTLTextureRenderer")}
	})
	return _GTMTLTextureRendererClass
}

// GetGTMTLTextureRendererClass returns the class object for GTMTLTextureRenderer.
func GetGTMTLTextureRendererClass() GTMTLTextureRendererClass {
	return getGTMTLTextureRendererClass()
}

type GTMTLTextureRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLTextureRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLTextureRendererClass) Alloc() GTMTLTextureRenderer {
	rv := objc.SendIfResponds[GTMTLTextureRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLTextureRenderer.EncodeWaitsCommandBuffer]
//   - [GTMTLTextureRenderer.GetPipelineStateFromCacheWithDescriptorWithFormat]
//   - [GTMTLTextureRenderer.RenderWithEncoderWithFormatRenderTargetSizeViewContentsScale]
//   - [GTMTLTextureRenderer.RenderOverlayColorShrinkToFitWithEncoderWithFormatTransformAnchorBoundsRenderTargetSizeViewContentsScale]
//   - [GTMTLTextureRenderer.RenderTextureIsDepthStencilShrinkToFitWithEncoderWithFormatTransformAnchorBoundsRenderTargetSizeViewContentsScale]
//   - [GTMTLTextureRenderer.WrapLinear]
//   - [GTMTLTextureRenderer.InitWithDevice]
type GTMTLTextureRenderer struct {
	objectivec.Object
}

// GTMTLTextureRendererFromID constructs a [GTMTLTextureRenderer] from an objc.ID.
func GTMTLTextureRendererFromID(id objc.ID) GTMTLTextureRenderer {
	return GTMTLTextureRenderer{objectivec.Object{ID: id}}
}

// Ensure GTMTLTextureRenderer implements IGTMTLTextureRenderer.
var _ IGTMTLTextureRenderer = GTMTLTextureRenderer{}

// An interface definition for the [GTMTLTextureRenderer] class.
//
// # Methods
//
//   - [IGTMTLTextureRenderer.EncodeWaitsCommandBuffer]
//   - [IGTMTLTextureRenderer.GetPipelineStateFromCacheWithDescriptorWithFormat]
//   - [IGTMTLTextureRenderer.RenderWithEncoderWithFormatRenderTargetSizeViewContentsScale]
//   - [IGTMTLTextureRenderer.RenderOverlayColorShrinkToFitWithEncoderWithFormatTransformAnchorBoundsRenderTargetSizeViewContentsScale]
//   - [IGTMTLTextureRenderer.RenderTextureIsDepthStencilShrinkToFitWithEncoderWithFormatTransformAnchorBoundsRenderTargetSizeViewContentsScale]
//   - [IGTMTLTextureRenderer.WrapLinear]
//   - [IGTMTLTextureRenderer.InitWithDevice]
type IGTMTLTextureRenderer interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWaitsCommandBuffer(waits objectivec.IObject, buffer objectivec.IObject)
	GetPipelineStateFromCacheWithDescriptorWithFormat(cache objectivec.IObject, descriptor objectivec.IObject, format uint64) objectivec.IObject
	RenderWithEncoderWithFormatRenderTargetSizeViewContentsScale(render objectivec.IObject, encoder objectivec.IObject, format uint64, size corefoundation.CGSize, scale float64)
	RenderOverlayColorShrinkToFitWithEncoderWithFormatTransformAnchorBoundsRenderTargetSizeViewContentsScale(overlay objectivec.IObject, color uint32, fit bool, encoder objectivec.IObject, format uint64, transform quartzcore.CATransform3D, anchor corefoundation.CGPoint, bounds corefoundation.CGRect, size corefoundation.CGSize, scale float64)
	RenderTextureIsDepthStencilShrinkToFitWithEncoderWithFormatTransformAnchorBoundsRenderTargetSizeViewContentsScale(texture objectivec.IObject, stencil bool, fit bool, encoder objectivec.IObject, format uint64, transform quartzcore.CATransform3D, anchor corefoundation.CGPoint, bounds corefoundation.CGRect, size corefoundation.CGSize, scale float64)
	WrapLinear(linear objectivec.IObject) objectivec.IObject
	InitWithDevice(device objectivec.IObject) GTMTLTextureRenderer
}

// Init initializes the instance.
func (g GTMTLTextureRenderer) Init() GTMTLTextureRenderer {
	rv := objc.SendIfResponds[GTMTLTextureRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLTextureRenderer) Autorelease() GTMTLTextureRenderer {
	rv := objc.SendIfResponds[GTMTLTextureRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLTextureRenderer creates a new GTMTLTextureRenderer instance.
func NewGTMTLTextureRenderer() GTMTLTextureRenderer {
	class := getGTMTLTextureRendererClass()
	rv := objc.SendIfResponds[GTMTLTextureRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLTextureRendererWithDevice(device objectivec.IObject) GTMTLTextureRenderer {
	instance := getGTMTLTextureRendererClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLTextureRenderer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return GTMTLTextureRendererFromID(rv)
}

func (g GTMTLTextureRenderer) EncodeWaitsCommandBuffer(waits objectivec.IObject, buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWaits:commandBuffer:"), waits, buffer)
}
func (g GTMTLTextureRenderer) GetPipelineStateFromCacheWithDescriptorWithFormat(cache objectivec.IObject, descriptor objectivec.IObject, format uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getPipelineStateFromCache:withDescriptor:withFormat:"), cache, descriptor, format)
	return objectivec.Object{ID: rv}
}
func (g GTMTLTextureRenderer) RenderWithEncoderWithFormatRenderTargetSizeViewContentsScale(render objectivec.IObject, encoder objectivec.IObject, format uint64, size corefoundation.CGSize, scale float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("render:withEncoder:withFormat:renderTargetSize:viewContentsScale:"), render, encoder, format, size, scale)
}
func (g GTMTLTextureRenderer) RenderOverlayColorShrinkToFitWithEncoderWithFormatTransformAnchorBoundsRenderTargetSizeViewContentsScale(overlay objectivec.IObject, color uint32, fit bool, encoder objectivec.IObject, format uint64, transform quartzcore.CATransform3D, anchor corefoundation.CGPoint, bounds corefoundation.CGRect, size corefoundation.CGSize, scale float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("renderOverlay:color:shrinkToFit:withEncoder:withFormat:transform:anchor:bounds:renderTargetSize:viewContentsScale:"), overlay, color, fit, encoder, format, transform, anchor, bounds, size, scale)
}
func (g GTMTLTextureRenderer) RenderTextureIsDepthStencilShrinkToFitWithEncoderWithFormatTransformAnchorBoundsRenderTargetSizeViewContentsScale(texture objectivec.IObject, stencil bool, fit bool, encoder objectivec.IObject, format uint64, transform quartzcore.CATransform3D, anchor corefoundation.CGPoint, bounds corefoundation.CGRect, size corefoundation.CGSize, scale float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("renderTexture:isDepthStencil:shrinkToFit:withEncoder:withFormat:transform:anchor:bounds:renderTargetSize:viewContentsScale:"), texture, stencil, fit, encoder, format, transform, anchor, bounds, size, scale)
}
func (g GTMTLTextureRenderer) WrapLinear(linear objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("wrapLinear:"), linear)
	return objectivec.Object{ID: rv}
}
func (g GTMTLTextureRenderer) InitWithDevice(device objectivec.IObject) GTMTLTextureRenderer {
	rv := objc.SendIfResponds[GTMTLTextureRenderer](g.ID, objc.Sel("initWithDevice:"), device)
	return rv
}
