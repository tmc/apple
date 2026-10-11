// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDuplicatesAnalyzer] class.
var (
	_DvtVMUDuplicatesAnalyzerClass     DvtVMUDuplicatesAnalyzerClass
	_DvtVMUDuplicatesAnalyzerClassOnce sync.Once
)

func getDvtVMUDuplicatesAnalyzerClass() DvtVMUDuplicatesAnalyzerClass {
	_DvtVMUDuplicatesAnalyzerClassOnce.Do(func() {
		_DvtVMUDuplicatesAnalyzerClass = DvtVMUDuplicatesAnalyzerClass{class: objc.GetClass("DVT_VMUDuplicatesAnalyzer")}
	})
	return _DvtVMUDuplicatesAnalyzerClass
}

// GetDvtVMUDuplicatesAnalyzerClass returns the class object for DVT_VMUDuplicatesAnalyzer.
func GetDvtVMUDuplicatesAnalyzerClass() DvtVMUDuplicatesAnalyzerClass {
	return getDvtVMUDuplicatesAnalyzerClass()
}

type DvtVMUDuplicatesAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDuplicatesAnalyzerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDuplicatesAnalyzerClass) Alloc() DvtVMUDuplicatesAnalyzer {
	rv := objc.SendIfResponds[DvtVMUDuplicatesAnalyzer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDuplicatesAnalyzer._analysisSummaryWithGraphOrScanner]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock]
//   - [DvtVMUDuplicatesAnalyzer.SummaryWithGraphBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock]
//   - [DvtVMUDuplicatesAnalyzer.InvertCallTrees]
//   - [DvtVMUDuplicatesAnalyzer.SetInvertCallTrees]
//   - [DvtVMUDuplicatesAnalyzer.ShowRawClassNames]
//   - [DvtVMUDuplicatesAnalyzer.SetShowRawClassNames]
//   - [DvtVMUDuplicatesAnalyzer.StringsOnly]
//   - [DvtVMUDuplicatesAnalyzer.SetStringsOnly]
//   - [DvtVMUDuplicatesAnalyzer.MinimumLabelCount]
//   - [DvtVMUDuplicatesAnalyzer.SetMinimumLabelCount]
//   - [DvtVMUDuplicatesAnalyzer.ShowStacks]
//   - [DvtVMUDuplicatesAnalyzer.SetShowStacks]
//   - [DvtVMUDuplicatesAnalyzer.FullStacks]
//   - [DvtVMUDuplicatesAnalyzer.SetFullStacks]
//   - [DvtVMUDuplicatesAnalyzer.ShowCallTrees]
//   - [DvtVMUDuplicatesAnalyzer.SetShowCallTrees]
//   - [DvtVMUDuplicatesAnalyzer.Quiet]
//   - [DvtVMUDuplicatesAnalyzer.SetQuiet]
//   - [DvtVMUDuplicatesAnalyzer.ObjectContentLevel]
//   - [DvtVMUDuplicatesAnalyzer.SetObjectContentLevel]
type DvtVMUDuplicatesAnalyzer struct {
	DvtVMUAnalyzerBase
}

// DvtVMUDuplicatesAnalyzerFromID constructs a [DvtVMUDuplicatesAnalyzer] from an objc.ID.
func DvtVMUDuplicatesAnalyzerFromID(id objc.ID) DvtVMUDuplicatesAnalyzer {
	return DvtVMUDuplicatesAnalyzer{DvtVMUAnalyzerBase: DvtVMUAnalyzerBaseFromID(id)}
}

// DVT_VMUDuplicatesAnalyzerFromID is an alias for [DvtVMUDuplicatesAnalyzerFromID] for cross-framework compatibility.
func DVT_VMUDuplicatesAnalyzerFromID(id objc.ID) DvtVMUDuplicatesAnalyzer {
	return DvtVMUDuplicatesAnalyzerFromID(id)
}

// Ensure DvtVMUDuplicatesAnalyzer implements IDvtVMUDuplicatesAnalyzer.
var _ IDvtVMUDuplicatesAnalyzer = DvtVMUDuplicatesAnalyzer{}

// An interface definition for the [DvtVMUDuplicatesAnalyzer] class.
//
// # Methods
//
//   - [IDvtVMUDuplicatesAnalyzer._analysisSummaryWithGraphOrScanner]
//   - [IDvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock]
//   - [IDvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock]
//   - [IDvtVMUDuplicatesAnalyzer.SummaryWithGraphBlock]
//   - [IDvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock]
//   - [IDvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock]
//   - [IDvtVMUDuplicatesAnalyzer.InvertCallTrees]
//   - [IDvtVMUDuplicatesAnalyzer.SetInvertCallTrees]
//   - [IDvtVMUDuplicatesAnalyzer.ShowRawClassNames]
//   - [IDvtVMUDuplicatesAnalyzer.SetShowRawClassNames]
//   - [IDvtVMUDuplicatesAnalyzer.StringsOnly]
//   - [IDvtVMUDuplicatesAnalyzer.SetStringsOnly]
//   - [IDvtVMUDuplicatesAnalyzer.MinimumLabelCount]
//   - [IDvtVMUDuplicatesAnalyzer.SetMinimumLabelCount]
//   - [IDvtVMUDuplicatesAnalyzer.ShowStacks]
//   - [IDvtVMUDuplicatesAnalyzer.SetShowStacks]
//   - [IDvtVMUDuplicatesAnalyzer.FullStacks]
//   - [IDvtVMUDuplicatesAnalyzer.SetFullStacks]
//   - [IDvtVMUDuplicatesAnalyzer.ShowCallTrees]
//   - [IDvtVMUDuplicatesAnalyzer.SetShowCallTrees]
//   - [IDvtVMUDuplicatesAnalyzer.Quiet]
//   - [IDvtVMUDuplicatesAnalyzer.SetQuiet]
//   - [IDvtVMUDuplicatesAnalyzer.ObjectContentLevel]
//   - [IDvtVMUDuplicatesAnalyzer.SetObjectContentLevel]
type IDvtVMUDuplicatesAnalyzer interface {
	IDvtVMUAnalyzerBase

	// Topic: Methods

	_analysisSummaryWithGraphOrScanner(scanner objectivec.IObject) objectivec.IObject
	FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock(graph objectivec.IObject, symbolicator unsafe.Pointer, reader objectivec.IObject, block unsafe.Pointer) bool
	FindStringDupsByStackStackLogReaderFieldBlock(stack objectivec.IObject, reader objectivec.IObject, block unsafe.Pointer) bool
	SummaryWithGraphBlock(graph objectivec.IObject, block unsafe.Pointer)
	FindStringDupsInGraphSymbolicatorStackLogReaderBlock(graph objectivec.IObject, symbolicator unsafe.Pointer, reader objectivec.IObject, block unsafe.Pointer) bool
	FindStringDupsByStackStackLogReaderBlock(stack objectivec.IObject, reader objectivec.IObject, block unsafe.Pointer) bool
	InvertCallTrees() bool
	SetInvertCallTrees(value bool)
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	StringsOnly() bool
	SetStringsOnly(value bool)
	MinimumLabelCount() uint64
	SetMinimumLabelCount(value uint64)
	ShowStacks() bool
	SetShowStacks(value bool)
	FullStacks() bool
	SetFullStacks(value bool)
	ShowCallTrees() bool
	SetShowCallTrees(value bool)
	Quiet() bool
	SetQuiet(value bool)
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
}

// Init initializes the instance.
func (d DvtVMUDuplicatesAnalyzer) Init() DvtVMUDuplicatesAnalyzer {
	rv := objc.SendIfResponds[DvtVMUDuplicatesAnalyzer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDuplicatesAnalyzer) Autorelease() DvtVMUDuplicatesAnalyzer {
	rv := objc.SendIfResponds[DvtVMUDuplicatesAnalyzer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDuplicatesAnalyzer creates a new DvtVMUDuplicatesAnalyzer instance.
func NewDvtVMUDuplicatesAnalyzer() DvtVMUDuplicatesAnalyzer {
	class := getDvtVMUDuplicatesAnalyzerClass()
	rv := objc.SendIfResponds[DvtVMUDuplicatesAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUDuplicatesAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUDuplicatesAnalyzer {
	instance := getDvtVMUDuplicatesAnalyzerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return DvtVMUDuplicatesAnalyzerFromID(rv)
}

func (d DvtVMUDuplicatesAnalyzer) _analysisSummaryWithGraphOrScanner(scanner objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_analysisSummaryWithGraphOrScanner:"), scanner)
	return objectivec.Object{ID: rv}
}

// AnalysisSummaryWithGraphOrScanner is an exported wrapper for the private method _analysisSummaryWithGraphOrScanner.
func (d DvtVMUDuplicatesAnalyzer) AnalysisSummaryWithGraphOrScanner(scanner objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_analysisSummaryWithGraphOrScanner:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_analysisSummaryWithGraphOrScanner:"}
		return nil, err
	}
	return d._analysisSummaryWithGraphOrScanner(scanner), nil
}

// CanAnalysisSummaryWithGraphOrScanner reports whether the receiver responds to the private selector _analysisSummaryWithGraphOrScanner:.
func (d DvtVMUDuplicatesAnalyzer) CanAnalysisSummaryWithGraphOrScanner() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_analysisSummaryWithGraphOrScanner:"))
}
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock(graph objectivec.IObject, symbolicator unsafe.Pointer, reader objectivec.IObject, block unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("findStringDupsInGraph:symbolicator:stackLogReader:fieldBlock:"), graph, symbolicator, reader, block)
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsByStackStackLogReaderFieldBlock(stack objectivec.IObject, reader objectivec.IObject, block unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("findStringDupsByStack:stackLogReader:fieldBlock:"), stack, reader, block)
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SummaryWithGraphBlock(graph objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("summaryWithGraph:block:"), graph, block)
}
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsInGraphSymbolicatorStackLogReaderBlock(graph objectivec.IObject, symbolicator unsafe.Pointer, reader objectivec.IObject, block unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("findStringDupsInGraph:symbolicator:stackLogReader:block:"), graph, symbolicator, reader, block)
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsByStackStackLogReaderBlock(stack objectivec.IObject, reader objectivec.IObject, block unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("findStringDupsByStack:stackLogReader:block:"), stack, reader, block)
	return rv
}

func (d DvtVMUDuplicatesAnalyzer) InvertCallTrees() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("invertCallTrees"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetInvertCallTrees(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInvertCallTrees:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) StringsOnly() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("stringsOnly"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetStringsOnly(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStringsOnly:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) MinimumLabelCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("minimumLabelCount"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetMinimumLabelCount(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMinimumLabelCount:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) ShowStacks() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showStacks"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetShowStacks(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowStacks:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) FullStacks() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("fullStacks"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetFullStacks(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFullStacks:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) ShowCallTrees() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showCallTrees"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetShowCallTrees(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowCallTrees:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) Quiet() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("quiet"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetQuiet(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setQuiet:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevel:"), value)
}
