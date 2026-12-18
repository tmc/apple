// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTDeviceInfoService] class.
var (
	_DTDeviceInfoServiceClass     DTDeviceInfoServiceClass
	_DTDeviceInfoServiceClassOnce sync.Once
)

func getDTDeviceInfoServiceClass() DTDeviceInfoServiceClass {
	_DTDeviceInfoServiceClassOnce.Do(func() {
		_DTDeviceInfoServiceClass = DTDeviceInfoServiceClass{class: objc.GetClass("DTDeviceInfoService")}
	})
	return _DTDeviceInfoServiceClass
}

// GetDTDeviceInfoServiceClass returns the class object for DTDeviceInfoService.
func GetDTDeviceInfoServiceClass() DTDeviceInfoServiceClass {
	return getDTDeviceInfoServiceClass()
}

type DTDeviceInfoServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTDeviceInfoServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTDeviceInfoServiceClass) Alloc() DTDeviceInfoService {
	rv := objc.SendIfResponds[DTDeviceInfoService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTDeviceInfoService._configurationProperties]
//   - [DTDeviceInfoService._getIOMFBProperties]
//   - [DTDeviceInfoService._lookupInt32Sysctl]
//   - [DTDeviceInfoService._lookupInt64Sysctl]
//   - [DTDeviceInfoService._processDictionaryForProcInfo]
//   - [DTDeviceInfoService.AllAnalysisModes]
//   - [DTDeviceInfoService.CounterAnalysisWithName]
//   - [DTDeviceInfoService.CreateSignatureFromLibraryUUIDSharedCacheUUIDAndPath]
//   - [DTDeviceInfoService.DeepSymbolOwnerSignatureForPidUuid]
//   - [DTDeviceInfoService.DirectoryListingForPath]
//   - [DTDeviceInfoService.EnableExpiredPidTracking]
//   - [DTDeviceInfoService.ExecnameForPid]
//   - [DTDeviceInfoService.HardwareInformation]
//   - [DTDeviceInfoService.HwCPU64BitCapable]
//   - [DTDeviceInfoService.HwCPUsubtype]
//   - [DTDeviceInfoService.HwCPUtype]
//   - [DTDeviceInfoService.IconDescriptionFileForAppPath]
//   - [DTDeviceInfoService.IsRunningPid]
//   - [DTDeviceInfoService.KpepDatabase]
//   - [DTDeviceInfoService.LookupSysctl]
//   - [DTDeviceInfoService.MachKernelName]
//   - [DTDeviceInfoService.MachTimeInfo]
//   - [DTDeviceInfoService.MessageReceived]
//   - [DTDeviceInfoService.NameForUID]
//   - [DTDeviceInfoService.NetworkInformation]
//   - [DTDeviceInfoService.NumberOfCpus]
//   - [DTDeviceInfoService.NumberOfPhysicalCpus]
//   - [DTDeviceInfoService.ProductVersion]
//   - [DTDeviceInfoService.RetrieveHardwareCounterConfigurableOffset]
//   - [DTDeviceInfoService.RunningProcessWithPid]
//   - [DTDeviceInfoService.RunningProcesses]
//   - [DTDeviceInfoService.SymbolicatorSignatureForPidTrackingSelector]
//   - [DTDeviceInfoService.SysmonCoalitionAttributes]
//   - [DTDeviceInfoService.SysmonProcessAttributes]
//   - [DTDeviceInfoService.SysmonSystemAttributes]
//   - [DTDeviceInfoService.TraceCodesFile]
//   - [DTDeviceInfoService.UniqueID]
//   - [DTDeviceInfoService.UnregisterSignatureTrackingForPid]
//   - [DTDeviceInfoService.InitWithChannel]
//   - [DTDeviceInfoService.DebugDescription]
//   - [DTDeviceInfoService.Description]
//   - [DTDeviceInfoService.Hash]
//   - [DTDeviceInfoService.Superclass]
type DTDeviceInfoService struct {
	objectivec.Object
}

// DTDeviceInfoServiceFromID constructs a [DTDeviceInfoService] from an objc.ID.
func DTDeviceInfoServiceFromID(id objc.ID) DTDeviceInfoService {
	return DTDeviceInfoService{objectivec.Object{ID: id}}
}

// NOTE: DTDeviceInfoService embeds objectivec.Object because the parent type is
// unavailable, but IDTDeviceInfoService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTDeviceInfoService] class.
//
// # Methods
//
//   - [IDTDeviceInfoService._configurationProperties]
//   - [IDTDeviceInfoService._getIOMFBProperties]
//   - [IDTDeviceInfoService._lookupInt32Sysctl]
//   - [IDTDeviceInfoService._lookupInt64Sysctl]
//   - [IDTDeviceInfoService._processDictionaryForProcInfo]
//   - [IDTDeviceInfoService.AllAnalysisModes]
//   - [IDTDeviceInfoService.CounterAnalysisWithName]
//   - [IDTDeviceInfoService.CreateSignatureFromLibraryUUIDSharedCacheUUIDAndPath]
//   - [IDTDeviceInfoService.DeepSymbolOwnerSignatureForPidUuid]
//   - [IDTDeviceInfoService.DirectoryListingForPath]
//   - [IDTDeviceInfoService.EnableExpiredPidTracking]
//   - [IDTDeviceInfoService.ExecnameForPid]
//   - [IDTDeviceInfoService.HardwareInformation]
//   - [IDTDeviceInfoService.HwCPU64BitCapable]
//   - [IDTDeviceInfoService.HwCPUsubtype]
//   - [IDTDeviceInfoService.HwCPUtype]
//   - [IDTDeviceInfoService.IconDescriptionFileForAppPath]
//   - [IDTDeviceInfoService.IsRunningPid]
//   - [IDTDeviceInfoService.KpepDatabase]
//   - [IDTDeviceInfoService.LookupSysctl]
//   - [IDTDeviceInfoService.MachKernelName]
//   - [IDTDeviceInfoService.MachTimeInfo]
//   - [IDTDeviceInfoService.MessageReceived]
//   - [IDTDeviceInfoService.NameForUID]
//   - [IDTDeviceInfoService.NetworkInformation]
//   - [IDTDeviceInfoService.NumberOfCpus]
//   - [IDTDeviceInfoService.NumberOfPhysicalCpus]
//   - [IDTDeviceInfoService.ProductVersion]
//   - [IDTDeviceInfoService.RetrieveHardwareCounterConfigurableOffset]
//   - [IDTDeviceInfoService.RunningProcessWithPid]
//   - [IDTDeviceInfoService.RunningProcesses]
//   - [IDTDeviceInfoService.SymbolicatorSignatureForPidTrackingSelector]
//   - [IDTDeviceInfoService.SysmonCoalitionAttributes]
//   - [IDTDeviceInfoService.SysmonProcessAttributes]
//   - [IDTDeviceInfoService.SysmonSystemAttributes]
//   - [IDTDeviceInfoService.TraceCodesFile]
//   - [IDTDeviceInfoService.UniqueID]
//   - [IDTDeviceInfoService.UnregisterSignatureTrackingForPid]
//   - [IDTDeviceInfoService.InitWithChannel]
//   - [IDTDeviceInfoService.DebugDescription]
//   - [IDTDeviceInfoService.Description]
//   - [IDTDeviceInfoService.Hash]
//   - [IDTDeviceInfoService.Superclass]
type IDTDeviceInfoService interface {
	IDTXService

	// Topic: Methods

	_configurationProperties() objectivec.IObject
	_getIOMFBProperties() objectivec.IObject
	_lookupInt32Sysctl(int32Sysctl string) objectivec.IObject
	_lookupInt64Sysctl(int64Sysctl string) objectivec.IObject
	_processDictionaryForProcInfo(info objectivec.IObject) objectivec.IObject
	AllAnalysisModes() objectivec.IObject
	CounterAnalysisWithName(name objectivec.IObject) objectivec.IObject
	CreateSignatureFromLibraryUUIDSharedCacheUUIDAndPath(uuid objectivec.IObject, uuid2 objectivec.IObject, path objectivec.IObject) objectivec.IObject
	DeepSymbolOwnerSignatureForPidUuid(pid objectivec.IObject, uuid objectivec.IObject) objectivec.IObject
	DirectoryListingForPath(path objectivec.IObject) objectivec.IObject
	EnableExpiredPidTracking(tracking objectivec.IObject)
	ExecnameForPid(pid objectivec.IObject) objectivec.IObject
	HardwareInformation() objectivec.IObject
	HwCPU64BitCapable() int32
	HwCPUsubtype() int32
	HwCPUtype() int32
	IconDescriptionFileForAppPath(path objectivec.IObject) objectivec.IObject
	IsRunningPid(pid objectivec.IObject) objectivec.IObject
	KpepDatabase() objectivec.IObject
	LookupSysctl(sysctl string) objectivec.IObject
	MachKernelName() objectivec.IObject
	MachTimeInfo() objectivec.IObject
	MessageReceived(received objectivec.IObject)
	NameForUID(uid objectivec.IObject) objectivec.IObject
	NetworkInformation() objectivec.IObject
	NumberOfCpus() int32
	NumberOfPhysicalCpus() int32
	ProductVersion() objectivec.IObject
	RetrieveHardwareCounterConfigurableOffset() objectivec.IObject
	RunningProcessWithPid(pid objectivec.IObject) objectivec.IObject
	RunningProcesses() objectivec.IObject
	SymbolicatorSignatureForPidTrackingSelector(pid objectivec.IObject, selector objectivec.IObject) objectivec.IObject
	SysmonCoalitionAttributes() objectivec.IObject
	SysmonProcessAttributes() objectivec.IObject
	SysmonSystemAttributes() objectivec.IObject
	TraceCodesFile() objectivec.IObject
	UniqueID() objectivec.IObject
	UnregisterSignatureTrackingForPid(pid objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DTDeviceInfoService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTDeviceInfoService) Init() DTDeviceInfoService {
	rv := objc.SendIfResponds[DTDeviceInfoService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTDeviceInfoService) Autorelease() DTDeviceInfoService {
	rv := objc.SendIfResponds[DTDeviceInfoService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTDeviceInfoService creates a new DTDeviceInfoService instance.
func NewDTDeviceInfoService() DTDeviceInfoService {
	class := getDTDeviceInfoServiceClass()
	rv := objc.SendIfResponds[DTDeviceInfoService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTDeviceInfoServiceWithChannel(channel objectivec.IObject) DTDeviceInfoService {
	instance := getDTDeviceInfoServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTDeviceInfoService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTDeviceInfoServiceFromID(rv)
}

func (d DTDeviceInfoService) _configurationProperties() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_configurationProperties"))
	return objectivec.Object{ID: rv}
}

// ConfigurationProperties is an exported wrapper for the private method _configurationProperties.
func (d DTDeviceInfoService) ConfigurationProperties() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_configurationProperties")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_configurationProperties"}
		return nil, err
	}
	return d._configurationProperties(), nil
}

// CanConfigurationProperties reports whether the receiver responds to the private selector _configurationProperties.
func (d DTDeviceInfoService) CanConfigurationProperties() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_configurationProperties"))
}
func (d DTDeviceInfoService) _getIOMFBProperties() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_getIOMFBProperties"))
	return objectivec.Object{ID: rv}
}

// GetIOMFBProperties is an exported wrapper for the private method _getIOMFBProperties.
func (d DTDeviceInfoService) GetIOMFBProperties() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_getIOMFBProperties")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getIOMFBProperties"}
		return nil, err
	}
	return d._getIOMFBProperties(), nil
}

// CanGetIOMFBProperties reports whether the receiver responds to the private selector _getIOMFBProperties.
func (d DTDeviceInfoService) CanGetIOMFBProperties() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_getIOMFBProperties"))
}
func (d DTDeviceInfoService) _lookupInt32Sysctl(int32Sysctl string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_lookupInt32Sysctl:"), unsafe.Pointer(unsafe.StringData(int32Sysctl+"\x00")))
	return objectivec.Object{ID: rv}
}

// LookupInt32Sysctl is an exported wrapper for the private method _lookupInt32Sysctl.
func (d DTDeviceInfoService) LookupInt32Sysctl(int32Sysctl string) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_lookupInt32Sysctl:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_lookupInt32Sysctl:"}
		return nil, err
	}
	return d._lookupInt32Sysctl(int32Sysctl), nil
}

// CanLookupInt32Sysctl reports whether the receiver responds to the private selector _lookupInt32Sysctl:.
func (d DTDeviceInfoService) CanLookupInt32Sysctl() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_lookupInt32Sysctl:"))
}
func (d DTDeviceInfoService) _lookupInt64Sysctl(int64Sysctl string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_lookupInt64Sysctl:"), unsafe.Pointer(unsafe.StringData(int64Sysctl+"\x00")))
	return objectivec.Object{ID: rv}
}

// LookupInt64Sysctl is an exported wrapper for the private method _lookupInt64Sysctl.
func (d DTDeviceInfoService) LookupInt64Sysctl(int64Sysctl string) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_lookupInt64Sysctl:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_lookupInt64Sysctl:"}
		return nil, err
	}
	return d._lookupInt64Sysctl(int64Sysctl), nil
}

// CanLookupInt64Sysctl reports whether the receiver responds to the private selector _lookupInt64Sysctl:.
func (d DTDeviceInfoService) CanLookupInt64Sysctl() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_lookupInt64Sysctl:"))
}
func (d DTDeviceInfoService) _processDictionaryForProcInfo(info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_processDictionaryForProcInfo:"), info)
	return objectivec.Object{ID: rv}
}

// ProcessDictionaryForProcInfo is an exported wrapper for the private method _processDictionaryForProcInfo.
func (d DTDeviceInfoService) ProcessDictionaryForProcInfo(info objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processDictionaryForProcInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processDictionaryForProcInfo:"}
		return nil, err
	}
	return d._processDictionaryForProcInfo(info), nil
}

// CanProcessDictionaryForProcInfo reports whether the receiver responds to the private selector _processDictionaryForProcInfo:.
func (d DTDeviceInfoService) CanProcessDictionaryForProcInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processDictionaryForProcInfo:"))
}
func (d DTDeviceInfoService) AllAnalysisModes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allAnalysisModes"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) CounterAnalysisWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("counterAnalysisWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) CreateSignatureFromLibraryUUIDSharedCacheUUIDAndPath(uuid objectivec.IObject, uuid2 objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createSignatureFromLibraryUUID:sharedCacheUUID:andPath:"), uuid, uuid2, path)
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) DeepSymbolOwnerSignatureForPidUuid(pid objectivec.IObject, uuid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("deepSymbolOwnerSignatureForPid:uuid:"), pid, uuid)
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) DirectoryListingForPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("directoryListingForPath:"), path)
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) EnableExpiredPidTracking(tracking objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enableExpiredPidTracking:"), tracking)
}
func (d DTDeviceInfoService) ExecnameForPid(pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("execnameForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) HardwareInformation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("hardwareInformation"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) HwCPU64BitCapable() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("hwCPU64BitCapable"))
	return rv
}
func (d DTDeviceInfoService) HwCPUsubtype() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("hwCPUsubtype"))
	return rv
}
func (d DTDeviceInfoService) HwCPUtype() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("hwCPUtype"))
	return rv
}
func (d DTDeviceInfoService) IconDescriptionFileForAppPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("iconDescriptionFileForAppPath:"), path)
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) IsRunningPid(pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("isRunningPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) KpepDatabase() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("kpepDatabase"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) LookupSysctl(sysctl string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("lookupSysctl:"), unsafe.Pointer(unsafe.StringData(sysctl+"\x00")))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) MachKernelName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("machKernelName"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) MachTimeInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("machTimeInfo"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTDeviceInfoService) NameForUID(uid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nameForUID:"), uid)
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) NetworkInformation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("networkInformation"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) NumberOfCpus() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("numberOfCpus"))
	return rv
}
func (d DTDeviceInfoService) NumberOfPhysicalCpus() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("numberOfPhysicalCpus"))
	return rv
}
func (d DTDeviceInfoService) ProductVersion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("productVersion"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) RetrieveHardwareCounterConfigurableOffset() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("retrieveHardwareCounterConfigurableOffset"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) RunningProcessWithPid(pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("runningProcessWithPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) RunningProcesses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("runningProcesses"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) SymbolicatorSignatureForPidTrackingSelector(pid objectivec.IObject, selector objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolicatorSignatureForPid:trackingSelector:"), pid, selector)
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) SysmonCoalitionAttributes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sysmonCoalitionAttributes"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) SysmonProcessAttributes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sysmonProcessAttributes"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) SysmonSystemAttributes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sysmonSystemAttributes"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) TraceCodesFile() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("traceCodesFile"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) UniqueID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("uniqueID"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceInfoService) UnregisterSignatureTrackingForPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unregisterSignatureTrackingForPid:"), pid)
}
func (d DTDeviceInfoService) InitWithChannel(channel objectivec.IObject) DTDeviceInfoService {
	rv := objc.SendIfResponds[DTDeviceInfoService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTDeviceInfoServiceClass DTDeviceInfoServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTDeviceInfoServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTDeviceInfoService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTDeviceInfoService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTDeviceInfoService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTDeviceInfoService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
