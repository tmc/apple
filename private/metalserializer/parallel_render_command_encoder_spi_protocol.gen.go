// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLParallelRenderCommandEncoderSPI protocol.
type MTLParallelRenderCommandEncoderSPI interface {
	objectivec.IObject

	// SampledRenderCommandEncoderWithProgramInfoBufferCapacity protocol.
	SampledRenderCommandEncoderWithProgramInfoBufferCapacity(buffer unsafe.Pointer, capacity uint64) objectivec.IObject

	// SeparateCommits protocol.
	SeparateCommits() bool

	// SetSeparateCommits protocol.
	SetSeparateCommits(commits bool)
}

// MTLParallelRenderCommandEncoderSPIObject wraps an existing Objective-C object that conforms to the MTLParallelRenderCommandEncoderSPI protocol.
type MTLParallelRenderCommandEncoderSPIObject struct {
	objectivec.Object
}

func (o MTLParallelRenderCommandEncoderSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLParallelRenderCommandEncoderSPIObjectFromID constructs a [MTLParallelRenderCommandEncoderSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLParallelRenderCommandEncoderSPIObjectFromID(id objc.ID) MTLParallelRenderCommandEncoderSPIObject {
	return MTLParallelRenderCommandEncoderSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLParallelRenderCommandEncoderSPIObject) SampledRenderCommandEncoderWithProgramInfoBufferCapacity(buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sampledRenderCommandEncoderWithProgramInfoBuffer:capacity:"), buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (o MTLParallelRenderCommandEncoderSPIObject) SeparateCommits() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("separateCommits"))
	return rv
}
func (o MTLParallelRenderCommandEncoderSPIObject) SetSeparateCommits(commits bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSeparateCommits:"), commits)
}
