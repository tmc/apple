// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTOSLogLoaderConfiguration] class.
var (
	_DTOSLogLoaderConfigurationClass     DTOSLogLoaderConfigurationClass
	_DTOSLogLoaderConfigurationClassOnce sync.Once
)

func getDTOSLogLoaderConfigurationClass() DTOSLogLoaderConfigurationClass {
	_DTOSLogLoaderConfigurationClassOnce.Do(func() {
		_DTOSLogLoaderConfigurationClass = DTOSLogLoaderConfigurationClass{class: objc.GetClass("DTOSLogLoaderConfiguration")}
	})
	return _DTOSLogLoaderConfigurationClass
}

// GetDTOSLogLoaderConfigurationClass returns the class object for DTOSLogLoaderConfiguration.
func GetDTOSLogLoaderConfigurationClass() DTOSLogLoaderConfigurationClass {
	return getDTOSLogLoaderConfigurationClass()
}

type DTOSLogLoaderConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTOSLogLoaderConfigurationClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTOSLogLoaderConfigurationClass) Alloc() DTOSLogLoaderConfiguration {
	rv := objc.SendIfResponds[DTOSLogLoaderConfiguration](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTOSLogLoaderConfiguration.ColumnInclusions]
//   - [DTOSLogLoaderConfiguration.DynamicTracingEnabledSubsystems]
//   - [DTOSLogLoaderConfiguration.EnableBacktraceReplacement]
//   - [DTOSLogLoaderConfiguration.FilterPredicate]
//   - [DTOSLogLoaderConfiguration.SetFilterPredicate]
//   - [DTOSLogLoaderConfiguration.ImportForcedEndDate]
//   - [DTOSLogLoaderConfiguration.ImportForcedStartDate]
//   - [DTOSLogLoaderConfiguration.ImportedFileURL]
//   - [DTOSLogLoaderConfiguration.LoaderExclusions]
//   - [DTOSLogLoaderConfiguration.LogSubsystemCategoryPairsToEnable]
//   - [DTOSLogLoaderConfiguration.MachContinuousStart]
//   - [DTOSLogLoaderConfiguration.MachTimebase]
//   - [DTOSLogLoaderConfiguration.Mode]
//   - [DTOSLogLoaderConfiguration.SignpostConfig]
//   - [DTOSLogLoaderConfiguration.SignpostSubsystemCategoryPairsToEnable]
//   - [DTOSLogLoaderConfiguration.TrackPidToExecNameMapping]
//   - [DTOSLogLoaderConfiguration.InitWithFilterPredicateSignpostConfigLoaderExclusionsColumnInclusionsModeEnableBacktraceReplacementMachTimebaseMachContinuousStartImportedFileURLImportForcedStartDateImportForcedEndDateTrackPidToExecNameMappingDynamicTracingEnabledSubsystemsLogSubsystemCategoryPairsToEnableSignpostSubsystemCategoryPairsToEnable]
type DTOSLogLoaderConfiguration struct {
	objectivec.Object
}

// DTOSLogLoaderConfigurationFromID constructs a [DTOSLogLoaderConfiguration] from an objc.ID.
func DTOSLogLoaderConfigurationFromID(id objc.ID) DTOSLogLoaderConfiguration {
	return DTOSLogLoaderConfiguration{objectivec.Object{ID: id}}
}

// Ensure DTOSLogLoaderConfiguration implements IDTOSLogLoaderConfiguration.
var _ IDTOSLogLoaderConfiguration = DTOSLogLoaderConfiguration{}

// An interface definition for the [DTOSLogLoaderConfiguration] class.
//
// # Methods
//
//   - [IDTOSLogLoaderConfiguration.ColumnInclusions]
//   - [IDTOSLogLoaderConfiguration.DynamicTracingEnabledSubsystems]
//   - [IDTOSLogLoaderConfiguration.EnableBacktraceReplacement]
//   - [IDTOSLogLoaderConfiguration.FilterPredicate]
//   - [IDTOSLogLoaderConfiguration.SetFilterPredicate]
//   - [IDTOSLogLoaderConfiguration.ImportForcedEndDate]
//   - [IDTOSLogLoaderConfiguration.ImportForcedStartDate]
//   - [IDTOSLogLoaderConfiguration.ImportedFileURL]
//   - [IDTOSLogLoaderConfiguration.LoaderExclusions]
//   - [IDTOSLogLoaderConfiguration.LogSubsystemCategoryPairsToEnable]
//   - [IDTOSLogLoaderConfiguration.MachContinuousStart]
//   - [IDTOSLogLoaderConfiguration.MachTimebase]
//   - [IDTOSLogLoaderConfiguration.Mode]
//   - [IDTOSLogLoaderConfiguration.SignpostConfig]
//   - [IDTOSLogLoaderConfiguration.SignpostSubsystemCategoryPairsToEnable]
//   - [IDTOSLogLoaderConfiguration.TrackPidToExecNameMapping]
//   - [IDTOSLogLoaderConfiguration.InitWithFilterPredicateSignpostConfigLoaderExclusionsColumnInclusionsModeEnableBacktraceReplacementMachTimebaseMachContinuousStartImportedFileURLImportForcedStartDateImportForcedEndDateTrackPidToExecNameMappingDynamicTracingEnabledSubsystemsLogSubsystemCategoryPairsToEnableSignpostSubsystemCategoryPairsToEnable]
type IDTOSLogLoaderConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	ColumnInclusions() uint64
	DynamicTracingEnabledSubsystems() foundation.INSArray
	EnableBacktraceReplacement() bool
	FilterPredicate() foundation.NSPredicate
	SetFilterPredicate(value foundation.NSPredicate)
	ImportForcedEndDate() foundation.NSDate
	ImportForcedStartDate() foundation.NSDate
	ImportedFileURL() foundation.NSURL
	LoaderExclusions() uint64
	LogSubsystemCategoryPairsToEnable() foundation.INSDictionary
	MachContinuousStart() uint64
	MachTimebase() MachTimebaseInfo
	Mode() uint64
	SignpostConfig() uint64
	SignpostSubsystemCategoryPairsToEnable() foundation.INSDictionary
	TrackPidToExecNameMapping() bool
	InitWithFilterPredicateSignpostConfigLoaderExclusionsColumnInclusionsModeEnableBacktraceReplacementMachTimebaseMachContinuousStartImportedFileURLImportForcedStartDateImportForcedEndDateTrackPidToExecNameMappingDynamicTracingEnabledSubsystemsLogSubsystemCategoryPairsToEnableSignpostSubsystemCategoryPairsToEnable(predicate objectivec.IObject, config uint64, exclusions uint64, inclusions uint64, mode uint64, replacement bool, timebase MachTimebaseInfo, start uint64, url foundation.NSURL, date objectivec.IObject, date2 objectivec.IObject, mapping bool, subsystems objectivec.IObject, enable objectivec.IObject, enable2 objectivec.IObject) DTOSLogLoaderConfiguration
}

// Init initializes the instance.
func (d DTOSLogLoaderConfiguration) Init() DTOSLogLoaderConfiguration {
	rv := objc.SendIfResponds[DTOSLogLoaderConfiguration](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTOSLogLoaderConfiguration) Autorelease() DTOSLogLoaderConfiguration {
	rv := objc.SendIfResponds[DTOSLogLoaderConfiguration](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTOSLogLoaderConfiguration creates a new DTOSLogLoaderConfiguration instance.
func NewDTOSLogLoaderConfiguration() DTOSLogLoaderConfiguration {
	class := getDTOSLogLoaderConfigurationClass()
	rv := objc.SendIfResponds[DTOSLogLoaderConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTOSLogLoaderConfigurationWithFilterPredicateSignpostConfigLoaderExclusionsColumnInclusionsModeEnableBacktraceReplacementMachTimebaseMachContinuousStartImportedFileURLImportForcedStartDateImportForcedEndDateTrackPidToExecNameMappingDynamicTracingEnabledSubsystemsLogSubsystemCategoryPairsToEnableSignpostSubsystemCategoryPairsToEnable(predicate objectivec.IObject, config uint64, exclusions uint64, inclusions uint64, mode uint64, replacement bool, timebase MachTimebaseInfo, start uint64, url foundation.NSURL, date objectivec.IObject, date2 objectivec.IObject, mapping bool, subsystems objectivec.IObject, enable objectivec.IObject, enable2 objectivec.IObject) DTOSLogLoaderConfiguration {
	instance := getDTOSLogLoaderConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFilterPredicate:signpostConfig:loaderExclusions:columnInclusions:mode:enableBacktraceReplacement:machTimebase:machContinuousStart:importedFileURL:importForcedStartDate:importForcedEndDate:trackPidToExecNameMapping:dynamicTracingEnabledSubsystems:logSubsystemCategoryPairsToEnable:signpostSubsystemCategoryPairsToEnable:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTOSLogLoaderConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilterPredicate:signpostConfig:loaderExclusions:columnInclusions:mode:enableBacktraceReplacement:machTimebase:machContinuousStart:importedFileURL:importForcedStartDate:importForcedEndDate:trackPidToExecNameMapping:dynamicTracingEnabledSubsystems:logSubsystemCategoryPairsToEnable:signpostSubsystemCategoryPairsToEnable:"), predicate, config, exclusions, inclusions, mode, replacement, timebase, start, url, date, date2, mapping, subsystems, enable, enable2)
	return DTOSLogLoaderConfigurationFromID(rv)
}

func (d DTOSLogLoaderConfiguration) InitWithFilterPredicateSignpostConfigLoaderExclusionsColumnInclusionsModeEnableBacktraceReplacementMachTimebaseMachContinuousStartImportedFileURLImportForcedStartDateImportForcedEndDateTrackPidToExecNameMappingDynamicTracingEnabledSubsystemsLogSubsystemCategoryPairsToEnableSignpostSubsystemCategoryPairsToEnable(predicate objectivec.IObject, config uint64, exclusions uint64, inclusions uint64, mode uint64, replacement bool, timebase MachTimebaseInfo, start uint64, url foundation.NSURL, date objectivec.IObject, date2 objectivec.IObject, mapping bool, subsystems objectivec.IObject, enable objectivec.IObject, enable2 objectivec.IObject) DTOSLogLoaderConfiguration {
	rv := objc.SendIfResponds[DTOSLogLoaderConfiguration](d.ID, objc.Sel("initWithFilterPredicate:signpostConfig:loaderExclusions:columnInclusions:mode:enableBacktraceReplacement:machTimebase:machContinuousStart:importedFileURL:importForcedStartDate:importForcedEndDate:trackPidToExecNameMapping:dynamicTracingEnabledSubsystems:logSubsystemCategoryPairsToEnable:signpostSubsystemCategoryPairsToEnable:"), predicate, config, exclusions, inclusions, mode, replacement, timebase, start, url, date, date2, mapping, subsystems, enable, enable2)
	return rv
}

func (d DTOSLogLoaderConfiguration) ColumnInclusions() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("columnInclusions"))
	return rv
}
func (d DTOSLogLoaderConfiguration) DynamicTracingEnabledSubsystems() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dynamicTracingEnabledSubsystems"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTOSLogLoaderConfiguration) EnableBacktraceReplacement() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enableBacktraceReplacement"))
	return rv
}
func (d DTOSLogLoaderConfiguration) FilterPredicate() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("filterPredicate"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (d DTOSLogLoaderConfiguration) SetFilterPredicate(value foundation.NSPredicate) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFilterPredicate:"), value)
}
func (d DTOSLogLoaderConfiguration) ImportForcedEndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("importForcedEndDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (d DTOSLogLoaderConfiguration) ImportForcedStartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("importForcedStartDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (d DTOSLogLoaderConfiguration) ImportedFileURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("importedFileURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (d DTOSLogLoaderConfiguration) LoaderExclusions() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("loaderExclusions"))
	return rv
}
func (d DTOSLogLoaderConfiguration) LogSubsystemCategoryPairsToEnable() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("logSubsystemCategoryPairsToEnable"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTOSLogLoaderConfiguration) MachContinuousStart() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("machContinuousStart"))
	return rv
}
func (d DTOSLogLoaderConfiguration) MachTimebase() MachTimebaseInfo {
	rv := objc.SendIfResponds[MachTimebaseInfo](d.ID, objc.Sel("machTimebase"))
	return MachTimebaseInfo(rv)
}
func (d DTOSLogLoaderConfiguration) Mode() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("mode"))
	return rv
}
func (d DTOSLogLoaderConfiguration) SignpostConfig() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("signpostConfig"))
	return rv
}
func (d DTOSLogLoaderConfiguration) SignpostSubsystemCategoryPairsToEnable() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("signpostSubsystemCategoryPairsToEnable"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTOSLogLoaderConfiguration) TrackPidToExecNameMapping() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("trackPidToExecNameMapping"))
	return rv
}
