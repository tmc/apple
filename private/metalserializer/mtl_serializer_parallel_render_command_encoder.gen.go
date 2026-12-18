// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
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
//   - [MTLSerializerParallelRenderCommandEncoder.SeparateCommits]
//   - [MTLSerializerParallelRenderCommandEncoder.SetSeparateCommits]
//   - [MTLSerializerParallelRenderCommandEncoder.Serializer]
//   - [MTLSerializerParallelRenderCommandEncoder.InitWithCommandBufferRenderPassDescriptor]
//   - [MTLSerializerParallelRenderCommandEncoder.InitWithCommandBufferRenderPassDescriptorSerializer]
//   - [MTLSerializerParallelRenderCommandEncoder.DebugDescription]
//   - [MTLSerializerParallelRenderCommandEncoder.Description]
//   - [MTLSerializerParallelRenderCommandEncoder.Hash]
//   - [MTLSerializerParallelRenderCommandEncoder.Superclass]
type MTLSerializerParallelRenderCommandEncoder struct {
	metal.MTLParallelRenderCommandEncoderObject
}

// MTLSerializerParallelRenderCommandEncoderFromID constructs a [MTLSerializerParallelRenderCommandEncoder] from an objc.ID.
func MTLSerializerParallelRenderCommandEncoderFromID(id objc.ID) MTLSerializerParallelRenderCommandEncoder {
	return MTLSerializerParallelRenderCommandEncoder{MTLParallelRenderCommandEncoderObject: metal.MTLParallelRenderCommandEncoderObjectFromID(id)}
}

// Ensure MTLSerializerParallelRenderCommandEncoder implements IMTLSerializerParallelRenderCommandEncoder.
var _ IMTLSerializerParallelRenderCommandEncoder = MTLSerializerParallelRenderCommandEncoder{}

// An interface definition for the [MTLSerializerParallelRenderCommandEncoder] class.
//
// # Methods
//
//   - [IMTLSerializerParallelRenderCommandEncoder.SeparateCommits]
//   - [IMTLSerializerParallelRenderCommandEncoder.SetSeparateCommits]
//   - [IMTLSerializerParallelRenderCommandEncoder.Serializer]
//   - [IMTLSerializerParallelRenderCommandEncoder.InitWithCommandBufferRenderPassDescriptor]
//   - [IMTLSerializerParallelRenderCommandEncoder.InitWithCommandBufferRenderPassDescriptorSerializer]
//   - [IMTLSerializerParallelRenderCommandEncoder.DebugDescription]
//   - [IMTLSerializerParallelRenderCommandEncoder.Description]
//   - [IMTLSerializerParallelRenderCommandEncoder.Hash]
//   - [IMTLSerializerParallelRenderCommandEncoder.Superclass]
type IMTLSerializerParallelRenderCommandEncoder interface {
	metal.MTLParallelRenderCommandEncoder

	// Topic: Methods

	SeparateCommits() bool
	SetSeparateCommits(value bool)
	Serializer() IMTLSerializer
	InitWithCommandBufferRenderPassDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerParallelRenderCommandEncoder
	InitWithCommandBufferRenderPassDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerParallelRenderCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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

func NewMTLSerializerParallelRenderCommandEncoderWithCommandBufferRenderPassDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerParallelRenderCommandEncoder {
	instance := getMTLSerializerParallelRenderCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:renderPassDescriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerParallelRenderCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:renderPassDescriptor:"), buffer, descriptor)
	return MTLSerializerParallelRenderCommandEncoderFromID(rv)
}

func NewMTLSerializerParallelRenderCommandEncoderWithCommandBufferRenderPassDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerParallelRenderCommandEncoder {
	instance := getMTLSerializerParallelRenderCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:renderPassDescriptor:serializer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerParallelRenderCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:renderPassDescriptor:serializer:"), buffer, descriptor, serializer)
	return MTLSerializerParallelRenderCommandEncoderFromID(rv)
}

func (m MTLSerializerParallelRenderCommandEncoder) InitWithCommandBufferRenderPassDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerParallelRenderCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:renderPassDescriptor:"), buffer, descriptor)
	return rv
}
func (m MTLSerializerParallelRenderCommandEncoder) InitWithCommandBufferRenderPassDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerParallelRenderCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:renderPassDescriptor:serializer:"), buffer, descriptor, serializer)
	return rv
}

func (m MTLSerializerParallelRenderCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLSerializerParallelRenderCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLSerializerParallelRenderCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLSerializerParallelRenderCommandEncoder) SeparateCommits() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("separateCommits"))
	return rv
}
func (m MTLSerializerParallelRenderCommandEncoder) SetSeparateCommits(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSeparateCommits:"), value)
}
func (m MTLSerializerParallelRenderCommandEncoder) Serializer() IMTLSerializer {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("serializer"))
	return MTLSerializerFromID(objc.ID(rv))
}
func (m MTLSerializerParallelRenderCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
