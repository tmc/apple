// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUCallTreeNode] class.
var (
	_VMUCallTreeNodeClass     VMUCallTreeNodeClass
	_VMUCallTreeNodeClassOnce sync.Once
)

func getVMUCallTreeNodeClass() VMUCallTreeNodeClass {
	_VMUCallTreeNodeClassOnce.Do(func() {
		_VMUCallTreeNodeClass = VMUCallTreeNodeClass{class: objc.GetClass("VMUCallTreeNode")}
	})
	return _VMUCallTreeNodeClass
}

// GetVMUCallTreeNodeClass returns the class object for VMUCallTreeNode.
func GetVMUCallTreeNodeClass() VMUCallTreeNodeClass {
	return getVMUCallTreeNodeClass()
}

type VMUCallTreeNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUCallTreeNodeClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUCallTreeNodeClass) Alloc() VMUCallTreeNode {
	rv := objc.SendIfResponds[VMUCallTreeNode](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUCallTreeNode._printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions]
//   - [VMUCallTreeNode.AddChild]
//   - [VMUCallTreeNode.Address]
//   - [VMUCallTreeNode.AllChildren]
//   - [VMUCallTreeNode.BrowserName]
//   - [VMUCallTreeNode.CallTreeHasBranches]
//   - [VMUCallTreeNode.ChargeLibrariesInSetToCallerParentLibrary]
//   - [VMUCallTreeNode.ChargeLibrariesToCallersKeepBoundaries]
//   - [VMUCallTreeNode.ChargeSystemLibrariesToCallersAndKeepBoundaries]
//   - [VMUCallTreeNode.ChildAtIndex]
//   - [VMUCallTreeNode.Compare]
//   - [VMUCallTreeNode.CompareNodeNamesWithoutSizeAndCount]
//   - [VMUCallTreeNode.ComparePuttingMainThreadFirst]
//   - [VMUCallTreeNode.ComparePuttingRetainCycleNodesAtTop]
//   - [VMUCallTreeNode.CompareSizeAndCount]
//   - [VMUCallTreeNode.Count]
//   - [VMUCallTreeNode.CountFunctionOccurrencesInTree]
//   - [VMUCallTreeNode.FilterOutSymbols]
//   - [VMUCallTreeNode.FilterOutSymbolsRequired]
//   - [VMUCallTreeNode.FindOrAddChildWithNameAddress]
//   - [VMUCallTreeNode.FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode]
//   - [VMUCallTreeNode.FullOutputWithThreshold]
//   - [VMUCallTreeNode.FullOutputWithThresholdShowPseudoNodes]
//   - [VMUCallTreeNode.GetBrowserName]
//   - [VMUCallTreeNode.InvertedNode]
//   - [VMUCallTreeNode.IsMallocBlockContentNode]
//   - [VMUCallTreeNode.IsPseudo]
//   - [VMUCallTreeNode.LargestTopOfStackPath]
//   - [VMUCallTreeNode.Name]
//   - [VMUCallTreeNode.NameWithStringsForSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [VMUCallTreeNode.NameWithoutOffset]
//   - [VMUCallTreeNode.NumBytes]
//   - [VMUCallTreeNode.NumChildren]
//   - [VMUCallTreeNode.Parent]
//   - [VMUCallTreeNode.ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [VMUCallTreeNode.PrintCallTree]
//   - [VMUCallTreeNode.PrintCallTreeToFile]
//   - [VMUCallTreeNode.PrintCallTreeToFileCumulativeOutputOptions]
//   - [VMUCallTreeNode.PruneCount]
//   - [VMUCallTreeNode.PruneMallocSize]
//   - [VMUCallTreeNode.PseudoName]
//   - [VMUCallTreeNode.PseudoNodeTopOfStackChild]
//   - [VMUCallTreeNode.SetChildren]
//   - [VMUCallTreeNode.SortedChildren]
//   - [VMUCallTreeNode.SortedChildrenWithPseudoNode]
//   - [VMUCallTreeNode.SortedChildrenWithPseudoNodeWithCompare]
//   - [VMUCallTreeNode.StringFromCallTreeIndentIfNoBranches]
//   - [VMUCallTreeNode.StringFromCallTreeIndentIfNoBranchesShowPseudoNodes]
//   - [VMUCallTreeNode.StringFromCallTreeWithOptions]
//   - [VMUCallTreeNode.SumOfChildCounts]
//   - [VMUCallTreeNode.SymbolNameIsUnknown]
//   - [VMUCallTreeNode.InitWithNameAddressCountNumBytes]
type VMUCallTreeNode struct {
	objectivec.Object
}

// VMUCallTreeNodeFromID constructs a [VMUCallTreeNode] from an objc.ID.
func VMUCallTreeNodeFromID(id objc.ID) VMUCallTreeNode {
	return VMUCallTreeNode{objectivec.Object{ID: id}}
}

// Ensure VMUCallTreeNode implements IVMUCallTreeNode.
var _ IVMUCallTreeNode = VMUCallTreeNode{}

// An interface definition for the [VMUCallTreeNode] class.
//
// # Methods
//
//   - [IVMUCallTreeNode._printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions]
//   - [IVMUCallTreeNode.AddChild]
//   - [IVMUCallTreeNode.Address]
//   - [IVMUCallTreeNode.AllChildren]
//   - [IVMUCallTreeNode.BrowserName]
//   - [IVMUCallTreeNode.CallTreeHasBranches]
//   - [IVMUCallTreeNode.ChargeLibrariesInSetToCallerParentLibrary]
//   - [IVMUCallTreeNode.ChargeLibrariesToCallersKeepBoundaries]
//   - [IVMUCallTreeNode.ChargeSystemLibrariesToCallersAndKeepBoundaries]
//   - [IVMUCallTreeNode.ChildAtIndex]
//   - [IVMUCallTreeNode.Compare]
//   - [IVMUCallTreeNode.CompareNodeNamesWithoutSizeAndCount]
//   - [IVMUCallTreeNode.ComparePuttingMainThreadFirst]
//   - [IVMUCallTreeNode.ComparePuttingRetainCycleNodesAtTop]
//   - [IVMUCallTreeNode.CompareSizeAndCount]
//   - [IVMUCallTreeNode.Count]
//   - [IVMUCallTreeNode.CountFunctionOccurrencesInTree]
//   - [IVMUCallTreeNode.FilterOutSymbols]
//   - [IVMUCallTreeNode.FilterOutSymbolsRequired]
//   - [IVMUCallTreeNode.FindOrAddChildWithNameAddress]
//   - [IVMUCallTreeNode.FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode]
//   - [IVMUCallTreeNode.FullOutputWithThreshold]
//   - [IVMUCallTreeNode.FullOutputWithThresholdShowPseudoNodes]
//   - [IVMUCallTreeNode.GetBrowserName]
//   - [IVMUCallTreeNode.InvertedNode]
//   - [IVMUCallTreeNode.IsMallocBlockContentNode]
//   - [IVMUCallTreeNode.IsPseudo]
//   - [IVMUCallTreeNode.LargestTopOfStackPath]
//   - [IVMUCallTreeNode.Name]
//   - [IVMUCallTreeNode.NameWithStringsForSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [IVMUCallTreeNode.NameWithoutOffset]
//   - [IVMUCallTreeNode.NumBytes]
//   - [IVMUCallTreeNode.NumChildren]
//   - [IVMUCallTreeNode.Parent]
//   - [IVMUCallTreeNode.ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [IVMUCallTreeNode.PrintCallTree]
//   - [IVMUCallTreeNode.PrintCallTreeToFile]
//   - [IVMUCallTreeNode.PrintCallTreeToFileCumulativeOutputOptions]
//   - [IVMUCallTreeNode.PruneCount]
//   - [IVMUCallTreeNode.PruneMallocSize]
//   - [IVMUCallTreeNode.PseudoName]
//   - [IVMUCallTreeNode.PseudoNodeTopOfStackChild]
//   - [IVMUCallTreeNode.SetChildren]
//   - [IVMUCallTreeNode.SortedChildren]
//   - [IVMUCallTreeNode.SortedChildrenWithPseudoNode]
//   - [IVMUCallTreeNode.SortedChildrenWithPseudoNodeWithCompare]
//   - [IVMUCallTreeNode.StringFromCallTreeIndentIfNoBranches]
//   - [IVMUCallTreeNode.StringFromCallTreeIndentIfNoBranchesShowPseudoNodes]
//   - [IVMUCallTreeNode.StringFromCallTreeWithOptions]
//   - [IVMUCallTreeNode.SumOfChildCounts]
//   - [IVMUCallTreeNode.SymbolNameIsUnknown]
//   - [IVMUCallTreeNode.InitWithNameAddressCountNumBytes]
type IVMUCallTreeNode interface {
	objectivec.IObject

	// Topic: Methods

	_printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions(file *SFILE, output objectivec.IObject, string_ objectivec.IObject, count uint32, functions objectivec.IObject, options uint64)
	AddChild(child objectivec.IObject)
	Address() uint64
	AllChildren() objectivec.IObject
	BrowserName() objectivec.IObject
	CallTreeHasBranches() bool
	ChargeLibrariesInSetToCallerParentLibrary(set objectivec.IObject, caller objectivec.IObject, library objectivec.IObject) objectivec.IObject
	ChargeLibrariesToCallersKeepBoundaries(callers objectivec.IObject, boundaries bool) objectivec.IObject
	ChargeSystemLibrariesToCallersAndKeepBoundaries(boundaries bool) objectivec.IObject
	ChildAtIndex(index uint32) objectivec.IObject
	Compare(compare objectivec.IObject) int64
	CompareNodeNamesWithoutSizeAndCount(count objectivec.IObject) int64
	ComparePuttingMainThreadFirst(first objectivec.IObject) int64
	ComparePuttingRetainCycleNodesAtTop(top objectivec.IObject) int64
	CompareSizeAndCount(count objectivec.IObject) int64
	Count() uint32
	CountFunctionOccurrencesInTree(tree objectivec.IObject)
	FilterOutSymbols(symbols objectivec.IObject) objectivec.IObject
	FilterOutSymbolsRequired(symbols objectivec.IObject, required objectivec.IObject) objectivec.IObject
	FindOrAddChildWithNameAddress(name objectivec.IObject, address uint64) objectivec.IObject
	FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode(name objectivec.IObject, address uint64, type_ int32, node bool) objectivec.IObject
	FullOutputWithThreshold(threshold uint32) objectivec.IObject
	FullOutputWithThresholdShowPseudoNodes(threshold uint32, nodes bool) objectivec.IObject
	GetBrowserName(name objectivec.IObject)
	InvertedNode() objectivec.IObject
	IsMallocBlockContentNode() bool
	IsPseudo() bool
	LargestTopOfStackPath() objectivec.IObject
	Name() objectivec.IObject
	NameWithStringsForSymbolLibraryLoadAddressOffsetAddressSuffix(symbol objectivec.IObject, library objectivec.IObject, address objectivec.IObject, offset objectivec.IObject, address2 objectivec.IObject, suffix objectivec.IObject) objectivec.IObject
	NameWithoutOffset() objectivec.IObject
	NumBytes() uint64
	NumChildren() uint32
	Parent() objectivec.IObject
	ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix(symbol *objc.ID, library *objc.ID, address *uint64, offset *uint64, address2 *uint64, suffix *objc.ID)
	PrintCallTree()
	PrintCallTreeToFile(file *SFILE)
	PrintCallTreeToFileCumulativeOutputOptions(file *SFILE, output objectivec.IObject, options uint64)
	PruneCount(count uint32) objectivec.IObject
	PruneMallocSize(size uint64) objectivec.IObject
	PseudoName() objectivec.IObject
	PseudoNodeTopOfStackChild() objectivec.IObject
	SetChildren(children objectivec.IObject)
	SortedChildren() objectivec.IObject
	SortedChildrenWithPseudoNode() objectivec.IObject
	SortedChildrenWithPseudoNodeWithCompare(node objectivec.IObject, compare objc.SEL) objectivec.IObject
	StringFromCallTreeIndentIfNoBranches(branches bool) objectivec.IObject
	StringFromCallTreeIndentIfNoBranchesShowPseudoNodes(branches bool, nodes bool) objectivec.IObject
	StringFromCallTreeWithOptions(options uint64) objectivec.IObject
	SumOfChildCounts() uint32
	SymbolNameIsUnknown() bool
	InitWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) VMUCallTreeNode
}

// Init initializes the instance.
func (v VMUCallTreeNode) Init() VMUCallTreeNode {
	rv := objc.SendIfResponds[VMUCallTreeNode](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUCallTreeNode) Autorelease() VMUCallTreeNode {
	rv := objc.SendIfResponds[VMUCallTreeNode](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUCallTreeNode creates a new VMUCallTreeNode instance.
func NewVMUCallTreeNode() VMUCallTreeNode {
	class := getVMUCallTreeNodeClass()
	rv := objc.SendIfResponds[VMUCallTreeNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUCallTreeNodeWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) VMUCallTreeNode {
	instance := getVMUCallTreeNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:address:count:numBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreeNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return VMUCallTreeNodeFromID(rv)
}

func (v VMUCallTreeNode) _printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions(file *SFILE, output objectivec.IObject, string_ objectivec.IObject, count uint32, functions objectivec.IObject, options uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:"), unsafe.Pointer(file), output, string_, count, functions, options)
}

// PrintCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions is an exported wrapper for the private method _printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions.
func (v VMUCallTreeNode) PrintCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions(file *SFILE, output objectivec.IObject, string_ objectivec.IObject, count uint32, functions objectivec.IObject, options uint64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:"}
		return err
	}
	v._printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions(file, output, string_, count, functions, options)
	return nil
}

// CanPrintCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions reports whether the receiver responds to the private selector _printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:.
func (v VMUCallTreeNode) CanPrintCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:"))
}
func (v VMUCallTreeNode) AddChild(child objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addChild:"), child)
}
func (v VMUCallTreeNode) Address() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("address"))
	return rv
}
func (v VMUCallTreeNode) AllChildren() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("allChildren"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) BrowserName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("browserName"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) CallTreeHasBranches() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("callTreeHasBranches"))
	return rv
}
func (v VMUCallTreeNode) ChargeLibrariesInSetToCallerParentLibrary(set objectivec.IObject, caller objectivec.IObject, library objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("chargeLibrariesInSet:toCaller:parentLibrary:"), set, caller, library)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) ChargeLibrariesToCallersKeepBoundaries(callers objectivec.IObject, boundaries bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("chargeLibrariesToCallers:keepBoundaries:"), callers, boundaries)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) ChargeSystemLibrariesToCallersAndKeepBoundaries(boundaries bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("chargeSystemLibrariesToCallersAndKeepBoundaries:"), boundaries)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) ChildAtIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("childAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) Compare(compare objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("compare:"), compare)
	return rv
}
func (v VMUCallTreeNode) CompareNodeNamesWithoutSizeAndCount(count objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("compareNodeNamesWithoutSizeAndCount:"), count)
	return rv
}
func (v VMUCallTreeNode) ComparePuttingMainThreadFirst(first objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("comparePuttingMainThreadFirst:"), first)
	return rv
}
func (v VMUCallTreeNode) ComparePuttingRetainCycleNodesAtTop(top objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("comparePuttingRetainCycleNodesAtTop:"), top)
	return rv
}
func (v VMUCallTreeNode) CompareSizeAndCount(count objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("compareSizeAndCount:"), count)
	return rv
}
func (v VMUCallTreeNode) Count() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("count"))
	return rv
}
func (v VMUCallTreeNode) CountFunctionOccurrencesInTree(tree objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("countFunctionOccurrencesInTree:"), tree)
}
func (v VMUCallTreeNode) FilterOutSymbols(symbols objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("filterOutSymbols:"), symbols)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) FilterOutSymbolsRequired(symbols objectivec.IObject, required objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("filterOutSymbols:required:"), symbols, required)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) FindOrAddChildWithNameAddress(name objectivec.IObject, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("findOrAddChildWithName:address:"), name, address)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode(name objectivec.IObject, address uint64, type_ int32, node bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("findOrAddChildWithName:address:nodeSearchType:isLeafNode:"), name, address, type_, node)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) FullOutputWithThreshold(threshold uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("fullOutputWithThreshold:"), threshold)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) FullOutputWithThresholdShowPseudoNodes(threshold uint32, nodes bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("fullOutputWithThreshold:showPseudoNodes:"), threshold, nodes)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) GetBrowserName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("getBrowserName:"), name)
}
func (v VMUCallTreeNode) InvertedNode() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("invertedNode"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) IsMallocBlockContentNode() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isMallocBlockContentNode"))
	return rv
}
func (v VMUCallTreeNode) IsPseudo() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isPseudo"))
	return rv
}
func (v VMUCallTreeNode) LargestTopOfStackPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("largestTopOfStackPath"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) NameWithStringsForSymbolLibraryLoadAddressOffsetAddressSuffix(symbol objectivec.IObject, library objectivec.IObject, address objectivec.IObject, offset objectivec.IObject, address2 objectivec.IObject, suffix objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nameWithStringsForSymbol:library:loadAddress:offset:address:suffix:"), symbol, library, address, offset, address2, suffix)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) NameWithoutOffset() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nameWithoutOffset"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) NumBytes() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("numBytes"))
	return rv
}
func (v VMUCallTreeNode) NumChildren() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("numChildren"))
	return rv
}
func (v VMUCallTreeNode) Parent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parent"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix(symbol *objc.ID, library *objc.ID, address *uint64, offset *uint64, address2 *uint64, suffix *objc.ID) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("parseNameIntoSymbol:library:loadAddress:offset:address:suffix:"), unsafe.Pointer(symbol), unsafe.Pointer(library), unsafe.Pointer(address), unsafe.Pointer(offset), unsafe.Pointer(address2), unsafe.Pointer(suffix))
}
func (v VMUCallTreeNode) PrintCallTree() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printCallTree"))
}
func (v VMUCallTreeNode) PrintCallTreeToFile(file *SFILE) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printCallTreeToFile:"), unsafe.Pointer(file))
}
func (v VMUCallTreeNode) PrintCallTreeToFileCumulativeOutputOptions(file *SFILE, output objectivec.IObject, options uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printCallTreeToFile:cumulativeOutput:options:"), unsafe.Pointer(file), output, options)
}
func (v VMUCallTreeNode) PruneCount(count uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("pruneCount:"), count)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) PruneMallocSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("pruneMallocSize:"), size)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) PseudoName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("pseudoName"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) PseudoNodeTopOfStackChild() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("pseudoNodeTopOfStackChild"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) SetChildren(children objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setChildren:"), children)
}
func (v VMUCallTreeNode) SortedChildren() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sortedChildren"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) SortedChildrenWithPseudoNode() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sortedChildrenWithPseudoNode"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) SortedChildrenWithPseudoNodeWithCompare(node objectivec.IObject, compare objc.SEL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sortedChildrenWithPseudoNode:withCompare:"), node, compare)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) StringFromCallTreeIndentIfNoBranches(branches bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stringFromCallTreeIndentIfNoBranches:"), branches)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) StringFromCallTreeIndentIfNoBranchesShowPseudoNodes(branches bool, nodes bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stringFromCallTreeIndentIfNoBranches:showPseudoNodes:"), branches, nodes)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) StringFromCallTreeWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stringFromCallTreeWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) SumOfChildCounts() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("sumOfChildCounts"))
	return rv
}
func (v VMUCallTreeNode) SymbolNameIsUnknown() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("symbolNameIsUnknown"))
	return rv
}
func (v VMUCallTreeNode) InitWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) VMUCallTreeNode {
	rv := objc.SendIfResponds[VMUCallTreeNode](v.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return rv
}

func (_VMUCallTreeNodeClass VMUCallTreeNodeClass) MakeFakeRootForNode(node objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUCallTreeNodeClass.class), objc.Sel("makeFakeRootForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (_VMUCallTreeNodeClass VMUCallTreeNodeClass) NodeWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUCallTreeNodeClass.class), objc.Sel("nodeWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return objectivec.Object{ID: rv}
}
func (_VMUCallTreeNodeClass VMUCallTreeNodeClass) RootForSamplesSymbolicator(samples objectivec.IObject, symbolicator CSTypeRef) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUCallTreeNodeClass.class), objc.Sel("rootForSamples:symbolicator:"), samples, symbolicator)
	return objectivec.Object{ID: rv}
}
func (_VMUCallTreeNodeClass VMUCallTreeNodeClass) RootForSamplesSymbolicatorSamplerOptions(samples objectivec.IObject, symbolicator CSTypeRef, sampler objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUCallTreeNodeClass.class), objc.Sel("rootForSamples:symbolicator:sampler:options:"), samples, symbolicator, sampler, options)
	return objectivec.Object{ID: rv}
}
