// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLResource protocol.
type MTLResource interface {
	objectivec.IObject

	// SetPurgeableState protocol.
	SetPurgeableState(state uint64) uint64

	// MakeAliasable protocol.
	MakeAliasable()

	// IsAliasable protocol.
	IsAliasable() bool

	// SetOwnerWithIdentity protocol.
	SetOwnerWithIdentity(identity uint32) int
}

// MTLResourceObject wraps an existing Objective-C object that conforms to the MTLResource protocol.
type MTLResourceObject struct {
	objectivec.Object
}

func (o MTLResourceObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLResourceObjectFromID constructs a [MTLResourceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLResourceObjectFromID(id objc.ID) MTLResourceObject {
	return MTLResourceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLResourceObject) SetPurgeableState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("setPurgeableState:"), state)
	return rv
}
func (o MTLResourceObject) MakeAliasable() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("makeAliasable"))
}
func (o MTLResourceObject) IsAliasable() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAliasable"))
	return rv
}
func (o MTLResourceObject) SetOwnerWithIdentity(identity uint32) int {
	rv := objc.SendIfResponds[int](o.ID, objc.Sel("setOwnerWithIdentity:"), identity)
	return rv
}
