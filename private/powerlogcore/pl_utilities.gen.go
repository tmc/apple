// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLUtilities] class.
var (
	_PLUtilitiesClass     PLUtilitiesClass
	_PLUtilitiesClassOnce sync.Once
)

func getPLUtilitiesClass() PLUtilitiesClass {
	_PLUtilitiesClassOnce.Do(func() {
		_PLUtilitiesClass = PLUtilitiesClass{class: objc.GetClass("PLUtilities")}
	})
	return _PLUtilitiesClass
}

// GetPLUtilitiesClass returns the class object for PLUtilities.
func GetPLUtilitiesClass() PLUtilitiesClass {
	return getPLUtilitiesClass()
}

type PLUtilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLUtilitiesClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLUtilitiesClass) Alloc() PLUtilities {
	rv := objc.SendIfResponds[PLUtilities](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLUtilities struct {
	objectivec.Object
}

// PLUtilitiesFromID constructs a [PLUtilities] from an objc.ID.
func PLUtilitiesFromID(id objc.ID) PLUtilities {
	return PLUtilities{objectivec.Object{ID: id}}
}

// Ensure PLUtilities implements IPLUtilities.
var _ IPLUtilities = PLUtilities{}

// An interface definition for the [PLUtilities] class.
type IPLUtilities interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PLUtilities) Init() PLUtilities {
	rv := objc.SendIfResponds[PLUtilities](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLUtilities) Autorelease() PLUtilities {
	rv := objc.SendIfResponds[PLUtilities](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLUtilities creates a new PLUtilities instance.
func NewPLUtilities() PLUtilities {
	class := getPLUtilitiesClass()
	rv := objc.SendIfResponds[PLUtilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PLUtilitiesClass PLUtilitiesClass) AppDeletionEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("AppDeletionEnabled"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) JSONSanitizeDictionary(dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("JSONSanitizeDictionary:"), dictionary)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) MavRevStringQuery() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("MavRevStringQuery"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) OverrideAllowlistEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("OverrideAllowlistEnabled"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) PLCopyItemsFromPathToPath(path objectivec.IObject, path2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("PLCopyItemsFromPath:toPath:"), path, path2)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) PreUnlockTelemetryEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("PreUnlockTelemetryEnabled"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) SwitchToIncrementalVacuumEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("SwitchToIncrementalVacuumEnabled"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) AllSubClassesForClass(class objc.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("allSubClassesForClass:"), class)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) AllowQueryFromPeer(peer objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("allowQueryFromPeer:"), peer)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) AutomatedDeviceGroup() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("automatedDeviceGroup"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) BinaryPathForPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("binaryPathForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) BucketForValueForBucketSize(value int64, size int32) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_PLUtilitiesClass.class), objc.Sel("bucketForValue:forBucketSize:"), value, size)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) BuildVersion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("buildVersion"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) BundleIDFromPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("bundleIDFromPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) BundleIDFromProcessName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("bundleIDFromProcessName:"), name)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) BundleIDFromURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("bundleIDFromURL:"), url)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) BundleVersionFromURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("bundleVersionFromURL:"), url)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) CanLogModeFullMode(mode objectivec.IObject, mode2 bool) int16 {
	rv := objc.SendIfResponds[int16](objc.ID(_PLUtilitiesClass.class), objc.Sel("canLogMode:fullMode:"), mode, mode2)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) CleanLaunchdApplicationMacOS(os objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("cleanLaunchdApplicationMacOS:"), os)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) CleanLaunchdName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("cleanLaunchdName:"), name)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) CoalitionIDForPid(pid int32) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_PLUtilitiesClass.class), objc.Sel("coalitionIDForPid:"), pid)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) CompareFilesByKeyFile1File2SortAscending(key objectivec.IObject, file1 objectivec.IObject, file2 objectivec.IObject, ascending bool) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_PLUtilitiesClass.class), objc.Sel("compareFilesByKey:file1:file2:sortAscending:"), key, file1, file2, ascending)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) CompressWithSourceWithDestinationWithLevel(source objectivec.IObject, destination objectivec.IObject, level int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("compressWithSource:withDestination:withLevel:"), source, destination, level)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) CompressWithSourceStreamWithDestinationWithLevel(stream *SFILE, destination *SFILE, level int32) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLUtilitiesClass.class), objc.Sel("compressWithSourceStream:withDestination:withLevel:"), unsafe.Pointer(stream), unsafe.Pointer(destination), level)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) ConnectionToQuarantine(quarantine objectivec.IObject) int16 {
	rv := objc.SendIfResponds[int16](objc.ID(_PLUtilitiesClass.class), objc.Sel("connectionToQuarantine:"), quarantine)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) ContainerPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("containerPath"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) ConvertToBase10FromBaseN(base10 objectivec.IObject, n int32) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_PLUtilitiesClass.class), objc.Sel("convertToBase10:fromBaseN:"), base10, n)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) CrashReporterKey() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("crashReporterKey"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) CreateAndChownDirectory(directory objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("createAndChownDirectory:"), directory)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) CreateAndChownDirectoryIfDirectoryDoesNotExist(exist objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("createAndChownDirectoryIfDirectoryDoesNotExist:"), exist)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) DateFromTimeval(timeval kernel.Timeval) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("dateFromTimeval:"), timeval)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) DateFromTimevalSystemTime(time kernel.Timeval) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("dateFromTimevalSystemTime:"), time)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) DateFromnSecEpoch(epoch uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("dateFromnSecEpoch:"), epoch)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) DecompressWithSourceWithDestinationWithRemoveSrc(source objectivec.IObject, destination objectivec.IObject, src bool) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("decompressWithSource:withDestination:withRemoveSrc:"), source, destination, src)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) DecompressWithSourceStreamWithDestinationStream(stream *SFILE, stream2 *SFILE) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLUtilitiesClass.class), objc.Sel("decompressWithSourceStream:withDestinationStream:"), unsafe.Pointer(stream), unsafe.Pointer(stream2))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) DefaultBatteryEnergyCapacity() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLUtilitiesClass.class), objc.Sel("defaultBatteryEnergyCapacity"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) DeviceBootArgs() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("deviceBootArgs"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) DeviceBootTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("deviceBootTime"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) DeviceBootUUID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("deviceBootUUID"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) DeviceRebooted() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("deviceRebooted"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) DirectorySize(size objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_PLUtilitiesClass.class), objc.Sel("directorySize:"), size)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) DispatchSyncIfNotCallerQueueWithBlock(queue objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("dispatchSyncIfNotCallerQueue:withBlock:"), queue, _block1)
}
func (_PLUtilitiesClass PLUtilitiesClass) DispatchTimeInSeconds(seconds float64) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_PLUtilitiesClass.class), objc.Sel("dispatchTimeInSeconds:"), seconds)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) ExitSafe(safe int32) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("exitSafe:"), safe)
}
func (_PLUtilitiesClass PLUtilitiesClass) ExitWithReason(reason int16) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("exitWithReason:"), reason)
}
func (_PLUtilitiesClass PLUtilitiesClass) ExitWithReasonAction(reason int16, action int16) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("exitWithReason:action:"), reason, action)
}
func (_PLUtilitiesClass PLUtilitiesClass) ExitWithReasonConnection(reason int16, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("exitWithReason:connection:"), reason, connection)
}
func (_PLUtilitiesClass PLUtilitiesClass) ExitWithReasonSync(sync int16) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("exitWithReasonSync:"), sync)
}
func (_PLUtilitiesClass PLUtilitiesClass) ExperimentGroup() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("experimentGroup"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) ExtractDateStringAndUUIDStringFromFilePath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("extractDateStringAndUUIDStringFromFilePath:"), path)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) FullModeDaemonName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("fullModeDaemonName"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) FullProcessNameForPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("fullProcessNameForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GasGaugeEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("gasGaugeEnabled"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) GenerateAndUpdateSaltValue(value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("generateAndUpdateSaltValue:"), value)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GenerateHashValueWithSalt(value objectivec.IObject, salt objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("generateHashValue:withSalt:"), value, salt)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GetAllowblocklist() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("getAllowblocklist"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GetCurrMachAbsTimeInSecs() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_PLUtilitiesClass.class), objc.Sel("getCurrMachAbsTimeInSecs"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) GetCurrentMonotonicAndMachAbsTimeMachAbsTimeMachContTime(time *objc.ID, time2 *uint64, time3 *uint64) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("getCurrentMonotonicAndMachAbsTime:machAbsTime:machContTime:"), unsafe.Pointer(time), unsafe.Pointer(time2), unsafe.Pointer(time3))
}
func (_PLUtilitiesClass PLUtilitiesClass) GetDefaultL0bThresholdForDeviceType() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLUtilitiesClass.class), objc.Sel("getDefaultL0bThresholdForDeviceType"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) GetFirstBatteryTimestamp() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("getFirstBatteryTimestamp"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GetHardwarePerfKind(kind uint32) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_PLUtilitiesClass.class), objc.Sel("getHardwarePerfKind:"), kind)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) GetHardwarePerfLevels() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_PLUtilitiesClass.class), objc.Sel("getHardwarePerfLevels"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) GetIdentifierFromEntry(entry objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("getIdentifierFromEntry:"), entry)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GetJetsamPriority(priority int32) JetsamPriorityInfo {
	rv := objc.SendIfResponds[JetsamPriorityInfo](objc.ID(_PLUtilitiesClass.class), objc.Sel("getJetsamPriority:"), priority)
	return JetsamPriorityInfo(rv)
}
func (_PLUtilitiesClass PLUtilitiesClass) GetKVPairsForCASubmissionFromEntry(entry objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("getKVPairsForCASubmissionFromEntry:"), entry)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GetLastBatteryTimestamp() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("getLastBatteryTimestamp"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GetLastSystemTimeOffset() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLUtilitiesClass.class), objc.Sel("getLastSystemTimeOffset"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) GetMachTimebase() *MachTimebaseInfo {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_PLUtilitiesClass.class), objc.Sel("getMachTimebase"))
	return (*MachTimebaseInfo)(rv)
}
func (_PLUtilitiesClass PLUtilitiesClass) GetMachbaseTimeRatio() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLUtilitiesClass.class), objc.Sel("getMachbaseTimeRatio"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) GetOverridableMonotonicNow() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("getOverridableMonotonicNow"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GetPerfStatsForProcess(process objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("getPerfStatsForProcess:"), process)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GetProcessMemoryLimit(limit int32) ProcessMemoryLimitInfo {
	rv := objc.SendIfResponds[ProcessMemoryLimitInfo](objc.ID(_PLUtilitiesClass.class), objc.Sel("getProcessMemoryLimit:"), limit)
	return ProcessMemoryLimitInfo(rv)
}
func (_PLUtilitiesClass PLUtilitiesClass) GetSessionsAllowlist() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("getSessionsAllowlist"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) GrabSysctlValue(value objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLUtilitiesClass.class), objc.Sel("grabSysctlValue:"), value)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) GrabSysctlValueInt64(int64_ objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_PLUtilitiesClass.class), objc.Sel("grabSysctlValueInt64:"), int64_)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) HasBattery() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("hasBattery"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) HasGasGauge() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("hasGasGauge"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) HasInternalKey() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("hasInternalKey"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) HasInternalKeyWithKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("hasInternalKey:"), key)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) HashString(string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("hashString:"), string_)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) InBUIDemoMode() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("inBUIDemoMode"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IntervalPeakCADictionaryForLaunchdNameIntervalMaxKB(name objectivec.IObject, kb uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("intervalPeakCADictionaryForLaunchdName:intervalMaxKB:"), name, kb)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) IsALSCurveHigherThanDefault() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isALSCurveHigherThanDefault"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsAppAnalyticsEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isAppAnalyticsEnabled"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsDaemonOrAppleXPCService(xPCService int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isDaemonOrAppleXPCService:"), xPCService)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsEduMode() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isEduMode"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsFullModeDaemon() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isFullModeDaemon"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsHealthDataSubmissionAllowed() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isHealthDataSubmissionAllowed"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsHeySiriEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isHeySiriEnabled"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsImproveFitnessPlusEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isImproveFitnessPlusEnabled"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsLiteModeDaemon() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isLiteModeDaemon"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsPerfPowerMetricd() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isPerfPowerMetricd"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsPingPongChargingWithAndBatteryLevelPercent(with bool, percent float64) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isPingPongChargingWith:andBatteryLevelPercent:"), with, percent)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsPowerexceptionsd() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isPowerexceptionsd"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsPowerlogHelperd() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isPowerlogHelperd"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsSafetyDataSubmissionAllowed() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isSafetyDataSubmissionAllowed"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsSiriEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isSiriEnabled"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) IsValidString(string_ objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("isValidString:"), string_)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) LaunchdNameToProcessName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("launchdNameToProcessName:"), name)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) LiteModeDaemonName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("liteModeDaemonName"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) LogModeForEntryKeyWithKeyAndValue(key objectivec.IObject, key2 objectivec.IObject, value objectivec.IObject) int16 {
	rv := objc.SendIfResponds[int16](objc.ID(_PLUtilitiesClass.class), objc.Sel("logModeForEntryKey:withKey:andValue:"), key, key2, value)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) MachTimeFromSeconds(seconds float64) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_PLUtilitiesClass.class), objc.Sel("machTimeFromSeconds:"), seconds)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) MaxProcessCount() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_PLUtilitiesClass.class), objc.Sel("maxProcessCount"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) MobileUserADG() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("mobileUserADG"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) ModeForEntryKeyWithKeyName(key objectivec.IObject, name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("modeForEntryKey:withKeyName:"), key, name)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) MoveItemAtPathToPathWithNameError(path objectivec.IObject, path2 objectivec.IObject, name objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("moveItemAtPath:toPath:withName:error:"), path, path2, name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("moveItemAtPath:toPath:withName:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (_PLUtilitiesClass PLUtilitiesClass) NsFromMachTime(time uint64) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLUtilitiesClass.class), objc.Sel("nsFromMachTime:"), time)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) NumFilesAtPath(path objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLUtilitiesClass.class), objc.Sel("numFilesAtPath:"), path)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) PUUIDForPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("pUUIDForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) PidForProcessName(name objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLUtilitiesClass.class), objc.Sel("pidForProcessName:"), name)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) PostNotificationNameObjectUserInfo(name objectivec.IObject, object objectivec.IObject, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("postNotificationName:object:userInfo:"), name, object, info)
}
func (_PLUtilitiesClass PLUtilitiesClass) PowerlogDefaultForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("powerlogDefaultForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) ProcessNameForPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("processNameForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) QuarantineToPathAction(path objectivec.IObject, action int16) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("quarantineToPath:action:"), path, action)
}
func (_PLUtilitiesClass PLUtilitiesClass) RefreshBUI() {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("refreshBUI"))
}
func (_PLUtilitiesClass PLUtilitiesClass) RemoveOldestFilesFromDirectoryContainingFileNameSubstring(remove int32, directory objectivec.IObject, substring objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLUtilitiesClass.class), objc.Sel("remove:oldestFilesFromDirectory:containingFileNameSubstring:"), remove, directory, substring)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) RemoveFirstPartyBundleIDPrefix(iDPrefix objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("removeFirstPartyBundleIDPrefix:"), iDPrefix)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) ReportZlibResultToCAForEvent(ca int32, event objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("reportZlibResultToCA:forEvent:"), ca, event)
}
func (_PLUtilitiesClass PLUtilitiesClass) RoundToSigFigWithSigFig(fig int32, fig2 int32) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_PLUtilitiesClass.class), objc.Sel("roundToSigFig:withSigFig:"), fig, fig2)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) RoundToSigFigDoubleWithSigFig(double float64, fig int32) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLUtilitiesClass.class), objc.Sel("roundToSigFigDouble:withSigFig:"), double, fig)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) RunningAsMobileUser() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("runningAsMobileUser"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) RunningAsUser() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("runningAsUser"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) SanitizeCAPayload(cAPayload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("sanitizeCAPayload:"), cAPayload)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) SecondsFromMachTime(time uint64) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLUtilitiesClass.class), objc.Sel("secondsFromMachTime:"), time)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) SetMobileOwnerForFile(file objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("setMobileOwnerForFile:"), file)
}
func (_PLUtilitiesClass PLUtilitiesClass) SetPermissionsForFileToValue(file objectivec.IObject, value uint16) {
	objc.SendIfResponds[struct{}](objc.ID(_PLUtilitiesClass.class), objc.Sel("setPermissionsForFile:toValue:"), file, value)
}
func (_PLUtilitiesClass PLUtilitiesClass) ShortUUIDString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("shortUUIDString"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) ShouldCreateQuarantine() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("shouldCreateQuarantine"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) ShouldLogForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("shouldLogForEntryKey:"), key)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) ShouldLogForEntryKeyWithKeyAndValue(key objectivec.IObject, key2 objectivec.IObject, value objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("shouldLogForEntryKey:withKey:andValue:"), key, key2, value)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) ShouldLogPreUnlockTelemetry() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLUtilitiesClass.class), objc.Sel("shouldLogPreUnlockTelemetry"))
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) SupplementalBuildVersion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("supplementalBuildVersion"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) TransactionWorkQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("transactionWorkQueue"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) UidForProcessName(name objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_PLUtilitiesClass.class), objc.Sel("uidForProcessName:"), name)
	return rv
}
func (_PLUtilitiesClass PLUtilitiesClass) WorkQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("workQueue"))
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) WorkQueueForClass(class objc.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("workQueueForClass:"), class)
	return objectivec.Object{ID: rv}
}
func (_PLUtilitiesClass PLUtilitiesClass) WorkQueueForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLUtilitiesClass.class), objc.Sel("workQueueForKey:"), key)
	return objectivec.Object{ID: rv}
}

// DispatchSyncIfNotCallerQueueWithBlockSync is a synchronous wrapper around [PLUtilities.DispatchSyncIfNotCallerQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLUtilitiesClass) DispatchSyncIfNotCallerQueueWithBlockSync(ctx context.Context, queue objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.DispatchSyncIfNotCallerQueueWithBlock(queue, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
