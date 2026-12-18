// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUProcessDescription] class.
var (
	_DvtVMUProcessDescriptionClass     DvtVMUProcessDescriptionClass
	_DvtVMUProcessDescriptionClassOnce sync.Once
)

func getDvtVMUProcessDescriptionClass() DvtVMUProcessDescriptionClass {
	_DvtVMUProcessDescriptionClassOnce.Do(func() {
		_DvtVMUProcessDescriptionClass = DvtVMUProcessDescriptionClass{class: objc.GetClass("DVT_VMUProcessDescription")}
	})
	return _DvtVMUProcessDescriptionClass
}

// GetDvtVMUProcessDescriptionClass returns the class object for DVT_VMUProcessDescription.
func GetDvtVMUProcessDescriptionClass() DvtVMUProcessDescriptionClass {
	return getDvtVMUProcessDescriptionClass()
}

type DvtVMUProcessDescriptionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUProcessDescriptionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUProcessDescriptionClass) Alloc() DvtVMUProcessDescription {
	rv := objc.SendIfResponds[DvtVMUProcessDescription](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUProcessDescription._binaryImagesDescriptionForRanges]
//   - [DvtVMUProcessDescription._buildInfoDescription]
//   - [DvtVMUProcessDescription._buildVersionDictionary]
//   - [DvtVMUProcessDescription._bundleLock]
//   - [DvtVMUProcessDescription._cpuTypeDescription]
//   - [DvtVMUProcessDescription._extractInfoPlistFromSymbolOwnerWithMemory]
//   - [DvtVMUProcessDescription._libraryLoaded]
//   - [DvtVMUProcessDescription._osVersionDictionary]
//   - [DvtVMUProcessDescription._rangesOfBinaryImagesForBacktraces]
//   - [DvtVMUProcessDescription._readDataFromMemoryAtAddressSize]
//   - [DvtVMUProcessDescription._sanitizeVersion]
//   - [DvtVMUProcessDescription._systemVersionDescription]
//   - [DvtVMUProcessDescription.AnalysisToolDescription]
//   - [DvtVMUProcessDescription.BinaryImageDictionaryForAddress]
//   - [DvtVMUProcessDescription.BinaryImages]
//   - [DvtVMUProcessDescription.BinaryImagesDescription]
//   - [DvtVMUProcessDescription.BinaryImagesDescriptionForBacktraces]
//   - [DvtVMUProcessDescription.CleansePathsIncludingBinaryImageList]
//   - [DvtVMUProcessDescription.ClearCrashReporterInfo]
//   - [DvtVMUProcessDescription.CpuType]
//   - [DvtVMUProcessDescription.Date]
//   - [DvtVMUProcessDescription.DateAndVersionDescription]
//   - [DvtVMUProcessDescription.DisplayName]
//   - [DvtVMUProcessDescription.ExecutablePath]
//   - [DvtVMUProcessDescription.HasRootsPresent]
//   - [DvtVMUProcessDescription.SetHasRootsPresent]
//   - [DvtVMUProcessDescription.IdleExitStatus]
//   - [DvtVMUProcessDescription.Is64Bit]
//   - [DvtVMUProcessDescription.IsTranslated]
//   - [DvtVMUProcessDescription.LaunchTime]
//   - [DvtVMUProcessDescription.ParentPid]
//   - [DvtVMUProcessDescription.ParentProcessName]
//   - [DvtVMUProcessDescription.ParentProcessPath]
//   - [DvtVMUProcessDescription.PhysicalFootprint]
//   - [DvtVMUProcessDescription.PhysicalFootprintPeak]
//   - [DvtVMUProcessDescription.Pid]
//   - [DvtVMUProcessDescription.ProcessDescriptionHeader]
//   - [DvtVMUProcessDescription.ProcessIdentifier]
//   - [DvtVMUProcessDescription.ProcessName]
//   - [DvtVMUProcessDescription.ProcessStatisticsDescription]
//   - [DvtVMUProcessDescription.ProcessVersion]
//   - [DvtVMUProcessDescription.ProcessVersionDictionary]
//   - [DvtVMUProcessDescription.SetCrashReporterInfo]
//   - [DvtVMUProcessDescription.Task]
//   - [DvtVMUProcessDescription.TaskIsCorpse]
//   - [DvtVMUProcessDescription.UsesMTE]
//   - [DvtVMUProcessDescription.ValueForEnvVar]
//   - [DvtVMUProcessDescription.InitFromCorpseOrCore]
//   - [DvtVMUProcessDescription.InitFromLiveProcess]
//   - [DvtVMUProcessDescription.InitWithPidOrTask]
//   - [DvtVMUProcessDescription.InitWithTaskGetBinariesList]
//   - [DvtVMUProcessDescription.InitWithVMUTaskMemoryCacheGetBinariesList]
type DvtVMUProcessDescription struct {
	objectivec.Object
}

// DvtVMUProcessDescriptionFromID constructs a [DvtVMUProcessDescription] from an objc.ID.
func DvtVMUProcessDescriptionFromID(id objc.ID) DvtVMUProcessDescription {
	return DvtVMUProcessDescription{objectivec.Object{ID: id}}
}

// DVT_VMUProcessDescriptionFromID is an alias for [DvtVMUProcessDescriptionFromID] for cross-framework compatibility.
func DVT_VMUProcessDescriptionFromID(id objc.ID) DvtVMUProcessDescription {
	return DvtVMUProcessDescriptionFromID(id)
}

// Ensure DvtVMUProcessDescription implements IDvtVMUProcessDescription.
var _ IDvtVMUProcessDescription = DvtVMUProcessDescription{}

// An interface definition for the [DvtVMUProcessDescription] class.
//
// # Methods
//
//   - [IDvtVMUProcessDescription._binaryImagesDescriptionForRanges]
//   - [IDvtVMUProcessDescription._buildInfoDescription]
//   - [IDvtVMUProcessDescription._buildVersionDictionary]
//   - [IDvtVMUProcessDescription._bundleLock]
//   - [IDvtVMUProcessDescription._cpuTypeDescription]
//   - [IDvtVMUProcessDescription._extractInfoPlistFromSymbolOwnerWithMemory]
//   - [IDvtVMUProcessDescription._libraryLoaded]
//   - [IDvtVMUProcessDescription._osVersionDictionary]
//   - [IDvtVMUProcessDescription._rangesOfBinaryImagesForBacktraces]
//   - [IDvtVMUProcessDescription._readDataFromMemoryAtAddressSize]
//   - [IDvtVMUProcessDescription._sanitizeVersion]
//   - [IDvtVMUProcessDescription._systemVersionDescription]
//   - [IDvtVMUProcessDescription.AnalysisToolDescription]
//   - [IDvtVMUProcessDescription.BinaryImageDictionaryForAddress]
//   - [IDvtVMUProcessDescription.BinaryImages]
//   - [IDvtVMUProcessDescription.BinaryImagesDescription]
//   - [IDvtVMUProcessDescription.BinaryImagesDescriptionForBacktraces]
//   - [IDvtVMUProcessDescription.CleansePathsIncludingBinaryImageList]
//   - [IDvtVMUProcessDescription.ClearCrashReporterInfo]
//   - [IDvtVMUProcessDescription.CpuType]
//   - [IDvtVMUProcessDescription.Date]
//   - [IDvtVMUProcessDescription.DateAndVersionDescription]
//   - [IDvtVMUProcessDescription.DisplayName]
//   - [IDvtVMUProcessDescription.ExecutablePath]
//   - [IDvtVMUProcessDescription.HasRootsPresent]
//   - [IDvtVMUProcessDescription.SetHasRootsPresent]
//   - [IDvtVMUProcessDescription.IdleExitStatus]
//   - [IDvtVMUProcessDescription.Is64Bit]
//   - [IDvtVMUProcessDescription.IsTranslated]
//   - [IDvtVMUProcessDescription.LaunchTime]
//   - [IDvtVMUProcessDescription.ParentPid]
//   - [IDvtVMUProcessDescription.ParentProcessName]
//   - [IDvtVMUProcessDescription.ParentProcessPath]
//   - [IDvtVMUProcessDescription.PhysicalFootprint]
//   - [IDvtVMUProcessDescription.PhysicalFootprintPeak]
//   - [IDvtVMUProcessDescription.Pid]
//   - [IDvtVMUProcessDescription.ProcessDescriptionHeader]
//   - [IDvtVMUProcessDescription.ProcessIdentifier]
//   - [IDvtVMUProcessDescription.ProcessName]
//   - [IDvtVMUProcessDescription.ProcessStatisticsDescription]
//   - [IDvtVMUProcessDescription.ProcessVersion]
//   - [IDvtVMUProcessDescription.ProcessVersionDictionary]
//   - [IDvtVMUProcessDescription.SetCrashReporterInfo]
//   - [IDvtVMUProcessDescription.Task]
//   - [IDvtVMUProcessDescription.TaskIsCorpse]
//   - [IDvtVMUProcessDescription.UsesMTE]
//   - [IDvtVMUProcessDescription.ValueForEnvVar]
//   - [IDvtVMUProcessDescription.InitFromCorpseOrCore]
//   - [IDvtVMUProcessDescription.InitFromLiveProcess]
//   - [IDvtVMUProcessDescription.InitWithPidOrTask]
//   - [IDvtVMUProcessDescription.InitWithTaskGetBinariesList]
//   - [IDvtVMUProcessDescription.InitWithVMUTaskMemoryCacheGetBinariesList]
type IDvtVMUProcessDescription interface {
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
	InitWithPidOrTask(pid int32, task uint32) DvtVMUProcessDescription
	InitWithTaskGetBinariesList(task uint32, list bool) DvtVMUProcessDescription
	InitWithVMUTaskMemoryCacheGetBinariesList(cache objectivec.IObject, list bool) DvtVMUProcessDescription
}

// Init initializes the instance.
func (d DvtVMUProcessDescription) Init() DvtVMUProcessDescription {
	rv := objc.SendIfResponds[DvtVMUProcessDescription](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUProcessDescription) Autorelease() DvtVMUProcessDescription {
	rv := objc.SendIfResponds[DvtVMUProcessDescription](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUProcessDescription creates a new DvtVMUProcessDescription instance.
func NewDvtVMUProcessDescription() DvtVMUProcessDescription {
	class := getDvtVMUProcessDescriptionClass()
	rv := objc.SendIfResponds[DvtVMUProcessDescription](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUProcessDescriptionWithPidOrTask(pid int32, task uint32) DvtVMUProcessDescription {
	instance := getDvtVMUProcessDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPid:orTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcessDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:orTask:"), pid, task)
	return DvtVMUProcessDescriptionFromID(rv)
}

func NewDvtVMUProcessDescriptionWithTaskGetBinariesList(task uint32, list bool) DvtVMUProcessDescription {
	instance := getDvtVMUProcessDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:getBinariesList:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcessDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:getBinariesList:"), task, list)
	return DvtVMUProcessDescriptionFromID(rv)
}

func NewDvtVMUProcessDescriptionWithVMUTaskMemoryCacheGetBinariesList(cache objectivec.IObject, list bool) DvtVMUProcessDescription {
	instance := getDvtVMUProcessDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTaskMemoryCache:getBinariesList:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcessDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTaskMemoryCache:getBinariesList:"), cache, list)
	return DvtVMUProcessDescriptionFromID(rv)
}

func (d DvtVMUProcessDescription) _binaryImagesDescriptionForRanges(ranges objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_binaryImagesDescriptionForRanges:"), ranges)
	return objectivec.Object{ID: rv}
}

// BinaryImagesDescriptionForRanges is an exported wrapper for the private method _binaryImagesDescriptionForRanges.
func (d DvtVMUProcessDescription) BinaryImagesDescriptionForRanges(ranges objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_binaryImagesDescriptionForRanges:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_binaryImagesDescriptionForRanges:"}
		return nil, err
	}
	return d._binaryImagesDescriptionForRanges(ranges), nil
}

// CanBinaryImagesDescriptionForRanges reports whether the receiver responds to the private selector _binaryImagesDescriptionForRanges:.
func (d DvtVMUProcessDescription) CanBinaryImagesDescriptionForRanges() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_binaryImagesDescriptionForRanges:"))
}
func (d DvtVMUProcessDescription) _buildInfoDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_buildInfoDescription"))
	return objectivec.Object{ID: rv}
}

// BuildInfoDescription is an exported wrapper for the private method _buildInfoDescription.
func (d DvtVMUProcessDescription) BuildInfoDescription() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_buildInfoDescription")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildInfoDescription"}
		return nil, err
	}
	return d._buildInfoDescription(), nil
}

// CanBuildInfoDescription reports whether the receiver responds to the private selector _buildInfoDescription.
func (d DvtVMUProcessDescription) CanBuildInfoDescription() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_buildInfoDescription"))
}
func (d DvtVMUProcessDescription) _buildVersionDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_buildVersionDictionary"))
	return objectivec.Object{ID: rv}
}

// BuildVersionDictionary is an exported wrapper for the private method _buildVersionDictionary.
func (d DvtVMUProcessDescription) BuildVersionDictionary() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_buildVersionDictionary")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildVersionDictionary"}
		return nil, err
	}
	return d._buildVersionDictionary(), nil
}

// CanBuildVersionDictionary reports whether the receiver responds to the private selector _buildVersionDictionary.
func (d DvtVMUProcessDescription) CanBuildVersionDictionary() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_buildVersionDictionary"))
}
func (d DvtVMUProcessDescription) _bundleLock() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_bundleLock"))
	return objectivec.Object{ID: rv}
}

// BundleLock is an exported wrapper for the private method _bundleLock.
func (d DvtVMUProcessDescription) BundleLock() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_bundleLock")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_bundleLock"}
		return nil, err
	}
	return d._bundleLock(), nil
}

// CanBundleLock reports whether the receiver responds to the private selector _bundleLock.
func (d DvtVMUProcessDescription) CanBundleLock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_bundleLock"))
}
func (d DvtVMUProcessDescription) _cpuTypeDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_cpuTypeDescription"))
	return objectivec.Object{ID: rv}
}

// CpuTypeDescription is an exported wrapper for the private method _cpuTypeDescription.
func (d DvtVMUProcessDescription) CpuTypeDescription() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_cpuTypeDescription")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cpuTypeDescription"}
		return nil, err
	}
	return d._cpuTypeDescription(), nil
}

// CanCpuTypeDescription reports whether the receiver responds to the private selector _cpuTypeDescription.
func (d DvtVMUProcessDescription) CanCpuTypeDescription() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_cpuTypeDescription"))
}
func (d DvtVMUProcessDescription) _extractInfoPlistFromSymbolOwnerWithMemory(owner CSTypeRef, memory objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_extractInfoPlistFromSymbolOwner:withMemory:"), owner, memory)
	return objectivec.Object{ID: rv}
}

// ExtractInfoPlistFromSymbolOwnerWithMemory is an exported wrapper for the private method _extractInfoPlistFromSymbolOwnerWithMemory.
func (d DvtVMUProcessDescription) ExtractInfoPlistFromSymbolOwnerWithMemory(owner CSTypeRef, memory objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_extractInfoPlistFromSymbolOwner:withMemory:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_extractInfoPlistFromSymbolOwner:withMemory:"}
		return nil, err
	}
	return d._extractInfoPlistFromSymbolOwnerWithMemory(owner, memory), nil
}

// CanExtractInfoPlistFromSymbolOwnerWithMemory reports whether the receiver responds to the private selector _extractInfoPlistFromSymbolOwner:withMemory:.
func (d DvtVMUProcessDescription) CanExtractInfoPlistFromSymbolOwnerWithMemory() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_extractInfoPlistFromSymbolOwner:withMemory:"))
}
func (d DvtVMUProcessDescription) _libraryLoaded(loaded CSTypeRef) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_libraryLoaded:"), loaded)
}

// LibraryLoaded is an exported wrapper for the private method _libraryLoaded.
func (d DvtVMUProcessDescription) LibraryLoaded(loaded CSTypeRef) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_libraryLoaded:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_libraryLoaded:"}
		return err
	}
	d._libraryLoaded(loaded)
	return nil
}

// CanLibraryLoaded reports whether the receiver responds to the private selector _libraryLoaded:.
func (d DvtVMUProcessDescription) CanLibraryLoaded() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_libraryLoaded:"))
}
func (d DvtVMUProcessDescription) _osVersionDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_osVersionDictionary"))
	return objectivec.Object{ID: rv}
}

// OsVersionDictionary is an exported wrapper for the private method _osVersionDictionary.
func (d DvtVMUProcessDescription) OsVersionDictionary() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_osVersionDictionary")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_osVersionDictionary"}
		return nil, err
	}
	return d._osVersionDictionary(), nil
}

// CanOsVersionDictionary reports whether the receiver responds to the private selector _osVersionDictionary.
func (d DvtVMUProcessDescription) CanOsVersionDictionary() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_osVersionDictionary"))
}
func (d DvtVMUProcessDescription) _rangesOfBinaryImagesForBacktraces(images objectivec.IObject, backtraces objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_rangesOfBinaryImages:forBacktraces:"), images, backtraces)
	return objectivec.Object{ID: rv}
}

// RangesOfBinaryImagesForBacktraces is an exported wrapper for the private method _rangesOfBinaryImagesForBacktraces.
func (d DvtVMUProcessDescription) RangesOfBinaryImagesForBacktraces(images objectivec.IObject, backtraces objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_rangesOfBinaryImages:forBacktraces:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_rangesOfBinaryImages:forBacktraces:"}
		return nil, err
	}
	return d._rangesOfBinaryImagesForBacktraces(images, backtraces), nil
}

// CanRangesOfBinaryImagesForBacktraces reports whether the receiver responds to the private selector _rangesOfBinaryImages:forBacktraces:.
func (d DvtVMUProcessDescription) CanRangesOfBinaryImagesForBacktraces() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_rangesOfBinaryImages:forBacktraces:"))
}
func (d DvtVMUProcessDescription) _readDataFromMemoryAtAddressSize(memory objectivec.IObject, address uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_readDataFromMemory:atAddress:size:"), memory, address, size)
	return objectivec.Object{ID: rv}
}

// ReadDataFromMemoryAtAddressSize is an exported wrapper for the private method _readDataFromMemoryAtAddressSize.
func (d DvtVMUProcessDescription) ReadDataFromMemoryAtAddressSize(memory objectivec.IObject, address uint64, size uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_readDataFromMemory:atAddress:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readDataFromMemory:atAddress:size:"}
		return nil, err
	}
	return d._readDataFromMemoryAtAddressSize(memory, address, size), nil
}

// CanReadDataFromMemoryAtAddressSize reports whether the receiver responds to the private selector _readDataFromMemory:atAddress:size:.
func (d DvtVMUProcessDescription) CanReadDataFromMemoryAtAddressSize() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_readDataFromMemory:atAddress:size:"))
}
func (d DvtVMUProcessDescription) _sanitizeVersion(version objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_sanitizeVersion:"), version)
	return objectivec.Object{ID: rv}
}

// SanitizeVersion is an exported wrapper for the private method _sanitizeVersion.
func (d DvtVMUProcessDescription) SanitizeVersion(version objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sanitizeVersion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sanitizeVersion:"}
		return nil, err
	}
	return d._sanitizeVersion(version), nil
}

// CanSanitizeVersion reports whether the receiver responds to the private selector _sanitizeVersion:.
func (d DvtVMUProcessDescription) CanSanitizeVersion() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sanitizeVersion:"))
}
func (d DvtVMUProcessDescription) _systemVersionDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_systemVersionDescription"))
	return objectivec.Object{ID: rv}
}

// SystemVersionDescription is an exported wrapper for the private method _systemVersionDescription.
func (d DvtVMUProcessDescription) SystemVersionDescription() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_systemVersionDescription")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_systemVersionDescription"}
		return nil, err
	}
	return d._systemVersionDescription(), nil
}

// CanSystemVersionDescription reports whether the receiver responds to the private selector _systemVersionDescription.
func (d DvtVMUProcessDescription) CanSystemVersionDescription() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_systemVersionDescription"))
}
func (d DvtVMUProcessDescription) AnalysisToolDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("analysisToolDescription"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) BinaryImageDictionaryForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImageDictionaryForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) BinaryImages() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImages"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) BinaryImagesDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagesDescription"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) BinaryImagesDescriptionForBacktraces(backtraces objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagesDescriptionForBacktraces:"), backtraces)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) CleansePathsIncludingBinaryImageList(list bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("cleansePathsIncludingBinaryImageList:"), list)
}
func (d DvtVMUProcessDescription) ClearCrashReporterInfo() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("clearCrashReporterInfo"))
}
func (d DvtVMUProcessDescription) CpuType() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("cpuType"))
	return rv
}
func (d DvtVMUProcessDescription) Date() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("date"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) DateAndVersionDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dateAndVersionDescription"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) DisplayName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("displayName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) ExecutablePath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("executablePath"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) Is64Bit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("is64Bit"))
	return rv
}
func (d DvtVMUProcessDescription) IsTranslated() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTranslated"))
	return rv
}
func (d DvtVMUProcessDescription) LaunchTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("launchTime"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) ParentPid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("parentPid"))
	return rv
}
func (d DvtVMUProcessDescription) ParentProcessName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parentProcessName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) ParentProcessPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parentProcessPath"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) Pid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUProcessDescription) ProcessDescriptionHeader() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processDescriptionHeader"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) ProcessIdentifier() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processIdentifier"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) ProcessName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) ProcessStatisticsDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processStatisticsDescription"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) ProcessVersion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processVersion"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) ProcessVersionDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processVersionDictionary"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) SetCrashReporterInfo() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCrashReporterInfo"))
}
func (d DvtVMUProcessDescription) Task() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("task"))
	return rv
}
func (d DvtVMUProcessDescription) TaskIsCorpse() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("taskIsCorpse"))
	return rv
}
func (d DvtVMUProcessDescription) UsesMTE() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("usesMTE"))
	return rv
}
func (d DvtVMUProcessDescription) ValueForEnvVar(var_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("valueForEnvVar:"), var_)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessDescription) InitFromCorpseOrCore() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("initFromCorpseOrCore"))
	return rv
}
func (d DvtVMUProcessDescription) InitFromLiveProcess() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("initFromLiveProcess"))
}
func (d DvtVMUProcessDescription) InitWithPidOrTask(pid int32, task uint32) DvtVMUProcessDescription {
	rv := objc.SendIfResponds[DvtVMUProcessDescription](d.ID, objc.Sel("initWithPid:orTask:"), pid, task)
	return rv
}
func (d DvtVMUProcessDescription) InitWithTaskGetBinariesList(task uint32, list bool) DvtVMUProcessDescription {
	rv := objc.SendIfResponds[DvtVMUProcessDescription](d.ID, objc.Sel("initWithTask:getBinariesList:"), task, list)
	return rv
}
func (d DvtVMUProcessDescription) InitWithVMUTaskMemoryCacheGetBinariesList(cache objectivec.IObject, list bool) DvtVMUProcessDescription {
	rv := objc.SendIfResponds[DvtVMUProcessDescription](d.ID, objc.Sel("initWithVMUTaskMemoryCache:getBinariesList:"), cache, list)
	return rv
}

func (_DvtVMUProcessDescriptionClass DvtVMUProcessDescriptionClass) BuildBinaryImagePathToUUIDDictFromBinaryImagesDescription(description objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUProcessDescriptionClass.class), objc.Sel("buildBinaryImagePathToUUIDDictFromBinaryImagesDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUProcessDescriptionClass DvtVMUProcessDescriptionClass) ParseBinaryImagesDescription(description objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUProcessDescriptionClass.class), objc.Sel("parseBinaryImagesDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUProcessDescriptionClass DvtVMUProcessDescriptionClass) SymbolicatorFromBinaryImagesDescription(description objectivec.IObject) CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](objc.ID(_DvtVMUProcessDescriptionClass.class), objc.Sel("symbolicatorFromBinaryImagesDescription:"), description)
	return CSTypeRef(rv)
}
func (_DvtVMUProcessDescriptionClass DvtVMUProcessDescriptionClass) SymbolicatorFromBinaryImagesDescriptionWithArchitecture(description objectivec.IObject, architecture CSArchitecture) CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](objc.ID(_DvtVMUProcessDescriptionClass.class), objc.Sel("symbolicatorFromBinaryImagesDescription:withArchitecture:"), description, architecture)
	return CSTypeRef(rv)
}

func (d DvtVMUProcessDescription) HasRootsPresent() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasRootsPresent"))
	return rv
}
func (d DvtVMUProcessDescription) SetHasRootsPresent(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHasRootsPresent:"), value)
}
func (d DvtVMUProcessDescription) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (d DvtVMUProcessDescription) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (d DvtVMUProcessDescription) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
