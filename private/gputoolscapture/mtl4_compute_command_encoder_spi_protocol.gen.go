// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4ComputeCommandEncoderSPI protocol.
type MTL4ComputeCommandEncoderSPI interface {
	objectivec.IObject

	// DeserializeInstanceAccelerationStructureReferencedAccelerationStructuresFromBuffer protocol.
	DeserializeInstanceAccelerationStructureReferencedAccelerationStructuresFromBuffer(structure objectivec.IObject, structures objectivec.IObject, buffer metal.MTL4BufferRange)

	// DeserializePrimitiveAccelerationStructureFromBuffer protocol.
	DeserializePrimitiveAccelerationStructureFromBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange)

	// FillBufferRangePattern4 protocol.
	FillBufferRangePattern4(buffer objectivec.IObject, range_ foundation.NSRange, pattern4 uint32)

	// SerializeInstanceAccelerationStructureReferencedAccelerationStructuresToBuffer protocol.
	SerializeInstanceAccelerationStructureReferencedAccelerationStructuresToBuffer(structure objectivec.IObject, structures objectivec.IObject, buffer metal.MTL4BufferRange)

	// SerializePrimitiveAccelerationStructureToBuffer protocol.
	SerializePrimitiveAccelerationStructureToBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange)

	// SetToolsDispatchBufferSPIAtIndex protocol.
	SetToolsDispatchBufferSPIAtIndex(spi uint64, index uint64)

	// WriteAccelerationStructureSerializationDataToBuffer protocol.
	WriteAccelerationStructureSerializationDataToBuffer(data objectivec.IObject, buffer metal.MTL4BufferRange)

	// WriteAccelerationStructureTraversalDepthToBuffer protocol.
	WriteAccelerationStructureTraversalDepthToBuffer(depth objectivec.IObject, buffer metal.MTL4BufferRange)

	// WriteDeserializedAccelerationStructureSizeToBuffer protocol.
	WriteDeserializedAccelerationStructureSizeToBuffer(size metal.MTL4BufferRange, buffer metal.MTL4BufferRange)

	// WriteGenericBVHStructureOfAccelerationStructureInto protocol.
	WriteGenericBVHStructureOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool

	// WriteGenericBVHStructureSizesOfAccelerationStructureInto protocol.
	WriteGenericBVHStructureSizesOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool

	// WriteGenericBVHStructureSizesOfAccelerationStructureToBuffer protocol.
	WriteGenericBVHStructureSizesOfAccelerationStructureToBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange)

	// WriteSerializedAccelerationStructureSizeToBuffer protocol.
	WriteSerializedAccelerationStructureSizeToBuffer(size objectivec.IObject, buffer metal.MTL4BufferRange)
}

// MTL4ComputeCommandEncoderSPIObject wraps an existing Objective-C object that conforms to the MTL4ComputeCommandEncoderSPI protocol.
type MTL4ComputeCommandEncoderSPIObject struct {
	objectivec.Object
}

func (o MTL4ComputeCommandEncoderSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4ComputeCommandEncoderSPIObjectFromID constructs a [MTL4ComputeCommandEncoderSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4ComputeCommandEncoderSPIObjectFromID(id objc.ID) MTL4ComputeCommandEncoderSPIObject {
	return MTL4ComputeCommandEncoderSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4ComputeCommandEncoderSPIObject) DeserializeInstanceAccelerationStructureReferencedAccelerationStructuresFromBuffer(structure objectivec.IObject, structures objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deserializeInstanceAccelerationStructure:referencedAccelerationStructures:fromBuffer:"), structure, structures, buffer)
}
func (o MTL4ComputeCommandEncoderSPIObject) DeserializePrimitiveAccelerationStructureFromBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deserializePrimitiveAccelerationStructure:fromBuffer:"), structure, buffer)
}
func (o MTL4ComputeCommandEncoderSPIObject) FillBufferRangePattern4(buffer objectivec.IObject, range_ foundation.NSRange, pattern4 uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fillBuffer:range:pattern4:"), buffer, range_, pattern4)
}
func (o MTL4ComputeCommandEncoderSPIObject) SerializeInstanceAccelerationStructureReferencedAccelerationStructuresToBuffer(structure objectivec.IObject, structures objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("serializeInstanceAccelerationStructure:referencedAccelerationStructures:toBuffer:"), structure, structures, buffer)
}
func (o MTL4ComputeCommandEncoderSPIObject) SerializePrimitiveAccelerationStructureToBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("serializePrimitiveAccelerationStructure:toBuffer:"), structure, buffer)
}
func (o MTL4ComputeCommandEncoderSPIObject) SetToolsDispatchBufferSPIAtIndex(spi uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setToolsDispatchBufferSPI:atIndex:"), spi, index)
}
func (o MTL4ComputeCommandEncoderSPIObject) WriteAccelerationStructureSerializationDataToBuffer(data objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeAccelerationStructureSerializationData:toBuffer:"), data, buffer)
}
func (o MTL4ComputeCommandEncoderSPIObject) WriteAccelerationStructureTraversalDepthToBuffer(depth objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeAccelerationStructureTraversalDepth:toBuffer:"), depth, buffer)
}
func (o MTL4ComputeCommandEncoderSPIObject) WriteDeserializedAccelerationStructureSizeToBuffer(size metal.MTL4BufferRange, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeDeserializedAccelerationStructureSize:toBuffer:"), size, buffer)
}
func (o MTL4ComputeCommandEncoderSPIObject) WriteGenericBVHStructureOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("writeGenericBVHStructureOfAccelerationStructure:into:"), structure, into)
	return rv
}
func (o MTL4ComputeCommandEncoderSPIObject) WriteGenericBVHStructureSizesOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("writeGenericBVHStructureSizesOfAccelerationStructure:into:"), structure, into)
	return rv
}
func (o MTL4ComputeCommandEncoderSPIObject) WriteGenericBVHStructureSizesOfAccelerationStructureToBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeGenericBVHStructureSizesOfAccelerationStructure:toBuffer:"), structure, buffer)
}
func (o MTL4ComputeCommandEncoderSPIObject) WriteSerializedAccelerationStructureSizeToBuffer(size objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeSerializedAccelerationStructureSize:toBuffer:"), size, buffer)
}
