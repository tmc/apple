// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTShaderProfilerStreamData] class.
var (
	_GTShaderProfilerStreamDataClass     GTShaderProfilerStreamDataClass
	_GTShaderProfilerStreamDataClassOnce sync.Once
)

func getGTShaderProfilerStreamDataClass() GTShaderProfilerStreamDataClass {
	_GTShaderProfilerStreamDataClassOnce.Do(func() {
		_GTShaderProfilerStreamDataClass = GTShaderProfilerStreamDataClass{class: objc.GetClass("GTShaderProfilerStreamData")}
	})
	return _GTShaderProfilerStreamDataClass
}

// GetGTShaderProfilerStreamDataClass returns the class object for GTShaderProfilerStreamData.
func GetGTShaderProfilerStreamDataClass() GTShaderProfilerStreamDataClass {
	return getGTShaderProfilerStreamDataClass()
}

type GTShaderProfilerStreamDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTShaderProfilerStreamDataClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTShaderProfilerStreamDataClass) Alloc() GTShaderProfilerStreamData {
	rv := objc.SendIfResponds[GTShaderProfilerStreamData](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTShaderProfilerStreamData.EncodeWithCoder]
//   - [GTShaderProfilerStreamData.Dealloc]
//   - [GTShaderProfilerStreamData.DebugDump]
//   - [GTShaderProfilerStreamData.EncodeError]
//   - [GTShaderProfilerStreamData.GPUCommandInfoFromFunctionIndexSubCommandIndex]
//   - [GTShaderProfilerStreamData.PatchObjectIds]
//   - [GTShaderProfilerStreamData.EncodeAPSArrayForOldHostArray]
//   - [GTShaderProfilerStreamData._setupDataPath]
//   - [GTShaderProfilerStreamData._writeLocalDataDataPathTo]
//   - [GTShaderProfilerStreamData.CleanupLocalFiles]
//   - [GTShaderProfilerStreamData.DataFromUnarchvedMetadata]
//   - [GTShaderProfilerStreamData.EncoderInfoFromFunctionIndex]
//   - [GTShaderProfilerStreamData.EnumerateUnarchivedBatchIdFilteredCounterData]
//   - [GTShaderProfilerStreamData.EnumerateUnarchivedGPUTimelineData]
//   - [GTShaderProfilerStreamData.EnumerateUnarchivedShaderProfilerData]
//   - [GTShaderProfilerStreamData.InitWithCoder]
//   - [GTShaderProfilerStreamData.InitWithNewFileFormatV2Support]
//   - [GTShaderProfilerStreamData.InitWithPreSiBundle]
//   - [GTShaderProfilerStreamData.Version]
//   - [GTShaderProfilerStreamData.UnixTimestamp]
//   - [GTShaderProfilerStreamData.DataFileURL]
//   - [GTShaderProfilerStreamData.SupportsFileFormatV2]
//   - [GTShaderProfilerStreamData.SetSupportsFileFormatV2]
//   - [GTShaderProfilerStreamData.DataSourceHasUnusedResources]
//   - [GTShaderProfilerStreamData.DataSourceCaptureRange]
//   - [GTShaderProfilerStreamData.IsPreSiData]
//   - [GTShaderProfilerStreamData.PreSiBundleURL]
//   - [GTShaderProfilerStreamData.MetalPluginName]
//   - [GTShaderProfilerStreamData.SetMetalPluginName]
//   - [GTShaderProfilerStreamData.MetalDeviceName]
//   - [GTShaderProfilerStreamData.SetMetalDeviceName]
//   - [GTShaderProfilerStreamData.DeviceInfo]
//   - [GTShaderProfilerStreamData.SetDeviceInfo]
//   - [GTShaderProfilerStreamData.TraceName]
//   - [GTShaderProfilerStreamData.SetTraceName]
//   - [GTShaderProfilerStreamData.GpuGeneration]
//   - [GTShaderProfilerStreamData.ShortDescription]
//   - [GTShaderProfilerStreamData.ProfiledPerformanceState]
//   - [GTShaderProfilerStreamData.SetProfiledPerformanceState]
//   - [GTShaderProfilerStreamData.ProfiledProfilerMode]
//   - [GTShaderProfilerStreamData.SetProfiledProfilerMode]
//   - [GTShaderProfilerStreamData.ProfiledExecutionMode]
//   - [GTShaderProfilerStreamData.SetProfiledExecutionMode]
//   - [GTShaderProfilerStreamData.Strings]
//   - [GTShaderProfilerStreamData.GpuCommandInfoData]
//   - [GTShaderProfilerStreamData.EncoderInfoData]
//   - [GTShaderProfilerStreamData.PipelineStateInfoData]
//   - [GTShaderProfilerStreamData.CommandBufferInfoData]
//   - [GTShaderProfilerStreamData.FunctionInfoData]
//   - [GTShaderProfilerStreamData.GpuCommands]
//   - [GTShaderProfilerStreamData.GpuCommandInfoCount]
//   - [GTShaderProfilerStreamData.Encoders]
//   - [GTShaderProfilerStreamData.EncoderInfoCount]
//   - [GTShaderProfilerStreamData.CommandBuffers]
//   - [GTShaderProfilerStreamData.CommandBufferInfoCount]
//   - [GTShaderProfilerStreamData.PipelineStates]
//   - [GTShaderProfilerStreamData.PipelineStateInfoCount]
//   - [GTShaderProfilerStreamData.FunctionInfo]
//   - [GTShaderProfilerStreamData.FunctionInfoCount]
//   - [GTShaderProfilerStreamData.BlitCallCount]
//   - [GTShaderProfilerStreamData.PipelinePerformanceStatistics]
//   - [GTShaderProfilerStreamData.ArchivedShaderProfilerData]
//   - [GTShaderProfilerStreamData.ArchivedGPUTimelineData]
//   - [GTShaderProfilerStreamData.ArchivedBatchIdFilteredCounterData]
//   - [GTShaderProfilerStreamData.BatchIdFilterableCounters]
//   - [GTShaderProfilerStreamData.ArchivedAPSData]
//   - [GTShaderProfilerStreamData.ArchivedAPSTimelineData]
//   - [GTShaderProfilerStreamData.ArchivedAPSCounterData]
//   - [GTShaderProfilerStreamData.UnarchivedShaderProfilerData]
//   - [GTShaderProfilerStreamData.UnarchivedGPUTimelineData]
//   - [GTShaderProfilerStreamData.UnarchivedBatchIdFilteredCounterData]
//   - [GTShaderProfilerStreamData.UnarchivedAPSData]
//   - [GTShaderProfilerStreamData.UnarchivedAPSTimelineData]
//   - [GTShaderProfilerStreamData.UnarchivedAPSCounterData]
type GTShaderProfilerStreamData struct {
	objectivec.Object
}

// GTShaderProfilerStreamDataFromID constructs a [GTShaderProfilerStreamData] from an objc.ID.
func GTShaderProfilerStreamDataFromID(id objc.ID) GTShaderProfilerStreamData {
	return GTShaderProfilerStreamData{objectivec.Object{ID: id}}
}

// Ensure GTShaderProfilerStreamData implements IGTShaderProfilerStreamData.
var _ IGTShaderProfilerStreamData = GTShaderProfilerStreamData{}

// An interface definition for the [GTShaderProfilerStreamData] class.
//
// # Methods
//
//   - [IGTShaderProfilerStreamData.EncodeWithCoder]
//   - [IGTShaderProfilerStreamData.Dealloc]
//   - [IGTShaderProfilerStreamData.DebugDump]
//   - [IGTShaderProfilerStreamData.EncodeError]
//   - [IGTShaderProfilerStreamData.GPUCommandInfoFromFunctionIndexSubCommandIndex]
//   - [IGTShaderProfilerStreamData.PatchObjectIds]
//   - [IGTShaderProfilerStreamData.EncodeAPSArrayForOldHostArray]
//   - [IGTShaderProfilerStreamData._setupDataPath]
//   - [IGTShaderProfilerStreamData._writeLocalDataDataPathTo]
//   - [IGTShaderProfilerStreamData.CleanupLocalFiles]
//   - [IGTShaderProfilerStreamData.DataFromUnarchvedMetadata]
//   - [IGTShaderProfilerStreamData.EncoderInfoFromFunctionIndex]
//   - [IGTShaderProfilerStreamData.EnumerateUnarchivedBatchIdFilteredCounterData]
//   - [IGTShaderProfilerStreamData.EnumerateUnarchivedGPUTimelineData]
//   - [IGTShaderProfilerStreamData.EnumerateUnarchivedShaderProfilerData]
//   - [IGTShaderProfilerStreamData.InitWithCoder]
//   - [IGTShaderProfilerStreamData.InitWithNewFileFormatV2Support]
//   - [IGTShaderProfilerStreamData.InitWithPreSiBundle]
//   - [IGTShaderProfilerStreamData.Version]
//   - [IGTShaderProfilerStreamData.UnixTimestamp]
//   - [IGTShaderProfilerStreamData.DataFileURL]
//   - [IGTShaderProfilerStreamData.SupportsFileFormatV2]
//   - [IGTShaderProfilerStreamData.SetSupportsFileFormatV2]
//   - [IGTShaderProfilerStreamData.DataSourceHasUnusedResources]
//   - [IGTShaderProfilerStreamData.DataSourceCaptureRange]
//   - [IGTShaderProfilerStreamData.IsPreSiData]
//   - [IGTShaderProfilerStreamData.PreSiBundleURL]
//   - [IGTShaderProfilerStreamData.MetalPluginName]
//   - [IGTShaderProfilerStreamData.SetMetalPluginName]
//   - [IGTShaderProfilerStreamData.MetalDeviceName]
//   - [IGTShaderProfilerStreamData.SetMetalDeviceName]
//   - [IGTShaderProfilerStreamData.DeviceInfo]
//   - [IGTShaderProfilerStreamData.SetDeviceInfo]
//   - [IGTShaderProfilerStreamData.TraceName]
//   - [IGTShaderProfilerStreamData.SetTraceName]
//   - [IGTShaderProfilerStreamData.GpuGeneration]
//   - [IGTShaderProfilerStreamData.ShortDescription]
//   - [IGTShaderProfilerStreamData.ProfiledPerformanceState]
//   - [IGTShaderProfilerStreamData.SetProfiledPerformanceState]
//   - [IGTShaderProfilerStreamData.ProfiledProfilerMode]
//   - [IGTShaderProfilerStreamData.SetProfiledProfilerMode]
//   - [IGTShaderProfilerStreamData.ProfiledExecutionMode]
//   - [IGTShaderProfilerStreamData.SetProfiledExecutionMode]
//   - [IGTShaderProfilerStreamData.Strings]
//   - [IGTShaderProfilerStreamData.GpuCommandInfoData]
//   - [IGTShaderProfilerStreamData.EncoderInfoData]
//   - [IGTShaderProfilerStreamData.PipelineStateInfoData]
//   - [IGTShaderProfilerStreamData.CommandBufferInfoData]
//   - [IGTShaderProfilerStreamData.FunctionInfoData]
//   - [IGTShaderProfilerStreamData.GpuCommands]
//   - [IGTShaderProfilerStreamData.GpuCommandInfoCount]
//   - [IGTShaderProfilerStreamData.Encoders]
//   - [IGTShaderProfilerStreamData.EncoderInfoCount]
//   - [IGTShaderProfilerStreamData.CommandBuffers]
//   - [IGTShaderProfilerStreamData.CommandBufferInfoCount]
//   - [IGTShaderProfilerStreamData.PipelineStates]
//   - [IGTShaderProfilerStreamData.PipelineStateInfoCount]
//   - [IGTShaderProfilerStreamData.FunctionInfo]
//   - [IGTShaderProfilerStreamData.FunctionInfoCount]
//   - [IGTShaderProfilerStreamData.BlitCallCount]
//   - [IGTShaderProfilerStreamData.PipelinePerformanceStatistics]
//   - [IGTShaderProfilerStreamData.ArchivedShaderProfilerData]
//   - [IGTShaderProfilerStreamData.ArchivedGPUTimelineData]
//   - [IGTShaderProfilerStreamData.ArchivedBatchIdFilteredCounterData]
//   - [IGTShaderProfilerStreamData.BatchIdFilterableCounters]
//   - [IGTShaderProfilerStreamData.ArchivedAPSData]
//   - [IGTShaderProfilerStreamData.ArchivedAPSTimelineData]
//   - [IGTShaderProfilerStreamData.ArchivedAPSCounterData]
//   - [IGTShaderProfilerStreamData.UnarchivedShaderProfilerData]
//   - [IGTShaderProfilerStreamData.UnarchivedGPUTimelineData]
//   - [IGTShaderProfilerStreamData.UnarchivedBatchIdFilteredCounterData]
//   - [IGTShaderProfilerStreamData.UnarchivedAPSData]
//   - [IGTShaderProfilerStreamData.UnarchivedAPSTimelineData]
//   - [IGTShaderProfilerStreamData.UnarchivedAPSCounterData]
type IGTShaderProfilerStreamData interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Dealloc()
	DebugDump(dump objectivec.IObject)
	EncodeError(encode objectivec.IObject) (objectivec.IObject, error)
	GPUCommandInfoFromFunctionIndexSubCommandIndex(index uint32, index2 int) unsafe.Pointer
	PatchObjectIds(ids objectivec.IObject)
	EncodeAPSArrayForOldHostArray(host objectivec.IObject, array objectivec.IObject)
	_setupDataPath() objectivec.IObject
	_writeLocalDataDataPathTo(data objectivec.IObject, path objectivec.IObject, to objectivec.IObject)
	CleanupLocalFiles()
	DataFromUnarchvedMetadata(metadata objectivec.IObject) objectivec.IObject
	EncoderInfoFromFunctionIndex(index uint32) unsafe.Pointer
	EnumerateUnarchivedBatchIdFilteredCounterData(data unsafe.Pointer)
	EnumerateUnarchivedGPUTimelineData(data unsafe.Pointer)
	EnumerateUnarchivedShaderProfilerData(data unsafe.Pointer)
	InitWithCoder(coder foundation.INSCoder) GTShaderProfilerStreamData
	InitWithNewFileFormatV2Support(support bool) GTShaderProfilerStreamData
	InitWithPreSiBundle(bundle objectivec.IObject) GTShaderProfilerStreamData
	Version() uint64
	UnixTimestamp() int64
	DataFileURL() foundation.NSURL
	SupportsFileFormatV2() bool
	SetSupportsFileFormatV2(value bool)
	DataSourceHasUnusedResources() bool
	DataSourceCaptureRange() unsafe.Pointer
	IsPreSiData() bool
	PreSiBundleURL() foundation.NSURL
	MetalPluginName() string
	SetMetalPluginName(value string)
	MetalDeviceName() string
	SetMetalDeviceName(value string)
	DeviceInfo() IGTShaderProfilerDeviceInfo
	SetDeviceInfo(value IGTShaderProfilerDeviceInfo)
	TraceName() string
	SetTraceName(value string)
	GpuGeneration() uint32
	ShortDescription() string
	ProfiledPerformanceState() uint32
	SetProfiledPerformanceState(value uint32)
	ProfiledProfilerMode() uint32
	SetProfiledProfilerMode(value uint32)
	ProfiledExecutionMode() uint32
	SetProfiledExecutionMode(value uint32)
	Strings() foundation.INSArray
	GpuCommandInfoData() foundation.NSData
	EncoderInfoData() foundation.NSData
	PipelineStateInfoData() foundation.NSData
	CommandBufferInfoData() foundation.NSData
	FunctionInfoData() foundation.NSData
	GpuCommands() unsafe.Pointer
	GpuCommandInfoCount() uint64
	Encoders() unsafe.Pointer
	EncoderInfoCount() uint64
	CommandBuffers() unsafe.Pointer
	CommandBufferInfoCount() uint64
	PipelineStates() unsafe.Pointer
	PipelineStateInfoCount() uint64
	FunctionInfo() unsafe.Pointer
	FunctionInfoCount() uint64
	BlitCallCount() uint64
	PipelinePerformanceStatistics() foundation.INSDictionary
	ArchivedShaderProfilerData() foundation.INSArray
	ArchivedGPUTimelineData() foundation.INSArray
	ArchivedBatchIdFilteredCounterData() foundation.INSArray
	BatchIdFilterableCounters() foundation.INSArray
	ArchivedAPSData() foundation.INSArray
	ArchivedAPSTimelineData() foundation.INSArray
	ArchivedAPSCounterData() foundation.INSArray
	UnarchivedShaderProfilerData() foundation.INSArray
	UnarchivedGPUTimelineData() foundation.INSArray
	UnarchivedBatchIdFilteredCounterData() foundation.INSArray
	UnarchivedAPSData() foundation.INSArray
	UnarchivedAPSTimelineData() foundation.INSArray
	UnarchivedAPSCounterData() foundation.INSArray
}

// Init initializes the instance.
func (g GTShaderProfilerStreamData) Init() GTShaderProfilerStreamData {
	rv := objc.SendIfResponds[GTShaderProfilerStreamData](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTShaderProfilerStreamData) Autorelease() GTShaderProfilerStreamData {
	rv := objc.SendIfResponds[GTShaderProfilerStreamData](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTShaderProfilerStreamData creates a new GTShaderProfilerStreamData instance.
func NewGTShaderProfilerStreamData() GTShaderProfilerStreamData {
	class := getGTShaderProfilerStreamDataClass()
	rv := objc.SendIfResponds[GTShaderProfilerStreamData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTShaderProfilerStreamDataWithCoder(coder objectivec.IObject) GTShaderProfilerStreamData {
	instance := getGTShaderProfilerStreamDataClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTShaderProfilerStreamDataFromID(rv)
}

func NewGTShaderProfilerStreamDataWithNewFileFormatV2Support(support bool) GTShaderProfilerStreamData {
	instance := getGTShaderProfilerStreamDataClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNewFileFormatV2Support:"), support)
	return GTShaderProfilerStreamDataFromID(rv)
}

func NewGTShaderProfilerStreamDataWithPreSiBundle(bundle objectivec.IObject) GTShaderProfilerStreamData {
	instance := getGTShaderProfilerStreamDataClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPreSiBundle:"), bundle)
	return GTShaderProfilerStreamDataFromID(rv)
}

func (g GTShaderProfilerStreamData) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTShaderProfilerStreamData) Dealloc() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dealloc"))
}
func (g GTShaderProfilerStreamData) DebugDump(dump objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDump:"), dump)
}
func (g GTShaderProfilerStreamData) EncodeError(encode objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](g.ID, objc.Sel("encode:error:"), encode, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTShaderProfilerStreamData) GPUCommandInfoFromFunctionIndexSubCommandIndex(index uint32, index2 int) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("GPUCommandInfoFromFunctionIndex:subCommandIndex:"), index, index2)
	return rv
}
func (g GTShaderProfilerStreamData) PatchObjectIds(ids objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("patchObjectIds:"), ids)
}
func (g GTShaderProfilerStreamData) EncodeAPSArrayForOldHostArray(host objectivec.IObject, array objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeAPSArrayForOldHost:array:"), host, array)
}
func (g GTShaderProfilerStreamData) _setupDataPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_setupDataPath"))
	return objectivec.Object{ID: rv}
}

// SetupDataPath is an exported wrapper for the private method _setupDataPath.
func (g GTShaderProfilerStreamData) SetupDataPath() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_setupDataPath")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupDataPath"}
		return nil, err
	}
	return g._setupDataPath(), nil
}

// CanSetupDataPath reports whether the receiver responds to the private selector _setupDataPath.
func (g GTShaderProfilerStreamData) CanSetupDataPath() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_setupDataPath"))
}
func (g GTShaderProfilerStreamData) _writeLocalDataDataPathTo(data objectivec.IObject, path objectivec.IObject, to objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_writeLocalData:dataPath:to:"), data, path, to)
}

// WriteLocalDataDataPathTo is an exported wrapper for the private method _writeLocalDataDataPathTo.
func (g GTShaderProfilerStreamData) WriteLocalDataDataPathTo(data objectivec.IObject, path objectivec.IObject, to objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_writeLocalData:dataPath:to:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_writeLocalData:dataPath:to:"}
		return err
	}
	g._writeLocalDataDataPathTo(data, path, to)
	return nil
}

// CanWriteLocalDataDataPathTo reports whether the receiver responds to the private selector _writeLocalData:dataPath:to:.
func (g GTShaderProfilerStreamData) CanWriteLocalDataDataPathTo() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_writeLocalData:dataPath:to:"))
}
func (g GTShaderProfilerStreamData) CleanupLocalFiles() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("cleanupLocalFiles"))
}
func (g GTShaderProfilerStreamData) DataFromUnarchvedMetadata(metadata objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dataFromUnarchvedMetadata:"), metadata)
	return objectivec.Object{ID: rv}
}
func (g GTShaderProfilerStreamData) EncoderInfoFromFunctionIndex(index uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("encoderInfoFromFunctionIndex:"), index)
	return rv
}
func (g GTShaderProfilerStreamData) EnumerateUnarchivedBatchIdFilteredCounterData(data unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enumerateUnarchivedBatchIdFilteredCounterData:"), data)
}
func (g GTShaderProfilerStreamData) EnumerateUnarchivedGPUTimelineData(data unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enumerateUnarchivedGPUTimelineData:"), data)
}
func (g GTShaderProfilerStreamData) EnumerateUnarchivedShaderProfilerData(data unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enumerateUnarchivedShaderProfilerData:"), data)
}
func (g GTShaderProfilerStreamData) InitWithCoder(coder foundation.INSCoder) GTShaderProfilerStreamData {
	rv := objc.SendIfResponds[GTShaderProfilerStreamData](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTShaderProfilerStreamData) InitWithNewFileFormatV2Support(support bool) GTShaderProfilerStreamData {
	rv := objc.SendIfResponds[GTShaderProfilerStreamData](g.ID, objc.Sel("initWithNewFileFormatV2Support:"), support)
	return rv
}
func (g GTShaderProfilerStreamData) InitWithPreSiBundle(bundle objectivec.IObject) GTShaderProfilerStreamData {
	rv := objc.SendIfResponds[GTShaderProfilerStreamData](g.ID, objc.Sel("initWithPreSiBundle:"), bundle)
	return rv
}

func (_GTShaderProfilerStreamDataClass GTShaderProfilerStreamDataClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTShaderProfilerStreamDataClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTShaderProfilerStreamDataClass GTShaderProfilerStreamDataClass) DataForMetadataFromArchivedDataURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTShaderProfilerStreamDataClass.class), objc.Sel("dataForMetadataFromArchivedDataURL:"), url)
	return objectivec.Object{ID: rv}
}
func (_GTShaderProfilerStreamDataClass GTShaderProfilerStreamDataClass) DataFromArchivedDataURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTShaderProfilerStreamDataClass.class), objc.Sel("dataFromArchivedDataURL:"), url)
	return objectivec.Object{ID: rv}
}
func (_GTShaderProfilerStreamDataClass GTShaderProfilerStreamDataClass) SavedStreamDataFromCaptureArchive(archive objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTShaderProfilerStreamDataClass.class), objc.Sel("savedStreamDataFromCaptureArchive:"), archive)
	return objectivec.Object{ID: rv}
}
func (_GTShaderProfilerStreamDataClass GTShaderProfilerStreamDataClass) SteamDataFromData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTShaderProfilerStreamDataClass.class), objc.Sel("steamDataFromData:"), data)
	return objectivec.Object{ID: rv}
}
func (_GTShaderProfilerStreamDataClass GTShaderProfilerStreamDataClass) StreamDataClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTShaderProfilerStreamDataClass.class), objc.Sel("streamDataClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTShaderProfilerStreamData) Version() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("version"))
	return rv
}
func (g GTShaderProfilerStreamData) UnixTimestamp() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("unixTimestamp"))
	return rv
}
func (g GTShaderProfilerStreamData) DataFileURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dataFileURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) SupportsFileFormatV2() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("supportsFileFormatV2"))
	return rv
}
func (g GTShaderProfilerStreamData) SetSupportsFileFormatV2(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSupportsFileFormatV2:"), value)
}
func (g GTShaderProfilerStreamData) DataSourceHasUnusedResources() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("dataSourceHasUnusedResources"))
	return rv
}
func (g GTShaderProfilerStreamData) DataSourceCaptureRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dataSourceCaptureRange"))
	return rv
}
func (g GTShaderProfilerStreamData) IsPreSiData() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isPreSiData"))
	return rv
}
func (g GTShaderProfilerStreamData) PreSiBundleURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("preSiBundleURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) MetalPluginName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("metalPluginName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTShaderProfilerStreamData) SetMetalPluginName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMetalPluginName:"), objc.String(value))
}
func (g GTShaderProfilerStreamData) MetalDeviceName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("metalDeviceName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTShaderProfilerStreamData) SetMetalDeviceName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMetalDeviceName:"), objc.String(value))
}
func (g GTShaderProfilerStreamData) DeviceInfo() IGTShaderProfilerDeviceInfo {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceInfo"))
	return GTShaderProfilerDeviceInfoFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) SetDeviceInfo(value IGTShaderProfilerDeviceInfo) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceInfo:"), value)
}
func (g GTShaderProfilerStreamData) TraceName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("traceName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTShaderProfilerStreamData) SetTraceName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTraceName:"), objc.String(value))
}
func (g GTShaderProfilerStreamData) GpuGeneration() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("gpuGeneration"))
	return rv
}
func (g GTShaderProfilerStreamData) ShortDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("shortDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTShaderProfilerStreamData) ProfiledPerformanceState() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("profiledPerformanceState"))
	return rv
}
func (g GTShaderProfilerStreamData) SetProfiledPerformanceState(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProfiledPerformanceState:"), value)
}
func (g GTShaderProfilerStreamData) ProfiledProfilerMode() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("profiledProfilerMode"))
	return rv
}
func (g GTShaderProfilerStreamData) SetProfiledProfilerMode(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProfiledProfilerMode:"), value)
}
func (g GTShaderProfilerStreamData) ProfiledExecutionMode() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("profiledExecutionMode"))
	return rv
}
func (g GTShaderProfilerStreamData) SetProfiledExecutionMode(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProfiledExecutionMode:"), value)
}
func (g GTShaderProfilerStreamData) Strings() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("strings"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) GpuCommandInfoData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("gpuCommandInfoData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) EncoderInfoData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encoderInfoData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) PipelineStateInfoData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("pipelineStateInfoData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) CommandBufferInfoData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commandBufferInfoData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) FunctionInfoData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("functionInfoData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) GpuCommands() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("gpuCommands"))
	return rv
}
func (g GTShaderProfilerStreamData) GpuCommandInfoCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("gpuCommandInfoCount"))
	return rv
}
func (g GTShaderProfilerStreamData) Encoders() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("encoders"))
	return rv
}
func (g GTShaderProfilerStreamData) EncoderInfoCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("encoderInfoCount"))
	return rv
}
func (g GTShaderProfilerStreamData) CommandBuffers() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("commandBuffers"))
	return rv
}
func (g GTShaderProfilerStreamData) CommandBufferInfoCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("commandBufferInfoCount"))
	return rv
}
func (g GTShaderProfilerStreamData) PipelineStates() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("pipelineStates"))
	return rv
}
func (g GTShaderProfilerStreamData) PipelineStateInfoCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pipelineStateInfoCount"))
	return rv
}
func (g GTShaderProfilerStreamData) FunctionInfo() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("functionInfo"))
	return rv
}
func (g GTShaderProfilerStreamData) FunctionInfoCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("functionInfoCount"))
	return rv
}
func (g GTShaderProfilerStreamData) BlitCallCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("blitCallCount"))
	return rv
}
func (g GTShaderProfilerStreamData) PipelinePerformanceStatistics() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("pipelinePerformanceStatistics"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) ArchivedShaderProfilerData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("archivedShaderProfilerData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) ArchivedGPUTimelineData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("archivedGPUTimelineData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) ArchivedBatchIdFilteredCounterData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("archivedBatchIdFilteredCounterData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) BatchIdFilterableCounters() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("batchIdFilterableCounters"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) ArchivedAPSData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("archivedAPSData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) ArchivedAPSTimelineData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("archivedAPSTimelineData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) ArchivedAPSCounterData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("archivedAPSCounterData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) UnarchivedShaderProfilerData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("unarchivedShaderProfilerData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) UnarchivedGPUTimelineData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("unarchivedGPUTimelineData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) UnarchivedBatchIdFilteredCounterData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("unarchivedBatchIdFilteredCounterData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) UnarchivedAPSData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("unarchivedAPSData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) UnarchivedAPSTimelineData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("unarchivedAPSTimelineData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerStreamData) UnarchivedAPSCounterData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("unarchivedAPSCounterData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
