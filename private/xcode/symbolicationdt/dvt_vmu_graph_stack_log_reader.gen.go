// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [DvtVMUGraphStackLogReader.Dealloc]
//   - [DvtVMUGraphStackLogReader.StreamFullStackLogsToBlock]
//   - [DvtVMUGraphStackLogReader.CopyOriginalUniquingTable]
//   - [DvtVMUGraphStackLogReader.PopulateBacktraceUniquingTableWithCoreZonesZonesCount]
//   - [DvtVMUGraphStackLogReader.PopulateBacktraceUniquingTableWithStackLogs]
//   - [DvtVMUGraphStackLogReader.EnumerateUniquingTable]
//   - [DvtVMUGraphStackLogReader.SymbolicateBacktraceUniquingTable]
//   - [DvtVMUGraphStackLogReader._setFunctionNameForPCAddressRange]
//   - [DvtVMUGraphStackLogReader._setSourcePathLineNumberForPCAddressRange]
//   - [DvtVMUGraphStackLogReader._parseSourceInfoStringIntoComponents]
//   - [DvtVMUGraphStackLogReader.SourceLineRangeContainingPCaddress]
//   - [DvtVMUGraphStackLogReader.ContainsTimestampsByNode]
//   - [DvtVMUGraphStackLogReader.StackIDForNode]
//   - [DvtVMUGraphStackLogReader.TimestampForNode]
//   - [DvtVMUGraphStackLogReader.InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount]
//   - [DvtVMUGraphStackLogReader.InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs]
//   - [DvtVMUGraphStackLogReader.Graph]
//   - [DvtVMUGraphStackLogReader.SetGraph]
//   - [DvtVMUGraphStackLogReader.DiskLogs]
//   - [DvtVMUGraphStackLogReader.SetDiskLogs]
//   - [DvtVMUGraphStackLogReader.MaxTimestampDelta]
//   - [DvtVMUGraphStackLogReader.MslRecordsCount]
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
//   - [IDvtVMUGraphStackLogReader.Dealloc]
//   - [IDvtVMUGraphStackLogReader.StreamFullStackLogsToBlock]
//   - [IDvtVMUGraphStackLogReader.CopyOriginalUniquingTable]
//   - [IDvtVMUGraphStackLogReader.PopulateBacktraceUniquingTableWithCoreZonesZonesCount]
//   - [IDvtVMUGraphStackLogReader.PopulateBacktraceUniquingTableWithStackLogs]
//   - [IDvtVMUGraphStackLogReader.EnumerateUniquingTable]
//   - [IDvtVMUGraphStackLogReader.SymbolicateBacktraceUniquingTable]
//   - [IDvtVMUGraphStackLogReader._setFunctionNameForPCAddressRange]
//   - [IDvtVMUGraphStackLogReader._setSourcePathLineNumberForPCAddressRange]
//   - [IDvtVMUGraphStackLogReader._parseSourceInfoStringIntoComponents]
//   - [IDvtVMUGraphStackLogReader.SourceLineRangeContainingPCaddress]
//   - [IDvtVMUGraphStackLogReader.ContainsTimestampsByNode]
//   - [IDvtVMUGraphStackLogReader.StackIDForNode]
//   - [IDvtVMUGraphStackLogReader.TimestampForNode]
//   - [IDvtVMUGraphStackLogReader.InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount]
//   - [IDvtVMUGraphStackLogReader.InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs]
//   - [IDvtVMUGraphStackLogReader.Graph]
//   - [IDvtVMUGraphStackLogReader.SetGraph]
//   - [IDvtVMUGraphStackLogReader.DiskLogs]
//   - [IDvtVMUGraphStackLogReader.SetDiskLogs]
//   - [IDvtVMUGraphStackLogReader.MaxTimestampDelta]
//   - [IDvtVMUGraphStackLogReader.MslRecordsCount]
type IDvtVMUGraphStackLogReader interface {
	IDvtVMUStackLogReaderBase

	// Topic: Methods

	Dealloc()
	StreamFullStackLogsToBlock(block unsafe.Pointer) int
	CopyOriginalUniquingTable(table objectivec.IObject) bool
	PopulateBacktraceUniquingTableWithCoreZonesZonesCount(core objectivec.IObject, zones *uintptr, count uint32) bool
	PopulateBacktraceUniquingTableWithStackLogs(logs objectivec.IObject)
	EnumerateUniquingTable(table unsafe.Pointer)
	SymbolicateBacktraceUniquingTable()
	_setFunctionNameForPCAddressRange(name objectivec.IObject, range_ unsafe.Pointer)
	_setSourcePathLineNumberForPCAddressRange(path objectivec.IObject, number uint32, range_ unsafe.Pointer)
	_parseSourceInfoStringIntoComponents(string_ objectivec.IObject, components *uint32)
	SourceLineRangeContainingPCaddress(pcaddress uint64) unsafe.Pointer
	ContainsTimestampsByNode() bool
	StackIDForNode(node uint32) uint64
	TimestampForNode(node uint32) uint64
	InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount(core objectivec.IObject, symbolicator unsafe.Pointer, graph objectivec.IObject, timer objectivec.IObject, zones *uintptr, count uint32) DvtVMUGraphStackLogReader
	InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs(task objectivec.IObject, symbolicator unsafe.Pointer, graph objectivec.IObject, timer objectivec.IObject, disklogs bool) DvtVMUGraphStackLogReader
	Graph() IDvtVMUProcessObjectGraph
	SetGraph(value IDvtVMUProcessObjectGraph)
	DiskLogs() foundation.NSData
	SetDiskLogs(value foundation.NSData)
	MaxTimestampDelta() uint64
	MslRecordsCount() uint64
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

func NewDVT_VMUGraphStackLogReaderWithCoder(coder objectivec.IObject) DvtVMUGraphStackLogReader {
	instance := getDvtVMUGraphStackLogReaderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUGraphStackLogReaderFromID(rv)
}

func NewDVT_VMUGraphStackLogReaderWithCoreSymbolicatorGraphDebugTimerZonesZonesCount(core objectivec.IObject, symbolicator unsafe.Pointer, graph objectivec.IObject, timer objectivec.IObject, zones *uintptr, count uint32) DvtVMUGraphStackLogReader {
	instance := getDvtVMUGraphStackLogReaderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCore:symbolicator:graph:debugTimer:zones:zonesCount:"), core, symbolicator, graph, timer, zones, count)
	return DvtVMUGraphStackLogReaderFromID(rv)
}

func NewDVT_VMUGraphStackLogReaderWithTaskSymbolicatorGraphDebugTimerCollectDisklogs(task objectivec.IObject, symbolicator unsafe.Pointer, graph objectivec.IObject, timer objectivec.IObject, disklogs bool) DvtVMUGraphStackLogReader {
	instance := getDvtVMUGraphStackLogReaderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:graph:debugTimer:collectDisklogs:"), task, symbolicator, graph, timer, disklogs)
	return DvtVMUGraphStackLogReaderFromID(rv)
}

func (d DvtVMUGraphStackLogReader) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUGraphStackLogReader) StreamFullStackLogsToBlock(block unsafe.Pointer) int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("streamFullStackLogsToBlock:"), block)
	return rv
}
func (d DvtVMUGraphStackLogReader) CopyOriginalUniquingTable(table objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("copyOriginalUniquingTable:"), table)
	return rv
}
func (d DvtVMUGraphStackLogReader) PopulateBacktraceUniquingTableWithCoreZonesZonesCount(core objectivec.IObject, zones *uintptr, count uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("populateBacktraceUniquingTableWithCore:zones:zonesCount:"), core, zones, count)
	return rv
}
func (d DvtVMUGraphStackLogReader) PopulateBacktraceUniquingTableWithStackLogs(logs objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("populateBacktraceUniquingTableWithStackLogs:"), logs)
}
func (d DvtVMUGraphStackLogReader) EnumerateUniquingTable(table unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateUniquingTable:"), table)
}
func (d DvtVMUGraphStackLogReader) SymbolicateBacktraceUniquingTable() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolicateBacktraceUniquingTable"))
}
func (d DvtVMUGraphStackLogReader) _setFunctionNameForPCAddressRange(name objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setFunctionName:forPCAddressRange:"), name, range_)
}

// SetFunctionNameForPCAddressRange is an exported wrapper for the private method _setFunctionNameForPCAddressRange.
func (d DvtVMUGraphStackLogReader) SetFunctionNameForPCAddressRange(name objectivec.IObject, range_ unsafe.Pointer) error {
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
func (d DvtVMUGraphStackLogReader) _setSourcePathLineNumberForPCAddressRange(path objectivec.IObject, number uint32, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setSourcePath:lineNumber:forPCAddressRange:"), path, number, range_)
}

// SetSourcePathLineNumberForPCAddressRange is an exported wrapper for the private method _setSourcePathLineNumberForPCAddressRange.
func (d DvtVMUGraphStackLogReader) SetSourcePathLineNumberForPCAddressRange(path objectivec.IObject, number uint32, range_ unsafe.Pointer) error {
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
func (d DvtVMUGraphStackLogReader) _parseSourceInfoStringIntoComponents(string_ objectivec.IObject, components *uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_parseSourceInfoString:intoComponents:"), string_, unsafe.Pointer(components))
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
func (d DvtVMUGraphStackLogReader) SourceLineRangeContainingPCaddress(pcaddress uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("sourceLineRangeContainingPCaddress:"), pcaddress)
	return rv
}
func (d DvtVMUGraphStackLogReader) ContainsTimestampsByNode() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("containsTimestampsByNode"))
	return rv
}
func (d DvtVMUGraphStackLogReader) StackIDForNode(node uint32) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("stackIDForNode:"), node)
	return rv
}
func (d DvtVMUGraphStackLogReader) TimestampForNode(node uint32) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("timestampForNode:"), node)
	return rv
}
func (d DvtVMUGraphStackLogReader) InitWithCoreSymbolicatorGraphDebugTimerZonesZonesCount(core objectivec.IObject, symbolicator unsafe.Pointer, graph objectivec.IObject, timer objectivec.IObject, zones *uintptr, count uint32) DvtVMUGraphStackLogReader {
	rv := objc.SendIfResponds[DvtVMUGraphStackLogReader](d.ID, objc.Sel("initWithCore:symbolicator:graph:debugTimer:zones:zonesCount:"), core, symbolicator, graph, timer, zones, count)
	return rv
}
func (d DvtVMUGraphStackLogReader) InitWithTaskSymbolicatorGraphDebugTimerCollectDisklogs(task objectivec.IObject, symbolicator unsafe.Pointer, graph objectivec.IObject, timer objectivec.IObject, disklogs bool) DvtVMUGraphStackLogReader {
	rv := objc.SendIfResponds[DvtVMUGraphStackLogReader](d.ID, objc.Sel("initWithTask:symbolicator:graph:debugTimer:collectDisklogs:"), task, symbolicator, graph, timer, disklogs)
	return rv
}

func (_DvtVMUGraphStackLogReaderClass DvtVMUGraphStackLogReaderClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUGraphStackLogReaderClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DvtVMUGraphStackLogReader) Graph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("graph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
func (d DvtVMUGraphStackLogReader) SetGraph(value IDvtVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGraph:"), value)
}
func (d DvtVMUGraphStackLogReader) DiskLogs() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("diskLogs"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DvtVMUGraphStackLogReader) SetDiskLogs(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDiskLogs:"), value)
}
func (d DvtVMUGraphStackLogReader) MaxTimestampDelta() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("maxTimestampDelta"))
	return rv
}
func (d DvtVMUGraphStackLogReader) MslRecordsCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("mslRecordsCount"))
	return rv
}
