// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/quartzcore"
)

// The class instance for the [GTMTLTextureRenderEncoder] class.
var (
	_GTMTLTextureRenderEncoderClass     GTMTLTextureRenderEncoderClass
	_GTMTLTextureRenderEncoderClassOnce sync.Once
)

func getGTMTLTextureRenderEncoderClass() GTMTLTextureRenderEncoderClass {
	_GTMTLTextureRenderEncoderClassOnce.Do(func() {
		_GTMTLTextureRenderEncoderClass = GTMTLTextureRenderEncoderClass{class: objc.GetClass("GTMTLTextureRenderEncoder")}
	})
	return _GTMTLTextureRenderEncoderClass
}

// GetGTMTLTextureRenderEncoderClass returns the class object for GTMTLTextureRenderEncoder.
func GetGTMTLTextureRenderEncoderClass() GTMTLTextureRenderEncoderClass {
	return getGTMTLTextureRenderEncoderClass()
}

type GTMTLTextureRenderEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLTextureRenderEncoderClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLTextureRenderEncoderClass) Alloc() GTMTLTextureRenderEncoder {
	rv := objc.SendIfResponds[GTMTLTextureRenderEncoder](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLTextureRenderEncoder.Commands]
//   - [GTMTLTextureRenderEncoder.Device]
//   - [GTMTLTextureRenderEncoder.DrawOverlayColorShrinkToFit]
//   - [GTMTLTextureRenderEncoder.DrawOverlayColorShrinkToFitWaitEventWaitValue]
//   - [GTMTLTextureRenderEncoder.DrawTextureIsDepthStencilShrinkToFit]
//   - [GTMTLTextureRenderEncoder.DrawTextureIsDepthStencilShrinkToFitWaitEventWaitValue]
//   - [GTMTLTextureRenderEncoder.Reset]
//   - [GTMTLTextureRenderEncoder.ResetCommand]
//   - [GTMTLTextureRenderEncoder.SetAnchor]
//   - [GTMTLTextureRenderEncoder.SetBoundsContentsScale]
//   - [GTMTLTextureRenderEncoder.SetTransform]
//   - [GTMTLTextureRenderEncoder.SetWaitForEventValue]
//   - [GTMTLTextureRenderEncoder.SubmitCommand]
//   - [GTMTLTextureRenderEncoder.InitWithDevice]
type GTMTLTextureRenderEncoder struct {
	objectivec.Object
}

// GTMTLTextureRenderEncoderFromID constructs a [GTMTLTextureRenderEncoder] from an objc.ID.
func GTMTLTextureRenderEncoderFromID(id objc.ID) GTMTLTextureRenderEncoder {
	return GTMTLTextureRenderEncoder{objectivec.Object{ID: id}}
}

// Ensure GTMTLTextureRenderEncoder implements IGTMTLTextureRenderEncoder.
var _ IGTMTLTextureRenderEncoder = GTMTLTextureRenderEncoder{}

// An interface definition for the [GTMTLTextureRenderEncoder] class.
//
// # Methods
//
//   - [IGTMTLTextureRenderEncoder.Commands]
//   - [IGTMTLTextureRenderEncoder.Device]
//   - [IGTMTLTextureRenderEncoder.DrawOverlayColorShrinkToFit]
//   - [IGTMTLTextureRenderEncoder.DrawOverlayColorShrinkToFitWaitEventWaitValue]
//   - [IGTMTLTextureRenderEncoder.DrawTextureIsDepthStencilShrinkToFit]
//   - [IGTMTLTextureRenderEncoder.DrawTextureIsDepthStencilShrinkToFitWaitEventWaitValue]
//   - [IGTMTLTextureRenderEncoder.Reset]
//   - [IGTMTLTextureRenderEncoder.ResetCommand]
//   - [IGTMTLTextureRenderEncoder.SetAnchor]
//   - [IGTMTLTextureRenderEncoder.SetBoundsContentsScale]
//   - [IGTMTLTextureRenderEncoder.SetTransform]
//   - [IGTMTLTextureRenderEncoder.SetWaitForEventValue]
//   - [IGTMTLTextureRenderEncoder.SubmitCommand]
//   - [IGTMTLTextureRenderEncoder.InitWithDevice]
type IGTMTLTextureRenderEncoder interface {
	objectivec.IObject

	// Topic: Methods

	Commands() foundation.INSArray
	Device() unsafe.Pointer
	DrawOverlayColorShrinkToFit(overlay objectivec.IObject, color uint32, fit bool)
	DrawOverlayColorShrinkToFitWaitEventWaitValue(overlay objectivec.IObject, color uint32, fit bool, event objectivec.IObject, value uint64)
	DrawTextureIsDepthStencilShrinkToFit(texture objectivec.IObject, stencil bool, fit bool)
	DrawTextureIsDepthStencilShrinkToFitWaitEventWaitValue(texture objectivec.IObject, stencil bool, fit bool, event objectivec.IObject, value uint64)
	Reset()
	ResetCommand()
	SetAnchor(anchor corefoundation.CGPoint)
	SetBoundsContentsScale(bounds corefoundation.CGRect, scale float64)
	SetTransform(transform quartzcore.CATransform3D)
	SetWaitForEventValue(event objectivec.IObject, value uint64)
	SubmitCommand()
	InitWithDevice(device objectivec.IObject) GTMTLTextureRenderEncoder
}

// Init initializes the instance.
func (g GTMTLTextureRenderEncoder) Init() GTMTLTextureRenderEncoder {
	rv := objc.SendIfResponds[GTMTLTextureRenderEncoder](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLTextureRenderEncoder) Autorelease() GTMTLTextureRenderEncoder {
	rv := objc.SendIfResponds[GTMTLTextureRenderEncoder](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLTextureRenderEncoder creates a new GTMTLTextureRenderEncoder instance.
func NewGTMTLTextureRenderEncoder() GTMTLTextureRenderEncoder {
	class := getGTMTLTextureRenderEncoderClass()
	rv := objc.SendIfResponds[GTMTLTextureRenderEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLTextureRenderEncoderWithDevice(device objectivec.IObject) GTMTLTextureRenderEncoder {
	instance := getGTMTLTextureRenderEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLTextureRenderEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return GTMTLTextureRenderEncoderFromID(rv)
}

func (g GTMTLTextureRenderEncoder) DrawOverlayColorShrinkToFit(overlay objectivec.IObject, color uint32, fit bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("drawOverlay:color:shrinkToFit:"), overlay, color, fit)
}
func (g GTMTLTextureRenderEncoder) DrawOverlayColorShrinkToFitWaitEventWaitValue(overlay objectivec.IObject, color uint32, fit bool, event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("drawOverlay:color:shrinkToFit:waitEvent:waitValue:"), overlay, color, fit, event, value)
}
func (g GTMTLTextureRenderEncoder) DrawTextureIsDepthStencilShrinkToFit(texture objectivec.IObject, stencil bool, fit bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("drawTexture:isDepthStencil:shrinkToFit:"), texture, stencil, fit)
}
func (g GTMTLTextureRenderEncoder) DrawTextureIsDepthStencilShrinkToFitWaitEventWaitValue(texture objectivec.IObject, stencil bool, fit bool, event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("drawTexture:isDepthStencil:shrinkToFit:waitEvent:waitValue:"), texture, stencil, fit, event, value)
}
func (g GTMTLTextureRenderEncoder) Reset() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("reset"))
}
func (g GTMTLTextureRenderEncoder) ResetCommand() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("resetCommand"))
}
func (g GTMTLTextureRenderEncoder) SetAnchor(anchor corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAnchor:"), anchor)
}
func (g GTMTLTextureRenderEncoder) SetBoundsContentsScale(bounds corefoundation.CGRect, scale float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBounds:contentsScale:"), bounds, scale)
}
func (g GTMTLTextureRenderEncoder) SetTransform(transform quartzcore.CATransform3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTransform:"), transform)
}
func (g GTMTLTextureRenderEncoder) SetWaitForEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWaitForEvent:value:"), event, value)
}
func (g GTMTLTextureRenderEncoder) SubmitCommand() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("submitCommand"))
}
func (g GTMTLTextureRenderEncoder) InitWithDevice(device objectivec.IObject) GTMTLTextureRenderEncoder {
	rv := objc.SendIfResponds[GTMTLTextureRenderEncoder](g.ID, objc.Sel("initWithDevice:"), device)
	return rv
}

func (g GTMTLTextureRenderEncoder) Commands() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commands"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMTLTextureRenderEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("device"))
	return rv
}
