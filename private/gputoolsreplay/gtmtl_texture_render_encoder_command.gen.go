// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/quartzcore"
)

// The class instance for the [GTMTLTextureRenderEncoderCommand] class.
var (
	_GTMTLTextureRenderEncoderCommandClass     GTMTLTextureRenderEncoderCommandClass
	_GTMTLTextureRenderEncoderCommandClassOnce sync.Once
)

func getGTMTLTextureRenderEncoderCommandClass() GTMTLTextureRenderEncoderCommandClass {
	_GTMTLTextureRenderEncoderCommandClassOnce.Do(func() {
		_GTMTLTextureRenderEncoderCommandClass = GTMTLTextureRenderEncoderCommandClass{class: objc.GetClass("GTMTLTextureRenderEncoderCommand")}
	})
	return _GTMTLTextureRenderEncoderCommandClass
}

// GetGTMTLTextureRenderEncoderCommandClass returns the class object for GTMTLTextureRenderEncoderCommand.
func GetGTMTLTextureRenderEncoderCommandClass() GTMTLTextureRenderEncoderCommandClass {
	return getGTMTLTextureRenderEncoderCommandClass()
}

type GTMTLTextureRenderEncoderCommandClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLTextureRenderEncoderCommandClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLTextureRenderEncoderCommandClass) Alloc() GTMTLTextureRenderEncoderCommand {
	rv := objc.SendIfResponds[GTMTLTextureRenderEncoderCommand](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLTextureRenderEncoderCommand.Anchor]
//   - [GTMTLTextureRenderEncoderCommand.SetAnchor]
//   - [GTMTLTextureRenderEncoderCommand.Bounds]
//   - [GTMTLTextureRenderEncoderCommand.SetBounds]
//   - [GTMTLTextureRenderEncoderCommand.ContentsScale]
//   - [GTMTLTextureRenderEncoderCommand.SetContentsScale]
//   - [GTMTLTextureRenderEncoderCommand.DepthStencil]
//   - [GTMTLTextureRenderEncoderCommand.SetDepthStencil]
//   - [GTMTLTextureRenderEncoderCommand.Overlay]
//   - [GTMTLTextureRenderEncoderCommand.SetOverlay]
//   - [GTMTLTextureRenderEncoderCommand.Rgb]
//   - [GTMTLTextureRenderEncoderCommand.SetRgb]
//   - [GTMTLTextureRenderEncoderCommand.ShrinkToFit]
//   - [GTMTLTextureRenderEncoderCommand.SetShrinkToFit]
//   - [GTMTLTextureRenderEncoderCommand.Texture]
//   - [GTMTLTextureRenderEncoderCommand.SetTexture]
//   - [GTMTLTextureRenderEncoderCommand.Transform]
//   - [GTMTLTextureRenderEncoderCommand.SetTransform]
//   - [GTMTLTextureRenderEncoderCommand.WaitEvent]
//   - [GTMTLTextureRenderEncoderCommand.SetWaitEvent]
//   - [GTMTLTextureRenderEncoderCommand.WaitEventValue]
//   - [GTMTLTextureRenderEncoderCommand.SetWaitEventValue]
type GTMTLTextureRenderEncoderCommand struct {
	objectivec.Object
}

// GTMTLTextureRenderEncoderCommandFromID constructs a [GTMTLTextureRenderEncoderCommand] from an objc.ID.
func GTMTLTextureRenderEncoderCommandFromID(id objc.ID) GTMTLTextureRenderEncoderCommand {
	return GTMTLTextureRenderEncoderCommand{objectivec.Object{ID: id}}
}

// Ensure GTMTLTextureRenderEncoderCommand implements IGTMTLTextureRenderEncoderCommand.
var _ IGTMTLTextureRenderEncoderCommand = GTMTLTextureRenderEncoderCommand{}

// An interface definition for the [GTMTLTextureRenderEncoderCommand] class.
//
// # Methods
//
//   - [IGTMTLTextureRenderEncoderCommand.Anchor]
//   - [IGTMTLTextureRenderEncoderCommand.SetAnchor]
//   - [IGTMTLTextureRenderEncoderCommand.Bounds]
//   - [IGTMTLTextureRenderEncoderCommand.SetBounds]
//   - [IGTMTLTextureRenderEncoderCommand.ContentsScale]
//   - [IGTMTLTextureRenderEncoderCommand.SetContentsScale]
//   - [IGTMTLTextureRenderEncoderCommand.DepthStencil]
//   - [IGTMTLTextureRenderEncoderCommand.SetDepthStencil]
//   - [IGTMTLTextureRenderEncoderCommand.Overlay]
//   - [IGTMTLTextureRenderEncoderCommand.SetOverlay]
//   - [IGTMTLTextureRenderEncoderCommand.Rgb]
//   - [IGTMTLTextureRenderEncoderCommand.SetRgb]
//   - [IGTMTLTextureRenderEncoderCommand.ShrinkToFit]
//   - [IGTMTLTextureRenderEncoderCommand.SetShrinkToFit]
//   - [IGTMTLTextureRenderEncoderCommand.Texture]
//   - [IGTMTLTextureRenderEncoderCommand.SetTexture]
//   - [IGTMTLTextureRenderEncoderCommand.Transform]
//   - [IGTMTLTextureRenderEncoderCommand.SetTransform]
//   - [IGTMTLTextureRenderEncoderCommand.WaitEvent]
//   - [IGTMTLTextureRenderEncoderCommand.SetWaitEvent]
//   - [IGTMTLTextureRenderEncoderCommand.WaitEventValue]
//   - [IGTMTLTextureRenderEncoderCommand.SetWaitEventValue]
type IGTMTLTextureRenderEncoderCommand interface {
	objectivec.IObject

	// Topic: Methods

	Anchor() corefoundation.CGPoint
	SetAnchor(value corefoundation.CGPoint)
	Bounds() corefoundation.CGRect
	SetBounds(value corefoundation.CGRect)
	ContentsScale() float64
	SetContentsScale(value float64)
	DepthStencil() bool
	SetDepthStencil(value bool)
	Overlay() bool
	SetOverlay(value bool)
	Rgb() uint32
	SetRgb(value uint32)
	ShrinkToFit() bool
	SetShrinkToFit(value bool)
	Texture() unsafe.Pointer
	SetTexture(value unsafe.Pointer)
	Transform() quartzcore.CATransform3D
	SetTransform(value quartzcore.CATransform3D)
	WaitEvent() unsafe.Pointer
	SetWaitEvent(value unsafe.Pointer)
	WaitEventValue() uint64
	SetWaitEventValue(value uint64)
}

// Init initializes the instance.
func (g GTMTLTextureRenderEncoderCommand) Init() GTMTLTextureRenderEncoderCommand {
	rv := objc.SendIfResponds[GTMTLTextureRenderEncoderCommand](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLTextureRenderEncoderCommand) Autorelease() GTMTLTextureRenderEncoderCommand {
	rv := objc.SendIfResponds[GTMTLTextureRenderEncoderCommand](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLTextureRenderEncoderCommand creates a new GTMTLTextureRenderEncoderCommand instance.
func NewGTMTLTextureRenderEncoderCommand() GTMTLTextureRenderEncoderCommand {
	class := getGTMTLTextureRenderEncoderCommandClass()
	rv := objc.SendIfResponds[GTMTLTextureRenderEncoderCommand](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMTLTextureRenderEncoderCommand) Anchor() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](g.ID, objc.Sel("anchor"))
	return corefoundation.CGPoint(rv)
}
func (g GTMTLTextureRenderEncoderCommand) SetAnchor(value corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAnchor:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) Bounds() corefoundation.CGRect {
	rv := objc.SendIfResponds[corefoundation.CGRect](g.ID, objc.Sel("bounds"))
	return corefoundation.CGRect(rv)
}
func (g GTMTLTextureRenderEncoderCommand) SetBounds(value corefoundation.CGRect) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBounds:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) ContentsScale() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("contentsScale"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetContentsScale(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setContentsScale:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) DepthStencil() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("depthStencil"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetDepthStencil(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthStencil:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) Overlay() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("overlay"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetOverlay(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverlay:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) Rgb() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("rgb"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetRgb(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRgb:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) ShrinkToFit() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("shrinkToFit"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetShrinkToFit(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShrinkToFit:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) Texture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("texture"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTexture:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) Transform() quartzcore.CATransform3D {
	rv := objc.SendIfResponds[quartzcore.CATransform3D](g.ID, objc.Sel("transform"))
	return quartzcore.CATransform3D(rv)
}
func (g GTMTLTextureRenderEncoderCommand) SetTransform(value quartzcore.CATransform3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTransform:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) WaitEvent() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("waitEvent"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetWaitEvent(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWaitEvent:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) WaitEventValue() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("waitEventValue"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetWaitEventValue(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWaitEventValue:"), value)
}
