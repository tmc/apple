// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLTextureLayout protocol.
type MTLTextureLayout interface {
	objectivec.IObject

	// Alignment protocol.
	Alignment() uint64

	// FinalizeTextureMemory protocol.
	FinalizeTextureMemory(memory unsafe.Pointer)

	// InitializeTextureMemory protocol.
	InitializeTextureMemory(memory unsafe.Pointer)

	// Size protocol.
	Size() uint64
}

// MTLTextureLayoutObject wraps an existing Objective-C object that conforms to the MTLTextureLayout protocol.
type MTLTextureLayoutObject struct {
	objectivec.Object
}

func (o MTLTextureLayoutObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLTextureLayoutObjectFromID constructs a [MTLTextureLayoutObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLTextureLayoutObjectFromID(id objc.ID) MTLTextureLayoutObject {
	return MTLTextureLayoutObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLTextureLayoutObject) Alignment() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("alignment"))
	return rv
}
func (o MTLTextureLayoutObject) FinalizeTextureMemory(memory unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("finalizeTextureMemory:"), memory)
}
func (o MTLTextureLayoutObject) InitializeTextureMemory(memory unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("initializeTextureMemory:"), memory)
}
func (o MTLTextureLayoutObject) Size() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("size"))
	return rv
}
