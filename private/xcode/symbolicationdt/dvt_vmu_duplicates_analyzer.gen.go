// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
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
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock]
//   - [DvtVMUDuplicatesAnalyzer.FullStacks]
//   - [DvtVMUDuplicatesAnalyzer.SetFullStacks]
//   - [DvtVMUDuplicatesAnalyzer.InvertCallTrees]
//   - [DvtVMUDuplicatesAnalyzer.SetInvertCallTrees]
//   - [DvtVMUDuplicatesAnalyzer.MinimumLabelCount]
//   - [DvtVMUDuplicatesAnalyzer.SetMinimumLabelCount]
//   - [DvtVMUDuplicatesAnalyzer.ObjectContentLevel]
//   - [DvtVMUDuplicatesAnalyzer.SetObjectContentLevel]
//   - [DvtVMUDuplicatesAnalyzer.Quiet]
//   - [DvtVMUDuplicatesAnalyzer.SetQuiet]
//   - [DvtVMUDuplicatesAnalyzer.ShowCallTrees]
//   - [DvtVMUDuplicatesAnalyzer.SetShowCallTrees]
//   - [DvtVMUDuplicatesAnalyzer.ShowRawClassNames]
//   - [DvtVMUDuplicatesAnalyzer.SetShowRawClassNames]
//   - [DvtVMUDuplicatesAnalyzer.ShowStacks]
//   - [DvtVMUDuplicatesAnalyzer.SetShowStacks]
//   - [DvtVMUDuplicatesAnalyzer.StringsOnly]
//   - [DvtVMUDuplicatesAnalyzer.SetStringsOnly]
//   - [DvtVMUDuplicatesAnalyzer.SummaryWithGraphBlock]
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
//   - [IDvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock]
//   - [IDvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock]
//   - [IDvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock]
//   - [IDvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock]
//   - [IDvtVMUDuplicatesAnalyzer.FullStacks]
//   - [IDvtVMUDuplicatesAnalyzer.SetFullStacks]
//   - [IDvtVMUDuplicatesAnalyzer.InvertCallTrees]
//   - [IDvtVMUDuplicatesAnalyzer.SetInvertCallTrees]
//   - [IDvtVMUDuplicatesAnalyzer.MinimumLabelCount]
//   - [IDvtVMUDuplicatesAnalyzer.SetMinimumLabelCount]
//   - [IDvtVMUDuplicatesAnalyzer.ObjectContentLevel]
//   - [IDvtVMUDuplicatesAnalyzer.SetObjectContentLevel]
//   - [IDvtVMUDuplicatesAnalyzer.Quiet]
//   - [IDvtVMUDuplicatesAnalyzer.SetQuiet]
//   - [IDvtVMUDuplicatesAnalyzer.ShowCallTrees]
//   - [IDvtVMUDuplicatesAnalyzer.SetShowCallTrees]
//   - [IDvtVMUDuplicatesAnalyzer.ShowRawClassNames]
//   - [IDvtVMUDuplicatesAnalyzer.SetShowRawClassNames]
//   - [IDvtVMUDuplicatesAnalyzer.ShowStacks]
//   - [IDvtVMUDuplicatesAnalyzer.SetShowStacks]
//   - [IDvtVMUDuplicatesAnalyzer.StringsOnly]
//   - [IDvtVMUDuplicatesAnalyzer.SetStringsOnly]
//   - [IDvtVMUDuplicatesAnalyzer.SummaryWithGraphBlock]
type IDvtVMUDuplicatesAnalyzer interface {
	IDvtVMUAnalyzerBase

	// Topic: Methods

	_analysisSummaryWithGraphOrScanner(scanner objectivec.IObject) objectivec.IObject
	FindStringDupsByStackStackLogReaderBlock(stack objectivec.IObject, reader objectivec.IObject, block VoidHandler) bool
	FindStringDupsByStackStackLogReaderFieldBlock(stack objectivec.IObject, reader objectivec.IObject, block VoidHandler) bool
	FindStringDupsInGraphSymbolicatorStackLogReaderBlock(graph objectivec.IObject, symbolicator CSTypeRef, reader objectivec.IObject, block VoidHandler) bool
	FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock(graph objectivec.IObject, symbolicator CSTypeRef, reader objectivec.IObject, block VoidHandler) bool
	FullStacks() bool
	SetFullStacks(value bool)
	InvertCallTrees() bool
	SetInvertCallTrees(value bool)
	MinimumLabelCount() uint64
	SetMinimumLabelCount(value uint64)
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	Quiet() bool
	SetQuiet(value bool)
	ShowCallTrees() bool
	SetShowCallTrees(value bool)
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	ShowStacks() bool
	SetShowStacks(value bool)
	StringsOnly() bool
	SetStringsOnly(value bool)
	SummaryWithGraphBlock(graph objectivec.IObject, block VoidHandler)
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

func NewDvtVMUDuplicatesAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUDuplicatesAnalyzer {
	instance := getDvtVMUDuplicatesAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDuplicatesAnalyzer{}
	}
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
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsByStackStackLogReaderBlock(stack objectivec.IObject, reader objectivec.IObject, block VoidHandler) bool {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("findStringDupsByStack:stackLogReader:block:"), stack, reader, _block2)
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsByStackStackLogReaderFieldBlock(stack objectivec.IObject, reader objectivec.IObject, block VoidHandler) bool {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("findStringDupsByStack:stackLogReader:fieldBlock:"), stack, reader, _block2)
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsInGraphSymbolicatorStackLogReaderBlock(graph objectivec.IObject, symbolicator CSTypeRef, reader objectivec.IObject, block VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("findStringDupsInGraph:symbolicator:stackLogReader:block:"), graph, symbolicator, reader, _block3)
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock(graph objectivec.IObject, symbolicator CSTypeRef, reader objectivec.IObject, block VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("findStringDupsInGraph:symbolicator:stackLogReader:fieldBlock:"), graph, symbolicator, reader, _block3)
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SummaryWithGraphBlock(graph objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("summaryWithGraph:block:"), graph, _block1)
}

func (d DvtVMUDuplicatesAnalyzer) FullStacks() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("fullStacks"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetFullStacks(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFullStacks:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) InvertCallTrees() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("invertCallTrees"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetInvertCallTrees(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInvertCallTrees:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) MinimumLabelCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("minimumLabelCount"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetMinimumLabelCount(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMinimumLabelCount:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) Quiet() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("quiet"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetQuiet(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setQuiet:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) ShowCallTrees() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showCallTrees"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetShowCallTrees(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowCallTrees:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) ShowStacks() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showStacks"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetShowStacks(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowStacks:"), value)
}
func (d DvtVMUDuplicatesAnalyzer) StringsOnly() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("stringsOnly"))
	return rv
}
func (d DvtVMUDuplicatesAnalyzer) SetStringsOnly(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStringsOnly:"), value)
}

// FindStringDupsByStackStackLogReaderBlockSync is a synchronous wrapper around [DvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsByStackStackLogReaderBlockSync(ctx context.Context, stack objectivec.IObject, reader objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.FindStringDupsByStackStackLogReaderBlock(stack, reader, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// FindStringDupsByStackStackLogReaderFieldBlockSync is a synchronous wrapper around [DvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsByStackStackLogReaderFieldBlockSync(ctx context.Context, stack objectivec.IObject, reader objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.FindStringDupsByStackStackLogReaderFieldBlock(stack, reader, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// FindStringDupsInGraphSymbolicatorStackLogReaderBlockSync is a synchronous wrapper around [DvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsInGraphSymbolicatorStackLogReaderBlockSync(ctx context.Context, graph objectivec.IObject, symbolicator CSTypeRef, reader objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.FindStringDupsInGraphSymbolicatorStackLogReaderBlock(graph, symbolicator, reader, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlockSync is a synchronous wrapper around [DvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDuplicatesAnalyzer) FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlockSync(ctx context.Context, graph objectivec.IObject, symbolicator CSTypeRef, reader objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock(graph, symbolicator, reader, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SummaryWithGraphBlockSync is a synchronous wrapper around [DvtVMUDuplicatesAnalyzer.SummaryWithGraphBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDuplicatesAnalyzer) SummaryWithGraphBlockSync(ctx context.Context, graph objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.SummaryWithGraphBlock(graph, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
