// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLIntersectionFunctionTable protocol.
type MTLIntersectionFunctionTable interface {
	objectivec.IObject

	// GpuResourceID protocol.
	GpuResourceID() metal.MTLResourceID

	// SetBufferOffsetAtIndex protocol.
	SetBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)

	// SetBuffersOffsetsWithRange protocol.
	SetBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange)

	// SetFunctionAtIndex protocol.
	SetFunctionAtIndex(function objectivec.IObject, index uint64)

	// SetFunctionsWithRange protocol.
	SetFunctionsWithRange(functions []objectivec.IObject, range_ foundation.NSRange)

	// SetOpaqueCurveIntersectionFunctionWithSignatureAtIndex protocol.
	SetOpaqueCurveIntersectionFunctionWithSignatureAtIndex(signature uint64, index uint64)

	// SetOpaqueCurveIntersectionFunctionWithSignatureWithRange protocol.
	SetOpaqueCurveIntersectionFunctionWithSignatureWithRange(signature uint64, range_ foundation.NSRange)

	// SetOpaqueTriangleIntersectionFunctionWithSignatureAtIndex protocol.
	SetOpaqueTriangleIntersectionFunctionWithSignatureAtIndex(signature uint64, index uint64)

	// SetOpaqueTriangleIntersectionFunctionWithSignatureWithRange protocol.
	SetOpaqueTriangleIntersectionFunctionWithSignatureWithRange(signature uint64, range_ foundation.NSRange)

	// SetVisibleFunctionTableAtBufferIndex protocol.
	SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)

	// SetVisibleFunctionTablesWithBufferRange protocol.
	SetVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
}

// MTLIntersectionFunctionTableObject wraps an existing Objective-C object that conforms to the MTLIntersectionFunctionTable protocol.
type MTLIntersectionFunctionTableObject struct {
	objectivec.Object
}

func (o MTLIntersectionFunctionTableObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLIntersectionFunctionTableObjectFromID constructs a [MTLIntersectionFunctionTableObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLIntersectionFunctionTableObjectFromID(id objc.ID) MTLIntersectionFunctionTableObject {
	return MTLIntersectionFunctionTableObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLIntersectionFunctionTableObject) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](o.ID, objc.Sel("gpuResourceID"))
	return rv
}
func (o MTLIntersectionFunctionTableObject) SetBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setBuffer:offset:atIndex:"), buffer, offset, index)
}
func (o MTLIntersectionFunctionTableObject) SetBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, range_)
}
func (o MTLIntersectionFunctionTableObject) SetFunctionAtIndex(function objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFunction:atIndex:"), function, index)
}
func (o MTLIntersectionFunctionTableObject) SetFunctionsWithRange(functions []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFunctions:withRange:"), objectivec.IObjectSliceToNSArray(functions), range_)
}
func (o MTLIntersectionFunctionTableObject) SetOpaqueCurveIntersectionFunctionWithSignatureAtIndex(signature uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOpaqueCurveIntersectionFunctionWithSignature:atIndex:"), signature, index)
}
func (o MTLIntersectionFunctionTableObject) SetOpaqueCurveIntersectionFunctionWithSignatureWithRange(signature uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOpaqueCurveIntersectionFunctionWithSignature:withRange:"), signature, range_)
}
func (o MTLIntersectionFunctionTableObject) SetOpaqueTriangleIntersectionFunctionWithSignatureAtIndex(signature uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOpaqueTriangleIntersectionFunctionWithSignature:atIndex:"), signature, index)
}
func (o MTLIntersectionFunctionTableObject) SetOpaqueTriangleIntersectionFunctionWithSignatureWithRange(signature uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOpaqueTriangleIntersectionFunctionWithSignature:withRange:"), signature, range_)
}
func (o MTLIntersectionFunctionTableObject) SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (o MTLIntersectionFunctionTableObject) SetVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
