// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLCommandQueue protocol.
type MTLCommandQueue interface {
	objectivec.IObject

	// CommandBuffer protocol.
	CommandBuffer() objectivec.IObject

	// CommandBufferWithDescriptor protocol.
	CommandBufferWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// CommandBufferWithUnretainedReferences protocol.
	CommandBufferWithUnretainedReferences() objectivec.IObject

	// InsertDebugCaptureBoundary protocol.
	InsertDebugCaptureBoundary()

	// AddResidencySet protocol.
	AddResidencySet(set objectivec.IObject)

	// AddResidencySetsCount protocol.
	AddResidencySetsCount(sets []objectivec.IObject, count uint64)

	// RemoveResidencySet protocol.
	RemoveResidencySet(set objectivec.IObject)

	// RemoveResidencySetsCount protocol.
	RemoveResidencySetsCount(sets []objectivec.IObject, count uint64)
}

// MTLCommandQueueObject wraps an existing Objective-C object that conforms to the MTLCommandQueue protocol.
type MTLCommandQueueObject struct {
	objectivec.Object
}

func (o MTLCommandQueueObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLCommandQueueObjectFromID constructs a [MTLCommandQueueObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLCommandQueueObjectFromID(id objc.ID) MTLCommandQueueObject {
	return MTLCommandQueueObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLCommandQueueObject) CommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("commandBuffer"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandQueueObject) CommandBufferWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("commandBufferWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandQueueObject) CommandBufferWithUnretainedReferences() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("commandBufferWithUnretainedReferences"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandQueueObject) InsertDebugCaptureBoundary() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("insertDebugCaptureBoundary"))
}
func (o MTLCommandQueueObject) AddResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addResidencySet:"), set)
}
func (o MTLCommandQueueObject) AddResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addResidencySets:count:"), objc.CArray(sets), count)
}
func (o MTLCommandQueueObject) RemoveResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("removeResidencySet:"), set)
}
func (o MTLCommandQueueObject) RemoveResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("removeResidencySets:count:"), objc.CArray(sets), count)
}
