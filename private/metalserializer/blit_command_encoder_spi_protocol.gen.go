// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLBlitCommandEncoderSPI protocol.
type MTLBlitCommandEncoderSPI interface {
	objectivec.IObject

	// CopyFromTensorSourceSliceToTensorDestinationSlice protocol.
	CopyFromTensorSourceSliceToTensorDestinationSlice(tensor objectivec.IObject, slice MTLTensorSlice, tensor2 objectivec.IObject, slice2 MTLTensorSlice)

	// FillBufferRangePattern4 protocol.
	FillBufferRangePattern4(buffer objectivec.IObject, range_ foundation.NSRange, pattern4 uint32)

	// InvalidateCompressedTexture protocol.
	InvalidateCompressedTexture(texture objectivec.IObject)

	// InvalidateCompressedTextureSliceLevel protocol.
	InvalidateCompressedTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64)

	// OptimizeContentsForTextureReadAccessPatternReadAccessor protocol.
	OptimizeContentsForTextureReadAccessPatternReadAccessor(texture objectivec.IObject, pattern int64, accessor int64)

	// OptimizeContentsForTextureReadAccessPatternReadAccessorSliceLevel protocol.
	OptimizeContentsForTextureReadAccessPatternReadAccessorSliceLevel(texture objectivec.IObject, pattern int64, accessor int64, slice uint64, level uint64)
}

// MTLBlitCommandEncoderSPIObject wraps an existing Objective-C object that conforms to the MTLBlitCommandEncoderSPI protocol.
type MTLBlitCommandEncoderSPIObject struct {
	objectivec.Object
}

func (o MTLBlitCommandEncoderSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLBlitCommandEncoderSPIObjectFromID constructs a [MTLBlitCommandEncoderSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLBlitCommandEncoderSPIObjectFromID(id objc.ID) MTLBlitCommandEncoderSPIObject {
	return MTLBlitCommandEncoderSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLBlitCommandEncoderSPIObject) CopyFromTensorSourceSliceToTensorDestinationSlice(tensor objectivec.IObject, slice MTLTensorSlice, tensor2 objectivec.IObject, slice2 MTLTensorSlice) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTensor:sourceSlice:toTensor:destinationSlice:"), tensor, slice, tensor2, slice2)
}
func (o MTLBlitCommandEncoderSPIObject) FillBufferRangePattern4(buffer objectivec.IObject, range_ foundation.NSRange, pattern4 uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fillBuffer:range:pattern4:"), buffer, range_, pattern4)
}
func (o MTLBlitCommandEncoderSPIObject) InvalidateCompressedTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("invalidateCompressedTexture:"), texture)
}
func (o MTLBlitCommandEncoderSPIObject) InvalidateCompressedTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("invalidateCompressedTexture:slice:level:"), texture, slice, level)
}
func (o MTLBlitCommandEncoderSPIObject) OptimizeContentsForTextureReadAccessPatternReadAccessor(texture objectivec.IObject, pattern int64, accessor int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeContentsForTexture:readAccessPattern:readAccessor:"), texture, pattern, accessor)
}
func (o MTLBlitCommandEncoderSPIObject) OptimizeContentsForTextureReadAccessPatternReadAccessorSliceLevel(texture objectivec.IObject, pattern int64, accessor int64, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeContentsForTexture:readAccessPattern:readAccessor:slice:level:"), texture, pattern, accessor, slice, level)
}
