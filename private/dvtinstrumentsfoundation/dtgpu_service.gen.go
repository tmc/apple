// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUService] class.
var (
	_DTGPUServiceClass     DTGPUServiceClass
	_DTGPUServiceClassOnce sync.Once
)

func getDTGPUServiceClass() DTGPUServiceClass {
	_DTGPUServiceClassOnce.Do(func() {
		_DTGPUServiceClass = DTGPUServiceClass{class: objc.GetClass("DTGPUService")}
	})
	return _DTGPUServiceClass
}

// GetDTGPUServiceClass returns the class object for DTGPUService.
func GetDTGPUServiceClass() DTGPUServiceClass {
	return getDTGPUServiceClass()
}

type DTGPUServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUServiceClass) Alloc() DTGPUService {
	rv := objc.SendIfResponds[DTGPUService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUService._addGPU]
//   - [DTGPUService._configureDataSourcesAndSendMessageCounterProfileIntervalWindowLimit]
//   - [DTGPUService._constructMessagePayloadSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex]
//   - [DTGPUService._findDataSourcesForTargetProcess]
//   - [DTGPUService._removeGPU]
//   - [DTGPUService._resetAllDataSources]
//   - [DTGPUService._sendError]
//   - [DTGPUService._sendErrorMessageCode]
//   - [DTGPUService._sendMessage]
//   - [DTGPUService._setupDataSources]
//   - [DTGPUService._startHeartbeatTimer]
//   - [DTGPUService._stopHeartbeatTimer]
//   - [DTGPUService._waitForProcessMetalDeviceCounterProfileIntervalWindowLimit]
//   - [DTGPUService.ConfigureAPS]
//   - [DTGPUService.ConfigureCountersCounterProfileIntervalWindowLimitTracingPID]
//   - [DTGPUService.CurrentConsistentGPUPerformanceState]
//   - [DTGPUService.DataSourceFromGPUIndex]
//   - [DTGPUService.Delegate]
//   - [DTGPUService.SetDelegate]
//   - [DTGPUService.DisableConsistentGPUPerformanceState]
//   - [DTGPUService.EnableConsistentGPUPerformanceStateAcceleratorID]
//   - [DTGPUService.EnableMultiSourceCounters]
//   - [DTGPUService.EnableShaderProfiler]
//   - [DTGPUService.FlushRemainingData]
//   - [DTGPUService.HandleExternalGPUEventsForDeviceNotification]
//   - [DTGPUService.ImportAPSData]
//   - [DTGPUService.MessageReceived]
//   - [DTGPUService.ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex]
//   - [DTGPUService.RequestDeviceGPUInfo]
//   - [DTGPUService.SetAPSCounterConfig]
//   - [DTGPUService.StartCollectingCounters]
//   - [DTGPUService.StopCollectingCounters]
//   - [DTGPUService.InitWithChannel]
//   - [DTGPUService.DebugDescription]
//   - [DTGPUService.Description]
//   - [DTGPUService.Hash]
//   - [DTGPUService.Superclass]
type DTGPUService struct {
	objectivec.Object
}

// DTGPUServiceFromID constructs a [DTGPUService] from an objc.ID.
func DTGPUServiceFromID(id objc.ID) DTGPUService {
	return DTGPUService{objectivec.Object{ID: id}}
}

// NOTE: DTGPUService embeds objectivec.Object because the parent type is
// unavailable, but IDTGPUService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTGPUService] class.
//
// # Methods
//
//   - [IDTGPUService._addGPU]
//   - [IDTGPUService._configureDataSourcesAndSendMessageCounterProfileIntervalWindowLimit]
//   - [IDTGPUService._constructMessagePayloadSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex]
//   - [IDTGPUService._findDataSourcesForTargetProcess]
//   - [IDTGPUService._removeGPU]
//   - [IDTGPUService._resetAllDataSources]
//   - [IDTGPUService._sendError]
//   - [IDTGPUService._sendErrorMessageCode]
//   - [IDTGPUService._sendMessage]
//   - [IDTGPUService._setupDataSources]
//   - [IDTGPUService._startHeartbeatTimer]
//   - [IDTGPUService._stopHeartbeatTimer]
//   - [IDTGPUService._waitForProcessMetalDeviceCounterProfileIntervalWindowLimit]
//   - [IDTGPUService.ConfigureAPS]
//   - [IDTGPUService.ConfigureCountersCounterProfileIntervalWindowLimitTracingPID]
//   - [IDTGPUService.CurrentConsistentGPUPerformanceState]
//   - [IDTGPUService.DataSourceFromGPUIndex]
//   - [IDTGPUService.Delegate]
//   - [IDTGPUService.SetDelegate]
//   - [IDTGPUService.DisableConsistentGPUPerformanceState]
//   - [IDTGPUService.EnableConsistentGPUPerformanceStateAcceleratorID]
//   - [IDTGPUService.EnableMultiSourceCounters]
//   - [IDTGPUService.EnableShaderProfiler]
//   - [IDTGPUService.FlushRemainingData]
//   - [IDTGPUService.HandleExternalGPUEventsForDeviceNotification]
//   - [IDTGPUService.ImportAPSData]
//   - [IDTGPUService.MessageReceived]
//   - [IDTGPUService.ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex]
//   - [IDTGPUService.RequestDeviceGPUInfo]
//   - [IDTGPUService.SetAPSCounterConfig]
//   - [IDTGPUService.StartCollectingCounters]
//   - [IDTGPUService.StopCollectingCounters]
//   - [IDTGPUService.InitWithChannel]
//   - [IDTGPUService.DebugDescription]
//   - [IDTGPUService.Description]
//   - [IDTGPUService.Hash]
//   - [IDTGPUService.Superclass]
type IDTGPUService interface {
	IDTXService

	// Topic: Methods

	_addGPU(gpu objectivec.IObject)
	_configureDataSourcesAndSendMessageCounterProfileIntervalWindowLimit(message objectivec.IObject, profile uint32, interval uint64, limit uint64)
	_constructMessagePayloadSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex(payload *uint64, count uint64, length uint64, source objectivec.IObject, type_ uint64, index uint32, index2 uint32) objectivec.IObject
	_findDataSourcesForTargetProcess(process int32) objectivec.IObject
	_removeGPU(gpu uint64)
	_resetAllDataSources()
	_sendError(error_ objectivec.IObject)
	_sendErrorMessageCode(message objectivec.IObject, code uint64)
	_sendMessage(message objectivec.IObject)
	_setupDataSources()
	_startHeartbeatTimer()
	_stopHeartbeatTimer()
	_waitForProcessMetalDeviceCounterProfileIntervalWindowLimit(device int32, profile uint32, interval uint64, limit uint64)
	ConfigureAPS(aps objectivec.IObject)
	ConfigureCountersCounterProfileIntervalWindowLimitTracingPID(counters uint64, profile uint32, interval uint64, limit uint64, pid int32)
	CurrentConsistentGPUPerformanceState() objectivec.IObject
	DataSourceFromGPUIndex(gPUIndex uint64) objectivec.IObject
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	DisableConsistentGPUPerformanceState(state uint64) objectivec.IObject
	EnableConsistentGPUPerformanceStateAcceleratorID(state uint64, id uint64) bool
	EnableMultiSourceCounters()
	EnableShaderProfiler()
	FlushRemainingData() objectivec.IObject
	HandleExternalGPUEventsForDeviceNotification(device objectivec.IObject, notification objectivec.IObject)
	ImportAPSData(aPSData objectivec.IObject)
	MessageReceived(received objectivec.IObject)
	ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex(data *uint64, count uint64, length uint64, source objectivec.IObject, type_ uint64, index uint32, index2 uint32)
	RequestDeviceGPUInfo() objectivec.IObject
	SetAPSCounterConfig(config objectivec.IObject)
	StartCollectingCounters()
	StopCollectingCounters() objectivec.IObject
	InitWithChannel(channel objectivec.IObject) DTGPUService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTGPUService) Init() DTGPUService {
	rv := objc.SendIfResponds[DTGPUService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUService) Autorelease() DTGPUService {
	rv := objc.SendIfResponds[DTGPUService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUService creates a new DTGPUService instance.
func NewDTGPUService() DTGPUService {
	class := getDTGPUServiceClass()
	rv := objc.SendIfResponds[DTGPUService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUServiceWithChannel(channel objectivec.IObject) DTGPUService {
	instance := getDTGPUServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTGPUServiceFromID(rv)
}

func (d DTGPUService) _addGPU(gpu objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addGPU:"), gpu)
}

// AddGPU is an exported wrapper for the private method _addGPU.
func (d DTGPUService) AddGPU(gpu objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addGPU:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addGPU:"}
		return err
	}
	d._addGPU(gpu)
	return nil
}

// CanAddGPU reports whether the receiver responds to the private selector _addGPU:.
func (d DTGPUService) CanAddGPU() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addGPU:"))
}
func (d DTGPUService) _configureDataSourcesAndSendMessageCounterProfileIntervalWindowLimit(message objectivec.IObject, profile uint32, interval uint64, limit uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_configureDataSourcesAndSendMessage:counterProfile:interval:windowLimit:"), message, profile, interval, limit)
}

// ConfigureDataSourcesAndSendMessageCounterProfileIntervalWindowLimit is an exported wrapper for the private method _configureDataSourcesAndSendMessageCounterProfileIntervalWindowLimit.
func (d DTGPUService) ConfigureDataSourcesAndSendMessageCounterProfileIntervalWindowLimit(message objectivec.IObject, profile uint32, interval uint64, limit uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_configureDataSourcesAndSendMessage:counterProfile:interval:windowLimit:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_configureDataSourcesAndSendMessage:counterProfile:interval:windowLimit:"}
		return err
	}
	d._configureDataSourcesAndSendMessageCounterProfileIntervalWindowLimit(message, profile, interval, limit)
	return nil
}

// CanConfigureDataSourcesAndSendMessageCounterProfileIntervalWindowLimit reports whether the receiver responds to the private selector _configureDataSourcesAndSendMessage:counterProfile:interval:windowLimit:.
func (d DTGPUService) CanConfigureDataSourcesAndSendMessageCounterProfileIntervalWindowLimit() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_configureDataSourcesAndSendMessage:counterProfile:interval:windowLimit:"))
}
func (d DTGPUService) _constructMessagePayloadSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex(payload *uint64, count uint64, length uint64, source objectivec.IObject, type_ uint64, index uint32, index2 uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_constructMessagePayload:sampleCount:length:dataSource:sampleType:ringBufferIndex:sourceIndex:"), unsafe.Pointer(payload), count, length, source, type_, index, index2)
	return objectivec.Object{ID: rv}
}

// ConstructMessagePayloadSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex is an exported wrapper for the private method _constructMessagePayloadSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex.
func (d DTGPUService) ConstructMessagePayloadSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex(payload *uint64, count uint64, length uint64, source objectivec.IObject, type_ uint64, index uint32, index2 uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_constructMessagePayload:sampleCount:length:dataSource:sampleType:ringBufferIndex:sourceIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_constructMessagePayload:sampleCount:length:dataSource:sampleType:ringBufferIndex:sourceIndex:"}
		return nil, err
	}
	return d._constructMessagePayloadSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex(payload, count, length, source, type_, index, index2), nil
}

// CanConstructMessagePayloadSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex reports whether the receiver responds to the private selector _constructMessagePayload:sampleCount:length:dataSource:sampleType:ringBufferIndex:sourceIndex:.
func (d DTGPUService) CanConstructMessagePayloadSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_constructMessagePayload:sampleCount:length:dataSource:sampleType:ringBufferIndex:sourceIndex:"))
}
func (d DTGPUService) _findDataSourcesForTargetProcess(process int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_findDataSourcesForTargetProcess:"), process)
	return objectivec.Object{ID: rv}
}

// FindDataSourcesForTargetProcess is an exported wrapper for the private method _findDataSourcesForTargetProcess.
func (d DTGPUService) FindDataSourcesForTargetProcess(process int32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_findDataSourcesForTargetProcess:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findDataSourcesForTargetProcess:"}
		return nil, err
	}
	return d._findDataSourcesForTargetProcess(process), nil
}

// CanFindDataSourcesForTargetProcess reports whether the receiver responds to the private selector _findDataSourcesForTargetProcess:.
func (d DTGPUService) CanFindDataSourcesForTargetProcess() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_findDataSourcesForTargetProcess:"))
}
func (d DTGPUService) _removeGPU(gpu uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_removeGPU:"), gpu)
}

// RemoveGPU is an exported wrapper for the private method _removeGPU.
func (d DTGPUService) RemoveGPU(gpu uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_removeGPU:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeGPU:"}
		return err
	}
	d._removeGPU(gpu)
	return nil
}

// CanRemoveGPU reports whether the receiver responds to the private selector _removeGPU:.
func (d DTGPUService) CanRemoveGPU() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_removeGPU:"))
}
func (d DTGPUService) _resetAllDataSources() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_resetAllDataSources"))
}

// ResetAllDataSources is an exported wrapper for the private method _resetAllDataSources.
func (d DTGPUService) ResetAllDataSources() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_resetAllDataSources")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_resetAllDataSources"}
		return err
	}
	d._resetAllDataSources()
	return nil
}

// CanResetAllDataSources reports whether the receiver responds to the private selector _resetAllDataSources.
func (d DTGPUService) CanResetAllDataSources() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_resetAllDataSources"))
}
func (d DTGPUService) _sendError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sendError:"), error_)
}

// SendError is an exported wrapper for the private method _sendError.
func (d DTGPUService) SendError(error_ objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sendError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sendError:"}
		return err
	}
	d._sendError(error_)
	return nil
}

// CanSendError reports whether the receiver responds to the private selector _sendError:.
func (d DTGPUService) CanSendError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sendError:"))
}
func (d DTGPUService) _sendErrorMessageCode(message objectivec.IObject, code uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sendErrorMessage:code:"), message, code)
}

// SendErrorMessageCode is an exported wrapper for the private method _sendErrorMessageCode.
func (d DTGPUService) SendErrorMessageCode(message objectivec.IObject, code uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sendErrorMessage:code:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sendErrorMessage:code:"}
		return err
	}
	d._sendErrorMessageCode(message, code)
	return nil
}

// CanSendErrorMessageCode reports whether the receiver responds to the private selector _sendErrorMessage:code:.
func (d DTGPUService) CanSendErrorMessageCode() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sendErrorMessage:code:"))
}
func (d DTGPUService) _sendMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sendMessage:"), message)
}

// SendMessage is an exported wrapper for the private method _sendMessage.
func (d DTGPUService) SendMessage(message objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sendMessage:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sendMessage:"}
		return err
	}
	d._sendMessage(message)
	return nil
}

// CanSendMessage reports whether the receiver responds to the private selector _sendMessage:.
func (d DTGPUService) CanSendMessage() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sendMessage:"))
}
func (d DTGPUService) _setupDataSources() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setupDataSources"))
}

// SetupDataSources is an exported wrapper for the private method _setupDataSources.
func (d DTGPUService) SetupDataSources() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setupDataSources")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupDataSources"}
		return err
	}
	d._setupDataSources()
	return nil
}

// CanSetupDataSources reports whether the receiver responds to the private selector _setupDataSources.
func (d DTGPUService) CanSetupDataSources() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setupDataSources"))
}
func (d DTGPUService) _startHeartbeatTimer() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_startHeartbeatTimer"))
}

// StartHeartbeatTimer is an exported wrapper for the private method _startHeartbeatTimer.
func (d DTGPUService) StartHeartbeatTimer() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_startHeartbeatTimer")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_startHeartbeatTimer"}
		return err
	}
	d._startHeartbeatTimer()
	return nil
}

// CanStartHeartbeatTimer reports whether the receiver responds to the private selector _startHeartbeatTimer.
func (d DTGPUService) CanStartHeartbeatTimer() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_startHeartbeatTimer"))
}
func (d DTGPUService) _stopHeartbeatTimer() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_stopHeartbeatTimer"))
}

// StopHeartbeatTimer is an exported wrapper for the private method _stopHeartbeatTimer.
func (d DTGPUService) StopHeartbeatTimer() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_stopHeartbeatTimer")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_stopHeartbeatTimer"}
		return err
	}
	d._stopHeartbeatTimer()
	return nil
}

// CanStopHeartbeatTimer reports whether the receiver responds to the private selector _stopHeartbeatTimer.
func (d DTGPUService) CanStopHeartbeatTimer() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_stopHeartbeatTimer"))
}
func (d DTGPUService) _waitForProcessMetalDeviceCounterProfileIntervalWindowLimit(device int32, profile uint32, interval uint64, limit uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_waitForProcessMetalDevice:counterProfile:interval:windowLimit:"), device, profile, interval, limit)
}

// WaitForProcessMetalDeviceCounterProfileIntervalWindowLimit is an exported wrapper for the private method _waitForProcessMetalDeviceCounterProfileIntervalWindowLimit.
func (d DTGPUService) WaitForProcessMetalDeviceCounterProfileIntervalWindowLimit(device int32, profile uint32, interval uint64, limit uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_waitForProcessMetalDevice:counterProfile:interval:windowLimit:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_waitForProcessMetalDevice:counterProfile:interval:windowLimit:"}
		return err
	}
	d._waitForProcessMetalDeviceCounterProfileIntervalWindowLimit(device, profile, interval, limit)
	return nil
}

// CanWaitForProcessMetalDeviceCounterProfileIntervalWindowLimit reports whether the receiver responds to the private selector _waitForProcessMetalDevice:counterProfile:interval:windowLimit:.
func (d DTGPUService) CanWaitForProcessMetalDeviceCounterProfileIntervalWindowLimit() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_waitForProcessMetalDevice:counterProfile:interval:windowLimit:"))
}
func (d DTGPUService) ConfigureAPS(aps objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("configureAPS:"), aps)
}
func (d DTGPUService) ConfigureCountersCounterProfileIntervalWindowLimitTracingPID(counters uint64, profile uint32, interval uint64, limit uint64, pid int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("configureCounters:counterProfile:interval:windowLimit:tracingPID:"), counters, profile, interval, limit, pid)
}
func (d DTGPUService) CurrentConsistentGPUPerformanceState() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("currentConsistentGPUPerformanceState"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUService) DataSourceFromGPUIndex(gPUIndex uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dataSourceFromGPUIndex:"), gPUIndex)
	return objectivec.Object{ID: rv}
}
func (d DTGPUService) DisableConsistentGPUPerformanceState(state uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("disableConsistentGPUPerformanceState:"), state)
	return objectivec.Object{ID: rv}
}
func (d DTGPUService) EnableConsistentGPUPerformanceStateAcceleratorID(state uint64, id uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enableConsistentGPUPerformanceState:acceleratorID:"), state, id)
	return rv
}
func (d DTGPUService) EnableMultiSourceCounters() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enableMultiSourceCounters"))
}
func (d DTGPUService) EnableShaderProfiler() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enableShaderProfiler"))
}
func (d DTGPUService) FlushRemainingData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("flushRemainingData"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUService) HandleExternalGPUEventsForDeviceNotification(device objectivec.IObject, notification objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("handleExternalGPUEventsForDevice:notification:"), device, notification)
}
func (d DTGPUService) ImportAPSData(aPSData objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("importAPSData:"), aPSData)
}
func (d DTGPUService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTGPUService) ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex(data *uint64, count uint64, length uint64, source objectivec.IObject, type_ uint64, index uint32, index2 uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readyToSendData:sampleCount:length:dataSource:sampleType:ringBufferIndex:sourceIndex:"), unsafe.Pointer(data), count, length, source, type_, index, index2)
}
func (d DTGPUService) RequestDeviceGPUInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("requestDeviceGPUInfo"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUService) SetAPSCounterConfig(config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAPSCounterConfig:"), config)
}
func (d DTGPUService) StartCollectingCounters() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startCollectingCounters"))
}
func (d DTGPUService) StopCollectingCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stopCollectingCounters"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUService) InitWithChannel(channel objectivec.IObject) DTGPUService {
	rv := objc.SendIfResponds[DTGPUService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTGPUServiceClass DTGPUServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTGPUServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
func (_DTGPUServiceClass DTGPUServiceClass) ServiceName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTGPUServiceClass.class), objc.Sel("serviceName"))
	return objectivec.Object{ID: rv}
}

func (d DTGPUService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUService) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("delegate"))
	return rv
}
func (d DTGPUService) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegate:"), value)
}
func (d DTGPUService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTGPUService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
