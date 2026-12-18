// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMioTraceData] class.
var (
	_GTMioTraceDataClass     GTMioTraceDataClass
	_GTMioTraceDataClassOnce sync.Once
)

func getGTMioTraceDataClass() GTMioTraceDataClass {
	_GTMioTraceDataClassOnce.Do(func() {
		_GTMioTraceDataClass = GTMioTraceDataClass{class: objc.GetClass("GTMioTraceData")}
	})
	return _GTMioTraceDataClass
}

// GetGTMioTraceDataClass returns the class object for GTMioTraceData.
func GetGTMioTraceDataClass() GTMioTraceDataClass {
	return getGTMioTraceDataClass()
}

type GTMioTraceDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMioTraceDataClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMioTraceDataClass) Alloc() GTMioTraceData {
	rv := objc.SendIfResponds[GTMioTraceData](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMioTraceData.LLVMConnectionHeld]
//   - [GTMioTraceData._storeError]
//   - [GTMioTraceData.ArchiveToFileCompressDataError]
//   - [GTMioTraceData.ArchivedDataError]
//   - [GTMioTraceData.Binaries]
//   - [GTMioTraceData.BinaryForDrawProgramType]
//   - [GTMioTraceData.BinaryForPipelineStateProgramType]
//   - [GTMioTraceData.BuildNonOverlappingCounters]
//   - [GTMioTraceData.Cancel]
//   - [GTMioTraceData.CancelToken]
//   - [GTMioTraceData.CliqueFromCliqueIndex]
//   - [GTMioTraceData.ComputePositionCount]
//   - [GTMioTraceData.ComputePositions]
//   - [GTMioTraceData.ConsistentStateAchieved]
//   - [GTMioTraceData.CostCount]
//   - [GTMioTraceData.CostForContextCost]
//   - [GTMioTraceData.CostForLevelLevelIdentifierScopeScopeIdentifierCost]
//   - [GTMioTraceData.CostForScopeScopeIdentifierCost]
//   - [GTMioTraceData.CostTimeline]
//   - [GTMioTraceData.Costs]
//   - [GTMioTraceData.DrawCount]
//   - [GTMioTraceData.DrawTraceCount]
//   - [GTMioTraceData.DrawTraces]
//   - [GTMioTraceData.Draws]
//   - [GTMioTraceData.DurationForDrawDataMaster]
//   - [GTMioTraceData.EncodeWithCoder]
//   - [GTMioTraceData.EncoderCount]
//   - [GTMioTraceData.EncoderFromFunctionIndex]
//   - [GTMioTraceData.Encoders]
//   - [GTMioTraceData.EnumerateBinariesForDrawEnumerator]
//   - [GTMioTraceData.EnumerateBinariesForEncoderEnumerator]
//   - [GTMioTraceData.EnumerateBinariesForForCliqueAtIndexUscIndexEnumerator]
//   - [GTMioTraceData.EnumerateBinariesForPipelineStateEnumerator]
//   - [GTMioTraceData.EnumerateBinaryRangesForCliqueUscDataEnumerator]
//   - [GTMioTraceData.EnumerateBinaryRangesForCliqueAtIndexUscIndexEnumerator]
//   - [GTMioTraceData.EnumerateDrawsForEncoderEnumerator]
//   - [GTMioTraceData.EnumerateDrawsForPipelineStateEnumerator]
//   - [GTMioTraceData.EnumerateEncoders]
//   - [GTMioTraceData.EnumerateInstructionsForCliqueUscDataEnumerator]
//   - [GTMioTraceData.EnumerateInstructionsForCliqueAtIndexUscIndexEnumerator]
//   - [GTMioTraceData.EnumerateKickAtFunctionIndexEnumerator]
//   - [GTMioTraceData.EnumeratePipelineStates]
//   - [GTMioTraceData.EnumerateUniqueTracesForBinaryEnumerator]
//   - [GTMioTraceData.ExecutionHistoryForCliqueUscIndexDelegate]
//   - [GTMioTraceData.ExecutionHistoryForDrawProgramTypeDelegateProgressController]
//   - [GTMioTraceData.ExecutionHistoryForPipelineStateProgramTypeDelegateProgressController]
//   - [GTMioTraceData.FragmentPositionCount]
//   - [GTMioTraceData.FragmentPositions]
//   - [GTMioTraceData.GpuCost]
//   - [GTMioTraceData.GpuInfo]
//   - [GTMioTraceData.GpuTime]
//   - [GTMioTraceData.HandleBatchIdFilteredData]
//   - [GTMioTraceData.HandlePerDrawRawCounterData]
//   - [GTMioTraceData.HasSeparateCostsTimeline]
//   - [GTMioTraceData.InstructionCountForScopeScopeIdentifierDataMaster]
//   - [GTMioTraceData.IsMio]
//   - [GTMioTraceData.KickDurationForEncoder]
//   - [GTMioTraceData.KickDurationForEncoderDataMaster]
//   - [GTMioTraceData.Kicks]
//   - [GTMioTraceData.KicksCount]
//   - [GTMioTraceData.LoadCostTimeline]
//   - [GTMioTraceData.LoadTimeline]
//   - [GTMioTraceData.LoadingCostTimeline]
//   - [GTMioTraceData.LoadingProgress]
//   - [GTMioTraceData.MGPUs]
//   - [GTMioTraceData.MetalFXCallDuration]
//   - [GTMioTraceData.NonOverlappingCounters]
//   - [GTMioTraceData.NonOverlappingTimeline]
//   - [GTMioTraceData.NumDrawsForPipelineState]
//   - [GTMioTraceData.ObservePerDrawCounterUpdates]
//   - [GTMioTraceData.OverlappingTimeline]
//   - [GTMioTraceData.PipelineStateCount]
//   - [GTMioTraceData.ProfiledState]
//   - [GTMioTraceData.RequestCostTimeline]
//   - [GTMioTraceData.RiaTraceCount]
//   - [GTMioTraceData.RiaTraces]
//   - [GTMioTraceData.ShaderBinaryInfo]
//   - [GTMioTraceData.ShaderBinaryInfoCount]
//   - [GTMioTraceData.StreamData]
//   - [GTMioTraceData.SyncedBatchIDObserverCopy]
//   - [GTMioTraceData.TimelineCounters]
//   - [GTMioTraceData.TimestampBegin]
//   - [GTMioTraceData.TimestampEnd]
//   - [GTMioTraceData.TotalCostForScopeScopeIdentifierDataMaster]
//   - [GTMioTraceData.UnixTimestamp]
//   - [GTMioTraceData.Uscs]
//   - [GTMioTraceData.UseMinimumTracingMode]
//   - [GTMioTraceData.InitWithArchivedDataError]
//   - [GTMioTraceData.InitWithCoder]
//   - [GTMioTraceData.InitWithStreamDataLlvmHelperPathOptions]
//   - [GTMioTraceData.InitWithTraceDatabaseDeallocator]
//   - [GTMioTraceData.Version]
type GTMioTraceData struct {
	objectivec.Object
}

// GTMioTraceDataFromID constructs a [GTMioTraceData] from an objc.ID.
func GTMioTraceDataFromID(id objc.ID) GTMioTraceData {
	return GTMioTraceData{objectivec.Object{ID: id}}
}

// Ensure GTMioTraceData implements IGTMioTraceData.
var _ IGTMioTraceData = GTMioTraceData{}

// An interface definition for the [GTMioTraceData] class.
//
// # Methods
//
//   - [IGTMioTraceData.LLVMConnectionHeld]
//   - [IGTMioTraceData._storeError]
//   - [IGTMioTraceData.ArchiveToFileCompressDataError]
//   - [IGTMioTraceData.ArchivedDataError]
//   - [IGTMioTraceData.Binaries]
//   - [IGTMioTraceData.BinaryForDrawProgramType]
//   - [IGTMioTraceData.BinaryForPipelineStateProgramType]
//   - [IGTMioTraceData.BuildNonOverlappingCounters]
//   - [IGTMioTraceData.Cancel]
//   - [IGTMioTraceData.CancelToken]
//   - [IGTMioTraceData.CliqueFromCliqueIndex]
//   - [IGTMioTraceData.ComputePositionCount]
//   - [IGTMioTraceData.ComputePositions]
//   - [IGTMioTraceData.ConsistentStateAchieved]
//   - [IGTMioTraceData.CostCount]
//   - [IGTMioTraceData.CostForContextCost]
//   - [IGTMioTraceData.CostForLevelLevelIdentifierScopeScopeIdentifierCost]
//   - [IGTMioTraceData.CostForScopeScopeIdentifierCost]
//   - [IGTMioTraceData.CostTimeline]
//   - [IGTMioTraceData.Costs]
//   - [IGTMioTraceData.DrawCount]
//   - [IGTMioTraceData.DrawTraceCount]
//   - [IGTMioTraceData.DrawTraces]
//   - [IGTMioTraceData.Draws]
//   - [IGTMioTraceData.DurationForDrawDataMaster]
//   - [IGTMioTraceData.EncodeWithCoder]
//   - [IGTMioTraceData.EncoderCount]
//   - [IGTMioTraceData.EncoderFromFunctionIndex]
//   - [IGTMioTraceData.Encoders]
//   - [IGTMioTraceData.EnumerateBinariesForDrawEnumerator]
//   - [IGTMioTraceData.EnumerateBinariesForEncoderEnumerator]
//   - [IGTMioTraceData.EnumerateBinariesForForCliqueAtIndexUscIndexEnumerator]
//   - [IGTMioTraceData.EnumerateBinariesForPipelineStateEnumerator]
//   - [IGTMioTraceData.EnumerateBinaryRangesForCliqueUscDataEnumerator]
//   - [IGTMioTraceData.EnumerateBinaryRangesForCliqueAtIndexUscIndexEnumerator]
//   - [IGTMioTraceData.EnumerateDrawsForEncoderEnumerator]
//   - [IGTMioTraceData.EnumerateDrawsForPipelineStateEnumerator]
//   - [IGTMioTraceData.EnumerateEncoders]
//   - [IGTMioTraceData.EnumerateInstructionsForCliqueUscDataEnumerator]
//   - [IGTMioTraceData.EnumerateInstructionsForCliqueAtIndexUscIndexEnumerator]
//   - [IGTMioTraceData.EnumerateKickAtFunctionIndexEnumerator]
//   - [IGTMioTraceData.EnumeratePipelineStates]
//   - [IGTMioTraceData.EnumerateUniqueTracesForBinaryEnumerator]
//   - [IGTMioTraceData.ExecutionHistoryForCliqueUscIndexDelegate]
//   - [IGTMioTraceData.ExecutionHistoryForDrawProgramTypeDelegateProgressController]
//   - [IGTMioTraceData.ExecutionHistoryForPipelineStateProgramTypeDelegateProgressController]
//   - [IGTMioTraceData.FragmentPositionCount]
//   - [IGTMioTraceData.FragmentPositions]
//   - [IGTMioTraceData.GpuCost]
//   - [IGTMioTraceData.GpuInfo]
//   - [IGTMioTraceData.GpuTime]
//   - [IGTMioTraceData.HandleBatchIdFilteredData]
//   - [IGTMioTraceData.HandlePerDrawRawCounterData]
//   - [IGTMioTraceData.HasSeparateCostsTimeline]
//   - [IGTMioTraceData.InstructionCountForScopeScopeIdentifierDataMaster]
//   - [IGTMioTraceData.IsMio]
//   - [IGTMioTraceData.KickDurationForEncoder]
//   - [IGTMioTraceData.KickDurationForEncoderDataMaster]
//   - [IGTMioTraceData.Kicks]
//   - [IGTMioTraceData.KicksCount]
//   - [IGTMioTraceData.LoadCostTimeline]
//   - [IGTMioTraceData.LoadTimeline]
//   - [IGTMioTraceData.LoadingCostTimeline]
//   - [IGTMioTraceData.LoadingProgress]
//   - [IGTMioTraceData.MGPUs]
//   - [IGTMioTraceData.MetalFXCallDuration]
//   - [IGTMioTraceData.NonOverlappingCounters]
//   - [IGTMioTraceData.NonOverlappingTimeline]
//   - [IGTMioTraceData.NumDrawsForPipelineState]
//   - [IGTMioTraceData.ObservePerDrawCounterUpdates]
//   - [IGTMioTraceData.OverlappingTimeline]
//   - [IGTMioTraceData.PipelineStateCount]
//   - [IGTMioTraceData.ProfiledState]
//   - [IGTMioTraceData.RequestCostTimeline]
//   - [IGTMioTraceData.RiaTraceCount]
//   - [IGTMioTraceData.RiaTraces]
//   - [IGTMioTraceData.ShaderBinaryInfo]
//   - [IGTMioTraceData.ShaderBinaryInfoCount]
//   - [IGTMioTraceData.StreamData]
//   - [IGTMioTraceData.SyncedBatchIDObserverCopy]
//   - [IGTMioTraceData.TimelineCounters]
//   - [IGTMioTraceData.TimestampBegin]
//   - [IGTMioTraceData.TimestampEnd]
//   - [IGTMioTraceData.TotalCostForScopeScopeIdentifierDataMaster]
//   - [IGTMioTraceData.UnixTimestamp]
//   - [IGTMioTraceData.Uscs]
//   - [IGTMioTraceData.UseMinimumTracingMode]
//   - [IGTMioTraceData.InitWithArchivedDataError]
//   - [IGTMioTraceData.InitWithCoder]
//   - [IGTMioTraceData.InitWithStreamDataLlvmHelperPathOptions]
//   - [IGTMioTraceData.InitWithTraceDatabaseDeallocator]
//   - [IGTMioTraceData.Version]
type IGTMioTraceData interface {
	objectivec.IObject

	// Topic: Methods

	LLVMConnectionHeld() bool
	_storeError(_store bool) (objectivec.IObject, error)
	ArchiveToFileCompressDataError(file objectivec.IObject, data bool) (bool, error)
	ArchivedDataError(data bool) (objectivec.IObject, error)
	Binaries() objectivec.IObject
	BinaryForDrawProgramType(draw uint32, type_ uint16) objectivec.IObject
	BinaryForPipelineStateProgramType(state uint64, type_ uint16) objectivec.IObject
	BuildNonOverlappingCounters(counters unsafe.Pointer)
	Cancel()
	CancelToken(token uint64)
	CliqueFromCliqueIndex(index *GTMioUSCCliqueIndex) *GTMioUSCCliqueMetadata
	ComputePositionCount() uint64
	ComputePositions() *GTMioCliqueComputePosition
	ConsistentStateAchieved() bool
	CostCount() uint64
	CostForContextCost(context *GTMioCostContext, cost *GTMioCostInfo) bool
	CostForLevelLevelIdentifierScopeScopeIdentifierCost(level uint16, identifier uint32, scope uint16, identifier2 uint64, cost *GTMioCostInfo) bool
	CostForScopeScopeIdentifierCost(scope uint16, identifier uint64, cost *GTMioCostInfo) bool
	CostTimeline() unsafe.Pointer
	Costs() *GTMioCostInfo
	DrawCount() uint64
	DrawTraceCount() uint64
	DrawTraces() *GTMioDrawTrace
	Draws() *GTMioDrawMetadata
	DurationForDrawDataMaster(draw uint32, master uint16) uint64
	EncodeWithCoder(coder foundation.INSCoder)
	EncoderCount() uint64
	EncoderFromFunctionIndex(index uint32) *GTMioEncoderMetadata
	Encoders() *GTMioEncoderMetadata
	EnumerateBinariesForDrawEnumerator(draw uint32, enumerator VoidHandler)
	EnumerateBinariesForEncoderEnumerator(encoder uint32, enumerator VoidHandler)
	EnumerateBinariesForForCliqueAtIndexUscIndexEnumerator(index uint32, index2 uint32, enumerator VoidHandler)
	EnumerateBinariesForPipelineStateEnumerator(state uint64, enumerator VoidHandler)
	EnumerateBinaryRangesForCliqueUscDataEnumerator(clique *GTMioUSCCliqueMetadata, data objectivec.IObject, enumerator VoidHandler)
	EnumerateBinaryRangesForCliqueAtIndexUscIndexEnumerator(index uint32, index2 uint32, enumerator VoidHandler)
	EnumerateDrawsForEncoderEnumerator(encoder uint32, enumerator VoidHandler)
	EnumerateDrawsForPipelineStateEnumerator(state uint64, enumerator VoidHandler)
	EnumerateEncoders(encoders VoidHandler)
	EnumerateInstructionsForCliqueUscDataEnumerator(clique *GTMioUSCCliqueMetadata, data objectivec.IObject, enumerator VoidHandler)
	EnumerateInstructionsForCliqueAtIndexUscIndexEnumerator(index uint32, index2 uint32, enumerator VoidHandler)
	EnumerateKickAtFunctionIndexEnumerator(index uint32, enumerator VoidHandler)
	EnumeratePipelineStates(states VoidHandler)
	EnumerateUniqueTracesForBinaryEnumerator(binary uint32, enumerator VoidHandler)
	ExecutionHistoryForCliqueUscIndexDelegate(clique uint32, index uint32, delegate objectivec.IObject)
	ExecutionHistoryForDrawProgramTypeDelegateProgressController(draw uint32, type_ uint16, delegate objectivec.IObject, controller objectivec.IObject)
	ExecutionHistoryForPipelineStateProgramTypeDelegateProgressController(state uint64, type_ uint16, delegate objectivec.IObject, controller objectivec.IObject)
	FragmentPositionCount() uint64
	FragmentPositions() *GTMioCliqueFragmentPosition
	GpuCost() *GTMioCostInfo
	GpuInfo() IGTMioGPUInfo
	GpuTime() uint64
	HandleBatchIdFilteredData(data objectivec.IObject)
	HandlePerDrawRawCounterData(data objectivec.IObject)
	HasSeparateCostsTimeline() bool
	InstructionCountForScopeScopeIdentifierDataMaster(scope uint16, identifier uint64, master uint16) uint64
	IsMio() bool
	KickDurationForEncoder(encoder uint32) uint64
	KickDurationForEncoderDataMaster(encoder uint32, master uint16) uint64
	Kicks() *GTMioKickTrace
	KicksCount() uint64
	LoadCostTimeline()
	LoadTimeline()
	LoadingCostTimeline() bool
	LoadingProgress() float64
	MGPUs() objectivec.IObject
	MetalFXCallDuration(duration uint64) uint64
	NonOverlappingCounters() IGTMioNonOverlappingCounters
	NonOverlappingTimeline() unsafe.Pointer
	NumDrawsForPipelineState(state uint64) uint64
	ObservePerDrawCounterUpdates(updates objectivec.IObject) objectivec.IObject
	OverlappingTimeline() unsafe.Pointer
	PipelineStateCount() uint64
	ProfiledState() uint32
	RequestCostTimeline(timeline VoidHandler) objectivec.IObject
	RiaTraceCount() uint64
	RiaTraces() *GTMioRIATrace
	ShaderBinaryInfo() *GTMioShaderBinaryInfo
	ShaderBinaryInfoCount() uint64
	StreamData() IGTShaderProfilerStreamData
	SyncedBatchIDObserverCopy() objectivec.IObject
	TimelineCounters() objectivec.IObject
	TimestampBegin() uint64
	TimestampEnd() uint64
	TotalCostForScopeScopeIdentifierDataMaster(scope uint16, identifier uint64, master uint16) float64
	UnixTimestamp() int64
	Uscs() objectivec.IObject
	UseMinimumTracingMode() bool
	InitWithArchivedDataError(data objectivec.IObject) (GTMioTraceData, error)
	InitWithCoder(coder foundation.INSCoder) GTMioTraceData
	InitWithStreamDataLlvmHelperPathOptions(data objectivec.IObject, path objectivec.IObject, options GTMioTraceDataBuilderOptions) GTMioTraceData
	InitWithTraceDatabaseDeallocator(database uint64, deallocator VoidHandler) GTMioTraceData
	Version() uint32
}

// Init initializes the instance.
func (g GTMioTraceData) Init() GTMioTraceData {
	rv := objc.SendIfResponds[GTMioTraceData](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMioTraceData) Autorelease() GTMioTraceData {
	rv := objc.SendIfResponds[GTMioTraceData](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMioTraceData creates a new GTMioTraceData instance.
func NewGTMioTraceData() GTMioTraceData {
	class := getGTMioTraceDataClass()
	rv := objc.SendIfResponds[GTMioTraceData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMioTraceDataWithArchivedDataError(data objectivec.IObject) (GTMioTraceData, error) {
	var errorPtr objc.ID
	instance := getGTMioTraceDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArchivedData:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioTraceData{}, &objc.UnrecognizedSelectorError{Selector: "initWithArchivedData:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchivedData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return GTMioTraceData{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return GTMioTraceData{}, objc.ErrInitFailed
	}
	return GTMioTraceDataFromID(rv), nil
}

func NewGTMioTraceDataWithCoder(coder objectivec.IObject) GTMioTraceData {
	instance := getGTMioTraceDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioTraceData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMioTraceDataFromID(rv)
}

func NewGTMioTraceDataWithStreamDataLlvmHelperPathOptions(data objectivec.IObject, path objectivec.IObject, options GTMioTraceDataBuilderOptions) GTMioTraceData {
	instance := getGTMioTraceDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStreamData:llvmHelperPath:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioTraceData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStreamData:llvmHelperPath:options:"), data, path, options)
	return GTMioTraceDataFromID(rv)
}

func (g GTMioTraceData) _storeError(_store bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_store:error:"), _store, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// StoreError is an exported wrapper for the private method _storeError.
func (g GTMioTraceData) StoreError(_store bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_store:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_store:error:"}
		return nil, err
	}
	return g._storeError(_store)
}

// CanStoreError reports whether the receiver responds to the private selector _store:error:.
func (g GTMioTraceData) CanStoreError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_store:error:"))
}
func (g GTMioTraceData) ArchiveToFileCompressDataError(file objectivec.IObject, data bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("archiveToFile:compressData:error:"), file, data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("archiveToFile:compressData:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTMioTraceData) ArchivedDataError(data bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("archivedData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTMioTraceData) Binaries() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("binaries"))
	return objectivec.Object{ID: rv}
}
func (g GTMioTraceData) BinaryForDrawProgramType(draw uint32, type_ uint16) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("binaryForDraw:programType:"), draw, type_)
	return objectivec.Object{ID: rv}
}
func (g GTMioTraceData) BinaryForPipelineStateProgramType(state uint64, type_ uint16) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("binaryForPipelineState:programType:"), state, type_)
	return objectivec.Object{ID: rv}
}
func (g GTMioTraceData) BuildNonOverlappingCounters(counters unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("buildNonOverlappingCounters:"), counters)
}
func (g GTMioTraceData) Cancel() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cancel"))
}
func (g GTMioTraceData) CancelToken(token uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cancelToken:"), token)
}
func (g GTMioTraceData) CliqueFromCliqueIndex(index *GTMioUSCCliqueIndex) *GTMioUSCCliqueMetadata {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("cliqueFromCliqueIndex:"), unsafe.Pointer(index))
	return (*GTMioUSCCliqueMetadata)(rv)
}
func (g GTMioTraceData) ComputePositionCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("computePositionCount"))
	return rv
}
func (g GTMioTraceData) ComputePositions() *GTMioCliqueComputePosition {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("computePositions"))
	return (*GTMioCliqueComputePosition)(rv)
}
func (g GTMioTraceData) CostCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("costCount"))
	return rv
}
func (g GTMioTraceData) CostForContextCost(context *GTMioCostContext, cost *GTMioCostInfo) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("costForContext:cost:"), unsafe.Pointer(context), unsafe.Pointer(cost))
	return rv
}
func (g GTMioTraceData) CostForLevelLevelIdentifierScopeScopeIdentifierCost(level uint16, identifier uint32, scope uint16, identifier2 uint64, cost *GTMioCostInfo) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("costForLevel:levelIdentifier:scope:scopeIdentifier:cost:"), level, identifier, scope, identifier2, unsafe.Pointer(cost))
	return rv
}
func (g GTMioTraceData) CostForScopeScopeIdentifierCost(scope uint16, identifier uint64, cost *GTMioCostInfo) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("costForScope:scopeIdentifier:cost:"), scope, identifier, unsafe.Pointer(cost))
	return rv
}
func (g GTMioTraceData) Costs() *GTMioCostInfo {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("costs"))
	return (*GTMioCostInfo)(rv)
}
func (g GTMioTraceData) DrawCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("drawCount"))
	return rv
}
func (g GTMioTraceData) DrawTraceCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("drawTraceCount"))
	return rv
}
func (g GTMioTraceData) DrawTraces() *GTMioDrawTrace {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("drawTraces"))
	return (*GTMioDrawTrace)(rv)
}
func (g GTMioTraceData) Draws() *GTMioDrawMetadata {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("draws"))
	return (*GTMioDrawMetadata)(rv)
}
func (g GTMioTraceData) DurationForDrawDataMaster(draw uint32, master uint16) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("durationForDraw:dataMaster:"), draw, master)
	return rv
}
func (g GTMioTraceData) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMioTraceData) EncoderCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("encoderCount"))
	return rv
}
func (g GTMioTraceData) EncoderFromFunctionIndex(index uint32) *GTMioEncoderMetadata {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("encoderFromFunctionIndex:"), index)
	return (*GTMioEncoderMetadata)(rv)
}
func (g GTMioTraceData) Encoders() *GTMioEncoderMetadata {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("encoders"))
	return (*GTMioEncoderMetadata)(rv)
}
func (g GTMioTraceData) EnumerateBinariesForDrawEnumerator(draw uint32, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateBinariesForDraw:enumerator:"), draw, _block1)
}
func (g GTMioTraceData) EnumerateBinariesForEncoderEnumerator(encoder uint32, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateBinariesForEncoder:enumerator:"), encoder, _block1)
}
func (g GTMioTraceData) EnumerateBinariesForForCliqueAtIndexUscIndexEnumerator(index uint32, index2 uint32, enumerator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(enumerator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateBinariesForForCliqueAtIndex:uscIndex:enumerator:"), index, index2, _block2)
}
func (g GTMioTraceData) EnumerateBinariesForPipelineStateEnumerator(state uint64, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateBinariesForPipelineState:enumerator:"), state, _block1)
}
func (g GTMioTraceData) EnumerateBinaryRangesForCliqueUscDataEnumerator(clique *GTMioUSCCliqueMetadata, data objectivec.IObject, enumerator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(enumerator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateBinaryRangesForClique:uscData:enumerator:"), clique, data, _block2)
}
func (g GTMioTraceData) EnumerateBinaryRangesForCliqueAtIndexUscIndexEnumerator(index uint32, index2 uint32, enumerator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(enumerator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateBinaryRangesForCliqueAtIndex:uscIndex:enumerator:"), index, index2, _block2)
}
func (g GTMioTraceData) EnumerateDrawsForEncoderEnumerator(encoder uint32, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateDrawsForEncoder:enumerator:"), encoder, _block1)
}
func (g GTMioTraceData) EnumerateDrawsForPipelineStateEnumerator(state uint64, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateDrawsForPipelineState:enumerator:"), state, _block1)
}
func (g GTMioTraceData) EnumerateEncoders(encoders VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(encoders)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateEncoders:"), _block0)
}
func (g GTMioTraceData) EnumerateInstructionsForCliqueUscDataEnumerator(clique *GTMioUSCCliqueMetadata, data objectivec.IObject, enumerator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(enumerator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateInstructionsForClique:uscData:enumerator:"), clique, data, _block2)
}
func (g GTMioTraceData) EnumerateInstructionsForCliqueAtIndexUscIndexEnumerator(index uint32, index2 uint32, enumerator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(enumerator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateInstructionsForCliqueAtIndex:uscIndex:enumerator:"), index, index2, _block2)
}
func (g GTMioTraceData) EnumerateKickAtFunctionIndexEnumerator(index uint32, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateKickAtFunctionIndex:enumerator:"), index, _block1)
}
func (g GTMioTraceData) EnumeratePipelineStates(states VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(states)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumeratePipelineStates:"), _block0)
}
func (g GTMioTraceData) EnumerateUniqueTracesForBinaryEnumerator(binary uint32, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateUniqueTracesForBinary:enumerator:"), binary, _block1)
}
func (g GTMioTraceData) ExecutionHistoryForCliqueUscIndexDelegate(clique uint32, index uint32, delegate objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("executionHistoryForClique:uscIndex:delegate:"), clique, index, delegate)
}
func (g GTMioTraceData) ExecutionHistoryForDrawProgramTypeDelegateProgressController(draw uint32, type_ uint16, delegate objectivec.IObject, controller objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("executionHistoryForDraw:programType:delegate:progressController:"), draw, type_, delegate, controller)
}
func (g GTMioTraceData) ExecutionHistoryForPipelineStateProgramTypeDelegateProgressController(state uint64, type_ uint16, delegate objectivec.IObject, controller objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("executionHistoryForPipelineState:programType:delegate:progressController:"), state, type_, delegate, controller)
}
func (g GTMioTraceData) FragmentPositionCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("fragmentPositionCount"))
	return rv
}
func (g GTMioTraceData) FragmentPositions() *GTMioCliqueFragmentPosition {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("fragmentPositions"))
	return (*GTMioCliqueFragmentPosition)(rv)
}
func (g GTMioTraceData) GpuCost() *GTMioCostInfo {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("gpuCost"))
	return (*GTMioCostInfo)(rv)
}
func (g GTMioTraceData) HandleBatchIdFilteredData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("handleBatchIdFilteredData:"), data)
}
func (g GTMioTraceData) HandlePerDrawRawCounterData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("handlePerDrawRawCounterData:"), data)
}
func (g GTMioTraceData) InstructionCountForScopeScopeIdentifierDataMaster(scope uint16, identifier uint64, master uint16) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("instructionCountForScope:scopeIdentifier:dataMaster:"), scope, identifier, master)
	return rv
}
func (g GTMioTraceData) KickDurationForEncoder(encoder uint32) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("kickDurationForEncoder:"), encoder)
	return rv
}
func (g GTMioTraceData) KickDurationForEncoderDataMaster(encoder uint32, master uint16) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("kickDurationForEncoder:dataMaster:"), encoder, master)
	return rv
}
func (g GTMioTraceData) Kicks() *GTMioKickTrace {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("kicks"))
	return (*GTMioKickTrace)(rv)
}
func (g GTMioTraceData) KicksCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("kicksCount"))
	return rv
}
func (g GTMioTraceData) LoadCostTimeline() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("loadCostTimeline"))
}
func (g GTMioTraceData) LoadTimeline() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("loadTimeline"))
}
func (g GTMioTraceData) MGPUs() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mGPUs"))
	return objectivec.Object{ID: rv}
}
func (g GTMioTraceData) MetalFXCallDuration(duration uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("metalFXCallDuration:"), duration)
	return rv
}
func (g GTMioTraceData) NumDrawsForPipelineState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("numDrawsForPipelineState:"), state)
	return rv
}
func (g GTMioTraceData) ObservePerDrawCounterUpdates(updates objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("observePerDrawCounterUpdates:"), updates)
	return objectivec.Object{ID: rv}
}
func (g GTMioTraceData) PipelineStateCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pipelineStateCount"))
	return rv
}
func (g GTMioTraceData) RequestCostTimeline(timeline VoidHandler) objectivec.IObject {
	_block0, _cleanup0 := NewVoidBlock(timeline)
	defer _cleanup0()
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("requestCostTimeline:"), _block0)
	return objectivec.Object{ID: rv}
}
func (g GTMioTraceData) RiaTraceCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("riaTraceCount"))
	return rv
}
func (g GTMioTraceData) RiaTraces() *GTMioRIATrace {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("riaTraces"))
	return (*GTMioRIATrace)(rv)
}
func (g GTMioTraceData) ShaderBinaryInfo() *GTMioShaderBinaryInfo {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("shaderBinaryInfo"))
	return (*GTMioShaderBinaryInfo)(rv)
}
func (g GTMioTraceData) ShaderBinaryInfoCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("shaderBinaryInfoCount"))
	return rv
}
func (g GTMioTraceData) SyncedBatchIDObserverCopy() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("syncedBatchIDObserverCopy"))
	return objectivec.Object{ID: rv}
}
func (g GTMioTraceData) TimelineCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("timelineCounters"))
	return objectivec.Object{ID: rv}
}
func (g GTMioTraceData) TimestampBegin() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("timestampBegin"))
	return rv
}
func (g GTMioTraceData) TimestampEnd() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("timestampEnd"))
	return rv
}
func (g GTMioTraceData) TotalCostForScopeScopeIdentifierDataMaster(scope uint16, identifier uint64, master uint16) float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("totalCostForScope:scopeIdentifier:dataMaster:"), scope, identifier, master)
	return rv
}
func (g GTMioTraceData) Uscs() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("uscs"))
	return objectivec.Object{ID: rv}
}
func (g GTMioTraceData) InitWithArchivedDataError(data objectivec.IObject) (GTMioTraceData, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("initWithArchivedData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return GTMioTraceData{}, foundation.NSErrorFrom(errorPtr)
	}
	return GTMioTraceDataFromID(rv), nil

}
func (g GTMioTraceData) InitWithCoder(coder foundation.INSCoder) GTMioTraceData {
	rv := objc.SendIfResponds[GTMioTraceData](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTMioTraceData) InitWithStreamDataLlvmHelperPathOptions(data objectivec.IObject, path objectivec.IObject, options GTMioTraceDataBuilderOptions) GTMioTraceData {
	rv := objc.SendIfResponds[GTMioTraceData](g.ID, objc.Sel("initWithStreamData:llvmHelperPath:options:"), data, path, options)
	return rv
}

var _gtmiotracedata_initwithtracedatabase_deallocator_p1_key byte

func (g GTMioTraceData) InitWithTraceDatabaseDeallocator(database uint64, deallocator VoidHandler) GTMioTraceData {
	_block1, _cleanup1 := NewVoidBlock(deallocator)
	defer _cleanup1()
	rv := objc.SendIfResponds[GTMioTraceData](g.ID, objc.Sel("initWithTraceDatabase:deallocator:"), database, _block1)
	return rv
}

func (_GTMioTraceDataClass GTMioTraceDataClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMioTraceDataClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTMioTraceDataClass GTMioTraceDataClass) TraceDataFromCompressedDataOriginalSizeCompressionAlgorithmError(data objectivec.IObject, size uint64, algorithm int64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMioTraceDataClass.class), objc.Sel("traceDataFromCompressedData:originalSize:compressionAlgorithm:error:"), data, size, algorithm, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_GTMioTraceDataClass GTMioTraceDataClass) TraceDataFromDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMioTraceDataClass.class), objc.Sel("traceDataFromData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_GTMioTraceDataClass GTMioTraceDataClass) TraceDataFromURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMioTraceDataClass.class), objc.Sel("traceDataFromURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_GTMioTraceDataClass GTMioTraceDataClass) UnarchiverFromDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMioTraceDataClass.class), objc.Sel("unarchiverFromData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (g GTMioTraceData) LLVMConnectionHeld() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("LLVMConnectionHeld"))
	return rv
}
func (g GTMioTraceData) ConsistentStateAchieved() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("consistentStateAchieved"))
	return rv
}
func (g GTMioTraceData) CostTimeline() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("costTimeline"))
	return rv
}
func (g GTMioTraceData) GpuInfo() IGTMioGPUInfo {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("gpuInfo"))
	return GTMioGPUInfoFromID(objc.ID(rv))
}
func (g GTMioTraceData) GpuTime() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("gpuTime"))
	return rv
}
func (g GTMioTraceData) HasSeparateCostsTimeline() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("hasSeparateCostsTimeline"))
	return rv
}
func (g GTMioTraceData) IsMio() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isMio"))
	return rv
}
func (g GTMioTraceData) LoadingCostTimeline() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("loadingCostTimeline"))
	return rv
}
func (g GTMioTraceData) LoadingProgress() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("loadingProgress"))
	return rv
}
func (g GTMioTraceData) NonOverlappingCounters() IGTMioNonOverlappingCounters {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("nonOverlappingCounters"))
	return GTMioNonOverlappingCountersFromID(objc.ID(rv))
}
func (g GTMioTraceData) NonOverlappingTimeline() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("nonOverlappingTimeline"))
	return rv
}
func (g GTMioTraceData) OverlappingTimeline() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("overlappingTimeline"))
	return rv
}
func (g GTMioTraceData) ProfiledState() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("profiledState"))
	return rv
}
func (g GTMioTraceData) StreamData() IGTShaderProfilerStreamData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("streamData"))
	return GTShaderProfilerStreamDataFromID(objc.ID(rv))
}
func (g GTMioTraceData) UnixTimestamp() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("unixTimestamp"))
	return rv
}
func (g GTMioTraceData) UseMinimumTracingMode() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("useMinimumTracingMode"))
	return rv
}
func (g GTMioTraceData) Version() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("version"))
	return rv
}

// EnumerateBinariesForDrawEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateBinariesForDrawEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateBinariesForDrawEnumeratorSync(ctx context.Context, draw uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateBinariesForDrawEnumerator(draw, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateBinariesForEncoderEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateBinariesForEncoderEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateBinariesForEncoderEnumeratorSync(ctx context.Context, encoder uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateBinariesForEncoderEnumerator(encoder, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateBinariesForForCliqueAtIndexUscIndexEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateBinariesForForCliqueAtIndexUscIndexEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateBinariesForForCliqueAtIndexUscIndexEnumeratorSync(ctx context.Context, index uint32, index2 uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateBinariesForForCliqueAtIndexUscIndexEnumerator(index, index2, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateBinariesForPipelineStateEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateBinariesForPipelineStateEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateBinariesForPipelineStateEnumeratorSync(ctx context.Context, state uint64) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateBinariesForPipelineStateEnumerator(state, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateBinaryRangesForCliqueUscDataEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateBinaryRangesForCliqueUscDataEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateBinaryRangesForCliqueUscDataEnumeratorSync(ctx context.Context, clique *GTMioUSCCliqueMetadata, data objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateBinaryRangesForCliqueUscDataEnumerator(clique, data, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateBinaryRangesForCliqueAtIndexUscIndexEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateBinaryRangesForCliqueAtIndexUscIndexEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateBinaryRangesForCliqueAtIndexUscIndexEnumeratorSync(ctx context.Context, index uint32, index2 uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateBinaryRangesForCliqueAtIndexUscIndexEnumerator(index, index2, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateDrawsForEncoderEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateDrawsForEncoderEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateDrawsForEncoderEnumeratorSync(ctx context.Context, encoder uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateDrawsForEncoderEnumerator(encoder, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateDrawsForPipelineStateEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateDrawsForPipelineStateEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateDrawsForPipelineStateEnumeratorSync(ctx context.Context, state uint64) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateDrawsForPipelineStateEnumerator(state, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateEncodersSync is a synchronous wrapper around [GTMioTraceData.EnumerateEncoders].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateEncodersSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateEncoders(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateInstructionsForCliqueUscDataEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateInstructionsForCliqueUscDataEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateInstructionsForCliqueUscDataEnumeratorSync(ctx context.Context, clique *GTMioUSCCliqueMetadata, data objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateInstructionsForCliqueUscDataEnumerator(clique, data, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateInstructionsForCliqueAtIndexUscIndexEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateInstructionsForCliqueAtIndexUscIndexEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateInstructionsForCliqueAtIndexUscIndexEnumeratorSync(ctx context.Context, index uint32, index2 uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateInstructionsForCliqueAtIndexUscIndexEnumerator(index, index2, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateKickAtFunctionIndexEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateKickAtFunctionIndexEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateKickAtFunctionIndexEnumeratorSync(ctx context.Context, index uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateKickAtFunctionIndexEnumerator(index, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumeratePipelineStatesSync is a synchronous wrapper around [GTMioTraceData.EnumeratePipelineStates].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumeratePipelineStatesSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumeratePipelineStates(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateUniqueTracesForBinaryEnumeratorSync is a synchronous wrapper around [GTMioTraceData.EnumerateUniqueTracesForBinaryEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) EnumerateUniqueTracesForBinaryEnumeratorSync(ctx context.Context, binary uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateUniqueTracesForBinaryEnumerator(binary, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RequestCostTimelineSync is a synchronous wrapper around [GTMioTraceData.RequestCostTimeline].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioTraceData) RequestCostTimelineSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.RequestCostTimeline(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
