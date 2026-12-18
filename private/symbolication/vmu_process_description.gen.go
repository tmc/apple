// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUProcessDescription] class.
var (
	_VMUProcessDescriptionClass     VMUProcessDescriptionClass
	_VMUProcessDescriptionClassOnce sync.Once
)

func getVMUProcessDescriptionClass() VMUProcessDescriptionClass {
	_VMUProcessDescriptionClassOnce.Do(func() {
		_VMUProcessDescriptionClass = VMUProcessDescriptionClass{class: objc.GetClass("VMUProcessDescription")}
	})
	return _VMUProcessDescriptionClass
}

// GetVMUProcessDescriptionClass returns the class object for VMUProcessDescription.
func GetVMUProcessDescriptionClass() VMUProcessDescriptionClass {
	return getVMUProcessDescriptionClass()
}

type VMUProcessDescriptionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUProcessDescriptionClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUProcessDescriptionClass) Alloc() VMUProcessDescription {
	rv := objc.SendIfResponds[VMUProcessDescription](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUProcessDescription._binaryImagesDescriptionForRanges]
//   - [VMUProcessDescription._buildInfoDescription]
//   - [VMUProcessDescription._buildVersionDictionary]
//   - [VMUProcessDescription._bundleLock]
//   - [VMUProcessDescription._cpuTypeDescription]
//   - [VMUProcessDescription._extractInfoPlistFromSymbolOwnerWithMemory]
//   - [VMUProcessDescription._libraryLoaded]
//   - [VMUProcessDescription._osVersionDictionary]
//   - [VMUProcessDescription._rangesOfBinaryImagesForBacktraces]
//   - [VMUProcessDescription._readDataFromMemoryAtAddressSize]
//   - [VMUProcessDescription._sanitizeVersion]
//   - [VMUProcessDescription._systemVersionDescription]
//   - [VMUProcessDescription.AnalysisToolDescription]
//   - [VMUProcessDescription.BinaryImageDictionaryForAddress]
//   - [VMUProcessDescription.BinaryImages]
//   - [VMUProcessDescription.BinaryImagesDescription]
//   - [VMUProcessDescription.BinaryImagesDescriptionForBacktraces]
//   - [VMUProcessDescription.CleansePathsIncludingBinaryImageList]
//   - [VMUProcessDescription.ClearCrashReporterInfo]
//   - [VMUProcessDescription.CpuType]
//   - [VMUProcessDescription.Date]
//   - [VMUProcessDescription.DateAndVersionDescription]
//   - [VMUProcessDescription.DisplayName]
//   - [VMUProcessDescription.ExecutablePath]
//   - [VMUProcessDescription.HasRootsPresent]
//   - [VMUProcessDescription.SetHasRootsPresent]
//   - [VMUProcessDescription.IdleExitStatus]
//   - [VMUProcessDescription.Is64Bit]
//   - [VMUProcessDescription.IsTranslated]
//   - [VMUProcessDescription.LaunchTime]
//   - [VMUProcessDescription.ParentPid]
//   - [VMUProcessDescription.ParentProcessName]
//   - [VMUProcessDescription.ParentProcessPath]
//   - [VMUProcessDescription.PhysicalFootprint]
//   - [VMUProcessDescription.PhysicalFootprintPeak]
//   - [VMUProcessDescription.Pid]
//   - [VMUProcessDescription.ProcessDescriptionHeader]
//   - [VMUProcessDescription.ProcessIdentifier]
//   - [VMUProcessDescription.ProcessName]
//   - [VMUProcessDescription.ProcessStatisticsDescription]
//   - [VMUProcessDescription.ProcessVersion]
//   - [VMUProcessDescription.ProcessVersionDictionary]
//   - [VMUProcessDescription.SetCrashReporterInfo]
//   - [VMUProcessDescription.Task]
//   - [VMUProcessDescription.TaskIsCorpse]
//   - [VMUProcessDescription.UsesMTE]
//   - [VMUProcessDescription.ValueForEnvVar]
//   - [VMUProcessDescription.InitFromCorpseOrCore]
//   - [VMUProcessDescription.InitFromLiveProcess]
//   - [VMUProcessDescription.InitWithPidOrTask]
//   - [VMUProcessDescription.InitWithTaskGetBinariesList]
//   - [VMUProcessDescription.InitWithVMUTaskMemoryCacheGetBinariesList]
type VMUProcessDescription struct {
	objectivec.Object
}

// VMUProcessDescriptionFromID constructs a [VMUProcessDescription] from an objc.ID.
func VMUProcessDescriptionFromID(id objc.ID) VMUProcessDescription {
	return VMUProcessDescription{objectivec.Object{ID: id}}
}

// Ensure VMUProcessDescription implements IVMUProcessDescription.
var _ IVMUProcessDescription = VMUProcessDescription{}

// An interface definition for the [VMUProcessDescription] class.
//
// # Methods
//
//   - [IVMUProcessDescription._binaryImagesDescriptionForRanges]
//   - [IVMUProcessDescription._buildInfoDescription]
//   - [IVMUProcessDescription._buildVersionDictionary]
//   - [IVMUProcessDescription._bundleLock]
//   - [IVMUProcessDescription._cpuTypeDescription]
//   - [IVMUProcessDescription._extractInfoPlistFromSymbolOwnerWithMemory]
//   - [IVMUProcessDescription._libraryLoaded]
//   - [IVMUProcessDescription._osVersionDictionary]
//   - [IVMUProcessDescription._rangesOfBinaryImagesForBacktraces]
//   - [IVMUProcessDescription._readDataFromMemoryAtAddressSize]
//   - [IVMUProcessDescription._sanitizeVersion]
//   - [IVMUProcessDescription._systemVersionDescription]
//   - [IVMUProcessDescription.AnalysisToolDescription]
//   - [IVMUProcessDescription.BinaryImageDictionaryForAddress]
//   - [IVMUProcessDescription.BinaryImages]
//   - [IVMUProcessDescription.BinaryImagesDescription]
//   - [IVMUProcessDescription.BinaryImagesDescriptionForBacktraces]
//   - [IVMUProcessDescription.CleansePathsIncludingBinaryImageList]
//   - [IVMUProcessDescription.ClearCrashReporterInfo]
//   - [IVMUProcessDescription.CpuType]
//   - [IVMUProcessDescription.Date]
//   - [IVMUProcessDescription.DateAndVersionDescription]
//   - [IVMUProcessDescription.DisplayName]
//   - [IVMUProcessDescription.ExecutablePath]
//   - [IVMUProcessDescription.HasRootsPresent]
//   - [IVMUProcessDescription.SetHasRootsPresent]
//   - [IVMUProcessDescription.IdleExitStatus]
//   - [IVMUProcessDescription.Is64Bit]
//   - [IVMUProcessDescription.IsTranslated]
//   - [IVMUProcessDescription.LaunchTime]
//   - [IVMUProcessDescription.ParentPid]
//   - [IVMUProcessDescription.ParentProcessName]
//   - [IVMUProcessDescription.ParentProcessPath]
//   - [IVMUProcessDescription.PhysicalFootprint]
//   - [IVMUProcessDescription.PhysicalFootprintPeak]
//   - [IVMUProcessDescription.Pid]
//   - [IVMUProcessDescription.ProcessDescriptionHeader]
//   - [IVMUProcessDescription.ProcessIdentifier]
//   - [IVMUProcessDescription.ProcessName]
//   - [IVMUProcessDescription.ProcessStatisticsDescription]
//   - [IVMUProcessDescription.ProcessVersion]
//   - [IVMUProcessDescription.ProcessVersionDictionary]
//   - [IVMUProcessDescription.SetCrashReporterInfo]
//   - [IVMUProcessDescription.Task]
//   - [IVMUProcessDescription.TaskIsCorpse]
//   - [IVMUProcessDescription.UsesMTE]
//   - [IVMUProcessDescription.ValueForEnvVar]
//   - [IVMUProcessDescription.InitFromCorpseOrCore]
//   - [IVMUProcessDescription.InitFromLiveProcess]
//   - [IVMUProcessDescription.InitWithPidOrTask]
//   - [IVMUProcessDescription.InitWithTaskGetBinariesList]
//   - [IVMUProcessDescription.InitWithVMUTaskMemoryCacheGetBinariesList]
type IVMUProcessDescription interface {
	objectivec.IObject

	// Topic: Methods

	_binaryImagesDescriptionForRanges(ranges objectivec.IObject) objectivec.IObject
	_buildInfoDescription() objectivec.IObject
	_buildVersionDictionary() objectivec.IObject
	_bundleLock() objectivec.IObject
	_cpuTypeDescription() objectivec.IObject
	_extractInfoPlistFromSymbolOwnerWithMemory(owner CSTypeRef, memory objectivec.IObject) objectivec.IObject
	_libraryLoaded(loaded CSTypeRef)
	_osVersionDictionary() objectivec.IObject
	_rangesOfBinaryImagesForBacktraces(images objectivec.IObject, backtraces objectivec.IObject) objectivec.IObject
	_readDataFromMemoryAtAddressSize(memory objectivec.IObject, address uint64, size uint64) objectivec.IObject
	_sanitizeVersion(version objectivec.IObject) objectivec.IObject
	_systemVersionDescription() objectivec.IObject
	AnalysisToolDescription() objectivec.IObject
	BinaryImageDictionaryForAddress(address uint64) objectivec.IObject
	BinaryImages() objectivec.IObject
	BinaryImagesDescription() objectivec.IObject
	BinaryImagesDescriptionForBacktraces(backtraces objectivec.IObject) objectivec.IObject
	CleansePathsIncludingBinaryImageList(list bool)
	ClearCrashReporterInfo()
	CpuType() int32
	Date() objectivec.IObject
	DateAndVersionDescription() objectivec.IObject
	DisplayName() objectivec.IObject
	ExecutablePath() objectivec.IObject
	HasRootsPresent() bool
	SetHasRootsPresent(value bool)
	IdleExitStatus() uint32
	Is64Bit() bool
	IsTranslated() bool
	LaunchTime() objectivec.IObject
	ParentPid() int32
	ParentProcessName() objectivec.IObject
	ParentProcessPath() objectivec.IObject
	PhysicalFootprint() uint64
	PhysicalFootprintPeak() uint64
	Pid() int32
	ProcessDescriptionHeader() objectivec.IObject
	ProcessIdentifier() objectivec.IObject
	ProcessName() objectivec.IObject
	ProcessStatisticsDescription() objectivec.IObject
	ProcessVersion() objectivec.IObject
	ProcessVersionDictionary() objectivec.IObject
	SetCrashReporterInfo()
	Task() uint32
	TaskIsCorpse() bool
	UsesMTE() bool
	ValueForEnvVar(var_ objectivec.IObject) objectivec.IObject
	InitFromCorpseOrCore() bool
	InitFromLiveProcess()
	InitWithPidOrTask(pid int32, task uint32) VMUProcessDescription
	InitWithTaskGetBinariesList(task uint32, list bool) VMUProcessDescription
	InitWithVMUTaskMemoryCacheGetBinariesList(cache objectivec.IObject, list bool) VMUProcessDescription
}

// Init initializes the instance.
func (v VMUProcessDescription) Init() VMUProcessDescription {
	rv := objc.SendIfResponds[VMUProcessDescription](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUProcessDescription) Autorelease() VMUProcessDescription {
	rv := objc.SendIfResponds[VMUProcessDescription](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUProcessDescription creates a new VMUProcessDescription instance.
func NewVMUProcessDescription() VMUProcessDescription {
	class := getVMUProcessDescriptionClass()
	rv := objc.SendIfResponds[VMUProcessDescription](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUProcessDescriptionWithPidOrTask(pid int32, task uint32) VMUProcessDescription {
	instance := getVMUProcessDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPid:orTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcessDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:orTask:"), pid, task)
	return VMUProcessDescriptionFromID(rv)
}

func NewVMUProcessDescriptionWithTaskGetBinariesList(task uint32, list bool) VMUProcessDescription {
	instance := getVMUProcessDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:getBinariesList:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcessDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:getBinariesList:"), task, list)
	return VMUProcessDescriptionFromID(rv)
}

func NewVMUProcessDescriptionWithVMUTaskMemoryCacheGetBinariesList(cache objectivec.IObject, list bool) VMUProcessDescription {
	instance := getVMUProcessDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTaskMemoryCache:getBinariesList:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcessDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTaskMemoryCache:getBinariesList:"), cache, list)
	return VMUProcessDescriptionFromID(rv)
}

func (v VMUProcessDescription) _binaryImagesDescriptionForRanges(ranges objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_binaryImagesDescriptionForRanges:"), ranges)
	return objectivec.Object{ID: rv}
}

// BinaryImagesDescriptionForRanges is an exported wrapper for the private method _binaryImagesDescriptionForRanges.
func (v VMUProcessDescription) BinaryImagesDescriptionForRanges(ranges objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_binaryImagesDescriptionForRanges:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_binaryImagesDescriptionForRanges:"}
		return nil, err
	}
	return v._binaryImagesDescriptionForRanges(ranges), nil
}

// CanBinaryImagesDescriptionForRanges reports whether the receiver responds to the private selector _binaryImagesDescriptionForRanges:.
func (v VMUProcessDescription) CanBinaryImagesDescriptionForRanges() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_binaryImagesDescriptionForRanges:"))
}
func (v VMUProcessDescription) _buildInfoDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_buildInfoDescription"))
	return objectivec.Object{ID: rv}
}

// BuildInfoDescription is an exported wrapper for the private method _buildInfoDescription.
func (v VMUProcessDescription) BuildInfoDescription() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_buildInfoDescription")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildInfoDescription"}
		return nil, err
	}
	return v._buildInfoDescription(), nil
}

// CanBuildInfoDescription reports whether the receiver responds to the private selector _buildInfoDescription.
func (v VMUProcessDescription) CanBuildInfoDescription() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_buildInfoDescription"))
}
func (v VMUProcessDescription) _buildVersionDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_buildVersionDictionary"))
	return objectivec.Object{ID: rv}
}

// BuildVersionDictionary is an exported wrapper for the private method _buildVersionDictionary.
func (v VMUProcessDescription) BuildVersionDictionary() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_buildVersionDictionary")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildVersionDictionary"}
		return nil, err
	}
	return v._buildVersionDictionary(), nil
}

// CanBuildVersionDictionary reports whether the receiver responds to the private selector _buildVersionDictionary.
func (v VMUProcessDescription) CanBuildVersionDictionary() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_buildVersionDictionary"))
}
func (v VMUProcessDescription) _bundleLock() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_bundleLock"))
	return objectivec.Object{ID: rv}
}

// BundleLock is an exported wrapper for the private method _bundleLock.
func (v VMUProcessDescription) BundleLock() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_bundleLock")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_bundleLock"}
		return nil, err
	}
	return v._bundleLock(), nil
}

// CanBundleLock reports whether the receiver responds to the private selector _bundleLock.
func (v VMUProcessDescription) CanBundleLock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_bundleLock"))
}
func (v VMUProcessDescription) _cpuTypeDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_cpuTypeDescription"))
	return objectivec.Object{ID: rv}
}

// CpuTypeDescription is an exported wrapper for the private method _cpuTypeDescription.
func (v VMUProcessDescription) CpuTypeDescription() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_cpuTypeDescription")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cpuTypeDescription"}
		return nil, err
	}
	return v._cpuTypeDescription(), nil
}

// CanCpuTypeDescription reports whether the receiver responds to the private selector _cpuTypeDescription.
func (v VMUProcessDescription) CanCpuTypeDescription() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_cpuTypeDescription"))
}
func (v VMUProcessDescription) _extractInfoPlistFromSymbolOwnerWithMemory(owner CSTypeRef, memory objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_extractInfoPlistFromSymbolOwner:withMemory:"), owner, memory)
	return objectivec.Object{ID: rv}
}

// ExtractInfoPlistFromSymbolOwnerWithMemory is an exported wrapper for the private method _extractInfoPlistFromSymbolOwnerWithMemory.
func (v VMUProcessDescription) ExtractInfoPlistFromSymbolOwnerWithMemory(owner CSTypeRef, memory objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_extractInfoPlistFromSymbolOwner:withMemory:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_extractInfoPlistFromSymbolOwner:withMemory:"}
		return nil, err
	}
	return v._extractInfoPlistFromSymbolOwnerWithMemory(owner, memory), nil
}

// CanExtractInfoPlistFromSymbolOwnerWithMemory reports whether the receiver responds to the private selector _extractInfoPlistFromSymbolOwner:withMemory:.
func (v VMUProcessDescription) CanExtractInfoPlistFromSymbolOwnerWithMemory() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_extractInfoPlistFromSymbolOwner:withMemory:"))
}
func (v VMUProcessDescription) _libraryLoaded(loaded CSTypeRef) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_libraryLoaded:"), loaded)
}

// LibraryLoaded is an exported wrapper for the private method _libraryLoaded.
func (v VMUProcessDescription) LibraryLoaded(loaded CSTypeRef) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_libraryLoaded:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_libraryLoaded:"}
		return err
	}
	v._libraryLoaded(loaded)
	return nil
}

// CanLibraryLoaded reports whether the receiver responds to the private selector _libraryLoaded:.
func (v VMUProcessDescription) CanLibraryLoaded() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_libraryLoaded:"))
}
func (v VMUProcessDescription) _osVersionDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_osVersionDictionary"))
	return objectivec.Object{ID: rv}
}

// OsVersionDictionary is an exported wrapper for the private method _osVersionDictionary.
func (v VMUProcessDescription) OsVersionDictionary() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_osVersionDictionary")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_osVersionDictionary"}
		return nil, err
	}
	return v._osVersionDictionary(), nil
}

// CanOsVersionDictionary reports whether the receiver responds to the private selector _osVersionDictionary.
func (v VMUProcessDescription) CanOsVersionDictionary() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_osVersionDictionary"))
}
func (v VMUProcessDescription) _rangesOfBinaryImagesForBacktraces(images objectivec.IObject, backtraces objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_rangesOfBinaryImages:forBacktraces:"), images, backtraces)
	return objectivec.Object{ID: rv}
}

// RangesOfBinaryImagesForBacktraces is an exported wrapper for the private method _rangesOfBinaryImagesForBacktraces.
func (v VMUProcessDescription) RangesOfBinaryImagesForBacktraces(images objectivec.IObject, backtraces objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_rangesOfBinaryImages:forBacktraces:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_rangesOfBinaryImages:forBacktraces:"}
		return nil, err
	}
	return v._rangesOfBinaryImagesForBacktraces(images, backtraces), nil
}

// CanRangesOfBinaryImagesForBacktraces reports whether the receiver responds to the private selector _rangesOfBinaryImages:forBacktraces:.
func (v VMUProcessDescription) CanRangesOfBinaryImagesForBacktraces() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_rangesOfBinaryImages:forBacktraces:"))
}
func (v VMUProcessDescription) _readDataFromMemoryAtAddressSize(memory objectivec.IObject, address uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_readDataFromMemory:atAddress:size:"), memory, address, size)
	return objectivec.Object{ID: rv}
}

// ReadDataFromMemoryAtAddressSize is an exported wrapper for the private method _readDataFromMemoryAtAddressSize.
func (v VMUProcessDescription) ReadDataFromMemoryAtAddressSize(memory objectivec.IObject, address uint64, size uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_readDataFromMemory:atAddress:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readDataFromMemory:atAddress:size:"}
		return nil, err
	}
	return v._readDataFromMemoryAtAddressSize(memory, address, size), nil
}

// CanReadDataFromMemoryAtAddressSize reports whether the receiver responds to the private selector _readDataFromMemory:atAddress:size:.
func (v VMUProcessDescription) CanReadDataFromMemoryAtAddressSize() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_readDataFromMemory:atAddress:size:"))
}
func (v VMUProcessDescription) _sanitizeVersion(version objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_sanitizeVersion:"), version)
	return objectivec.Object{ID: rv}
}

// SanitizeVersion is an exported wrapper for the private method _sanitizeVersion.
func (v VMUProcessDescription) SanitizeVersion(version objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_sanitizeVersion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sanitizeVersion:"}
		return nil, err
	}
	return v._sanitizeVersion(version), nil
}

// CanSanitizeVersion reports whether the receiver responds to the private selector _sanitizeVersion:.
func (v VMUProcessDescription) CanSanitizeVersion() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_sanitizeVersion:"))
}
func (v VMUProcessDescription) _systemVersionDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_systemVersionDescription"))
	return objectivec.Object{ID: rv}
}

// SystemVersionDescription is an exported wrapper for the private method _systemVersionDescription.
func (v VMUProcessDescription) SystemVersionDescription() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_systemVersionDescription")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_systemVersionDescription"}
		return nil, err
	}
	return v._systemVersionDescription(), nil
}

// CanSystemVersionDescription reports whether the receiver responds to the private selector _systemVersionDescription.
func (v VMUProcessDescription) CanSystemVersionDescription() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_systemVersionDescription"))
}
func (v VMUProcessDescription) AnalysisToolDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("analysisToolDescription"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) BinaryImageDictionaryForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImageDictionaryForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) BinaryImages() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImages"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) BinaryImagesDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagesDescription"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) BinaryImagesDescriptionForBacktraces(backtraces objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagesDescriptionForBacktraces:"), backtraces)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) CleansePathsIncludingBinaryImageList(list bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("cleansePathsIncludingBinaryImageList:"), list)
}
func (v VMUProcessDescription) ClearCrashReporterInfo() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("clearCrashReporterInfo"))
}
func (v VMUProcessDescription) CpuType() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("cpuType"))
	return rv
}
func (v VMUProcessDescription) Date() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("date"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) DateAndVersionDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dateAndVersionDescription"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) DisplayName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("displayName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) ExecutablePath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("executablePath"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) Is64Bit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("is64Bit"))
	return rv
}
func (v VMUProcessDescription) IsTranslated() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isTranslated"))
	return rv
}
func (v VMUProcessDescription) LaunchTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("launchTime"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) ParentPid() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("parentPid"))
	return rv
}
func (v VMUProcessDescription) ParentProcessName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parentProcessName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) ParentProcessPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parentProcessPath"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) Pid() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("pid"))
	return rv
}
func (v VMUProcessDescription) ProcessDescriptionHeader() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processDescriptionHeader"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) ProcessIdentifier() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processIdentifier"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) ProcessName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) ProcessStatisticsDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processStatisticsDescription"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) ProcessVersion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processVersion"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) ProcessVersionDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processVersionDictionary"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) SetCrashReporterInfo() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCrashReporterInfo"))
}
func (v VMUProcessDescription) Task() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("task"))
	return rv
}
func (v VMUProcessDescription) TaskIsCorpse() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("taskIsCorpse"))
	return rv
}
func (v VMUProcessDescription) UsesMTE() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("usesMTE"))
	return rv
}
func (v VMUProcessDescription) ValueForEnvVar(var_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("valueForEnvVar:"), var_)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessDescription) InitFromCorpseOrCore() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("initFromCorpseOrCore"))
	return rv
}
func (v VMUProcessDescription) InitFromLiveProcess() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("initFromLiveProcess"))
}
func (v VMUProcessDescription) InitWithPidOrTask(pid int32, task uint32) VMUProcessDescription {
	rv := objc.SendIfResponds[VMUProcessDescription](v.ID, objc.Sel("initWithPid:orTask:"), pid, task)
	return rv
}
func (v VMUProcessDescription) InitWithTaskGetBinariesList(task uint32, list bool) VMUProcessDescription {
	rv := objc.SendIfResponds[VMUProcessDescription](v.ID, objc.Sel("initWithTask:getBinariesList:"), task, list)
	return rv
}
func (v VMUProcessDescription) InitWithVMUTaskMemoryCacheGetBinariesList(cache objectivec.IObject, list bool) VMUProcessDescription {
	rv := objc.SendIfResponds[VMUProcessDescription](v.ID, objc.Sel("initWithVMUTaskMemoryCache:getBinariesList:"), cache, list)
	return rv
}

func (_VMUProcessDescriptionClass VMUProcessDescriptionClass) BuildBinaryImagePathToUUIDDictFromBinaryImagesDescription(description objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUProcessDescriptionClass.class), objc.Sel("buildBinaryImagePathToUUIDDictFromBinaryImagesDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (_VMUProcessDescriptionClass VMUProcessDescriptionClass) ParseBinaryImagesDescription(description objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUProcessDescriptionClass.class), objc.Sel("parseBinaryImagesDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (_VMUProcessDescriptionClass VMUProcessDescriptionClass) SymbolicatorFromBinaryImagesDescription(description objectivec.IObject) CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](objc.ID(_VMUProcessDescriptionClass.class), objc.Sel("symbolicatorFromBinaryImagesDescription:"), description)
	return CSTypeRef(rv)
}
func (_VMUProcessDescriptionClass VMUProcessDescriptionClass) SymbolicatorFromBinaryImagesDescriptionWithArchitecture(description objectivec.IObject, architecture CSArchitecture) CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](objc.ID(_VMUProcessDescriptionClass.class), objc.Sel("symbolicatorFromBinaryImagesDescription:withArchitecture:"), description, architecture)
	return CSTypeRef(rv)
}

func (v VMUProcessDescription) HasRootsPresent() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasRootsPresent"))
	return rv
}
func (v VMUProcessDescription) SetHasRootsPresent(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setHasRootsPresent:"), value)
}
func (v VMUProcessDescription) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (v VMUProcessDescription) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (v VMUProcessDescription) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
