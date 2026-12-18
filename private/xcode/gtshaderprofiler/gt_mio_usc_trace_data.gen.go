// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMioUSCTraceData] class.
var (
	_GTMioUSCTraceDataClass     GTMioUSCTraceDataClass
	_GTMioUSCTraceDataClassOnce sync.Once
)

func getGTMioUSCTraceDataClass() GTMioUSCTraceDataClass {
	_GTMioUSCTraceDataClassOnce.Do(func() {
		_GTMioUSCTraceDataClass = GTMioUSCTraceDataClass{class: objc.GetClass("GTMioUSCTraceData")}
	})
	return _GTMioUSCTraceDataClass
}

// GetGTMioUSCTraceDataClass returns the class object for GTMioUSCTraceData.
func GetGTMioUSCTraceDataClass() GTMioUSCTraceDataClass {
	return getGTMioUSCTraceDataClass()
}

type GTMioUSCTraceDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMioUSCTraceDataClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMioUSCTraceDataClass) Alloc() GTMioUSCTraceData {
	rv := objc.SendIfResponds[GTMioUSCTraceData](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMioUSCTraceData.BinaryTrace]
//   - [GTMioUSCTraceData.BinaryTraceCount]
//   - [GTMioUSCTraceData.ChildCliqueOfClique]
//   - [GTMioUSCTraceData.CliqueFirstPCCount]
//   - [GTMioUSCTraceData.CliqueFirstPCs]
//   - [GTMioUSCTraceData.Cliques]
//   - [GTMioUSCTraceData.CliquesCount]
//   - [GTMioUSCTraceData.CostCount]
//   - [GTMioUSCTraceData.CostForScopeScopeIdentifierCost]
//   - [GTMioUSCTraceData.Costs]
//   - [GTMioUSCTraceData.DatabaseInternal]
//   - [GTMioUSCTraceData.DrawTrace]
//   - [GTMioUSCTraceData.DrawTraceCount]
//   - [GTMioUSCTraceData.EnumerateCliquesForTimeRangeBeginEndEnumerator]
//   - [GTMioUSCTraceData.EnumerateInstructionTracesForCliqueRequiresTimestampsEnumerator]
//   - [GTMioUSCTraceData.EnumerateKickAtFunctionIndexEnumerator]
//   - [GTMioUSCTraceData.EnumerateKickCliquesEnumerator]
//   - [GTMioUSCTraceData.EnumerateKickCliquesAtFunctionIndexDataMasterEnumerator]
//   - [GTMioUSCTraceData.EnumerateKickTilesEnumerator]
//   - [GTMioUSCTraceData.EnumerateKickTilesAtFunctionIndexDataMasterEnumerator]
//   - [GTMioUSCTraceData.EnumerateKicksForEncoderCallback]
//   - [GTMioUSCTraceData.EnumerateTileCliquesEnumerator]
//   - [GTMioUSCTraceData.FirstBinaryAddressForCliqueAtIndex]
//   - [GTMioUSCTraceData.FirstBinaryIndexForCliqueAtIndex]
//   - [GTMioUSCTraceData.FirstPCForCliqueAtIndex]
//   - [GTMioUSCTraceData.Index]
//   - [GTMioUSCTraceData.InstructionCountForScopeScopeIdentifierDataMaster]
//   - [GTMioUSCTraceData.InstructionTraceInfoForClique]
//   - [GTMioUSCTraceData.InstructionTraceInfoForCliqueAtIndex]
//   - [GTMioUSCTraceData.KickCliqueIndexes]
//   - [GTMioUSCTraceData.KickCliqueIndexesCount]
//   - [GTMioUSCTraceData.KickDurationForEncoder]
//   - [GTMioUSCTraceData.KickDurationForEncoderDataMaster]
//   - [GTMioUSCTraceData.KickTileIndexes]
//   - [GTMioUSCTraceData.KickTileIndexesCount]
//   - [GTMioUSCTraceData.Kicks]
//   - [GTMioUSCTraceData.KicksCount]
//   - [GTMioUSCTraceData.MGPUIndex]
//   - [GTMioUSCTraceData.PcForInstructionBinaryIndex]
//   - [GTMioUSCTraceData.PipelineStateIdForCliqueAtIndex]
//   - [GTMioUSCTraceData.TileCliqueIndexes]
//   - [GTMioUSCTraceData.TileCliqueIndexesCount]
//   - [GTMioUSCTraceData.Tiles]
//   - [GTMioUSCTraceData.TilesCount]
//   - [GTMioUSCTraceData.TimelineCounters]
//   - [GTMioUSCTraceData.TotalCostForScopeScopeIdentifierDataMaster]
//   - [GTMioUSCTraceData.TraceData]
//   - [GTMioUSCTraceData.UscCost]
//   - [GTMioUSCTraceData.InitWithUSCDataMGPUIndexParent]
//   - [GTMioUSCTraceData.DebugDescription]
//   - [GTMioUSCTraceData.Description]
//   - [GTMioUSCTraceData.Hash]
//   - [GTMioUSCTraceData.Superclass]
type GTMioUSCTraceData struct {
	objectivec.Object
}

// GTMioUSCTraceDataFromID constructs a [GTMioUSCTraceData] from an objc.ID.
func GTMioUSCTraceDataFromID(id objc.ID) GTMioUSCTraceData {
	return GTMioUSCTraceData{objectivec.Object{ID: id}}
}

// Ensure GTMioUSCTraceData implements IGTMioUSCTraceData.
var _ IGTMioUSCTraceData = GTMioUSCTraceData{}

// An interface definition for the [GTMioUSCTraceData] class.
//
// # Methods
//
//   - [IGTMioUSCTraceData.BinaryTrace]
//   - [IGTMioUSCTraceData.BinaryTraceCount]
//   - [IGTMioUSCTraceData.ChildCliqueOfClique]
//   - [IGTMioUSCTraceData.CliqueFirstPCCount]
//   - [IGTMioUSCTraceData.CliqueFirstPCs]
//   - [IGTMioUSCTraceData.Cliques]
//   - [IGTMioUSCTraceData.CliquesCount]
//   - [IGTMioUSCTraceData.CostCount]
//   - [IGTMioUSCTraceData.CostForScopeScopeIdentifierCost]
//   - [IGTMioUSCTraceData.Costs]
//   - [IGTMioUSCTraceData.DatabaseInternal]
//   - [IGTMioUSCTraceData.DrawTrace]
//   - [IGTMioUSCTraceData.DrawTraceCount]
//   - [IGTMioUSCTraceData.EnumerateCliquesForTimeRangeBeginEndEnumerator]
//   - [IGTMioUSCTraceData.EnumerateInstructionTracesForCliqueRequiresTimestampsEnumerator]
//   - [IGTMioUSCTraceData.EnumerateKickAtFunctionIndexEnumerator]
//   - [IGTMioUSCTraceData.EnumerateKickCliquesEnumerator]
//   - [IGTMioUSCTraceData.EnumerateKickCliquesAtFunctionIndexDataMasterEnumerator]
//   - [IGTMioUSCTraceData.EnumerateKickTilesEnumerator]
//   - [IGTMioUSCTraceData.EnumerateKickTilesAtFunctionIndexDataMasterEnumerator]
//   - [IGTMioUSCTraceData.EnumerateKicksForEncoderCallback]
//   - [IGTMioUSCTraceData.EnumerateTileCliquesEnumerator]
//   - [IGTMioUSCTraceData.FirstBinaryAddressForCliqueAtIndex]
//   - [IGTMioUSCTraceData.FirstBinaryIndexForCliqueAtIndex]
//   - [IGTMioUSCTraceData.FirstPCForCliqueAtIndex]
//   - [IGTMioUSCTraceData.Index]
//   - [IGTMioUSCTraceData.InstructionCountForScopeScopeIdentifierDataMaster]
//   - [IGTMioUSCTraceData.InstructionTraceInfoForClique]
//   - [IGTMioUSCTraceData.InstructionTraceInfoForCliqueAtIndex]
//   - [IGTMioUSCTraceData.KickCliqueIndexes]
//   - [IGTMioUSCTraceData.KickCliqueIndexesCount]
//   - [IGTMioUSCTraceData.KickDurationForEncoder]
//   - [IGTMioUSCTraceData.KickDurationForEncoderDataMaster]
//   - [IGTMioUSCTraceData.KickTileIndexes]
//   - [IGTMioUSCTraceData.KickTileIndexesCount]
//   - [IGTMioUSCTraceData.Kicks]
//   - [IGTMioUSCTraceData.KicksCount]
//   - [IGTMioUSCTraceData.MGPUIndex]
//   - [IGTMioUSCTraceData.PcForInstructionBinaryIndex]
//   - [IGTMioUSCTraceData.PipelineStateIdForCliqueAtIndex]
//   - [IGTMioUSCTraceData.TileCliqueIndexes]
//   - [IGTMioUSCTraceData.TileCliqueIndexesCount]
//   - [IGTMioUSCTraceData.Tiles]
//   - [IGTMioUSCTraceData.TilesCount]
//   - [IGTMioUSCTraceData.TimelineCounters]
//   - [IGTMioUSCTraceData.TotalCostForScopeScopeIdentifierDataMaster]
//   - [IGTMioUSCTraceData.TraceData]
//   - [IGTMioUSCTraceData.UscCost]
//   - [IGTMioUSCTraceData.InitWithUSCDataMGPUIndexParent]
//   - [IGTMioUSCTraceData.DebugDescription]
//   - [IGTMioUSCTraceData.Description]
//   - [IGTMioUSCTraceData.Hash]
//   - [IGTMioUSCTraceData.Superclass]
type IGTMioUSCTraceData interface {
	objectivec.IObject

	// Topic: Methods

	BinaryTrace() *GTMioBinaryTrace
	BinaryTraceCount() uint64
	ChildCliqueOfClique(clique *GTMioUSCCliqueMetadata) *GTMioUSCCliqueMetadata
	CliqueFirstPCCount() uint64
	CliqueFirstPCs() unsafe.Pointer
	Cliques() *GTMioUSCCliqueMetadata
	CliquesCount() uint64
	CostCount() uint64
	CostForScopeScopeIdentifierCost(scope uint16, identifier uint64, cost *GTMioCostInfo) bool
	Costs() *GTMioCostInfo
	DatabaseInternal() uint64
	DrawTrace() *GTMioDrawTrace
	DrawTraceCount() uint64
	EnumerateCliquesForTimeRangeBeginEndEnumerator(begin uint64, end uint64, enumerator VoidHandler)
	EnumerateInstructionTracesForCliqueRequiresTimestampsEnumerator(clique *GTMioUSCCliqueMetadata, timestamps bool, enumerator VoidHandler)
	EnumerateKickAtFunctionIndexEnumerator(index uint32, enumerator VoidHandler)
	EnumerateKickCliquesEnumerator(cliques *GTMioUSCKickMetadata, enumerator VoidHandler)
	EnumerateKickCliquesAtFunctionIndexDataMasterEnumerator(index uint32, master uint16, enumerator VoidHandler)
	EnumerateKickTilesEnumerator(tiles *GTMioUSCKickMetadata, enumerator VoidHandler)
	EnumerateKickTilesAtFunctionIndexDataMasterEnumerator(index uint32, master uint16, enumerator VoidHandler)
	EnumerateKicksForEncoderCallback(encoder uint32, callback VoidHandler)
	EnumerateTileCliquesEnumerator(cliques *GTMioUSCTileMetadata, enumerator VoidHandler)
	FirstBinaryAddressForCliqueAtIndex(index uint32) uint64
	FirstBinaryIndexForCliqueAtIndex(index uint32) uint32
	FirstPCForCliqueAtIndex(index uint32) uint64
	Index() uint64
	InstructionCountForScopeScopeIdentifierDataMaster(scope uint16, identifier uint64, master uint16) uint64
	InstructionTraceInfoForClique(clique *GTMioUSCCliqueMetadata) *GTMioUSCInstructionTraceInfo
	InstructionTraceInfoForCliqueAtIndex(index uint32) *GTMioUSCInstructionTraceInfo
	KickCliqueIndexes() unsafe.Pointer
	KickCliqueIndexesCount() uint64
	KickDurationForEncoder(encoder uint32) uint64
	KickDurationForEncoderDataMaster(encoder uint32, master uint16) uint64
	KickTileIndexes() unsafe.Pointer
	KickTileIndexesCount() uint64
	Kicks() *GTMioUSCKickMetadata
	KicksCount() uint64
	MGPUIndex() uint64
	PcForInstructionBinaryIndex(instruction uint32, index uint32) uint64
	PipelineStateIdForCliqueAtIndex(index uint32) uint64
	TileCliqueIndexes() unsafe.Pointer
	TileCliqueIndexesCount() uint64
	Tiles() *GTMioUSCTileMetadata
	TilesCount() uint64
	TimelineCounters() IGTMioTimelineCounters
	TotalCostForScopeScopeIdentifierDataMaster(scope uint16, identifier uint64, master uint16) float64
	TraceData() unsafe.Pointer
	UscCost() *GTMioCostInfo
	InitWithUSCDataMGPUIndexParent(uSCData unsafe.Pointer, gPUIndex uint64, parent objectivec.IObject) GTMioUSCTraceData
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTMioUSCTraceData) Init() GTMioUSCTraceData {
	rv := objc.SendIfResponds[GTMioUSCTraceData](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMioUSCTraceData) Autorelease() GTMioUSCTraceData {
	rv := objc.SendIfResponds[GTMioUSCTraceData](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMioUSCTraceData creates a new GTMioUSCTraceData instance.
func NewGTMioUSCTraceData() GTMioUSCTraceData {
	class := getGTMioUSCTraceDataClass()
	rv := objc.SendIfResponds[GTMioUSCTraceData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMioUSCTraceDataWithUSCDataMGPUIndexParent(uSCData unsafe.Pointer, gPUIndex uint64, parent objectivec.IObject) GTMioUSCTraceData {
	instance := getGTMioUSCTraceDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithUSCData:mGPUIndex:parent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioUSCTraceData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithUSCData:mGPUIndex:parent:"), uSCData, gPUIndex, parent)
	return GTMioUSCTraceDataFromID(rv)
}

func (g GTMioUSCTraceData) ChildCliqueOfClique(clique *GTMioUSCCliqueMetadata) *GTMioUSCCliqueMetadata {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("childCliqueOfClique:"), unsafe.Pointer(clique))
	return (*GTMioUSCCliqueMetadata)(rv)
}
func (g GTMioUSCTraceData) CostForScopeScopeIdentifierCost(scope uint16, identifier uint64, cost *GTMioCostInfo) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("costForScope:scopeIdentifier:cost:"), scope, identifier, unsafe.Pointer(cost))
	return rv
}
func (g GTMioUSCTraceData) EnumerateCliquesForTimeRangeBeginEndEnumerator(begin uint64, end uint64, enumerator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(enumerator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateCliquesForTimeRangeBegin:end:enumerator:"), begin, end, _block2)
}
func (g GTMioUSCTraceData) EnumerateInstructionTracesForCliqueRequiresTimestampsEnumerator(clique *GTMioUSCCliqueMetadata, timestamps bool, enumerator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(enumerator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateInstructionTracesForClique:requiresTimestamps:enumerator:"), clique, timestamps, _block2)
}
func (g GTMioUSCTraceData) EnumerateKickAtFunctionIndexEnumerator(index uint32, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateKickAtFunctionIndex:enumerator:"), index, _block1)
}
func (g GTMioUSCTraceData) EnumerateKickCliquesEnumerator(cliques *GTMioUSCKickMetadata, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateKickCliques:enumerator:"), cliques, _block1)
}
func (g GTMioUSCTraceData) EnumerateKickCliquesAtFunctionIndexDataMasterEnumerator(index uint32, master uint16, enumerator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(enumerator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateKickCliquesAtFunctionIndex:dataMaster:enumerator:"), index, master, _block2)
}
func (g GTMioUSCTraceData) EnumerateKickTilesEnumerator(tiles *GTMioUSCKickMetadata, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateKickTiles:enumerator:"), tiles, _block1)
}
func (g GTMioUSCTraceData) EnumerateKickTilesAtFunctionIndexDataMasterEnumerator(index uint32, master uint16, enumerator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(enumerator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateKickTilesAtFunctionIndex:dataMaster:enumerator:"), index, master, _block2)
}
func (g GTMioUSCTraceData) EnumerateKicksForEncoderCallback(encoder uint32, callback VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(callback)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateKicksForEncoder:callback:"), encoder, _block1)
}
func (g GTMioUSCTraceData) EnumerateTileCliquesEnumerator(cliques *GTMioUSCTileMetadata, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateTileCliques:enumerator:"), cliques, _block1)
}
func (g GTMioUSCTraceData) FirstBinaryAddressForCliqueAtIndex(index uint32) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("firstBinaryAddressForCliqueAtIndex:"), index)
	return rv
}
func (g GTMioUSCTraceData) FirstBinaryIndexForCliqueAtIndex(index uint32) uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("firstBinaryIndexForCliqueAtIndex:"), index)
	return rv
}
func (g GTMioUSCTraceData) FirstPCForCliqueAtIndex(index uint32) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("firstPCForCliqueAtIndex:"), index)
	return rv
}
func (g GTMioUSCTraceData) InstructionCountForScopeScopeIdentifierDataMaster(scope uint16, identifier uint64, master uint16) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("instructionCountForScope:scopeIdentifier:dataMaster:"), scope, identifier, master)
	return rv
}
func (g GTMioUSCTraceData) InstructionTraceInfoForClique(clique *GTMioUSCCliqueMetadata) *GTMioUSCInstructionTraceInfo {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("instructionTraceInfoForClique:"), unsafe.Pointer(clique))
	return (*GTMioUSCInstructionTraceInfo)(rv)
}
func (g GTMioUSCTraceData) InstructionTraceInfoForCliqueAtIndex(index uint32) *GTMioUSCInstructionTraceInfo {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("instructionTraceInfoForCliqueAtIndex:"), index)
	return (*GTMioUSCInstructionTraceInfo)(rv)
}
func (g GTMioUSCTraceData) KickDurationForEncoder(encoder uint32) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("kickDurationForEncoder:"), encoder)
	return rv
}
func (g GTMioUSCTraceData) KickDurationForEncoderDataMaster(encoder uint32, master uint16) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("kickDurationForEncoder:dataMaster:"), encoder, master)
	return rv
}
func (g GTMioUSCTraceData) PcForInstructionBinaryIndex(instruction uint32, index uint32) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pcForInstruction:binaryIndex:"), instruction, index)
	return rv
}
func (g GTMioUSCTraceData) PipelineStateIdForCliqueAtIndex(index uint32) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pipelineStateIdForCliqueAtIndex:"), index)
	return rv
}
func (g GTMioUSCTraceData) TotalCostForScopeScopeIdentifierDataMaster(scope uint16, identifier uint64, master uint16) float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("totalCostForScope:scopeIdentifier:dataMaster:"), scope, identifier, master)
	return rv
}
func (g GTMioUSCTraceData) InitWithUSCDataMGPUIndexParent(uSCData unsafe.Pointer, gPUIndex uint64, parent objectivec.IObject) GTMioUSCTraceData {
	rv := objc.SendIfResponds[GTMioUSCTraceData](g.ID, objc.Sel("initWithUSCData:mGPUIndex:parent:"), uSCData, gPUIndex, parent)
	return rv
}

func (g GTMioUSCTraceData) BinaryTrace() *GTMioBinaryTrace {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("binaryTrace"))
	return (*GTMioBinaryTrace)(rv)
}
func (g GTMioUSCTraceData) BinaryTraceCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("binaryTraceCount"))
	return rv
}
func (g GTMioUSCTraceData) CliqueFirstPCCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("cliqueFirstPCCount"))
	return rv
}
func (g GTMioUSCTraceData) CliqueFirstPCs() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("cliqueFirstPCs"))
	return rv
}
func (g GTMioUSCTraceData) Cliques() *GTMioUSCCliqueMetadata {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("cliques"))
	return (*GTMioUSCCliqueMetadata)(rv)
}
func (g GTMioUSCTraceData) CliquesCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("cliquesCount"))
	return rv
}
func (g GTMioUSCTraceData) CostCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("costCount"))
	return rv
}
func (g GTMioUSCTraceData) Costs() *GTMioCostInfo {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("costs"))
	return (*GTMioCostInfo)(rv)
}
func (g GTMioUSCTraceData) DatabaseInternal() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("databaseInternal"))
	return rv
}
func (g GTMioUSCTraceData) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMioUSCTraceData) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMioUSCTraceData) DrawTrace() *GTMioDrawTrace {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("drawTrace"))
	return (*GTMioDrawTrace)(rv)
}
func (g GTMioUSCTraceData) DrawTraceCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("drawTraceCount"))
	return rv
}
func (g GTMioUSCTraceData) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTMioUSCTraceData) Index() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("index"))
	return rv
}
func (g GTMioUSCTraceData) KickCliqueIndexes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("kickCliqueIndexes"))
	return rv
}
func (g GTMioUSCTraceData) KickCliqueIndexesCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("kickCliqueIndexesCount"))
	return rv
}
func (g GTMioUSCTraceData) KickTileIndexes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("kickTileIndexes"))
	return rv
}
func (g GTMioUSCTraceData) KickTileIndexesCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("kickTileIndexesCount"))
	return rv
}
func (g GTMioUSCTraceData) Kicks() *GTMioUSCKickMetadata {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("kicks"))
	return (*GTMioUSCKickMetadata)(rv)
}
func (g GTMioUSCTraceData) KicksCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("kicksCount"))
	return rv
}
func (g GTMioUSCTraceData) MGPUIndex() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("mGPUIndex"))
	return rv
}
func (g GTMioUSCTraceData) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
func (g GTMioUSCTraceData) TileCliqueIndexes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("tileCliqueIndexes"))
	return rv
}
func (g GTMioUSCTraceData) TileCliqueIndexesCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("tileCliqueIndexesCount"))
	return rv
}
func (g GTMioUSCTraceData) Tiles() *GTMioUSCTileMetadata {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("tiles"))
	return (*GTMioUSCTileMetadata)(rv)
}
func (g GTMioUSCTraceData) TilesCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("tilesCount"))
	return rv
}
func (g GTMioUSCTraceData) TimelineCounters() IGTMioTimelineCounters {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("timelineCounters"))
	return GTMioTimelineCountersFromID(objc.ID(rv))
}
func (g GTMioUSCTraceData) TraceData() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("traceData"))
	return rv
}
func (g GTMioUSCTraceData) UscCost() *GTMioCostInfo {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("uscCost"))
	return (*GTMioCostInfo)(rv)
}

// EnumerateCliquesForTimeRangeBeginEndEnumeratorSync is a synchronous wrapper around [GTMioUSCTraceData.EnumerateCliquesForTimeRangeBeginEndEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioUSCTraceData) EnumerateCliquesForTimeRangeBeginEndEnumeratorSync(ctx context.Context, begin uint64, end uint64) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateCliquesForTimeRangeBeginEndEnumerator(begin, end, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateInstructionTracesForCliqueRequiresTimestampsEnumeratorSync is a synchronous wrapper around [GTMioUSCTraceData.EnumerateInstructionTracesForCliqueRequiresTimestampsEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioUSCTraceData) EnumerateInstructionTracesForCliqueRequiresTimestampsEnumeratorSync(ctx context.Context, clique *GTMioUSCCliqueMetadata, timestamps bool) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateInstructionTracesForCliqueRequiresTimestampsEnumerator(clique, timestamps, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateKickAtFunctionIndexEnumeratorSync is a synchronous wrapper around [GTMioUSCTraceData.EnumerateKickAtFunctionIndexEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioUSCTraceData) EnumerateKickAtFunctionIndexEnumeratorSync(ctx context.Context, index uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateKickAtFunctionIndexEnumerator(index, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateKickCliquesEnumeratorSync is a synchronous wrapper around [GTMioUSCTraceData.EnumerateKickCliquesEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioUSCTraceData) EnumerateKickCliquesEnumeratorSync(ctx context.Context, cliques *GTMioUSCKickMetadata) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateKickCliquesEnumerator(cliques, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateKickCliquesAtFunctionIndexDataMasterEnumeratorSync is a synchronous wrapper around [GTMioUSCTraceData.EnumerateKickCliquesAtFunctionIndexDataMasterEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioUSCTraceData) EnumerateKickCliquesAtFunctionIndexDataMasterEnumeratorSync(ctx context.Context, index uint32, master uint16) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateKickCliquesAtFunctionIndexDataMasterEnumerator(index, master, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateKickTilesEnumeratorSync is a synchronous wrapper around [GTMioUSCTraceData.EnumerateKickTilesEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioUSCTraceData) EnumerateKickTilesEnumeratorSync(ctx context.Context, tiles *GTMioUSCKickMetadata) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateKickTilesEnumerator(tiles, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateKickTilesAtFunctionIndexDataMasterEnumeratorSync is a synchronous wrapper around [GTMioUSCTraceData.EnumerateKickTilesAtFunctionIndexDataMasterEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioUSCTraceData) EnumerateKickTilesAtFunctionIndexDataMasterEnumeratorSync(ctx context.Context, index uint32, master uint16) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateKickTilesAtFunctionIndexDataMasterEnumerator(index, master, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateKicksForEncoderCallbackSync is a synchronous wrapper around [GTMioUSCTraceData.EnumerateKicksForEncoderCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioUSCTraceData) EnumerateKicksForEncoderCallbackSync(ctx context.Context, encoder uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateKicksForEncoderCallback(encoder, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateTileCliquesEnumeratorSync is a synchronous wrapper around [GTMioUSCTraceData.EnumerateTileCliquesEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioUSCTraceData) EnumerateTileCliquesEnumeratorSync(ctx context.Context, cliques *GTMioUSCTileMetadata) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateTileCliquesEnumerator(cliques, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
