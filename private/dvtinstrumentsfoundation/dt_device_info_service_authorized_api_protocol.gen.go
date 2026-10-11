// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTDeviceInfoServiceAuthorizedAPI protocol.
type DTDeviceInfoServiceAuthorizedAPI interface {
	objectivec.IObject

	// AllAnalysisModes protocol.
	AllAnalysisModes() objectivec.IObject

	// CounterAnalysisWithName protocol.
	CounterAnalysisWithName(name objectivec.IObject) objectivec.IObject

	// CreateSignatureFromLibraryUUIDSharedCacheUUIDAndPath protocol.
	CreateSignatureFromLibraryUUIDSharedCacheUUIDAndPath(uuid objectivec.IObject, uuid2 objectivec.IObject, path objectivec.IObject) objectivec.IObject

	// DeepSymbolOwnerSignatureForPidUuid protocol.
	DeepSymbolOwnerSignatureForPidUuid(pid objectivec.IObject, uuid objectivec.IObject) objectivec.IObject

	// DirectoryListingForPath protocol.
	DirectoryListingForPath(path objectivec.IObject) objectivec.IObject

	// EnableExpiredPidTracking protocol.
	EnableExpiredPidTracking(tracking objectivec.IObject)

	// ExecnameForPid protocol.
	ExecnameForPid(pid objectivec.IObject) objectivec.IObject

	// HardwareInformation protocol.
	HardwareInformation() objectivec.IObject

	// IconDescriptionFileForAppPath protocol.
	IconDescriptionFileForAppPath(path objectivec.IObject) objectivec.IObject

	// IsRunningPid protocol.
	IsRunningPid(pid objectivec.IObject) objectivec.IObject

	// KpepDatabase protocol.
	KpepDatabase() objectivec.IObject

	// MachKernelName protocol.
	MachKernelName() objectivec.IObject

	// MachTimeInfo protocol.
	MachTimeInfo() objectivec.IObject

	// NameForUID protocol.
	NameForUID(uid objectivec.IObject) objectivec.IObject

	// NetworkInformation protocol.
	NetworkInformation() objectivec.IObject

	// RetrieveHardwareCounterConfigurableOffset protocol.
	RetrieveHardwareCounterConfigurableOffset() objectivec.IObject

	// RunningProcessWithPid protocol.
	RunningProcessWithPid(pid objectivec.IObject) objectivec.IObject

	// RunningProcesses protocol.
	RunningProcesses() objectivec.IObject

	// SymbolicatorSignatureForPidTrackingSelector protocol.
	SymbolicatorSignatureForPidTrackingSelector(pid objectivec.IObject, selector objectivec.IObject) objectivec.IObject

	// SysmonCoalitionAttributes protocol.
	SysmonCoalitionAttributes() objectivec.IObject

	// SysmonProcessAttributes protocol.
	SysmonProcessAttributes() objectivec.IObject

	// SysmonSystemAttributes protocol.
	SysmonSystemAttributes() objectivec.IObject

	// TraceCodesFile protocol.
	TraceCodesFile() objectivec.IObject

	// UnregisterSignatureTrackingForPid protocol.
	UnregisterSignatureTrackingForPid(pid objectivec.IObject)
}

// DTDeviceInfoServiceAuthorizedAPIObject wraps an existing Objective-C object that conforms to the DTDeviceInfoServiceAuthorizedAPI protocol.
type DTDeviceInfoServiceAuthorizedAPIObject struct {
	objectivec.Object
}

func (o DTDeviceInfoServiceAuthorizedAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTDeviceInfoServiceAuthorizedAPIObjectFromID constructs a [DTDeviceInfoServiceAuthorizedAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTDeviceInfoServiceAuthorizedAPIObjectFromID(id objc.ID) DTDeviceInfoServiceAuthorizedAPIObject {
	return DTDeviceInfoServiceAuthorizedAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTDeviceInfoServiceAuthorizedAPIObject) AllAnalysisModes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("allAnalysisModes"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) CounterAnalysisWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("counterAnalysisWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) CreateSignatureFromLibraryUUIDSharedCacheUUIDAndPath(uuid objectivec.IObject, uuid2 objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("createSignatureFromLibraryUUID:sharedCacheUUID:andPath:"), uuid, uuid2, path)
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) DeepSymbolOwnerSignatureForPidUuid(pid objectivec.IObject, uuid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("deepSymbolOwnerSignatureForPid:uuid:"), pid, uuid)
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) DirectoryListingForPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("directoryListingForPath:"), path)
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) EnableExpiredPidTracking(tracking objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("enableExpiredPidTracking:"), tracking)
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) ExecnameForPid(pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("execnameForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) HardwareInformation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("hardwareInformation"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) IconDescriptionFileForAppPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("iconDescriptionFileForAppPath:"), path)
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) IsRunningPid(pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("isRunningPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) KpepDatabase() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("kpepDatabase"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) MachKernelName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("machKernelName"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) MachTimeInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("machTimeInfo"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) NameForUID(uid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("nameForUID:"), uid)
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) NetworkInformation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("networkInformation"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) RetrieveHardwareCounterConfigurableOffset() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("retrieveHardwareCounterConfigurableOffset"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) RunningProcessWithPid(pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("runningProcessWithPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) RunningProcesses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("runningProcesses"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) SymbolicatorSignatureForPidTrackingSelector(pid objectivec.IObject, selector objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("symbolicatorSignatureForPid:trackingSelector:"), pid, selector)
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) SysmonCoalitionAttributes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sysmonCoalitionAttributes"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) SysmonProcessAttributes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sysmonProcessAttributes"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) SysmonSystemAttributes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sysmonSystemAttributes"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) TraceCodesFile() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("traceCodesFile"))
	return objectivec.Object{ID: rv}
}
func (o DTDeviceInfoServiceAuthorizedAPIObject) UnregisterSignatureTrackingForPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("unregisterSignatureTrackingForPid:"), pid)
}
