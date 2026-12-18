// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUCallTreeNode] class.
var (
	_DvtVMUCallTreeNodeClass     DvtVMUCallTreeNodeClass
	_DvtVMUCallTreeNodeClassOnce sync.Once
)

func getDvtVMUCallTreeNodeClass() DvtVMUCallTreeNodeClass {
	_DvtVMUCallTreeNodeClassOnce.Do(func() {
		_DvtVMUCallTreeNodeClass = DvtVMUCallTreeNodeClass{class: objc.GetClass("DVT_VMUCallTreeNode")}
	})
	return _DvtVMUCallTreeNodeClass
}

// GetDvtVMUCallTreeNodeClass returns the class object for DVT_VMUCallTreeNode.
func GetDvtVMUCallTreeNodeClass() DvtVMUCallTreeNodeClass {
	return getDvtVMUCallTreeNodeClass()
}

type DvtVMUCallTreeNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUCallTreeNodeClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUCallTreeNodeClass) Alloc() DvtVMUCallTreeNode {
	rv := objc.SendIfResponds[DvtVMUCallTreeNode](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUCallTreeNode._printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions]
//   - [DvtVMUCallTreeNode.AddChild]
//   - [DvtVMUCallTreeNode.Address]
//   - [DvtVMUCallTreeNode.AllChildren]
//   - [DvtVMUCallTreeNode.BrowserName]
//   - [DvtVMUCallTreeNode.CallTreeHasBranches]
//   - [DvtVMUCallTreeNode.ChargeLibrariesInSetToCallerParentLibrary]
//   - [DvtVMUCallTreeNode.ChargeLibrariesToCallersKeepBoundaries]
//   - [DvtVMUCallTreeNode.ChargeSystemLibrariesToCallersAndKeepBoundaries]
//   - [DvtVMUCallTreeNode.ChildAtIndex]
//   - [DvtVMUCallTreeNode.Compare]
//   - [DvtVMUCallTreeNode.CompareNodeNamesWithoutSizeAndCount]
//   - [DvtVMUCallTreeNode.ComparePuttingMainThreadFirst]
//   - [DvtVMUCallTreeNode.ComparePuttingRetainCycleNodesAtTop]
//   - [DvtVMUCallTreeNode.CompareSizeAndCount]
//   - [DvtVMUCallTreeNode.Count]
//   - [DvtVMUCallTreeNode.CountFunctionOccurrencesInTree]
//   - [DvtVMUCallTreeNode.FilterOutSymbols]
//   - [DvtVMUCallTreeNode.FilterOutSymbolsRequired]
//   - [DvtVMUCallTreeNode.FindOrAddChildWithNameAddress]
//   - [DvtVMUCallTreeNode.FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode]
//   - [DvtVMUCallTreeNode.FullOutputWithThreshold]
//   - [DvtVMUCallTreeNode.FullOutputWithThresholdShowPseudoNodes]
//   - [DvtVMUCallTreeNode.GetBrowserName]
//   - [DvtVMUCallTreeNode.InvertedNode]
//   - [DvtVMUCallTreeNode.IsMallocBlockContentNode]
//   - [DvtVMUCallTreeNode.IsPseudo]
//   - [DvtVMUCallTreeNode.LargestTopOfStackPath]
//   - [DvtVMUCallTreeNode.Name]
//   - [DvtVMUCallTreeNode.NameWithStringsForSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [DvtVMUCallTreeNode.NameWithoutOffset]
//   - [DvtVMUCallTreeNode.NumBytes]
//   - [DvtVMUCallTreeNode.NumChildren]
//   - [DvtVMUCallTreeNode.Parent]
//   - [DvtVMUCallTreeNode.ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [DvtVMUCallTreeNode.PrintCallTree]
//   - [DvtVMUCallTreeNode.PrintCallTreeToFile]
//   - [DvtVMUCallTreeNode.PrintCallTreeToFileCumulativeOutputOptions]
//   - [DvtVMUCallTreeNode.PruneCount]
//   - [DvtVMUCallTreeNode.PruneMallocSize]
//   - [DvtVMUCallTreeNode.PseudoName]
//   - [DvtVMUCallTreeNode.PseudoNodeTopOfStackChild]
//   - [DvtVMUCallTreeNode.SetChildren]
//   - [DvtVMUCallTreeNode.SortedChildren]
//   - [DvtVMUCallTreeNode.SortedChildrenWithPseudoNode]
//   - [DvtVMUCallTreeNode.SortedChildrenWithPseudoNodeWithCompare]
//   - [DvtVMUCallTreeNode.StringFromCallTreeIndentIfNoBranches]
//   - [DvtVMUCallTreeNode.StringFromCallTreeIndentIfNoBranchesShowPseudoNodes]
//   - [DvtVMUCallTreeNode.StringFromCallTreeWithOptions]
//   - [DvtVMUCallTreeNode.SumOfChildCounts]
//   - [DvtVMUCallTreeNode.SymbolNameIsUnknown]
//   - [DvtVMUCallTreeNode.InitWithNameAddressCountNumBytes]
type DvtVMUCallTreeNode struct {
	objectivec.Object
}

// DvtVMUCallTreeNodeFromID constructs a [DvtVMUCallTreeNode] from an objc.ID.
func DvtVMUCallTreeNodeFromID(id objc.ID) DvtVMUCallTreeNode {
	return DvtVMUCallTreeNode{objectivec.Object{ID: id}}
}

// DVT_VMUCallTreeNodeFromID is an alias for [DvtVMUCallTreeNodeFromID] for cross-framework compatibility.
func DVT_VMUCallTreeNodeFromID(id objc.ID) DvtVMUCallTreeNode { return DvtVMUCallTreeNodeFromID(id) }

// Ensure DvtVMUCallTreeNode implements IDvtVMUCallTreeNode.
var _ IDvtVMUCallTreeNode = DvtVMUCallTreeNode{}

// An interface definition for the [DvtVMUCallTreeNode] class.
//
// # Methods
//
//   - [IDvtVMUCallTreeNode._printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions]
//   - [IDvtVMUCallTreeNode.AddChild]
//   - [IDvtVMUCallTreeNode.Address]
//   - [IDvtVMUCallTreeNode.AllChildren]
//   - [IDvtVMUCallTreeNode.BrowserName]
//   - [IDvtVMUCallTreeNode.CallTreeHasBranches]
//   - [IDvtVMUCallTreeNode.ChargeLibrariesInSetToCallerParentLibrary]
//   - [IDvtVMUCallTreeNode.ChargeLibrariesToCallersKeepBoundaries]
//   - [IDvtVMUCallTreeNode.ChargeSystemLibrariesToCallersAndKeepBoundaries]
//   - [IDvtVMUCallTreeNode.ChildAtIndex]
//   - [IDvtVMUCallTreeNode.Compare]
//   - [IDvtVMUCallTreeNode.CompareNodeNamesWithoutSizeAndCount]
//   - [IDvtVMUCallTreeNode.ComparePuttingMainThreadFirst]
//   - [IDvtVMUCallTreeNode.ComparePuttingRetainCycleNodesAtTop]
//   - [IDvtVMUCallTreeNode.CompareSizeAndCount]
//   - [IDvtVMUCallTreeNode.Count]
//   - [IDvtVMUCallTreeNode.CountFunctionOccurrencesInTree]
//   - [IDvtVMUCallTreeNode.FilterOutSymbols]
//   - [IDvtVMUCallTreeNode.FilterOutSymbolsRequired]
//   - [IDvtVMUCallTreeNode.FindOrAddChildWithNameAddress]
//   - [IDvtVMUCallTreeNode.FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode]
//   - [IDvtVMUCallTreeNode.FullOutputWithThreshold]
//   - [IDvtVMUCallTreeNode.FullOutputWithThresholdShowPseudoNodes]
//   - [IDvtVMUCallTreeNode.GetBrowserName]
//   - [IDvtVMUCallTreeNode.InvertedNode]
//   - [IDvtVMUCallTreeNode.IsMallocBlockContentNode]
//   - [IDvtVMUCallTreeNode.IsPseudo]
//   - [IDvtVMUCallTreeNode.LargestTopOfStackPath]
//   - [IDvtVMUCallTreeNode.Name]
//   - [IDvtVMUCallTreeNode.NameWithStringsForSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [IDvtVMUCallTreeNode.NameWithoutOffset]
//   - [IDvtVMUCallTreeNode.NumBytes]
//   - [IDvtVMUCallTreeNode.NumChildren]
//   - [IDvtVMUCallTreeNode.Parent]
//   - [IDvtVMUCallTreeNode.ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix]
//   - [IDvtVMUCallTreeNode.PrintCallTree]
//   - [IDvtVMUCallTreeNode.PrintCallTreeToFile]
//   - [IDvtVMUCallTreeNode.PrintCallTreeToFileCumulativeOutputOptions]
//   - [IDvtVMUCallTreeNode.PruneCount]
//   - [IDvtVMUCallTreeNode.PruneMallocSize]
//   - [IDvtVMUCallTreeNode.PseudoName]
//   - [IDvtVMUCallTreeNode.PseudoNodeTopOfStackChild]
//   - [IDvtVMUCallTreeNode.SetChildren]
//   - [IDvtVMUCallTreeNode.SortedChildren]
//   - [IDvtVMUCallTreeNode.SortedChildrenWithPseudoNode]
//   - [IDvtVMUCallTreeNode.SortedChildrenWithPseudoNodeWithCompare]
//   - [IDvtVMUCallTreeNode.StringFromCallTreeIndentIfNoBranches]
//   - [IDvtVMUCallTreeNode.StringFromCallTreeIndentIfNoBranchesShowPseudoNodes]
//   - [IDvtVMUCallTreeNode.StringFromCallTreeWithOptions]
//   - [IDvtVMUCallTreeNode.SumOfChildCounts]
//   - [IDvtVMUCallTreeNode.SymbolNameIsUnknown]
//   - [IDvtVMUCallTreeNode.InitWithNameAddressCountNumBytes]
type IDvtVMUCallTreeNode interface {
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
	InitWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) DvtVMUCallTreeNode
}

// Init initializes the instance.
func (d DvtVMUCallTreeNode) Init() DvtVMUCallTreeNode {
	rv := objc.SendIfResponds[DvtVMUCallTreeNode](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUCallTreeNode) Autorelease() DvtVMUCallTreeNode {
	rv := objc.SendIfResponds[DvtVMUCallTreeNode](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUCallTreeNode creates a new DvtVMUCallTreeNode instance.
func NewDvtVMUCallTreeNode() DvtVMUCallTreeNode {
	class := getDvtVMUCallTreeNodeClass()
	rv := objc.SendIfResponds[DvtVMUCallTreeNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUCallTreeNodeWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) DvtVMUCallTreeNode {
	instance := getDvtVMUCallTreeNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:address:count:numBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreeNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return DvtVMUCallTreeNodeFromID(rv)
}

func (d DvtVMUCallTreeNode) _printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions(file *SFILE, output objectivec.IObject, string_ objectivec.IObject, count uint32, functions objectivec.IObject, options uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:"), unsafe.Pointer(file), output, string_, count, functions, options)
}

// PrintCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions is an exported wrapper for the private method _printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions.
func (d DvtVMUCallTreeNode) PrintCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions(file *SFILE, output objectivec.IObject, string_ objectivec.IObject, count uint32, functions objectivec.IObject, options uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:"}
		return err
	}
	d._printCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions(file, output, string_, count, functions, options)
	return nil
}

// CanPrintCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions reports whether the receiver responds to the private selector _printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:.
func (d DvtVMUCallTreeNode) CanPrintCallTreeToFileCumulativeOutputIndentStringBranchPointCountTopFunctionsOptions() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_printCallTreeToFile:cumulativeOutput:indentString:branchPointCount:topFunctions:options:"))
}
func (d DvtVMUCallTreeNode) AddChild(child objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addChild:"), child)
}
func (d DvtVMUCallTreeNode) Address() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("address"))
	return rv
}
func (d DvtVMUCallTreeNode) AllChildren() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allChildren"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) BrowserName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("browserName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) CallTreeHasBranches() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("callTreeHasBranches"))
	return rv
}
func (d DvtVMUCallTreeNode) ChargeLibrariesInSetToCallerParentLibrary(set objectivec.IObject, caller objectivec.IObject, library objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("chargeLibrariesInSet:toCaller:parentLibrary:"), set, caller, library)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) ChargeLibrariesToCallersKeepBoundaries(callers objectivec.IObject, boundaries bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("chargeLibrariesToCallers:keepBoundaries:"), callers, boundaries)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) ChargeSystemLibrariesToCallersAndKeepBoundaries(boundaries bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("chargeSystemLibrariesToCallersAndKeepBoundaries:"), boundaries)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) ChildAtIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("childAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) Compare(compare objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("compare:"), compare)
	return rv
}
func (d DvtVMUCallTreeNode) CompareNodeNamesWithoutSizeAndCount(count objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("compareNodeNamesWithoutSizeAndCount:"), count)
	return rv
}
func (d DvtVMUCallTreeNode) ComparePuttingMainThreadFirst(first objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("comparePuttingMainThreadFirst:"), first)
	return rv
}
func (d DvtVMUCallTreeNode) ComparePuttingRetainCycleNodesAtTop(top objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("comparePuttingRetainCycleNodesAtTop:"), top)
	return rv
}
func (d DvtVMUCallTreeNode) CompareSizeAndCount(count objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("compareSizeAndCount:"), count)
	return rv
}
func (d DvtVMUCallTreeNode) Count() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("count"))
	return rv
}
func (d DvtVMUCallTreeNode) CountFunctionOccurrencesInTree(tree objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("countFunctionOccurrencesInTree:"), tree)
}
func (d DvtVMUCallTreeNode) FilterOutSymbols(symbols objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("filterOutSymbols:"), symbols)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) FilterOutSymbolsRequired(symbols objectivec.IObject, required objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("filterOutSymbols:required:"), symbols, required)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) FindOrAddChildWithNameAddress(name objectivec.IObject, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("findOrAddChildWithName:address:"), name, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) FindOrAddChildWithNameAddressNodeSearchTypeIsLeafNode(name objectivec.IObject, address uint64, type_ int32, node bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("findOrAddChildWithName:address:nodeSearchType:isLeafNode:"), name, address, type_, node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) FullOutputWithThreshold(threshold uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fullOutputWithThreshold:"), threshold)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) FullOutputWithThresholdShowPseudoNodes(threshold uint32, nodes bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fullOutputWithThreshold:showPseudoNodes:"), threshold, nodes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) GetBrowserName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("getBrowserName:"), name)
}
func (d DvtVMUCallTreeNode) InvertedNode() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("invertedNode"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) IsMallocBlockContentNode() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMallocBlockContentNode"))
	return rv
}
func (d DvtVMUCallTreeNode) IsPseudo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isPseudo"))
	return rv
}
func (d DvtVMUCallTreeNode) LargestTopOfStackPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("largestTopOfStackPath"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) NameWithStringsForSymbolLibraryLoadAddressOffsetAddressSuffix(symbol objectivec.IObject, library objectivec.IObject, address objectivec.IObject, offset objectivec.IObject, address2 objectivec.IObject, suffix objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nameWithStringsForSymbol:library:loadAddress:offset:address:suffix:"), symbol, library, address, offset, address2, suffix)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) NameWithoutOffset() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nameWithoutOffset"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) NumBytes() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("numBytes"))
	return rv
}
func (d DvtVMUCallTreeNode) NumChildren() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("numChildren"))
	return rv
}
func (d DvtVMUCallTreeNode) Parent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parent"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) ParseNameIntoSymbolLibraryLoadAddressOffsetAddressSuffix(symbol *objc.ID, library *objc.ID, address *uint64, offset *uint64, address2 *uint64, suffix *objc.ID) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("parseNameIntoSymbol:library:loadAddress:offset:address:suffix:"), unsafe.Pointer(symbol), unsafe.Pointer(library), unsafe.Pointer(address), unsafe.Pointer(offset), unsafe.Pointer(address2), unsafe.Pointer(suffix))
}
func (d DvtVMUCallTreeNode) PrintCallTree() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printCallTree"))
}
func (d DvtVMUCallTreeNode) PrintCallTreeToFile(file *SFILE) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printCallTreeToFile:"), unsafe.Pointer(file))
}
func (d DvtVMUCallTreeNode) PrintCallTreeToFileCumulativeOutputOptions(file *SFILE, output objectivec.IObject, options uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printCallTreeToFile:cumulativeOutput:options:"), unsafe.Pointer(file), output, options)
}
func (d DvtVMUCallTreeNode) PruneCount(count uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pruneCount:"), count)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) PruneMallocSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pruneMallocSize:"), size)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) PseudoName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pseudoName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) PseudoNodeTopOfStackChild() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pseudoNodeTopOfStackChild"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) SetChildren(children objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setChildren:"), children)
}
func (d DvtVMUCallTreeNode) SortedChildren() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sortedChildren"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) SortedChildrenWithPseudoNode() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sortedChildrenWithPseudoNode"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) SortedChildrenWithPseudoNodeWithCompare(node objectivec.IObject, compare objc.SEL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sortedChildrenWithPseudoNode:withCompare:"), node, compare)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) StringFromCallTreeIndentIfNoBranches(branches bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stringFromCallTreeIndentIfNoBranches:"), branches)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) StringFromCallTreeIndentIfNoBranchesShowPseudoNodes(branches bool, nodes bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stringFromCallTreeIndentIfNoBranches:showPseudoNodes:"), branches, nodes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) StringFromCallTreeWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stringFromCallTreeWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeNode) SumOfChildCounts() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sumOfChildCounts"))
	return rv
}
func (d DvtVMUCallTreeNode) SymbolNameIsUnknown() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("symbolNameIsUnknown"))
	return rv
}
func (d DvtVMUCallTreeNode) InitWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) DvtVMUCallTreeNode {
	rv := objc.SendIfResponds[DvtVMUCallTreeNode](d.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return rv
}

func (_DvtVMUCallTreeNodeClass DvtVMUCallTreeNodeClass) MakeFakeRootForNode(node objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUCallTreeNodeClass.class), objc.Sel("makeFakeRootForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUCallTreeNodeClass DvtVMUCallTreeNodeClass) NodeWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUCallTreeNodeClass.class), objc.Sel("nodeWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUCallTreeNodeClass DvtVMUCallTreeNodeClass) RootForSamplesSymbolicator(samples objectivec.IObject, symbolicator CSTypeRef) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUCallTreeNodeClass.class), objc.Sel("rootForSamples:symbolicator:"), samples, symbolicator)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUCallTreeNodeClass DvtVMUCallTreeNodeClass) RootForSamplesSymbolicatorSamplerOptions(samples objectivec.IObject, symbolicator CSTypeRef, sampler objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUCallTreeNodeClass.class), objc.Sel("rootForSamples:symbolicator:sampler:options:"), samples, symbolicator, sampler, options)
	return objectivec.Object{ID: rv}
}
