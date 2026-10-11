// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLSerializerParallelRenderCommandEncoder] class.
var (
	_MTLSerializerParallelRenderCommandEncoderClass     MTLSerializerParallelRenderCommandEncoderClass
	_MTLSerializerParallelRenderCommandEncoderClassOnce sync.Once
)

func getMTLSerializerParallelRenderCommandEncoderClass() MTLSerializerParallelRenderCommandEncoderClass {
	_MTLSerializerParallelRenderCommandEncoderClassOnce.Do(func() {
		_MTLSerializerParallelRenderCommandEncoderClass = MTLSerializerParallelRenderCommandEncoderClass{class: objc.GetClass("MTLSerializerParallelRenderCommandEncoder")}
	})
	return _MTLSerializerParallelRenderCommandEncoderClass
}

// GetMTLSerializerParallelRenderCommandEncoderClass returns the class object for MTLSerializerParallelRenderCommandEncoder.
func GetMTLSerializerParallelRenderCommandEncoderClass() MTLSerializerParallelRenderCommandEncoderClass {
	return getMTLSerializerParallelRenderCommandEncoderClass()
}

type MTLSerializerParallelRenderCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLSerializerParallelRenderCommandEncoderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLSerializerParallelRenderCommandEncoderClass) Alloc() MTLSerializerParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerParallelRenderCommandEncoder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLSerializerParallelRenderCommandEncoder.SetStencilStoreAction]
//   - [MTLSerializerParallelRenderCommandEncoder.SetDepthStoreAction]
//   - [MTLSerializerParallelRenderCommandEncoder.SetColorStoreActionOptionsAtIndex]
//   - [MTLSerializerParallelRenderCommandEncoder.SetDepthStoreActionOptions]
//   - [MTLSerializerParallelRenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [MTLSerializerParallelRenderCommandEncoder.SetStencilStoreActionOptions]
//   - [MTLSerializerParallelRenderCommandEncoder.Dealloc]
//   - [MTLSerializerParallelRenderCommandEncoder.EndEncoding]
//   - [MTLSerializerParallelRenderCommandEncoder.RenderCommandEncoder]
//   - [MTLSerializerParallelRenderCommandEncoder.InitWithCommandBufferRenderPassDescriptor]
//   - [MTLSerializerParallelRenderCommandEncoder.InitWithCommandBufferRenderPassDescriptorSerializer]
//   - [MTLSerializerParallelRenderCommandEncoder.Serializer]
//   - [MTLSerializerParallelRenderCommandEncoder.SeparateCommits]
//   - [MTLSerializerParallelRenderCommandEncoder.SetSeparateCommits]
//   - [MTLSerializerParallelRenderCommandEncoder.Device]
//   - [MTLSerializerParallelRenderCommandEncoder.Label]
//   - [MTLSerializerParallelRenderCommandEncoder.SetLabel]
//   - [MTLSerializerParallelRenderCommandEncoder.Hash]
//   - [MTLSerializerParallelRenderCommandEncoder.Superclass]
//   - [MTLSerializerParallelRenderCommandEncoder.Description]
//   - [MTLSerializerParallelRenderCommandEncoder.DebugDescription]
type MTLSerializerParallelRenderCommandEncoder struct {
	objectivec.Object
}

// MTLSerializerParallelRenderCommandEncoderFromID constructs a [MTLSerializerParallelRenderCommandEncoder] from an objc.ID.
func MTLSerializerParallelRenderCommandEncoderFromID(id objc.ID) MTLSerializerParallelRenderCommandEncoder {
	return MTLSerializerParallelRenderCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure MTLSerializerParallelRenderCommandEncoder implements IMTLSerializerParallelRenderCommandEncoder.
var _ IMTLSerializerParallelRenderCommandEncoder = MTLSerializerParallelRenderCommandEncoder{}

// An interface definition for the [MTLSerializerParallelRenderCommandEncoder] class.
//
// # Methods
//
//   - [IMTLSerializerParallelRenderCommandEncoder.SetStencilStoreAction]
//   - [IMTLSerializerParallelRenderCommandEncoder.SetDepthStoreAction]
//   - [IMTLSerializerParallelRenderCommandEncoder.SetColorStoreActionOptionsAtIndex]
//   - [IMTLSerializerParallelRenderCommandEncoder.SetDepthStoreActionOptions]
//   - [IMTLSerializerParallelRenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [IMTLSerializerParallelRenderCommandEncoder.SetStencilStoreActionOptions]
//   - [IMTLSerializerParallelRenderCommandEncoder.Dealloc]
//   - [IMTLSerializerParallelRenderCommandEncoder.EndEncoding]
//   - [IMTLSerializerParallelRenderCommandEncoder.RenderCommandEncoder]
//   - [IMTLSerializerParallelRenderCommandEncoder.InitWithCommandBufferRenderPassDescriptor]
//   - [IMTLSerializerParallelRenderCommandEncoder.InitWithCommandBufferRenderPassDescriptorSerializer]
//   - [IMTLSerializerParallelRenderCommandEncoder.Serializer]
//   - [IMTLSerializerParallelRenderCommandEncoder.SeparateCommits]
//   - [IMTLSerializerParallelRenderCommandEncoder.SetSeparateCommits]
//   - [IMTLSerializerParallelRenderCommandEncoder.Device]
//   - [IMTLSerializerParallelRenderCommandEncoder.Label]
//   - [IMTLSerializerParallelRenderCommandEncoder.SetLabel]
//   - [IMTLSerializerParallelRenderCommandEncoder.Hash]
//   - [IMTLSerializerParallelRenderCommandEncoder.Superclass]
//   - [IMTLSerializerParallelRenderCommandEncoder.Description]
//   - [IMTLSerializerParallelRenderCommandEncoder.DebugDescription]
type IMTLSerializerParallelRenderCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	SetStencilStoreAction(action uint64)
	SetDepthStoreAction(action uint64)
	SetColorStoreActionOptionsAtIndex(options uint64, index uint64)
	SetDepthStoreActionOptions(options uint64)
	SetColorStoreActionAtIndex(action uint64, index uint64)
	SetStencilStoreActionOptions(options uint64)
	Dealloc()
	EndEncoding()
	RenderCommandEncoder() objectivec.IObject
	InitWithCommandBufferRenderPassDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerParallelRenderCommandEncoder
	InitWithCommandBufferRenderPassDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerParallelRenderCommandEncoder
	Serializer() IMTLSerializer
	SeparateCommits() bool
	SetSeparateCommits(value bool)
	Device() unsafe.Pointer
	Label() string
	SetLabel(value string)
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (m MTLSerializerParallelRenderCommandEncoder) Init() MTLSerializerParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerParallelRenderCommandEncoder](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLSerializerParallelRenderCommandEncoder) Autorelease() MTLSerializerParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerParallelRenderCommandEncoder](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLSerializerParallelRenderCommandEncoder creates a new MTLSerializerParallelRenderCommandEncoder instance.
func NewMTLSerializerParallelRenderCommandEncoder() MTLSerializerParallelRenderCommandEncoder {
	class := getMTLSerializerParallelRenderCommandEncoderClass()
	rv := objc.SendIfResponds[MTLSerializerParallelRenderCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSerializerParallelRenderCommandEncoderWithCommandBufferRenderPassDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerParallelRenderCommandEncoder {
	instance := getMTLSerializerParallelRenderCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:renderPassDescriptor:"), buffer, descriptor)
	return MTLSerializerParallelRenderCommandEncoderFromID(rv)
}

func NewSerializerParallelRenderCommandEncoderWithCommandBufferRenderPassDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerParallelRenderCommandEncoder {
	instance := getMTLSerializerParallelRenderCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:renderPassDescriptor:serializer:"), buffer, descriptor, serializer)
	return MTLSerializerParallelRenderCommandEncoderFromID(rv)
}

func (m MTLSerializerParallelRenderCommandEncoder) SetStencilStoreAction(action uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setStencilStoreAction:"), action)
}
func (m MTLSerializerParallelRenderCommandEncoder) SetDepthStoreAction(action uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setDepthStoreAction:"), action)
}
func (m MTLSerializerParallelRenderCommandEncoder) SetColorStoreActionOptionsAtIndex(options uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setColorStoreActionOptions:atIndex:"), options, index)
}
func (m MTLSerializerParallelRenderCommandEncoder) SetDepthStoreActionOptions(options uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setDepthStoreActionOptions:"), options)
}
func (m MTLSerializerParallelRenderCommandEncoder) SetColorStoreActionAtIndex(action uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setColorStoreAction:atIndex:"), action, index)
}
func (m MTLSerializerParallelRenderCommandEncoder) SetStencilStoreActionOptions(options uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setStencilStoreActionOptions:"), options)
}
func (m MTLSerializerParallelRenderCommandEncoder) Dealloc() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dealloc"))
}
func (m MTLSerializerParallelRenderCommandEncoder) EndEncoding() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("endEncoding"))
}
func (m MTLSerializerParallelRenderCommandEncoder) RenderCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("renderCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (m MTLSerializerParallelRenderCommandEncoder) InitWithCommandBufferRenderPassDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerParallelRenderCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:renderPassDescriptor:"), buffer, descriptor)
	return rv
}
func (m MTLSerializerParallelRenderCommandEncoder) InitWithCommandBufferRenderPassDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerParallelRenderCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:renderPassDescriptor:serializer:"), buffer, descriptor, serializer)
	return rv
}

func (m MTLSerializerParallelRenderCommandEncoder) Serializer() IMTLSerializer {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("serializer"))
	return MTLSerializerFromID(objc.ID(rv))
}
func (m MTLSerializerParallelRenderCommandEncoder) SeparateCommits() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("separateCommits"))
	return rv
}
func (m MTLSerializerParallelRenderCommandEncoder) SetSeparateCommits(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSeparateCommits:"), value)
}
func (m MTLSerializerParallelRenderCommandEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("device"))
	return rv
}
func (m MTLSerializerParallelRenderCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLSerializerParallelRenderCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (m MTLSerializerParallelRenderCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLSerializerParallelRenderCommandEncoder) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](m.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (m MTLSerializerParallelRenderCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLSerializerParallelRenderCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
