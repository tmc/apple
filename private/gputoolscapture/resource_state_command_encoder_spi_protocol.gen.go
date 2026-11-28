// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLResourceStateCommandEncoderSPI protocol.
type MTLResourceStateCommandEncoderSPI interface {
	objectivec.IObject

	// CopyMappingStateFromTextureMipLevelSliceToBufferOffsetNumTiles protocol.
	CopyMappingStateFromTextureMipLevelSliceToBufferOffsetNumTiles(texture objectivec.IObject, level uint64, slice uint64, buffer objectivec.IObject, offset uint64, tiles uint64)
}

// MTLResourceStateCommandEncoderSPIObject wraps an existing Objective-C object that conforms to the MTLResourceStateCommandEncoderSPI protocol.
type MTLResourceStateCommandEncoderSPIObject struct {
	objectivec.Object
}

func (o MTLResourceStateCommandEncoderSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLResourceStateCommandEncoderSPIObjectFromID constructs a [MTLResourceStateCommandEncoderSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLResourceStateCommandEncoderSPIObjectFromID(id objc.ID) MTLResourceStateCommandEncoderSPIObject {
	return MTLResourceStateCommandEncoderSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLResourceStateCommandEncoderSPIObject) CopyMappingStateFromTextureMipLevelSliceToBufferOffsetNumTiles(texture objectivec.IObject, level uint64, slice uint64, buffer objectivec.IObject, offset uint64, tiles uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyMappingStateFromTexture:mipLevel:slice:toBuffer:offset:numTiles:"), texture, level, slice, buffer, offset, tiles)
}
