// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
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
//   - [GTMTLTextureRenderEncoderCommand.Transform]
//   - [GTMTLTextureRenderEncoderCommand.SetTransform]
//   - [GTMTLTextureRenderEncoderCommand.Bounds]
//   - [GTMTLTextureRenderEncoderCommand.SetBounds]
//   - [GTMTLTextureRenderEncoderCommand.Anchor]
//   - [GTMTLTextureRenderEncoderCommand.SetAnchor]
//   - [GTMTLTextureRenderEncoderCommand.Texture]
//   - [GTMTLTextureRenderEncoderCommand.SetTexture]
//   - [GTMTLTextureRenderEncoderCommand.WaitEvent]
//   - [GTMTLTextureRenderEncoderCommand.SetWaitEvent]
//   - [GTMTLTextureRenderEncoderCommand.WaitEventValue]
//   - [GTMTLTextureRenderEncoderCommand.SetWaitEventValue]
//   - [GTMTLTextureRenderEncoderCommand.ContentsScale]
//   - [GTMTLTextureRenderEncoderCommand.SetContentsScale]
//   - [GTMTLTextureRenderEncoderCommand.Rgb]
//   - [GTMTLTextureRenderEncoderCommand.SetRgb]
//   - [GTMTLTextureRenderEncoderCommand.DepthStencil]
//   - [GTMTLTextureRenderEncoderCommand.SetDepthStencil]
//   - [GTMTLTextureRenderEncoderCommand.Overlay]
//   - [GTMTLTextureRenderEncoderCommand.SetOverlay]
//   - [GTMTLTextureRenderEncoderCommand.ShrinkToFit]
//   - [GTMTLTextureRenderEncoderCommand.SetShrinkToFit]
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
//   - [IGTMTLTextureRenderEncoderCommand.Transform]
//   - [IGTMTLTextureRenderEncoderCommand.SetTransform]
//   - [IGTMTLTextureRenderEncoderCommand.Bounds]
//   - [IGTMTLTextureRenderEncoderCommand.SetBounds]
//   - [IGTMTLTextureRenderEncoderCommand.Anchor]
//   - [IGTMTLTextureRenderEncoderCommand.SetAnchor]
//   - [IGTMTLTextureRenderEncoderCommand.Texture]
//   - [IGTMTLTextureRenderEncoderCommand.SetTexture]
//   - [IGTMTLTextureRenderEncoderCommand.WaitEvent]
//   - [IGTMTLTextureRenderEncoderCommand.SetWaitEvent]
//   - [IGTMTLTextureRenderEncoderCommand.WaitEventValue]
//   - [IGTMTLTextureRenderEncoderCommand.SetWaitEventValue]
//   - [IGTMTLTextureRenderEncoderCommand.ContentsScale]
//   - [IGTMTLTextureRenderEncoderCommand.SetContentsScale]
//   - [IGTMTLTextureRenderEncoderCommand.Rgb]
//   - [IGTMTLTextureRenderEncoderCommand.SetRgb]
//   - [IGTMTLTextureRenderEncoderCommand.DepthStencil]
//   - [IGTMTLTextureRenderEncoderCommand.SetDepthStencil]
//   - [IGTMTLTextureRenderEncoderCommand.Overlay]
//   - [IGTMTLTextureRenderEncoderCommand.SetOverlay]
//   - [IGTMTLTextureRenderEncoderCommand.ShrinkToFit]
//   - [IGTMTLTextureRenderEncoderCommand.SetShrinkToFit]
type IGTMTLTextureRenderEncoderCommand interface {
	objectivec.IObject

	// Topic: Methods

	Transform() unsafe.Pointer
	SetTransform(value unsafe.Pointer)
	Bounds() unsafe.Pointer
	SetBounds(value unsafe.Pointer)
	Anchor() unsafe.Pointer
	SetAnchor(value unsafe.Pointer)
	Texture() unsafe.Pointer
	SetTexture(value unsafe.Pointer)
	WaitEvent() unsafe.Pointer
	SetWaitEvent(value unsafe.Pointer)
	WaitEventValue() uint64
	SetWaitEventValue(value uint64)
	ContentsScale() float64
	SetContentsScale(value float64)
	Rgb() uint32
	SetRgb(value uint32)
	DepthStencil() bool
	SetDepthStencil(value bool)
	Overlay() bool
	SetOverlay(value bool)
	ShrinkToFit() bool
	SetShrinkToFit(value bool)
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

func (g GTMTLTextureRenderEncoderCommand) Transform() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("transform"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetTransform(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTransform:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) Bounds() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("bounds"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetBounds(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBounds:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) Anchor() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("anchor"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetAnchor(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAnchor:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) Texture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("texture"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTexture:"), value)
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
func (g GTMTLTextureRenderEncoderCommand) ContentsScale() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("contentsScale"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetContentsScale(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setContentsScale:"), value)
}
func (g GTMTLTextureRenderEncoderCommand) Rgb() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("rgb"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetRgb(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRgb:"), value)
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
func (g GTMTLTextureRenderEncoderCommand) ShrinkToFit() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("shrinkToFit"))
	return rv
}
func (g GTMTLTextureRenderEncoderCommand) SetShrinkToFit(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShrinkToFit:"), value)
}
