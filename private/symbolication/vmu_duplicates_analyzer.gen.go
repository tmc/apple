// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDuplicatesAnalyzer] class.
var (
	_VMUDuplicatesAnalyzerClass     VMUDuplicatesAnalyzerClass
	_VMUDuplicatesAnalyzerClassOnce sync.Once
)

func getVMUDuplicatesAnalyzerClass() VMUDuplicatesAnalyzerClass {
	_VMUDuplicatesAnalyzerClassOnce.Do(func() {
		_VMUDuplicatesAnalyzerClass = VMUDuplicatesAnalyzerClass{class: objc.GetClass("VMUDuplicatesAnalyzer")}
	})
	return _VMUDuplicatesAnalyzerClass
}

// GetVMUDuplicatesAnalyzerClass returns the class object for VMUDuplicatesAnalyzer.
func GetVMUDuplicatesAnalyzerClass() VMUDuplicatesAnalyzerClass {
	return getVMUDuplicatesAnalyzerClass()
}

type VMUDuplicatesAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDuplicatesAnalyzerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDuplicatesAnalyzerClass) Alloc() VMUDuplicatesAnalyzer {
	rv := objc.SendIfResponds[VMUDuplicatesAnalyzer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDuplicatesAnalyzer._analysisSummaryWithGraphOrScanner]
//   - [VMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock]
//   - [VMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock]
//   - [VMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock]
//   - [VMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock]
//   - [VMUDuplicatesAnalyzer.FullStacks]
//   - [VMUDuplicatesAnalyzer.SetFullStacks]
//   - [VMUDuplicatesAnalyzer.InvertCallTrees]
//   - [VMUDuplicatesAnalyzer.SetInvertCallTrees]
//   - [VMUDuplicatesAnalyzer.MinimumLabelCount]
//   - [VMUDuplicatesAnalyzer.SetMinimumLabelCount]
//   - [VMUDuplicatesAnalyzer.ObjectContentLevel]
//   - [VMUDuplicatesAnalyzer.SetObjectContentLevel]
//   - [VMUDuplicatesAnalyzer.Quiet]
//   - [VMUDuplicatesAnalyzer.SetQuiet]
//   - [VMUDuplicatesAnalyzer.ShowCallTrees]
//   - [VMUDuplicatesAnalyzer.SetShowCallTrees]
//   - [VMUDuplicatesAnalyzer.ShowRawClassNames]
//   - [VMUDuplicatesAnalyzer.SetShowRawClassNames]
//   - [VMUDuplicatesAnalyzer.ShowStacks]
//   - [VMUDuplicatesAnalyzer.SetShowStacks]
//   - [VMUDuplicatesAnalyzer.StringsOnly]
//   - [VMUDuplicatesAnalyzer.SetStringsOnly]
//   - [VMUDuplicatesAnalyzer.SummaryWithGraphBlock]
type VMUDuplicatesAnalyzer struct {
	VMUAnalyzerBase
}

// VMUDuplicatesAnalyzerFromID constructs a [VMUDuplicatesAnalyzer] from an objc.ID.
func VMUDuplicatesAnalyzerFromID(id objc.ID) VMUDuplicatesAnalyzer {
	return VMUDuplicatesAnalyzer{VMUAnalyzerBase: VMUAnalyzerBaseFromID(id)}
}

// Ensure VMUDuplicatesAnalyzer implements IVMUDuplicatesAnalyzer.
var _ IVMUDuplicatesAnalyzer = VMUDuplicatesAnalyzer{}

// An interface definition for the [VMUDuplicatesAnalyzer] class.
//
// # Methods
//
//   - [IVMUDuplicatesAnalyzer._analysisSummaryWithGraphOrScanner]
//   - [IVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock]
//   - [IVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock]
//   - [IVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock]
//   - [IVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock]
//   - [IVMUDuplicatesAnalyzer.FullStacks]
//   - [IVMUDuplicatesAnalyzer.SetFullStacks]
//   - [IVMUDuplicatesAnalyzer.InvertCallTrees]
//   - [IVMUDuplicatesAnalyzer.SetInvertCallTrees]
//   - [IVMUDuplicatesAnalyzer.MinimumLabelCount]
//   - [IVMUDuplicatesAnalyzer.SetMinimumLabelCount]
//   - [IVMUDuplicatesAnalyzer.ObjectContentLevel]
//   - [IVMUDuplicatesAnalyzer.SetObjectContentLevel]
//   - [IVMUDuplicatesAnalyzer.Quiet]
//   - [IVMUDuplicatesAnalyzer.SetQuiet]
//   - [IVMUDuplicatesAnalyzer.ShowCallTrees]
//   - [IVMUDuplicatesAnalyzer.SetShowCallTrees]
//   - [IVMUDuplicatesAnalyzer.ShowRawClassNames]
//   - [IVMUDuplicatesAnalyzer.SetShowRawClassNames]
//   - [IVMUDuplicatesAnalyzer.ShowStacks]
//   - [IVMUDuplicatesAnalyzer.SetShowStacks]
//   - [IVMUDuplicatesAnalyzer.StringsOnly]
//   - [IVMUDuplicatesAnalyzer.SetStringsOnly]
//   - [IVMUDuplicatesAnalyzer.SummaryWithGraphBlock]
type IVMUDuplicatesAnalyzer interface {
	IVMUAnalyzerBase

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
func (v VMUDuplicatesAnalyzer) Init() VMUDuplicatesAnalyzer {
	rv := objc.SendIfResponds[VMUDuplicatesAnalyzer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDuplicatesAnalyzer) Autorelease() VMUDuplicatesAnalyzer {
	rv := objc.SendIfResponds[VMUDuplicatesAnalyzer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDuplicatesAnalyzer creates a new VMUDuplicatesAnalyzer instance.
func NewVMUDuplicatesAnalyzer() VMUDuplicatesAnalyzer {
	class := getVMUDuplicatesAnalyzerClass()
	rv := objc.SendIfResponds[VMUDuplicatesAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUDuplicatesAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) VMUDuplicatesAnalyzer {
	instance := getVMUDuplicatesAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDuplicatesAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return VMUDuplicatesAnalyzerFromID(rv)
}

func (v VMUDuplicatesAnalyzer) _analysisSummaryWithGraphOrScanner(scanner objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_analysisSummaryWithGraphOrScanner:"), scanner)
	return objectivec.Object{ID: rv}
}

// AnalysisSummaryWithGraphOrScanner is an exported wrapper for the private method _analysisSummaryWithGraphOrScanner.
func (v VMUDuplicatesAnalyzer) AnalysisSummaryWithGraphOrScanner(scanner objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_analysisSummaryWithGraphOrScanner:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_analysisSummaryWithGraphOrScanner:"}
		return nil, err
	}
	return v._analysisSummaryWithGraphOrScanner(scanner), nil
}

// CanAnalysisSummaryWithGraphOrScanner reports whether the receiver responds to the private selector _analysisSummaryWithGraphOrScanner:.
func (v VMUDuplicatesAnalyzer) CanAnalysisSummaryWithGraphOrScanner() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_analysisSummaryWithGraphOrScanner:"))
}
func (v VMUDuplicatesAnalyzer) FindStringDupsByStackStackLogReaderBlock(stack objectivec.IObject, reader objectivec.IObject, block VoidHandler) bool {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("findStringDupsByStack:stackLogReader:block:"), stack, reader, _block2)
	return rv
}
func (v VMUDuplicatesAnalyzer) FindStringDupsByStackStackLogReaderFieldBlock(stack objectivec.IObject, reader objectivec.IObject, block VoidHandler) bool {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("findStringDupsByStack:stackLogReader:fieldBlock:"), stack, reader, _block2)
	return rv
}
func (v VMUDuplicatesAnalyzer) FindStringDupsInGraphSymbolicatorStackLogReaderBlock(graph objectivec.IObject, symbolicator CSTypeRef, reader objectivec.IObject, block VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("findStringDupsInGraph:symbolicator:stackLogReader:block:"), graph, symbolicator, reader, _block3)
	return rv
}
func (v VMUDuplicatesAnalyzer) FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock(graph objectivec.IObject, symbolicator CSTypeRef, reader objectivec.IObject, block VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("findStringDupsInGraph:symbolicator:stackLogReader:fieldBlock:"), graph, symbolicator, reader, _block3)
	return rv
}
func (v VMUDuplicatesAnalyzer) SummaryWithGraphBlock(graph objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("summaryWithGraph:block:"), graph, _block1)
}

func (v VMUDuplicatesAnalyzer) FullStacks() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("fullStacks"))
	return rv
}
func (v VMUDuplicatesAnalyzer) SetFullStacks(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFullStacks:"), value)
}
func (v VMUDuplicatesAnalyzer) InvertCallTrees() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("invertCallTrees"))
	return rv
}
func (v VMUDuplicatesAnalyzer) SetInvertCallTrees(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setInvertCallTrees:"), value)
}
func (v VMUDuplicatesAnalyzer) MinimumLabelCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("minimumLabelCount"))
	return rv
}
func (v VMUDuplicatesAnalyzer) SetMinimumLabelCount(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMinimumLabelCount:"), value)
}
func (v VMUDuplicatesAnalyzer) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (v VMUDuplicatesAnalyzer) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (v VMUDuplicatesAnalyzer) Quiet() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("quiet"))
	return rv
}
func (v VMUDuplicatesAnalyzer) SetQuiet(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setQuiet:"), value)
}
func (v VMUDuplicatesAnalyzer) ShowCallTrees() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showCallTrees"))
	return rv
}
func (v VMUDuplicatesAnalyzer) SetShowCallTrees(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowCallTrees:"), value)
}
func (v VMUDuplicatesAnalyzer) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMUDuplicatesAnalyzer) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMUDuplicatesAnalyzer) ShowStacks() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showStacks"))
	return rv
}
func (v VMUDuplicatesAnalyzer) SetShowStacks(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowStacks:"), value)
}
func (v VMUDuplicatesAnalyzer) StringsOnly() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("stringsOnly"))
	return rv
}
func (v VMUDuplicatesAnalyzer) SetStringsOnly(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setStringsOnly:"), value)
}

// FindStringDupsByStackStackLogReaderBlockSync is a synchronous wrapper around [VMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDuplicatesAnalyzer) FindStringDupsByStackStackLogReaderBlockSync(ctx context.Context, stack objectivec.IObject, reader objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.FindStringDupsByStackStackLogReaderBlock(stack, reader, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// FindStringDupsByStackStackLogReaderFieldBlockSync is a synchronous wrapper around [VMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDuplicatesAnalyzer) FindStringDupsByStackStackLogReaderFieldBlockSync(ctx context.Context, stack objectivec.IObject, reader objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.FindStringDupsByStackStackLogReaderFieldBlock(stack, reader, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// FindStringDupsInGraphSymbolicatorStackLogReaderBlockSync is a synchronous wrapper around [VMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDuplicatesAnalyzer) FindStringDupsInGraphSymbolicatorStackLogReaderBlockSync(ctx context.Context, graph objectivec.IObject, symbolicator CSTypeRef, reader objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.FindStringDupsInGraphSymbolicatorStackLogReaderBlock(graph, symbolicator, reader, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlockSync is a synchronous wrapper around [VMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDuplicatesAnalyzer) FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlockSync(ctx context.Context, graph objectivec.IObject, symbolicator CSTypeRef, reader objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock(graph, symbolicator, reader, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SummaryWithGraphBlockSync is a synchronous wrapper around [VMUDuplicatesAnalyzer.SummaryWithGraphBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDuplicatesAnalyzer) SummaryWithGraphBlockSync(ctx context.Context, graph objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.SummaryWithGraphBlock(graph, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
