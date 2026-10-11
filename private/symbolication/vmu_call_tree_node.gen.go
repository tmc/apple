// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/kernel"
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
//   - [VMUCallTreeNode.Address]
//   - [VMUCallTreeNode.Parent]
//   - [VMUCallTreeNode.Name]
//   - [VMUCallTreeNode.Compare]
//   - [VMUCallTreeNode.Count]
//   - [VMUCallTreeNode.Dealloc]
//   - [VMUCallTreeNode.AddChild]
//   - [VMUCallTreeNode.ChildAtIndex]
//   - [VMUCallTreeNode.SetChildren]
//   - [VMUCallTreeNode.BrowserName]
//   - [VMUCallTreeNode.CountFunctionOccurrencesInTree]
//   - [VMUCallTreeNode.FindOrAddChildWithNameAddress]
//   - [VMUCallTreeNode.GetBrowserName]
//   - [VMUCallTreeNode._printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions]
//   - [VMUCallTreeNode.AllChildren]
//   - [VMUCallTreeNode.CallTreeHasBranches]
//   - [VMUCallTreeNode.ChargeLibrariesInSetToCallerParentLibrary]
//   - [VMUCallTreeNode.ChargeLibrariesToCallersKeepBoundaries]
//   - [VMUCallTreeNode.ChargeSystemLibrariesToCallersAndKeepBoundaries]
//   - [VMUCallTreeNode.ComparePuttingMainThreadFirst]
//   - [VMUCallTreeNode.ComparePuttingRetainCycleNodesAtTop]
//   - [VMUCallTreeNode.CompareSizeAndCount]
//   - [VMUCallTreeNode.FilterOutSymbols]
//   - [VMUCallTreeNode.FilterOutSymbolsRequired]
//   - [VMUCallTreeNode.FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode]
//   - [VMUCallTreeNode.FullOutputWithThreshold]
//   - [VMUCallTreeNode.FullOutputWithThresholdShowPseudoNodes]
//   - [VMUCallTreeNode.InvertedNode]
//   - [VMUCallTreeNode.IsMallocBlockContentNode]
//   - [VMUCallTreeNode.IsPseudo]
//   - [VMUCallTreeNode.LargestTopOfStackPath]
//   - [VMUCallTreeNode.NameWithStringsForSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [VMUCallTreeNode.NameWithoutOffset]
//   - [VMUCallTreeNode.NumBytes]
//   - [VMUCallTreeNode.NumChildren]
//   - [VMUCallTreeNode.ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [VMUCallTreeNode.PrintCallTree]
//   - [VMUCallTreeNode.PrintCallTreeToFile]
//   - [VMUCallTreeNode.PrintCallTreeToFileCumulativeOutputOptions]
//   - [VMUCallTreeNode.PruneCount]
//   - [VMUCallTreeNode.PruneMallocSize]
//   - [VMUCallTreeNode.PseudoName]
//   - [VMUCallTreeNode.PseudoNodeTopOfStackChild]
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
//   - [IVMUCallTreeNode.Address]
//   - [IVMUCallTreeNode.Parent]
//   - [IVMUCallTreeNode.Name]
//   - [IVMUCallTreeNode.Compare]
//   - [IVMUCallTreeNode.Count]
//   - [IVMUCallTreeNode.Dealloc]
//   - [IVMUCallTreeNode.AddChild]
//   - [IVMUCallTreeNode.ChildAtIndex]
//   - [IVMUCallTreeNode.SetChildren]
//   - [IVMUCallTreeNode.BrowserName]
//   - [IVMUCallTreeNode.CountFunctionOccurrencesInTree]
//   - [IVMUCallTreeNode.FindOrAddChildWithNameAddress]
//   - [IVMUCallTreeNode.GetBrowserName]
//   - [IVMUCallTreeNode._printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions]
//   - [IVMUCallTreeNode.AllChildren]
//   - [IVMUCallTreeNode.CallTreeHasBranches]
//   - [IVMUCallTreeNode.ChargeLibrariesInSetToCallerParentLibrary]
//   - [IVMUCallTreeNode.ChargeLibrariesToCallersKeepBoundaries]
//   - [IVMUCallTreeNode.ChargeSystemLibrariesToCallersAndKeepBoundaries]
//   - [IVMUCallTreeNode.ComparePuttingMainThreadFirst]
//   - [IVMUCallTreeNode.ComparePuttingRetainCycleNodesAtTop]
//   - [IVMUCallTreeNode.CompareSizeAndCount]
//   - [IVMUCallTreeNode.FilterOutSymbols]
//   - [IVMUCallTreeNode.FilterOutSymbolsRequired]
//   - [IVMUCallTreeNode.FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode]
//   - [IVMUCallTreeNode.FullOutputWithThreshold]
//   - [IVMUCallTreeNode.FullOutputWithThresholdShowPseudoNodes]
//   - [IVMUCallTreeNode.InvertedNode]
//   - [IVMUCallTreeNode.IsMallocBlockContentNode]
//   - [IVMUCallTreeNode.IsPseudo]
//   - [IVMUCallTreeNode.LargestTopOfStackPath]
//   - [IVMUCallTreeNode.NameWithStringsForSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [IVMUCallTreeNode.NameWithoutOffset]
//   - [IVMUCallTreeNode.NumBytes]
//   - [IVMUCallTreeNode.NumChildren]
//   - [IVMUCallTreeNode.ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [IVMUCallTreeNode.PrintCallTree]
//   - [IVMUCallTreeNode.PrintCallTreeToFile]
//   - [IVMUCallTreeNode.PrintCallTreeToFileCumulativeOutputOptions]
//   - [IVMUCallTreeNode.PruneCount]
//   - [IVMUCallTreeNode.PruneMallocSize]
//   - [IVMUCallTreeNode.PseudoName]
//   - [IVMUCallTreeNode.PseudoNodeTopOfStackChild]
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

	Address() uint64
	Parent() objectivec.IObject
	Name() objectivec.IObject
	Compare(compare objectivec.IObject) int64
	Count() uint32
	Dealloc()
	AddChild(child objectivec.IObject)
	ChildAtIndex(index uint32) objectivec.IObject
	SetChildren(children objectivec.IObject)
	BrowserName() objectivec.IObject
	CountFunctionOccurrencesInTree(tree objectivec.IObject)
	FindOrAddChildWithNameAddress(name objectivec.IObject, address uint64) objectivec.IObject
	GetBrowserName(name objectivec.IObject)
	_printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions(file *kernel.ID, output objectivec.IObject, string_ objectivec.IObject, count uint32, functions objectivec.IObject, options uint64)
	AllChildren() objectivec.IObject
	CallTreeHasBranches() bool
	ChargeLibrariesInSetToCallerParentLibrary(set objectivec.IObject, caller objectivec.IObject, library objectivec.IObject) objectivec.IObject
	ChargeLibrariesToCallersKeepBoundaries(callers objectivec.IObject, boundaries bool) objectivec.IObject
	ChargeSystemLibrariesToCallersAndKeepBoundaries(boundaries bool) objectivec.IObject
	ComparePuttingMainThreadFirst(first objectivec.IObject) int64
	ComparePuttingRetainCycleNodesAtTop(top objectivec.IObject) int64
	CompareSizeAndCount(count objectivec.IObject) int64
	FilterOutSymbols(symbols objectivec.IObject) objectivec.IObject
	FilterOutSymbolsRequired(symbols objectivec.IObject, required objectivec.IObject) objectivec.IObject
	FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode(name objectivec.IObject, address uint64, type_ int, node bool) objectivec.IObject
	FullOutputWithThreshold(threshold uint32) objectivec.IObject
	FullOutputWithThresholdShowPseudoNodes(threshold uint32, nodes bool) objectivec.IObject
	InvertedNode() objectivec.IObject
	IsMallocBlockContentNode() bool
	IsPseudo() bool
	LargestTopOfStackPath() objectivec.IObject
	NameWithStringsForSymbolLibraryLoadAddressOffsetAddressSuffix(symbol objectivec.IObject, library objectivec.IObject, address objectivec.IObject, offset objectivec.IObject, address2 objectivec.IObject, suffix objectivec.IObject) objectivec.IObject
	NameWithoutOffset() objectivec.IObject
	NumBytes() uint64
	NumChildren() uint32
	ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix(symbol []objectivec.IObject, library []objectivec.IObject, address *uint64, offset *uint64, address2 *uint64, suffix []objectivec.IObject)
	PrintCallTree()
	PrintCallTreeToFile(file *kernel.ID)
	PrintCallTreeToFileCumulativeOutputOptions(file *kernel.ID, output objectivec.IObject, options uint64)
	PruneCount(count uint32) objectivec.IObject
	PruneMallocSize(size uint64) objectivec.IObject
	PseudoName() objectivec.IObject
	PseudoNodeTopOfStackChild() objectivec.IObject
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return VMUCallTreeNodeFromID(rv)
}

func (v VMUCallTreeNode) Address() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("address"))
	return rv
}
func (v VMUCallTreeNode) Parent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parent"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) Compare(compare objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("compare:"), compare)
	return rv
}
func (v VMUCallTreeNode) Count() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("count"))
	return rv
}
func (v VMUCallTreeNode) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUCallTreeNode) AddChild(child objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addChild:"), child)
}
func (v VMUCallTreeNode) ChildAtIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("childAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) SetChildren(children objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setChildren:"), children)
}
func (v VMUCallTreeNode) BrowserName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("browserName"))
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) CountFunctionOccurrencesInTree(tree objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("countFunctionOccurrencesInTree:"), tree)
}
func (v VMUCallTreeNode) FindOrAddChildWithNameAddress(name objectivec.IObject, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("findOrAddChildWithName:address:"), name, address)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) GetBrowserName(name objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("getBrowserName:"), name)
}
func (v VMUCallTreeNode) _printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions(file *kernel.ID, output objectivec.IObject, string_ objectivec.IObject, count uint32, functions objectivec.IObject, options uint64) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:"), unsafe.Pointer(file), output, string_, count, functions, options)
}

// PrintCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions is an exported wrapper for the private method _printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions.
func (v VMUCallTreeNode) PrintCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions(file *kernel.ID, output objectivec.IObject, string_ objectivec.IObject, count uint32, functions objectivec.IObject, options uint64) error {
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
func (v VMUCallTreeNode) AllChildren() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("allChildren"))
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
func (v VMUCallTreeNode) FilterOutSymbols(symbols objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("filterOutSymbols:"), symbols)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) FilterOutSymbolsRequired(symbols objectivec.IObject, required objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("filterOutSymbols:required:"), symbols, required)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeNode) FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode(name objectivec.IObject, address uint64, type_ int, node bool) objectivec.IObject {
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
func (v VMUCallTreeNode) ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix(symbol []objectivec.IObject, library []objectivec.IObject, address *uint64, offset *uint64, address2 *uint64, suffix []objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parseNameIntoSymbol:library:loadAddress:offset:address:suffix:"), objectivec.IObjectSliceToNSArray(symbol), objectivec.IObjectSliceToNSArray(library), unsafe.Pointer(address), unsafe.Pointer(offset), unsafe.Pointer(address2), objectivec.IObjectSliceToNSArray(suffix))
}
func (v VMUCallTreeNode) PrintCallTree() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printCallTree"))
}
func (v VMUCallTreeNode) PrintCallTreeToFile(file *kernel.ID) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printCallTreeToFile:"), unsafe.Pointer(file))
}
func (v VMUCallTreeNode) PrintCallTreeToFileCumulativeOutputOptions(file *kernel.ID, output objectivec.IObject, options uint64) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printCallTreeToFile:cumulativeOutput:options:"), unsafe.Pointer(file), output, options)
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
func (_VMUCallTreeNodeClass VMUCallTreeNodeClass) RootForSamplesSymbolicator(samples objectivec.IObject, symbolicator unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUCallTreeNodeClass.class), objc.Sel("rootForSamples:symbolicator:"), samples, symbolicator)
	return objectivec.Object{ID: rv}
}
func (_VMUCallTreeNodeClass VMUCallTreeNodeClass) RootForSamplesSymbolicatorSamplerOptions(samples objectivec.IObject, symbolicator unsafe.Pointer, sampler objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUCallTreeNodeClass.class), objc.Sel("rootForSamples:symbolicator:sampler:options:"), samples, symbolicator, sampler, options)
	return objectivec.Object{ID: rv}
}
