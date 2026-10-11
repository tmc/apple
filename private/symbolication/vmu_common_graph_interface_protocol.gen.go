// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// VMUCommonGraphInterface protocol.
type VMUCommonGraphInterface interface {
	objectivec.IObject

	// CopyUserMarked protocol.
	CopyUserMarked() unsafe.Pointer

	// VmuVMRegionForAddress protocol.
	VmuVMRegionForAddress(address uint64) objectivec.IObject

	// VmuVMRegionForNode protocol.
	VmuVMRegionForNode(node uint32) objectivec.IObject

	// ShortLabelForNode protocol.
	ShortLabelForNode(node uint32) objectivec.IObject

	// LabelForNode protocol.
	LabelForNode(node uint32) objectivec.IObject

	// NodeDetails protocol.
	NodeDetails(details uint32) unsafe.Pointer

	// WithContentForNodeBlock protocol.
	WithContentForNodeBlock(node uint32, block unsafe.Pointer)

	// EnumerateObjectsWithBlock protocol.
	EnumerateObjectsWithBlock(block unsafe.Pointer) uint32

	// HasLabelsForNodes protocol.
	HasLabelsForNodes() bool

	// EnumerateMarkedObjectsWithBlock protocol.
	EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32

	// EnumerateRegionsWithBlock protocol.
	EnumerateRegionsWithBlock(block unsafe.Pointer) uint32

	// EnumerateReferencesWithBlock protocol.
	EnumerateReferencesWithBlock(block unsafe.Pointer) uint32

	// LedgerValueForKeyKeyExists protocol.
	LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64

	// ZoneNameForIndex protocol.
	ZoneNameForIndex(index uint32) objectivec.IObject

	// NodeForAddress protocol.
	NodeForAddress(address uint64) uint32

	// RefineTypesWithOverlay protocol.
	RefineTypesWithOverlay(overlay objectivec.IObject)
}

// VMUCommonGraphInterfaceObject wraps an existing Objective-C object that conforms to the VMUCommonGraphInterface protocol.
type VMUCommonGraphInterfaceObject struct {
	objectivec.Object
}

func (o VMUCommonGraphInterfaceObject) BaseObject() objectivec.Object {
	return o.Object
}

// VMUCommonGraphInterfaceObjectFromID constructs a [VMUCommonGraphInterfaceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VMUCommonGraphInterfaceObjectFromID(id objc.ID) VMUCommonGraphInterfaceObject {
	return VMUCommonGraphInterfaceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o VMUCommonGraphInterfaceObject) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) NodeDetails(details uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("nodeDetails:"), details)
	return rv
}
func (o VMUCommonGraphInterfaceObject) WithContentForNodeBlock(node uint32, block unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("withContentForNode:block:"), node, block)
}
func (o VMUCommonGraphInterfaceObject) EnumerateObjectsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("enumerateObjectsWithBlock:"), block)
	return rv
}
func (o VMUCommonGraphInterfaceObject) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, block)
	return rv
}
func (o VMUCommonGraphInterfaceObject) EnumerateRegionsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("enumerateRegionsWithBlock:"), block)
	return rv
}
func (o VMUCommonGraphInterfaceObject) EnumerateReferencesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("enumerateReferencesWithBlock:"), block)
	return rv
}
func (o VMUCommonGraphInterfaceObject) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (o VMUCommonGraphInterfaceObject) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (o VMUCommonGraphInterfaceObject) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
