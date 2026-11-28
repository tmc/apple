// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4RenderCommandEncoderSPI protocol.
type MTL4RenderCommandEncoderSPI interface {
	objectivec.IObject

	// SetLineWidth protocol.
	SetLineWidth(width float32)

	// SetToolsDispatchBufferSPIAtIndexStages protocol.
	SetToolsDispatchBufferSPIAtIndexStages(spi uint64, index uint64, stages uint64)
}

// MTL4RenderCommandEncoderSPIObject wraps an existing Objective-C object that conforms to the MTL4RenderCommandEncoderSPI protocol.
type MTL4RenderCommandEncoderSPIObject struct {
	objectivec.Object
}

func (o MTL4RenderCommandEncoderSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4RenderCommandEncoderSPIObjectFromID constructs a [MTL4RenderCommandEncoderSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4RenderCommandEncoderSPIObjectFromID(id objc.ID) MTL4RenderCommandEncoderSPIObject {
	return MTL4RenderCommandEncoderSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4RenderCommandEncoderSPIObject) SetLineWidth(width float32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLineWidth:"), width)
}
func (o MTL4RenderCommandEncoderSPIObject) SetToolsDispatchBufferSPIAtIndexStages(spi uint64, index uint64, stages uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setToolsDispatchBufferSPI:atIndex:stages:"), spi, index, stages)
}
