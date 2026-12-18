// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUGraphStackLogReader] class.
var (
	_DvtVMUGraphStackLogReaderClass     DvtVMUGraphStackLogReaderClass
	_DvtVMUGraphStackLogReaderClassOnce sync.Once
)

func getDvtVMUGraphStackLogReaderClass() DvtVMUGraphStackLogReaderClass {
	_DvtVMUGraphStackLogReaderClassOnce.Do(func() {
		_DvtVMUGraphStackLogReaderClass = DvtVMUGraphStackLogReaderClass{class: objc.GetClass("DVT_VMUGraphStackLogReader")}
	})
	return _DvtVMUGraphStackLogReaderClass
}

// GetDvtVMUGraphStackLogReaderClass returns the class object for DVT_VMUGraphStackLogReader.
func GetDvtVMUGraphStackLogReaderClass() DvtVMUGraphStackLogReaderClass {
	return getDvtVMUGraphStackLogReaderClass()
}

type DvtVMUGraphStackLogReaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUGraphStackLogReaderClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUGraphStackLogReaderClass) Alloc() DvtVMUGraphStackLogReader {
	rv := objc.SendIfResponds[DvtVMUGraphStackLogReader](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUGraphStackLogReader._parseSourceInfoStringIntoComponents]
//   - [DvtVMUGraphStackLogReader._setFunctionNameForPCAddressRange]
//   - [DvtVMUGraphStackLogReader._setSourcePathLineNumberForPCAddressRange]
//   - [DvtVMUGraphStackLogReader.ContainsTimestampsByNode]
//   - [DvtVMUGraphStackLogReader.CopyOriginalUniquingTable]
//   - [DvtVMUGraphStackLogReader.DiskLogs]
//   - [DvtVMUGraphStackLogReader.SetDiskLogs]
//   - [DvtVMUGraphStackLogReader.EnumerateUniquingTable]
//   - [DvtVMUGraphStackLogReader.Graph]
//   - [DvtVMUGraphStackLogReader.SetGraph]
//   - [DvtVMUGraphStackLogReader.MaxTimestampDelta]
//   - [DvtVMUGraphStackLogReader.MslRecordsCount]
//   - [DvtVMUGraphStackLogReader.NodesInUniquingTable]
//   - [DvtVMUGraphStackLogReader.PopulateBacktraceUniquingTableWithCoreZonesZonesCount]
//   - [DvtVMUGraphStackLogReader.PopulateBacktraceUniquingTableWithStackLogs]
//   - [DvtVMUGraphStackLogReader.SourceLineRangeContainingPCaddress]
//   - [DvtVMUGraphStackLogReader.StackIDForNode]
//   - [DvtVMUGraphStackLogReader.StreamFullStackLogsToBlock]
//   - [DvtVMUGraphStackLogReader.SymbolicateBacktraceUniquingTable]
//   - [DvtVMUGraphStackLogReader.TimestampForNode]
//   - [DvtVMUGraphStackLogReader.InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount]
//   - [DvtVMUGraphStackLogReader.InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs]
type DvtVMUGraphStackLogReader struct {
	DvtVMUStackLogReaderBase
}

// DvtVMUGraphStackLogReaderFromID constructs a [DvtVMUGraphStackLogReader] from an objc.ID.
func DvtVMUGraphStackLogReaderFromID(id objc.ID) DvtVMUGraphStackLogReader {
	return DvtVMUGraphStackLogReader{DvtVMUStackLogReaderBase: DvtVMUStackLogReaderBaseFromID(id)}
}

// DVT_VMUGraphStackLogReaderFromID is an alias for [DvtVMUGraphStackLogReaderFromID] for cross-framework compatibility.
func DVT_VMUGraphStackLogReaderFromID(id objc.ID) DvtVMUGraphStackLogReader {
	return DvtVMUGraphStackLogReaderFromID(id)
}

// Ensure DvtVMUGraphStackLogReader implements IDvtVMUGraphStackLogReader.
var _ IDvtVMUGraphStackLogReader = DvtVMUGraphStackLogReader{}

// An interface definition for the [DvtVMUGraphStackLogReader] class.
//
// # Methods
//
//   - [IDvtVMUGraphStackLogReader._parseSourceInfoStringIntoComponents]
//   - [IDvtVMUGraphStackLogReader._setFunctionNameForPCAddressRange]
//   - [IDvtVMUGraphStackLogReader._setSourcePathLineNumberForPCAddressRange]
//   - [IDvtVMUGraphStackLogReader.ContainsTimestampsByNode]
//   - [IDvtVMUGraphStackLogReader.CopyOriginalUniquingTable]
//   - [IDvtVMUGraphStackLogReader.DiskLogs]
//   - [IDvtVMUGraphStackLogReader.SetDiskLogs]
//   - [IDvtVMUGraphStackLogReader.EnumerateUniquingTable]
//   - [IDvtVMUGraphStackLogReader.Graph]
//   - [IDvtVMUGraphStackLogReader.SetGraph]
//   - [IDvtVMUGraphStackLogReader.MaxTimestampDelta]
//   - [IDvtVMUGraphStackLogReader.MslRecordsCount]
//   - [IDvtVMUGraphStackLogReader.NodesInUniquingTable]
//   - [IDvtVMUGraphStackLogReader.PopulateBacktraceUniquingTableWithCoreZonesZonesCount]
//   - [IDvtVMUGraphStackLogReader.PopulateBacktraceUniquingTableWithStackLogs]
//   - [IDvtVMUGraphStackLogReader.SourceLineRangeContainingPCaddress]
//   - [IDvtVMUGraphStackLogReader.StackIDForNode]
//   - [IDvtVMUGraphStackLogReader.StreamFullStackLogsToBlock]
//   - [IDvtVMUGraphStackLogReader.SymbolicateBacktraceUniquingTable]
//   - [IDvtVMUGraphStackLogReader.TimestampForNode]
//   - [IDvtVMUGraphStackLogReader.InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount]
//   - [IDvtVMUGraphStackLogReader.InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs]
type IDvtVMUGraphStackLogReader interface {
	IDvtVMUStackLogReaderBase

	// Topic: Methods

	_parseSourceInfoStringIntoComponents(string_ objectivec.IObject, components *uint32)
	_setFunctionNameForPCAddressRange(name objectivec.IObject, range_ VMURange)
	_setSourcePathLineNumberForPCAddressRange(path objectivec.IObject, number uint32, range_ VMURange)
	ContainsTimestampsByNode() bool
	CopyOriginalUniquingTable(table objectivec.IObject) bool
	DiskLogs() foundation.NSData
	SetDiskLogs(value foundation.NSData)
	EnumerateUniquingTable(table VoidHandler)
	Graph() IDvtVMUProcessObjectGraph
	SetGraph(value IDvtVMUProcessObjectGraph)
	MaxTimestampDelta() uint64
	MslRecordsCount() uint64
	NodesInUniquingTable() uint64
	PopulateBacktraceUniquingTableWithCoreZonesZonesCount(core objectivec.IObject, zones *VMUZoneNode, count uint32) bool
	PopulateBacktraceUniquingTableWithStackLogs(logs objectivec.IObject)
	SourceLineRangeContainingPCaddress(pCaddress uint64) VMURange
	StackIDForNode(node uint32) uint64
	StreamFullStackLogsToBlock(block VoidHandler) int32
	SymbolicateBacktraceUniquingTable()
	TimestampForNode(node uint32) uint64
	InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount(core objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, zones *VMUZoneNode, count uint32) DvtVMUGraphStackLogReader
	InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs(task objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, disklogs bool) DvtVMUGraphStackLogReader
}

// Init initializes the instance.
func (d DvtVMUGraphStackLogReader) Init() DvtVMUGraphStackLogReader {
	rv := objc.SendIfResponds[DvtVMUGraphStackLogReader](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUGraphStackLogReader) Autorelease() DvtVMUGraphStackLogReader {
	rv := objc.SendIfResponds[DvtVMUGraphStackLogReader](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUGraphStackLogReader creates a new DvtVMUGraphStackLogReader instance.
func NewDvtVMUGraphStackLogReader() DvtVMUGraphStackLogReader {
	class := getDvtVMUGraphStackLogReaderClass()
	rv := objc.SendIfResponds[DvtVMUGraphStackLogReader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUGraphStackLogReaderWithCoder(coder objectivec.IObject) DvtVMUGraphStackLogReader {
	instance := getDvtVMUGraphStackLogReaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUGraphStackLogReader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUGraphStackLogReaderFromID(rv)
}

func NewDvtVMUGraphStackLogReaderWithCoreSymbolicatorGraphDebugTimerZonesZonesCount(core objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, zones *VMUZoneNode, count uint32) DvtVMUGraphStackLogReader {
	instance := getDvtVMUGraphStackLogReaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCore:symbolicator:graph:debugTimer:zones:zonesCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUGraphStackLogReader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCore:symbolicator:graph:debugTimer:zones:zonesCount:"), core, symbolicator, graph, timer, unsafe.Pointer(zones), count)
	return DvtVMUGraphStackLogReaderFromID(rv)
}

func NewDvtVMUGraphStackLogReaderWithTaskSymbolicatorGraphDebugTimerCollectDisklogs(task objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, disklogs bool) DvtVMUGraphStackLogReader {
	instance := getDvtVMUGraphStackLogReaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:symbolicator:graph:debugTimer:collectDisklogs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUGraphStackLogReader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:graph:debugTimer:collectDisklogs:"), task, symbolicator, graph, timer, disklogs)
	return DvtVMUGraphStackLogReaderFromID(rv)
}

func (d DvtVMUGraphStackLogReader) _parseSourceInfoStringIntoComponents(string_ objectivec.IObject, components *uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_parseSourceInfoString:intoComponents:"), string_, unsafe.Pointer(components))
}

// ParseSourceInfoStringIntoComponents is an exported wrapper for the private method _parseSourceInfoStringIntoComponents.
func (d DvtVMUGraphStackLogReader) ParseSourceInfoStringIntoComponents(string_ objectivec.IObject, components *uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_parseSourceInfoString:intoComponents:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_parseSourceInfoString:intoComponents:"}
		return err
	}
	d._parseSourceInfoStringIntoComponents(string_, components)
	return nil
}

// CanParseSourceInfoStringIntoComponents reports whether the receiver responds to the private selector _parseSourceInfoString:intoComponents:.
func (d DvtVMUGraphStackLogReader) CanParseSourceInfoStringIntoComponents() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_parseSourceInfoString:intoComponents:"))
}
func (d DvtVMUGraphStackLogReader) _setFunctionNameForPCAddressRange(name objectivec.IObject, range_ VMURange) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setFunctionName:forPCAddressRange:"), name, range_)
}

// SetFunctionNameForPCAddressRange is an exported wrapper for the private method _setFunctionNameForPCAddressRange.
func (d DvtVMUGraphStackLogReader) SetFunctionNameForPCAddressRange(name objectivec.IObject, range_ VMURange) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setFunctionName:forPCAddressRange:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setFunctionName:forPCAddressRange:"}
		return err
	}
	d._setFunctionNameForPCAddressRange(name, range_)
	return nil
}

// CanSetFunctionNameForPCAddressRange reports whether the receiver responds to the private selector _setFunctionName:forPCAddressRange:.
func (d DvtVMUGraphStackLogReader) CanSetFunctionNameForPCAddressRange() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setFunctionName:forPCAddressRange:"))
}
func (d DvtVMUGraphStackLogReader) _setSourcePathLineNumberForPCAddressRange(path objectivec.IObject, number uint32, range_ VMURange) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setSourcePath:lineNumber:forPCAddressRange:"), path, number, range_)
}

// SetSourcePathLineNumberForPCAddressRange is an exported wrapper for the private method _setSourcePathLineNumberForPCAddressRange.
func (d DvtVMUGraphStackLogReader) SetSourcePathLineNumberForPCAddressRange(path objectivec.IObject, number uint32, range_ VMURange) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setSourcePath:lineNumber:forPCAddressRange:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSourcePath:lineNumber:forPCAddressRange:"}
		return err
	}
	d._setSourcePathLineNumberForPCAddressRange(path, number, range_)
	return nil
}

// CanSetSourcePathLineNumberForPCAddressRange reports whether the receiver responds to the private selector _setSourcePath:lineNumber:forPCAddressRange:.
func (d DvtVMUGraphStackLogReader) CanSetSourcePathLineNumberForPCAddressRange() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setSourcePath:lineNumber:forPCAddressRange:"))
}
func (d DvtVMUGraphStackLogReader) ContainsTimestampsByNode() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("containsTimestampsByNode"))
	return rv
}
func (d DvtVMUGraphStackLogReader) CopyOriginalUniquingTable(table objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("copyOriginalUniquingTable:"), table)
	return rv
}
func (d DvtVMUGraphStackLogReader) EnumerateUniquingTable(table VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(table)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateUniquingTable:"), _block0)
}
func (d DvtVMUGraphStackLogReader) PopulateBacktraceUniquingTableWithCoreZonesZonesCount(core objectivec.IObject, zones *VMUZoneNode, count uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("populateBacktraceUniquingTableWithCore:zones:zonesCount:"), core, unsafe.Pointer(zones), count)
	return rv
}
func (d DvtVMUGraphStackLogReader) PopulateBacktraceUniquingTableWithStackLogs(logs objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("populateBacktraceUniquingTableWithStackLogs:"), logs)
}
func (d DvtVMUGraphStackLogReader) SourceLineRangeContainingPCaddress(pCaddress uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("sourceLineRangeContainingPCaddress:"), pCaddress)
	return VMURange(rv)
}
func (d DvtVMUGraphStackLogReader) StackIDForNode(node uint32) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("stackIDForNode:"), node)
	return rv
}
func (d DvtVMUGraphStackLogReader) StreamFullStackLogsToBlock(block VoidHandler) int32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("streamFullStackLogsToBlock:"), _block0)
	return rv
}
func (d DvtVMUGraphStackLogReader) SymbolicateBacktraceUniquingTable() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("symbolicateBacktraceUniquingTable"))
}
func (d DvtVMUGraphStackLogReader) TimestampForNode(node uint32) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("timestampForNode:"), node)
	return rv
}
func (d DvtVMUGraphStackLogReader) InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount(core objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, zones *VMUZoneNode, count uint32) DvtVMUGraphStackLogReader {
	rv := objc.SendIfResponds[DvtVMUGraphStackLogReader](d.ID, objc.Sel("initWithCore:symbolicator:graph:debugTimer:zones:zonesCount:"), core, symbolicator, graph, timer, unsafe.Pointer(zones), count)
	return rv
}
func (d DvtVMUGraphStackLogReader) InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs(task objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, disklogs bool) DvtVMUGraphStackLogReader {
	rv := objc.SendIfResponds[DvtVMUGraphStackLogReader](d.ID, objc.Sel("initWithTask:symbolicator:graph:debugTimer:collectDisklogs:"), task, symbolicator, graph, timer, disklogs)
	return rv
}

func (_DvtVMUGraphStackLogReaderClass DvtVMUGraphStackLogReaderClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUGraphStackLogReaderClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DvtVMUGraphStackLogReader) DiskLogs() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("diskLogs"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DvtVMUGraphStackLogReader) SetDiskLogs(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDiskLogs:"), value)
}
func (d DvtVMUGraphStackLogReader) Graph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("graph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
func (d DvtVMUGraphStackLogReader) SetGraph(value IDvtVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGraph:"), value)
}
func (d DvtVMUGraphStackLogReader) MaxTimestampDelta() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("maxTimestampDelta"))
	return rv
}
func (d DvtVMUGraphStackLogReader) MslRecordsCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("mslRecordsCount"))
	return rv
}
func (d DvtVMUGraphStackLogReader) NodesInUniquingTable() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("nodesInUniquingTable"))
	return rv
}

// EnumerateUniquingTableSync is a synchronous wrapper around [DvtVMUGraphStackLogReader.EnumerateUniquingTable].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUGraphStackLogReader) EnumerateUniquingTableSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateUniquingTable(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// StreamFullStackLogsToBlockSync is a synchronous wrapper around [DvtVMUGraphStackLogReader.StreamFullStackLogsToBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUGraphStackLogReader) StreamFullStackLogsToBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.StreamFullStackLogsToBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
