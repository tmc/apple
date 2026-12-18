// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUGraphStackLogReader] class.
var (
	_VMUGraphStackLogReaderClass     VMUGraphStackLogReaderClass
	_VMUGraphStackLogReaderClassOnce sync.Once
)

func getVMUGraphStackLogReaderClass() VMUGraphStackLogReaderClass {
	_VMUGraphStackLogReaderClassOnce.Do(func() {
		_VMUGraphStackLogReaderClass = VMUGraphStackLogReaderClass{class: objc.GetClass("VMUGraphStackLogReader")}
	})
	return _VMUGraphStackLogReaderClass
}

// GetVMUGraphStackLogReaderClass returns the class object for VMUGraphStackLogReader.
func GetVMUGraphStackLogReaderClass() VMUGraphStackLogReaderClass {
	return getVMUGraphStackLogReaderClass()
}

type VMUGraphStackLogReaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUGraphStackLogReaderClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUGraphStackLogReaderClass) Alloc() VMUGraphStackLogReader {
	rv := objc.SendIfResponds[VMUGraphStackLogReader](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUGraphStackLogReader._parseSourceInfoStringIntoComponents]
//   - [VMUGraphStackLogReader._setFunctionNameForPCAddressRange]
//   - [VMUGraphStackLogReader._setSourcePathLineNumberForPCAddressRange]
//   - [VMUGraphStackLogReader.ContainsTimestampsByNode]
//   - [VMUGraphStackLogReader.CopyOriginalUniquingTable]
//   - [VMUGraphStackLogReader.DiskLogs]
//   - [VMUGraphStackLogReader.SetDiskLogs]
//   - [VMUGraphStackLogReader.EnumerateUniquingTable]
//   - [VMUGraphStackLogReader.Graph]
//   - [VMUGraphStackLogReader.SetGraph]
//   - [VMUGraphStackLogReader.MaxTimestampDelta]
//   - [VMUGraphStackLogReader.MslRecordsCount]
//   - [VMUGraphStackLogReader.NodesInUniquingTable]
//   - [VMUGraphStackLogReader.PopulateBacktraceUniquingTableWithCoreZonesZonesCount]
//   - [VMUGraphStackLogReader.PopulateBacktraceUniquingTableWithStackLogs]
//   - [VMUGraphStackLogReader.SourceLineRangeContainingPCaddress]
//   - [VMUGraphStackLogReader.StackIDForNode]
//   - [VMUGraphStackLogReader.StreamFullStackLogsToBlock]
//   - [VMUGraphStackLogReader.SymbolicateBacktraceUniquingTable]
//   - [VMUGraphStackLogReader.TimestampForNode]
//   - [VMUGraphStackLogReader.InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount]
//   - [VMUGraphStackLogReader.InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs]
type VMUGraphStackLogReader struct {
	VMUStackLogReaderBase
}

// VMUGraphStackLogReaderFromID constructs a [VMUGraphStackLogReader] from an objc.ID.
func VMUGraphStackLogReaderFromID(id objc.ID) VMUGraphStackLogReader {
	return VMUGraphStackLogReader{VMUStackLogReaderBase: VMUStackLogReaderBaseFromID(id)}
}

// Ensure VMUGraphStackLogReader implements IVMUGraphStackLogReader.
var _ IVMUGraphStackLogReader = VMUGraphStackLogReader{}

// An interface definition for the [VMUGraphStackLogReader] class.
//
// # Methods
//
//   - [IVMUGraphStackLogReader._parseSourceInfoStringIntoComponents]
//   - [IVMUGraphStackLogReader._setFunctionNameForPCAddressRange]
//   - [IVMUGraphStackLogReader._setSourcePathLineNumberForPCAddressRange]
//   - [IVMUGraphStackLogReader.ContainsTimestampsByNode]
//   - [IVMUGraphStackLogReader.CopyOriginalUniquingTable]
//   - [IVMUGraphStackLogReader.DiskLogs]
//   - [IVMUGraphStackLogReader.SetDiskLogs]
//   - [IVMUGraphStackLogReader.EnumerateUniquingTable]
//   - [IVMUGraphStackLogReader.Graph]
//   - [IVMUGraphStackLogReader.SetGraph]
//   - [IVMUGraphStackLogReader.MaxTimestampDelta]
//   - [IVMUGraphStackLogReader.MslRecordsCount]
//   - [IVMUGraphStackLogReader.NodesInUniquingTable]
//   - [IVMUGraphStackLogReader.PopulateBacktraceUniquingTableWithCoreZonesZonesCount]
//   - [IVMUGraphStackLogReader.PopulateBacktraceUniquingTableWithStackLogs]
//   - [IVMUGraphStackLogReader.SourceLineRangeContainingPCaddress]
//   - [IVMUGraphStackLogReader.StackIDForNode]
//   - [IVMUGraphStackLogReader.StreamFullStackLogsToBlock]
//   - [IVMUGraphStackLogReader.SymbolicateBacktraceUniquingTable]
//   - [IVMUGraphStackLogReader.TimestampForNode]
//   - [IVMUGraphStackLogReader.InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount]
//   - [IVMUGraphStackLogReader.InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs]
type IVMUGraphStackLogReader interface {
	IVMUStackLogReaderBase

	// Topic: Methods

	_parseSourceInfoStringIntoComponents(string_ objectivec.IObject, components *uint32)
	_setFunctionNameForPCAddressRange(name objectivec.IObject, range_ VMURange)
	_setSourcePathLineNumberForPCAddressRange(path objectivec.IObject, number uint32, range_ VMURange)
	ContainsTimestampsByNode() bool
	CopyOriginalUniquingTable(table objectivec.IObject) bool
	DiskLogs() foundation.NSData
	SetDiskLogs(value foundation.NSData)
	EnumerateUniquingTable(table VoidHandler)
	Graph() IVMUProcessObjectGraph
	SetGraph(value IVMUProcessObjectGraph)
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
	InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount(core objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, zones *VMUZoneNode, count uint32) VMUGraphStackLogReader
	InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs(task objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, disklogs bool) VMUGraphStackLogReader
}

// Init initializes the instance.
func (v VMUGraphStackLogReader) Init() VMUGraphStackLogReader {
	rv := objc.SendIfResponds[VMUGraphStackLogReader](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUGraphStackLogReader) Autorelease() VMUGraphStackLogReader {
	rv := objc.SendIfResponds[VMUGraphStackLogReader](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUGraphStackLogReader creates a new VMUGraphStackLogReader instance.
func NewVMUGraphStackLogReader() VMUGraphStackLogReader {
	class := getVMUGraphStackLogReaderClass()
	rv := objc.SendIfResponds[VMUGraphStackLogReader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUGraphStackLogReaderWithCoder(coder objectivec.IObject) VMUGraphStackLogReader {
	instance := getVMUGraphStackLogReaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUGraphStackLogReader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMUGraphStackLogReaderFromID(rv)
}

func NewVMUGraphStackLogReaderWithCoreSymbolicatorGraphDebugTimerZonesZonesCount(core objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, zones *VMUZoneNode, count uint32) VMUGraphStackLogReader {
	instance := getVMUGraphStackLogReaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCore:symbolicator:graph:debugTimer:zones:zonesCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUGraphStackLogReader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCore:symbolicator:graph:debugTimer:zones:zonesCount:"), core, symbolicator, graph, timer, unsafe.Pointer(zones), count)
	return VMUGraphStackLogReaderFromID(rv)
}

func NewVMUGraphStackLogReaderWithTaskSymbolicatorGraphDebugTimerCollectDisklogs(task objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, disklogs bool) VMUGraphStackLogReader {
	instance := getVMUGraphStackLogReaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:symbolicator:graph:debugTimer:collectDisklogs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUGraphStackLogReader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:graph:debugTimer:collectDisklogs:"), task, symbolicator, graph, timer, disklogs)
	return VMUGraphStackLogReaderFromID(rv)
}

func (v VMUGraphStackLogReader) _parseSourceInfoStringIntoComponents(string_ objectivec.IObject, components *uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_parseSourceInfoString:intoComponents:"), string_, unsafe.Pointer(components))
}

// ParseSourceInfoStringIntoComponents is an exported wrapper for the private method _parseSourceInfoStringIntoComponents.
func (v VMUGraphStackLogReader) ParseSourceInfoStringIntoComponents(string_ objectivec.IObject, components *uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_parseSourceInfoString:intoComponents:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_parseSourceInfoString:intoComponents:"}
		return err
	}
	v._parseSourceInfoStringIntoComponents(string_, components)
	return nil
}

// CanParseSourceInfoStringIntoComponents reports whether the receiver responds to the private selector _parseSourceInfoString:intoComponents:.
func (v VMUGraphStackLogReader) CanParseSourceInfoStringIntoComponents() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_parseSourceInfoString:intoComponents:"))
}
func (v VMUGraphStackLogReader) _setFunctionNameForPCAddressRange(name objectivec.IObject, range_ VMURange) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFunctionName:forPCAddressRange:"), name, range_)
}

// SetFunctionNameForPCAddressRange is an exported wrapper for the private method _setFunctionNameForPCAddressRange.
func (v VMUGraphStackLogReader) SetFunctionNameForPCAddressRange(name objectivec.IObject, range_ VMURange) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setFunctionName:forPCAddressRange:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setFunctionName:forPCAddressRange:"}
		return err
	}
	v._setFunctionNameForPCAddressRange(name, range_)
	return nil
}

// CanSetFunctionNameForPCAddressRange reports whether the receiver responds to the private selector _setFunctionName:forPCAddressRange:.
func (v VMUGraphStackLogReader) CanSetFunctionNameForPCAddressRange() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setFunctionName:forPCAddressRange:"))
}
func (v VMUGraphStackLogReader) _setSourcePathLineNumberForPCAddressRange(path objectivec.IObject, number uint32, range_ VMURange) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSourcePath:lineNumber:forPCAddressRange:"), path, number, range_)
}

// SetSourcePathLineNumberForPCAddressRange is an exported wrapper for the private method _setSourcePathLineNumberForPCAddressRange.
func (v VMUGraphStackLogReader) SetSourcePathLineNumberForPCAddressRange(path objectivec.IObject, number uint32, range_ VMURange) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setSourcePath:lineNumber:forPCAddressRange:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSourcePath:lineNumber:forPCAddressRange:"}
		return err
	}
	v._setSourcePathLineNumberForPCAddressRange(path, number, range_)
	return nil
}

// CanSetSourcePathLineNumberForPCAddressRange reports whether the receiver responds to the private selector _setSourcePath:lineNumber:forPCAddressRange:.
func (v VMUGraphStackLogReader) CanSetSourcePathLineNumberForPCAddressRange() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setSourcePath:lineNumber:forPCAddressRange:"))
}
func (v VMUGraphStackLogReader) ContainsTimestampsByNode() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("containsTimestampsByNode"))
	return rv
}
func (v VMUGraphStackLogReader) CopyOriginalUniquingTable(table objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("copyOriginalUniquingTable:"), table)
	return rv
}
func (v VMUGraphStackLogReader) EnumerateUniquingTable(table VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(table)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateUniquingTable:"), _block0)
}
func (v VMUGraphStackLogReader) PopulateBacktraceUniquingTableWithCoreZonesZonesCount(core objectivec.IObject, zones *VMUZoneNode, count uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("populateBacktraceUniquingTableWithCore:zones:zonesCount:"), core, unsafe.Pointer(zones), count)
	return rv
}
func (v VMUGraphStackLogReader) PopulateBacktraceUniquingTableWithStackLogs(logs objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("populateBacktraceUniquingTableWithStackLogs:"), logs)
}
func (v VMUGraphStackLogReader) SourceLineRangeContainingPCaddress(pCaddress uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("sourceLineRangeContainingPCaddress:"), pCaddress)
	return VMURange(rv)
}
func (v VMUGraphStackLogReader) StackIDForNode(node uint32) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("stackIDForNode:"), node)
	return rv
}
func (v VMUGraphStackLogReader) StreamFullStackLogsToBlock(block VoidHandler) int32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("streamFullStackLogsToBlock:"), _block0)
	return rv
}
func (v VMUGraphStackLogReader) SymbolicateBacktraceUniquingTable() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("symbolicateBacktraceUniquingTable"))
}
func (v VMUGraphStackLogReader) TimestampForNode(node uint32) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("timestampForNode:"), node)
	return rv
}
func (v VMUGraphStackLogReader) InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount(core objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, zones *VMUZoneNode, count uint32) VMUGraphStackLogReader {
	rv := objc.SendIfResponds[VMUGraphStackLogReader](v.ID, objc.Sel("initWithCore:symbolicator:graph:debugTimer:zones:zonesCount:"), core, symbolicator, graph, timer, unsafe.Pointer(zones), count)
	return rv
}
func (v VMUGraphStackLogReader) InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs(task objectivec.IObject, symbolicator CSTypeRef, graph objectivec.IObject, timer objectivec.IObject, disklogs bool) VMUGraphStackLogReader {
	rv := objc.SendIfResponds[VMUGraphStackLogReader](v.ID, objc.Sel("initWithTask:symbolicator:graph:debugTimer:collectDisklogs:"), task, symbolicator, graph, timer, disklogs)
	return rv
}

func (_VMUGraphStackLogReaderClass VMUGraphStackLogReaderClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VMUGraphStackLogReaderClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (v VMUGraphStackLogReader) DiskLogs() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("diskLogs"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (v VMUGraphStackLogReader) SetDiskLogs(value foundation.NSData) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDiskLogs:"), value)
}
func (v VMUGraphStackLogReader) Graph() IVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("graph"))
	return VMUProcessObjectGraphFromID(objc.ID(rv))
}
func (v VMUGraphStackLogReader) SetGraph(value IVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setGraph:"), value)
}
func (v VMUGraphStackLogReader) MaxTimestampDelta() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("maxTimestampDelta"))
	return rv
}
func (v VMUGraphStackLogReader) MslRecordsCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("mslRecordsCount"))
	return rv
}
func (v VMUGraphStackLogReader) NodesInUniquingTable() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("nodesInUniquingTable"))
	return rv
}

// EnumerateUniquingTableSync is a synchronous wrapper around [VMUGraphStackLogReader.EnumerateUniquingTable].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUGraphStackLogReader) EnumerateUniquingTableSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateUniquingTable(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// StreamFullStackLogsToBlockSync is a synchronous wrapper around [VMUGraphStackLogReader.StreamFullStackLogsToBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUGraphStackLogReader) StreamFullStackLogsToBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.StreamFullStackLogsToBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
