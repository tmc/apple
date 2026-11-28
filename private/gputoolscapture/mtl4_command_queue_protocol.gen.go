// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4CommandQueue protocol.
type MTL4CommandQueue interface {
	objectivec.IObject

	// AddResidencySet protocol.
	AddResidencySet(set objectivec.IObject)

	// AddResidencySetsCount protocol.
	AddResidencySetsCount(sets []objectivec.IObject, count uint64)

	// CommitCount protocol.
	CommitCount(commit []objectivec.IObject, count uint64)

	// CommitCountOptions protocol.
	CommitCountOptions(commit []objectivec.IObject, count uint64, options objectivec.IObject)

	// CopyBufferMappingsFromBufferToBufferOperationsCount protocol.
	CopyBufferMappingsFromBufferToBufferOperationsCount(buffer objectivec.IObject, buffer2 objectivec.IObject, operations unsafe.Pointer, count uint64)

	// CopyTextureMappingsFromTextureToTextureOperationsCount protocol.
	CopyTextureMappingsFromTextureToTextureOperationsCount(texture objectivec.IObject, texture2 objectivec.IObject, operations unsafe.Pointer, count uint64)

	// Device protocol.
	Device() objectivec.IObject

	// Label protocol.
	Label() objectivec.IObject

	// RemoveResidencySet protocol.
	RemoveResidencySet(set objectivec.IObject)

	// RemoveResidencySetsCount protocol.
	RemoveResidencySetsCount(sets []objectivec.IObject, count uint64)

	// SignalDrawable protocol.
	SignalDrawable(drawable objectivec.IObject)

	// SignalEventValue protocol.
	SignalEventValue(event objectivec.IObject, value uint64)

	// UpdateBufferMappingsHeapOperationsCount protocol.
	UpdateBufferMappingsHeapOperationsCount(mappings objectivec.IObject, heap objectivec.IObject, operations unsafe.Pointer, count uint64)

	// UpdateTextureMappingsHeapOperationsCount protocol.
	UpdateTextureMappingsHeapOperationsCount(mappings objectivec.IObject, heap objectivec.IObject, operations unsafe.Pointer, count uint64)

	// WaitForDrawable protocol.
	WaitForDrawable(drawable objectivec.IObject)

	// WaitForEventValue protocol.
	WaitForEventValue(event objectivec.IObject, value uint64)
}

// MTL4CommandQueueObject wraps an existing Objective-C object that conforms to the MTL4CommandQueue protocol.
type MTL4CommandQueueObject struct {
	objectivec.Object
}

func (o MTL4CommandQueueObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4CommandQueueObjectFromID constructs a [MTL4CommandQueueObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4CommandQueueObjectFromID(id objc.ID) MTL4CommandQueueObject {
	return MTL4CommandQueueObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4CommandQueueObject) AddResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addResidencySet:"), set)
}
func (o MTL4CommandQueueObject) AddResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addResidencySets:count:"), objc.CArray(sets), count)
}
func (o MTL4CommandQueueObject) CommitCount(commit []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("commit:count:"), objc.CArray(commit), count)
}
func (o MTL4CommandQueueObject) CommitCountOptions(commit []objectivec.IObject, count uint64, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("commit:count:options:"), objc.CArray(commit), count, options)
}
func (o MTL4CommandQueueObject) CopyBufferMappingsFromBufferToBufferOperationsCount(buffer objectivec.IObject, buffer2 objectivec.IObject, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyBufferMappingsFromBuffer:toBuffer:operations:count:"), buffer, buffer2, objc.CArray(operations), count)
}
func (o MTL4CommandQueueObject) CopyTextureMappingsFromTextureToTextureOperationsCount(texture objectivec.IObject, texture2 objectivec.IObject, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyTextureMappingsFromTexture:toTexture:operations:count:"), texture, texture2, objc.CArray(operations), count)
}
func (o MTL4CommandQueueObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandQueueObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandQueueObject) RemoveResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("removeResidencySet:"), set)
}
func (o MTL4CommandQueueObject) RemoveResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("removeResidencySets:count:"), objc.CArray(sets), count)
}
func (o MTL4CommandQueueObject) SignalDrawable(drawable objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("signalDrawable:"), drawable)
}
func (o MTL4CommandQueueObject) SignalEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("signalEvent:value:"), event, value)
}
func (o MTL4CommandQueueObject) UpdateBufferMappingsHeapOperationsCount(mappings objectivec.IObject, heap objectivec.IObject, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("updateBufferMappings:heap:operations:count:"), mappings, heap, objc.CArray(operations), count)
}
func (o MTL4CommandQueueObject) UpdateTextureMappingsHeapOperationsCount(mappings objectivec.IObject, heap objectivec.IObject, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("updateTextureMappings:heap:operations:count:"), mappings, heap, objc.CArray(operations), count)
}
func (o MTL4CommandQueueObject) WaitForDrawable(drawable objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForDrawable:"), drawable)
}
func (o MTL4CommandQueueObject) WaitForEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForEvent:value:"), event, value)
}
