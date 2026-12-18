// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// VMUCommonGraphInterface protocol.
type VMUCommonGraphInterface interface {
	objectivec.IObject

	// BinaryImagesDescription protocol.
	BinaryImagesDescription() objectivec.IObject

	// CopyUserMarked protocol.
	CopyUserMarked() unsafe.Pointer

	// EnumerateMarkedObjectsWithBlock protocol.
	EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block Uint32UnsafePointerBoolHandler) uint32

	// EnumerateObjectsWithBlock protocol.
	EnumerateObjectsWithBlock(block Uint32UnsafePointerBoolHandler) uint32

	// EnumerateReferencesWithBlock protocol.
	EnumerateReferencesWithBlock(block Uint32Uint32Uint32UnsafePointerBoolHandler) uint32

	// EnumerateRegionsWithBlock protocol.
	EnumerateRegionsWithBlock(block VMUVMRegionBoolHandler) uint32

	// ExecutablePath protocol.
	ExecutablePath() objectivec.IObject

	// HasClassInfosDerivedFromStackBacktraces protocol.
	HasClassInfosDerivedFromStackBacktraces() bool

	// HasLabelsForNodes protocol.
	HasLabelsForNodes() bool

	// IdleExitStatus protocol.
	IdleExitStatus() uint32

	// Is64bit protocol.
	Is64bit() bool

	// IsTranslatedByRosetta protocol.
	IsTranslatedByRosetta() bool

	// KernelPageSize protocol.
	KernelPageSize() uint32

	// LabelForNode protocol.
	LabelForNode(node uint32) objectivec.IObject

	// Ledger protocol.
	Ledger() objectivec.IObject

	// LedgerValueForKeyKeyExists protocol.
	LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64

	// NodeCount protocol.
	NodeCount() uint32

	// NodeForAddress protocol.
	NodeForAddress(address uint64) uint32

	// NodeNamespaceSize protocol.
	NodeNamespaceSize() uint32

	// PhysicalFootprint protocol.
	PhysicalFootprint() uint64

	// PhysicalFootprintPeak protocol.
	PhysicalFootprintPeak() uint64

	// Pid protocol.
	Pid() int32

	// ProcessDescriptionString protocol.
	ProcessDescriptionString() objectivec.IObject

	// ProcessName protocol.
	ProcessName() objectivec.IObject

	// RealizedClasses protocol.
	RealizedClasses() objectivec.IObject

	// RefineTypesWithOverlay protocol.
	RefineTypesWithOverlay(overlay objectivec.IObject)

	// RegionCount protocol.
	RegionCount() uint32

	// ShortLabelForNode protocol.
	ShortLabelForNode(node uint32) objectivec.IObject

	// ThreadCount protocol.
	ThreadCount() uint32

	// VmPageSize protocol.
	VmPageSize() uint32

	// VmuVMRegionForAddress protocol.
	VmuVMRegionForAddress(address uint64) objectivec.IObject

	// VmuVMRegionForNode protocol.
	VmuVMRegionForNode(node uint32) objectivec.IObject

	// WithContentForNodeBlock protocol.
	WithContentForNodeBlock(node uint32, block UnsafePointerHandler)

	// ZoneCount protocol.
	ZoneCount() uint32

	// ZoneNameForIndex protocol.
	ZoneNameForIndex(index uint32) objectivec.IObject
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

func (o VMUCommonGraphInterfaceObject) BinaryImagesDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("binaryImagesDescription"))
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block Uint32UnsafePointerBoolHandler) uint32 {
	_block1, _cleanup1 := NewUint32UnsafePointerBoolBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, objc.ID(_block1))
	return rv
}
func (o VMUCommonGraphInterfaceObject) EnumerateObjectsWithBlock(block Uint32UnsafePointerBoolHandler) uint32 {
	_block0, _cleanup0 := NewUint32UnsafePointerBoolBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("enumerateObjectsWithBlock:"), objc.ID(_block0))
	return rv
}
func (o VMUCommonGraphInterfaceObject) EnumerateReferencesWithBlock(block Uint32Uint32Uint32UnsafePointerBoolHandler) uint32 {
	_block0, _cleanup0 := NewUint32Uint32Uint32UnsafePointerBoolBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("enumerateReferencesWithBlock:"), objc.ID(_block0))
	return rv
}
func (o VMUCommonGraphInterfaceObject) EnumerateRegionsWithBlock(block VMUVMRegionBoolHandler) uint32 {
	_block0, _cleanup0 := NewVMUVMRegionBoolBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("enumerateRegionsWithBlock:"), objc.ID(_block0))
	return rv
}
func (o VMUCommonGraphInterfaceObject) ExecutablePath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("executablePath"))
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) Is64bit() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("is64bit"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) IsTranslatedByRosetta() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isTranslatedByRosetta"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) Ledger() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("ledger"))
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (o VMUCommonGraphInterfaceObject) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("nodeCount"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (o VMUCommonGraphInterfaceObject) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) Pid() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("pid"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) ProcessDescriptionString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("processDescriptionString"))
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) ProcessName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("processName"))
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) RealizedClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("realizedClasses"))
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (o VMUCommonGraphInterfaceObject) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("regionCount"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (o VMUCommonGraphInterfaceObject) ThreadCount() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("threadCount"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("vmPageSize"))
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
func (o VMUCommonGraphInterfaceObject) WithContentForNodeBlock(node uint32, block UnsafePointerHandler) {
	_block1, _cleanup1 := NewUnsafePointerBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("withContentForNode:block:"), node, objc.ID(_block1))
}
func (o VMUCommonGraphInterfaceObject) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("zoneCount"))
	return rv
}
func (o VMUCommonGraphInterfaceObject) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
