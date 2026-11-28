// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDepthStencilStateSPI protocol.
type MTLDepthStencilStateSPI interface {
	objectivec.IObject

	// ReadsDepth protocol.
	ReadsDepth() bool

	// ReadsStencil protocol.
	ReadsStencil() bool

	// ResourceIndex protocol.
	ResourceIndex() uint64

	// UniqueIdentifier protocol.
	UniqueIdentifier() uint64

	// WritesDepth protocol.
	WritesDepth() bool

	// WritesStencil protocol.
	WritesStencil() bool
}

// MTLDepthStencilStateSPIObject wraps an existing Objective-C object that conforms to the MTLDepthStencilStateSPI protocol.
type MTLDepthStencilStateSPIObject struct {
	objectivec.Object
}

func (o MTLDepthStencilStateSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDepthStencilStateSPIObjectFromID constructs a [MTLDepthStencilStateSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDepthStencilStateSPIObjectFromID(id objc.ID) MTLDepthStencilStateSPIObject {
	return MTLDepthStencilStateSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLDepthStencilStateSPIObject) ReadsDepth() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("readsDepth"))
	return rv
}
func (o MTLDepthStencilStateSPIObject) ReadsStencil() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("readsStencil"))
	return rv
}
func (o MTLDepthStencilStateSPIObject) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("resourceIndex"))
	return rv
}
func (o MTLDepthStencilStateSPIObject) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("uniqueIdentifier"))
	return rv
}
func (o MTLDepthStencilStateSPIObject) WritesDepth() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("writesDepth"))
	return rv
}
func (o MTLDepthStencilStateSPIObject) WritesStencil() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("writesStencil"))
	return rv
}
