// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissionConfig] class.
var (
	_PLSubmissionConfigClass     PLSubmissionConfigClass
	_PLSubmissionConfigClassOnce sync.Once
)

func getPLSubmissionConfigClass() PLSubmissionConfigClass {
	_PLSubmissionConfigClassOnce.Do(func() {
		_PLSubmissionConfigClass = PLSubmissionConfigClass{class: objc.GetClass("PLSubmissionConfig")}
	})
	return _PLSubmissionConfigClass
}

// GetPLSubmissionConfigClass returns the class object for PLSubmissionConfig.
func GetPLSubmissionConfigClass() PLSubmissionConfigClass {
	return getPLSubmissionConfigClass()
}

type PLSubmissionConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionConfigClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionConfigClass) Alloc() PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissionConfig.BlobFailureReason]
//   - [PLSubmissionConfig.SetBlobFailureReason]
//   - [PLSubmissionConfig.Builds]
//   - [PLSubmissionConfig.SetBuilds]
//   - [PLSubmissionConfig.CacheSize]
//   - [PLSubmissionConfig.SetCacheSize]
//   - [PLSubmissionConfig.CapSize]
//   - [PLSubmissionConfig.SetCapSize]
//   - [PLSubmissionConfig.CkTagConfig]
//   - [PLSubmissionConfig.SetCkTagConfig]
//   - [PLSubmissionConfig.ConditionCheckForEnergy]
//   - [PLSubmissionConfig.ConditionCheckForTaskingType]
//   - [PLSubmissionConfig.ConditionCheckForXcodeUserActions]
//   - [PLSubmissionConfig.ConfigDateApplied]
//   - [PLSubmissionConfig.SetConfigDateApplied]
//   - [PLSubmissionConfig.ConfigDateReceived]
//   - [PLSubmissionConfig.SetConfigDateReceived]
//   - [PLSubmissionConfig.ConfigUUID]
//   - [PLSubmissionConfig.SetConfigUUID]
//   - [PLSubmissionConfig.ContextDictionary]
//   - [PLSubmissionConfig.DefaultTaskingTypeParameters]
//   - [PLSubmissionConfig.SetDefaultTaskingTypeParameters]
//   - [PLSubmissionConfig.DeviceModel]
//   - [PLSubmissionConfig.SetDeviceModel]
//   - [PLSubmissionConfig.Dice]
//   - [PLSubmissionConfig.SetDice]
//   - [PLSubmissionConfig.EmitQueryEvent]
//   - [PLSubmissionConfig.EmitSubmitEvent]
//   - [PLSubmissionConfig.EmitTaskingTypeSpecifiedEvent]
//   - [PLSubmissionConfig.EmitTrialsTaskingDecisionEventEnrolledTrialsAppliedPercentage]
//   - [PLSubmissionConfig.EnableDPUpload]
//   - [PLSubmissionConfig.SetEnableDPUpload]
//   - [PLSubmissionConfig.EndDate]
//   - [PLSubmissionConfig.SetEndDate]
//   - [PLSubmissionConfig.EnrolledTrialNamespaces]
//   - [PLSubmissionConfig.SetEnrolledTrialNamespaces]
//   - [PLSubmissionConfig.EnrolledTrialsFromTaskingTrials]
//   - [PLSubmissionConfig.FilePath]
//   - [PLSubmissionConfig.SetFilePath]
//   - [PLSubmissionConfig.GetDateMarker]
//   - [PLSubmissionConfig.GetDateMarkerLegacy]
//   - [PLSubmissionConfig.GetSubmitReasonTypeToCAFieldValue]
//   - [PLSubmissionConfig.GetSubmitReasonTypeToDefaultsKey]
//   - [PLSubmissionConfig.GetSubmitReasonTypeToFlushReason]
//   - [PLSubmissionConfig.GetSubmitReasonTypeToReasonLog]
//   - [PLSubmissionConfig.GetSubmitReasonTypeToStorageEventOTAType]
//   - [PLSubmissionConfig.HasFileToSubmit]
//   - [PLSubmissionConfig.HashEntries]
//   - [PLSubmissionConfig.SetHashEntries]
//   - [PLSubmissionConfig.InitializeFilesToBeSubmitted]
//   - [PLSubmissionConfig.Internal]
//   - [PLSubmissionConfig.SetInternal]
//   - [PLSubmissionConfig.IsDRTasking]
//   - [PLSubmissionConfig.SetIsDRTasking]
//   - [PLSubmissionConfig.IsValidSubmissionFilesMask]
//   - [PLSubmissionConfig.IsValidTaskingBlob]
//   - [PLSubmissionConfig.LastBatteryTimestampSystem]
//   - [PLSubmissionConfig.SetLastBatteryTimestampSystem]
//   - [PLSubmissionConfig.LookupTableGroup]
//   - [PLSubmissionConfig.MssCycleInterval]
//   - [PLSubmissionConfig.SetMssCycleInterval]
//   - [PLSubmissionConfig.Ondemand]
//   - [PLSubmissionConfig.SetOndemand]
//   - [PLSubmissionConfig.PerModelTaskingTypeParameters]
//   - [PLSubmissionConfig.SetPerModelTaskingTypeParameters]
//   - [PLSubmissionConfig.PerModelTrialsPercentages]
//   - [PLSubmissionConfig.SetPerModelTrialsPercentages]
//   - [PLSubmissionConfig.PlTaskingTables]
//   - [PLSubmissionConfig.SetPlTaskingTables]
//   - [PLSubmissionConfig.PpsTaskingTables]
//   - [PLSubmissionConfig.SetPpsTaskingTables]
//   - [PLSubmissionConfig.ReadTaskingDefaults]
//   - [PLSubmissionConfig.ReadTaskingPayloadOverride]
//   - [PLSubmissionConfig.RemoveEntries]
//   - [PLSubmissionConfig.SetRemoveEntries]
//   - [PLSubmissionConfig.Request]
//   - [PLSubmissionConfig.SetRequest]
//   - [PLSubmissionConfig.ResolveTaskingTables]
//   - [PLSubmissionConfig.Seed]
//   - [PLSubmissionConfig.SetSeed]
//   - [PLSubmissionConfig.SetSubmittedFilesMask]
//   - [PLSubmissionConfig.ShouldStartTaskingToday]
//   - [PLSubmissionConfig.ShouldStartTrialsTaskingToday]
//   - [PLSubmissionConfig.ShouldSubmitToday]
//   - [PLSubmissionConfig.SignpostAllowlist]
//   - [PLSubmissionConfig.SetSignpostAllowlist]
//   - [PLSubmissionConfig.SignpostDisable]
//   - [PLSubmissionConfig.SetSignpostDisable]
//   - [PLSubmissionConfig.SplitBySubmissionType]
//   - [PLSubmissionConfig.StartDate]
//   - [PLSubmissionConfig.SetStartDate]
//   - [PLSubmissionConfig.SubmissionCategory]
//   - [PLSubmissionConfig.SubmissionMaskToString]
//   - [PLSubmissionConfig.SubmitBDC]
//   - [PLSubmissionConfig.SubmitBG]
//   - [PLSubmissionConfig.SubmitCE]
//   - [PLSubmissionConfig.SubmitFileStatsToAnalytics]
//   - [PLSubmissionConfig.SubmitMSS]
//   - [PLSubmissionConfig.SubmitPLL]
//   - [PLSubmissionConfig.SubmitPLLUpgrade]
//   - [PLSubmissionConfig.SubmitReasonType]
//   - [PLSubmissionConfig.SetSubmitReasonType]
//   - [PLSubmissionConfig.SubmitSP]
//   - [PLSubmissionConfig.SubmitXC]
//   - [PLSubmissionConfig.SubmittedFilesMask]
//   - [PLSubmissionConfig.TagUUID]
//   - [PLSubmissionConfig.SetTagUUID]
//   - [PLSubmissionConfig.TaskingBaselinePercentage]
//   - [PLSubmissionConfig.SetTaskingBaselinePercentage]
//   - [PLSubmissionConfig.TaskingBuild]
//   - [PLSubmissionConfig.SetTaskingBuild]
//   - [PLSubmissionConfig.TaskingDeviceModels]
//   - [PLSubmissionConfig.SetTaskingDeviceModels]
//   - [PLSubmissionConfig.TaskingFiles]
//   - [PLSubmissionConfig.SetTaskingFiles]
//   - [PLSubmissionConfig.TaskingPercentage]
//   - [PLSubmissionConfig.SetTaskingPercentage]
//   - [PLSubmissionConfig.TaskingPopulation]
//   - [PLSubmissionConfig.SetTaskingPopulation]
//   - [PLSubmissionConfig.TaskingTableGroups]
//   - [PLSubmissionConfig.SetTaskingTableGroups]
//   - [PLSubmissionConfig.TaskingTrials]
//   - [PLSubmissionConfig.SetTaskingTrials]
//   - [PLSubmissionConfig.TaskingTrialsPercentage]
//   - [PLSubmissionConfig.SetTaskingTrialsPercentage]
//   - [PLSubmissionConfig.TaskingType]
//   - [PLSubmissionConfig.SetTaskingType]
//   - [PLSubmissionConfig.TrimmingQueries]
//   - [PLSubmissionConfig.SetTrimmingQueries]
//   - [PLSubmissionConfig.InitTagInfoForReasonTypeWithStartDateWithEndDate]
//   - [PLSubmissionConfig.InitWithPayload]
//   - [PLSubmissionConfig.InitWithReasonType]
//   - [PLSubmissionConfig.InitWithReasonTypeDRConfig]
type PLSubmissionConfig struct {
	objectivec.Object
}

// PLSubmissionConfigFromID constructs a [PLSubmissionConfig] from an objc.ID.
func PLSubmissionConfigFromID(id objc.ID) PLSubmissionConfig {
	return PLSubmissionConfig{objectivec.Object{ID: id}}
}

// Ensure PLSubmissionConfig implements IPLSubmissionConfig.
var _ IPLSubmissionConfig = PLSubmissionConfig{}

// An interface definition for the [PLSubmissionConfig] class.
//
// # Methods
//
//   - [IPLSubmissionConfig.BlobFailureReason]
//   - [IPLSubmissionConfig.SetBlobFailureReason]
//   - [IPLSubmissionConfig.Builds]
//   - [IPLSubmissionConfig.SetBuilds]
//   - [IPLSubmissionConfig.CacheSize]
//   - [IPLSubmissionConfig.SetCacheSize]
//   - [IPLSubmissionConfig.CapSize]
//   - [IPLSubmissionConfig.SetCapSize]
//   - [IPLSubmissionConfig.CkTagConfig]
//   - [IPLSubmissionConfig.SetCkTagConfig]
//   - [IPLSubmissionConfig.ConditionCheckForEnergy]
//   - [IPLSubmissionConfig.ConditionCheckForTaskingType]
//   - [IPLSubmissionConfig.ConditionCheckForXcodeUserActions]
//   - [IPLSubmissionConfig.ConfigDateApplied]
//   - [IPLSubmissionConfig.SetConfigDateApplied]
//   - [IPLSubmissionConfig.ConfigDateReceived]
//   - [IPLSubmissionConfig.SetConfigDateReceived]
//   - [IPLSubmissionConfig.ConfigUUID]
//   - [IPLSubmissionConfig.SetConfigUUID]
//   - [IPLSubmissionConfig.ContextDictionary]
//   - [IPLSubmissionConfig.DefaultTaskingTypeParameters]
//   - [IPLSubmissionConfig.SetDefaultTaskingTypeParameters]
//   - [IPLSubmissionConfig.DeviceModel]
//   - [IPLSubmissionConfig.SetDeviceModel]
//   - [IPLSubmissionConfig.Dice]
//   - [IPLSubmissionConfig.SetDice]
//   - [IPLSubmissionConfig.EmitQueryEvent]
//   - [IPLSubmissionConfig.EmitSubmitEvent]
//   - [IPLSubmissionConfig.EmitTaskingTypeSpecifiedEvent]
//   - [IPLSubmissionConfig.EmitTrialsTaskingDecisionEventEnrolledTrialsAppliedPercentage]
//   - [IPLSubmissionConfig.EnableDPUpload]
//   - [IPLSubmissionConfig.SetEnableDPUpload]
//   - [IPLSubmissionConfig.EndDate]
//   - [IPLSubmissionConfig.SetEndDate]
//   - [IPLSubmissionConfig.EnrolledTrialNamespaces]
//   - [IPLSubmissionConfig.SetEnrolledTrialNamespaces]
//   - [IPLSubmissionConfig.EnrolledTrialsFromTaskingTrials]
//   - [IPLSubmissionConfig.FilePath]
//   - [IPLSubmissionConfig.SetFilePath]
//   - [IPLSubmissionConfig.GetDateMarker]
//   - [IPLSubmissionConfig.GetDateMarkerLegacy]
//   - [IPLSubmissionConfig.GetSubmitReasonTypeToCAFieldValue]
//   - [IPLSubmissionConfig.GetSubmitReasonTypeToDefaultsKey]
//   - [IPLSubmissionConfig.GetSubmitReasonTypeToFlushReason]
//   - [IPLSubmissionConfig.GetSubmitReasonTypeToReasonLog]
//   - [IPLSubmissionConfig.GetSubmitReasonTypeToStorageEventOTAType]
//   - [IPLSubmissionConfig.HasFileToSubmit]
//   - [IPLSubmissionConfig.HashEntries]
//   - [IPLSubmissionConfig.SetHashEntries]
//   - [IPLSubmissionConfig.InitializeFilesToBeSubmitted]
//   - [IPLSubmissionConfig.Internal]
//   - [IPLSubmissionConfig.SetInternal]
//   - [IPLSubmissionConfig.IsDRTasking]
//   - [IPLSubmissionConfig.SetIsDRTasking]
//   - [IPLSubmissionConfig.IsValidSubmissionFilesMask]
//   - [IPLSubmissionConfig.IsValidTaskingBlob]
//   - [IPLSubmissionConfig.LastBatteryTimestampSystem]
//   - [IPLSubmissionConfig.SetLastBatteryTimestampSystem]
//   - [IPLSubmissionConfig.LookupTableGroup]
//   - [IPLSubmissionConfig.MssCycleInterval]
//   - [IPLSubmissionConfig.SetMssCycleInterval]
//   - [IPLSubmissionConfig.Ondemand]
//   - [IPLSubmissionConfig.SetOndemand]
//   - [IPLSubmissionConfig.PerModelTaskingTypeParameters]
//   - [IPLSubmissionConfig.SetPerModelTaskingTypeParameters]
//   - [IPLSubmissionConfig.PerModelTrialsPercentages]
//   - [IPLSubmissionConfig.SetPerModelTrialsPercentages]
//   - [IPLSubmissionConfig.PlTaskingTables]
//   - [IPLSubmissionConfig.SetPlTaskingTables]
//   - [IPLSubmissionConfig.PpsTaskingTables]
//   - [IPLSubmissionConfig.SetPpsTaskingTables]
//   - [IPLSubmissionConfig.ReadTaskingDefaults]
//   - [IPLSubmissionConfig.ReadTaskingPayloadOverride]
//   - [IPLSubmissionConfig.RemoveEntries]
//   - [IPLSubmissionConfig.SetRemoveEntries]
//   - [IPLSubmissionConfig.Request]
//   - [IPLSubmissionConfig.SetRequest]
//   - [IPLSubmissionConfig.ResolveTaskingTables]
//   - [IPLSubmissionConfig.Seed]
//   - [IPLSubmissionConfig.SetSeed]
//   - [IPLSubmissionConfig.SetSubmittedFilesMask]
//   - [IPLSubmissionConfig.ShouldStartTaskingToday]
//   - [IPLSubmissionConfig.ShouldStartTrialsTaskingToday]
//   - [IPLSubmissionConfig.ShouldSubmitToday]
//   - [IPLSubmissionConfig.SignpostAllowlist]
//   - [IPLSubmissionConfig.SetSignpostAllowlist]
//   - [IPLSubmissionConfig.SignpostDisable]
//   - [IPLSubmissionConfig.SetSignpostDisable]
//   - [IPLSubmissionConfig.SplitBySubmissionType]
//   - [IPLSubmissionConfig.StartDate]
//   - [IPLSubmissionConfig.SetStartDate]
//   - [IPLSubmissionConfig.SubmissionCategory]
//   - [IPLSubmissionConfig.SubmissionMaskToString]
//   - [IPLSubmissionConfig.SubmitBDC]
//   - [IPLSubmissionConfig.SubmitBG]
//   - [IPLSubmissionConfig.SubmitCE]
//   - [IPLSubmissionConfig.SubmitFileStatsToAnalytics]
//   - [IPLSubmissionConfig.SubmitMSS]
//   - [IPLSubmissionConfig.SubmitPLL]
//   - [IPLSubmissionConfig.SubmitPLLUpgrade]
//   - [IPLSubmissionConfig.SubmitReasonType]
//   - [IPLSubmissionConfig.SetSubmitReasonType]
//   - [IPLSubmissionConfig.SubmitSP]
//   - [IPLSubmissionConfig.SubmitXC]
//   - [IPLSubmissionConfig.SubmittedFilesMask]
//   - [IPLSubmissionConfig.TagUUID]
//   - [IPLSubmissionConfig.SetTagUUID]
//   - [IPLSubmissionConfig.TaskingBaselinePercentage]
//   - [IPLSubmissionConfig.SetTaskingBaselinePercentage]
//   - [IPLSubmissionConfig.TaskingBuild]
//   - [IPLSubmissionConfig.SetTaskingBuild]
//   - [IPLSubmissionConfig.TaskingDeviceModels]
//   - [IPLSubmissionConfig.SetTaskingDeviceModels]
//   - [IPLSubmissionConfig.TaskingFiles]
//   - [IPLSubmissionConfig.SetTaskingFiles]
//   - [IPLSubmissionConfig.TaskingPercentage]
//   - [IPLSubmissionConfig.SetTaskingPercentage]
//   - [IPLSubmissionConfig.TaskingPopulation]
//   - [IPLSubmissionConfig.SetTaskingPopulation]
//   - [IPLSubmissionConfig.TaskingTableGroups]
//   - [IPLSubmissionConfig.SetTaskingTableGroups]
//   - [IPLSubmissionConfig.TaskingTrials]
//   - [IPLSubmissionConfig.SetTaskingTrials]
//   - [IPLSubmissionConfig.TaskingTrialsPercentage]
//   - [IPLSubmissionConfig.SetTaskingTrialsPercentage]
//   - [IPLSubmissionConfig.TaskingType]
//   - [IPLSubmissionConfig.SetTaskingType]
//   - [IPLSubmissionConfig.TrimmingQueries]
//   - [IPLSubmissionConfig.SetTrimmingQueries]
//   - [IPLSubmissionConfig.InitTagInfoForReasonTypeWithStartDateWithEndDate]
//   - [IPLSubmissionConfig.InitWithPayload]
//   - [IPLSubmissionConfig.InitWithReasonType]
//   - [IPLSubmissionConfig.InitWithReasonTypeDRConfig]
type IPLSubmissionConfig interface {
	objectivec.IObject

	// Topic: Methods

	BlobFailureReason() string
	SetBlobFailureReason(value string)
	Builds() foundation.INSArray
	SetBuilds(value foundation.INSArray)
	CacheSize() foundation.NSNumber
	SetCacheSize(value foundation.NSNumber)
	CapSize() foundation.NSNumber
	SetCapSize(value foundation.NSNumber)
	CkTagConfig() foundation.INSDictionary
	SetCkTagConfig(value foundation.INSDictionary)
	ConditionCheckForEnergy() bool
	ConditionCheckForTaskingType(type_ objectivec.IObject) bool
	ConditionCheckForXcodeUserActions() bool
	ConfigDateApplied() foundation.NSDate
	SetConfigDateApplied(value foundation.NSDate)
	ConfigDateReceived() foundation.NSDate
	SetConfigDateReceived(value foundation.NSDate)
	ConfigUUID() foundation.NSUUID
	SetConfigUUID(value foundation.NSUUID)
	ContextDictionary() objectivec.IObject
	DefaultTaskingTypeParameters() foundation.INSDictionary
	SetDefaultTaskingTypeParameters(value foundation.INSDictionary)
	DeviceModel() string
	SetDeviceModel(value string)
	Dice() float64
	SetDice(value float64)
	EmitQueryEvent(event bool)
	EmitSubmitEvent()
	EmitTaskingTypeSpecifiedEvent()
	EmitTrialsTaskingDecisionEventEnrolledTrialsAppliedPercentage(event bool, trials objectivec.IObject, percentage int32)
	EnableDPUpload() bool
	SetEnableDPUpload(value bool)
	EndDate() foundation.NSDate
	SetEndDate(value foundation.NSDate)
	EnrolledTrialNamespaces() foundation.INSArray
	SetEnrolledTrialNamespaces(value foundation.INSArray)
	EnrolledTrialsFromTaskingTrials() objectivec.IObject
	FilePath() string
	SetFilePath(value string)
	GetDateMarker() objectivec.IObject
	GetDateMarkerLegacy() objectivec.IObject
	GetSubmitReasonTypeToCAFieldValue() objectivec.IObject
	GetSubmitReasonTypeToDefaultsKey() objectivec.IObject
	GetSubmitReasonTypeToFlushReason() objectivec.IObject
	GetSubmitReasonTypeToReasonLog() objectivec.IObject
	GetSubmitReasonTypeToStorageEventOTAType() objectivec.IObject
	HasFileToSubmit() bool
	HashEntries() foundation.INSDictionary
	SetHashEntries(value foundation.INSDictionary)
	InitializeFilesToBeSubmitted()
	Internal() bool
	SetInternal(value bool)
	IsDRTasking() bool
	SetIsDRTasking(value bool)
	IsValidSubmissionFilesMask() bool
	IsValidTaskingBlob() bool
	LastBatteryTimestampSystem() foundation.NSDate
	SetLastBatteryTimestampSystem(value foundation.NSDate)
	LookupTableGroup(group objectivec.IObject) objectivec.IObject
	MssCycleInterval() foundation.NSNumber
	SetMssCycleInterval(value foundation.NSNumber)
	Ondemand() string
	SetOndemand(value string)
	PerModelTaskingTypeParameters() foundation.INSDictionary
	SetPerModelTaskingTypeParameters(value foundation.INSDictionary)
	PerModelTrialsPercentages() foundation.INSDictionary
	SetPerModelTrialsPercentages(value foundation.INSDictionary)
	PlTaskingTables() foundation.INSDictionary
	SetPlTaskingTables(value foundation.INSDictionary)
	PpsTaskingTables() foundation.INSDictionary
	SetPpsTaskingTables(value foundation.INSDictionary)
	ReadTaskingDefaults()
	ReadTaskingPayloadOverride(override objectivec.IObject)
	RemoveEntries() foundation.INSArray
	SetRemoveEntries(value foundation.INSArray)
	Request() string
	SetRequest(value string)
	ResolveTaskingTables() objectivec.IObject
	Seed() bool
	SetSeed(value bool)
	SetSubmittedFilesMask(mask uint64)
	ShouldStartTaskingToday() bool
	ShouldStartTrialsTaskingToday(today objectivec.IObject) bool
	ShouldSubmitToday() bool
	SignpostAllowlist() foundation.INSDictionary
	SetSignpostAllowlist(value foundation.INSDictionary)
	SignpostDisable() bool
	SetSignpostDisable(value bool)
	SplitBySubmissionType() objectivec.IObject
	StartDate() foundation.NSDate
	SetStartDate(value foundation.NSDate)
	SubmissionCategory() objectivec.IObject
	SubmissionMaskToString() objectivec.IObject
	SubmitBDC() bool
	SubmitBG() bool
	SubmitCE() bool
	SubmitFileStatsToAnalytics()
	SubmitMSS() bool
	SubmitPLL() bool
	SubmitPLLUpgrade() bool
	SubmitReasonType() int16
	SetSubmitReasonType(value int16)
	SubmitSP() bool
	SubmitXC() bool
	SubmittedFilesMask() uint64
	TagUUID() string
	SetTagUUID(value string)
	TaskingBaselinePercentage() foundation.NSNumber
	SetTaskingBaselinePercentage(value foundation.NSNumber)
	TaskingBuild() string
	SetTaskingBuild(value string)
	TaskingDeviceModels() string
	SetTaskingDeviceModels(value string)
	TaskingFiles() foundation.INSArray
	SetTaskingFiles(value foundation.INSArray)
	TaskingPercentage() foundation.INSDictionary
	SetTaskingPercentage(value foundation.INSDictionary)
	TaskingPopulation() string
	SetTaskingPopulation(value string)
	TaskingTableGroups() foundation.INSArray
	SetTaskingTableGroups(value foundation.INSArray)
	TaskingTrials() foundation.INSArray
	SetTaskingTrials(value foundation.INSArray)
	TaskingTrialsPercentage() foundation.NSNumber
	SetTaskingTrialsPercentage(value foundation.NSNumber)
	TaskingType() string
	SetTaskingType(value string)
	TrimmingQueries() foundation.INSArray
	SetTrimmingQueries(value foundation.INSArray)
	InitTagInfoForReasonTypeWithStartDateWithEndDate(type_ int16, date objectivec.IObject, date2 objectivec.IObject)
	InitWithPayload(payload objectivec.IObject) PLSubmissionConfig
	InitWithReasonType(type_ int16) PLSubmissionConfig
	InitWithReasonTypeDRConfig(type_ int16, rConfig objectivec.IObject) PLSubmissionConfig
}

// Init initializes the instance.
func (p PLSubmissionConfig) Init() PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissionConfig) Autorelease() PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissionConfig creates a new PLSubmissionConfig instance.
func NewPLSubmissionConfig() PLSubmissionConfig {
	class := getPLSubmissionConfigClass()
	rv := objc.SendIfResponds[PLSubmissionConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSubmissionConfigWithPayload(payload objectivec.IObject) PLSubmissionConfig {
	instance := getPLSubmissionConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPayload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPayload:"), payload)
	return PLSubmissionConfigFromID(rv)
}

func NewPLSubmissionConfigWithReasonType(type_ int16) PLSubmissionConfig {
	instance := getPLSubmissionConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithReasonType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithReasonType:"), type_)
	return PLSubmissionConfigFromID(rv)
}

func NewPLSubmissionConfigWithReasonTypeDRConfig(type_ int16, rConfig objectivec.IObject) PLSubmissionConfig {
	instance := getPLSubmissionConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithReasonType:DRConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithReasonType:DRConfig:"), type_, rConfig)
	return PLSubmissionConfigFromID(rv)
}

func (p PLSubmissionConfig) ConditionCheckForEnergy() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("conditionCheckForEnergy"))
	return rv
}
func (p PLSubmissionConfig) ConditionCheckForTaskingType(type_ objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("conditionCheckForTaskingType:"), type_)
	return rv
}
func (p PLSubmissionConfig) ConditionCheckForXcodeUserActions() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("conditionCheckForXcodeUserActions"))
	return rv
}
func (p PLSubmissionConfig) ContextDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("contextDictionary"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) EmitQueryEvent(event bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitQueryEvent:"), event)
}
func (p PLSubmissionConfig) EmitSubmitEvent() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitSubmitEvent"))
}
func (p PLSubmissionConfig) EmitTaskingTypeSpecifiedEvent() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitTaskingTypeSpecifiedEvent"))
}
func (p PLSubmissionConfig) EmitTrialsTaskingDecisionEventEnrolledTrialsAppliedPercentage(event bool, trials objectivec.IObject, percentage int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitTrialsTaskingDecisionEvent:enrolledTrials:appliedPercentage:"), event, trials, percentage)
}
func (p PLSubmissionConfig) EnrolledTrialsFromTaskingTrials() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enrolledTrialsFromTaskingTrials"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) GetDateMarker() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getDateMarker"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) GetDateMarkerLegacy() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getDateMarkerLegacy"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) GetSubmitReasonTypeToCAFieldValue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getSubmitReasonTypeToCAFieldValue"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) GetSubmitReasonTypeToDefaultsKey() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getSubmitReasonTypeToDefaultsKey"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) GetSubmitReasonTypeToFlushReason() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getSubmitReasonTypeToFlushReason"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) GetSubmitReasonTypeToReasonLog() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getSubmitReasonTypeToReasonLog"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) GetSubmitReasonTypeToStorageEventOTAType() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getSubmitReasonTypeToStorageEventOTAType"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) InitializeFilesToBeSubmitted() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initializeFilesToBeSubmitted"))
}
func (p PLSubmissionConfig) IsValidSubmissionFilesMask() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isValidSubmissionFilesMask"))
	return rv
}
func (p PLSubmissionConfig) IsValidTaskingBlob() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isValidTaskingBlob"))
	return rv
}
func (p PLSubmissionConfig) LookupTableGroup(group objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lookupTableGroup:"), group)
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) ReadTaskingDefaults() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("readTaskingDefaults"))
}
func (p PLSubmissionConfig) ReadTaskingPayloadOverride(override objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("readTaskingPayloadOverride:"), override)
}
func (p PLSubmissionConfig) ResolveTaskingTables() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("resolveTaskingTables"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) SetSubmittedFilesMask(mask uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSubmittedFilesMask:"), mask)
}
func (p PLSubmissionConfig) ShouldStartTaskingToday() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("shouldStartTaskingToday"))
	return rv
}
func (p PLSubmissionConfig) ShouldStartTrialsTaskingToday(today objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("shouldStartTrialsTaskingToday:"), today)
	return rv
}
func (p PLSubmissionConfig) ShouldSubmitToday() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("shouldSubmitToday"))
	return rv
}
func (p PLSubmissionConfig) SplitBySubmissionType() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("splitBySubmissionType"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) SubmissionCategory() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submissionCategory"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) SubmissionMaskToString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submissionMaskToString"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) SubmitFileStatsToAnalytics() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("submitFileStatsToAnalytics"))
}
func (p PLSubmissionConfig) InitTagInfoForReasonTypeWithStartDateWithEndDate(type_ int16, date objectivec.IObject, date2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initTagInfoForReasonType:withStartDate:withEndDate:"), type_, date, date2)
}
func (p PLSubmissionConfig) InitWithPayload(payload objectivec.IObject) PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](p.ID, objc.Sel("initWithPayload:"), payload)
	return rv
}
func (p PLSubmissionConfig) InitWithReasonType(type_ int16) PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](p.ID, objc.Sel("initWithReasonType:"), type_)
	return rv
}
func (p PLSubmissionConfig) InitWithReasonTypeDRConfig(type_ int16, rConfig objectivec.IObject) PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](p.ID, objc.Sel("initWithReasonType:DRConfig:"), type_, rConfig)
	return rv
}

func (_PLSubmissionConfigClass PLSubmissionConfigClass) ClearTaskingDefaults() {
	objc.SendIfResponds[struct{}](objc.ID(_PLSubmissionConfigClass.class), objc.Sel("clearTaskingDefaults"))
}
func (_PLSubmissionConfigClass PLSubmissionConfigClass) GetDateMarkerFromSystemDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSubmissionConfigClass.class), objc.Sel("getDateMarkerFromSystemDate:"), date)
	return objectivec.Object{ID: rv}
}
func (_PLSubmissionConfigClass PLSubmissionConfigClass) InternalSubmissionBehavior() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLSubmissionConfigClass.class), objc.Sel("internalSubmissionBehavior"))
	return rv
}
func (_PLSubmissionConfigClass PLSubmissionConfigClass) SubmitTaskingDefaultsCheckStateToCA(ca objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLSubmissionConfigClass.class), objc.Sel("submitTaskingDefaultsCheckStateToCA:"), ca)
}

func (p PLSubmissionConfig) BlobFailureReason() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("blobFailureReason"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetBlobFailureReason(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBlobFailureReason:"), objc.String(value))
}
func (p PLSubmissionConfig) Builds() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("builds"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetBuilds(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBuilds:"), value)
}
func (p PLSubmissionConfig) CacheSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cacheSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetCacheSize(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCacheSize:"), value)
}
func (p PLSubmissionConfig) CapSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("capSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetCapSize(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCapSize:"), value)
}
func (p PLSubmissionConfig) CkTagConfig() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("ckTagConfig"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetCkTagConfig(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCkTagConfig:"), value)
}
func (p PLSubmissionConfig) ConfigDateApplied() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configDateApplied"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetConfigDateApplied(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConfigDateApplied:"), value)
}
func (p PLSubmissionConfig) ConfigDateReceived() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configDateReceived"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetConfigDateReceived(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConfigDateReceived:"), value)
}
func (p PLSubmissionConfig) ConfigUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetConfigUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConfigUUID:"), value)
}
func (p PLSubmissionConfig) DefaultTaskingTypeParameters() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("defaultTaskingTypeParameters"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetDefaultTaskingTypeParameters(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDefaultTaskingTypeParameters:"), value)
}
func (p PLSubmissionConfig) DeviceModel() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deviceModel"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetDeviceModel(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDeviceModel:"), objc.String(value))
}
func (p PLSubmissionConfig) Dice() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("dice"))
	return rv
}
func (p PLSubmissionConfig) SetDice(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDice:"), value)
}
func (p PLSubmissionConfig) EnableDPUpload() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("enableDPUpload"))
	return rv
}
func (p PLSubmissionConfig) SetEnableDPUpload(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEnableDPUpload:"), value)
}
func (p PLSubmissionConfig) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetEndDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEndDate:"), value)
}
func (p PLSubmissionConfig) EnrolledTrialNamespaces() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enrolledTrialNamespaces"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetEnrolledTrialNamespaces(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEnrolledTrialNamespaces:"), value)
}
func (p PLSubmissionConfig) FilePath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filePath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetFilePath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilePath:"), objc.String(value))
}
func (p PLSubmissionConfig) HasFileToSubmit() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasFileToSubmit"))
	return rv
}
func (p PLSubmissionConfig) HashEntries() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("hashEntries"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetHashEntries(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHashEntries:"), value)
}
func (p PLSubmissionConfig) Internal() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("internal"))
	return rv
}
func (p PLSubmissionConfig) SetInternal(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInternal:"), value)
}
func (p PLSubmissionConfig) IsDRTasking() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isDRTasking"))
	return rv
}
func (p PLSubmissionConfig) SetIsDRTasking(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsDRTasking:"), value)
}
func (p PLSubmissionConfig) LastBatteryTimestampSystem() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastBatteryTimestampSystem"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetLastBatteryTimestampSystem(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastBatteryTimestampSystem:"), value)
}
func (p PLSubmissionConfig) MssCycleInterval() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("mssCycleInterval"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetMssCycleInterval(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMssCycleInterval:"), value)
}
func (p PLSubmissionConfig) Ondemand() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("ondemand"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetOndemand(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOndemand:"), objc.String(value))
}
func (p PLSubmissionConfig) PerModelTaskingTypeParameters() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("perModelTaskingTypeParameters"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetPerModelTaskingTypeParameters(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPerModelTaskingTypeParameters:"), value)
}
func (p PLSubmissionConfig) PerModelTrialsPercentages() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("perModelTrialsPercentages"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetPerModelTrialsPercentages(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPerModelTrialsPercentages:"), value)
}
func (p PLSubmissionConfig) PlTaskingTables() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("plTaskingTables"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetPlTaskingTables(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPlTaskingTables:"), value)
}
func (p PLSubmissionConfig) PpsTaskingTables() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("ppsTaskingTables"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetPpsTaskingTables(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPpsTaskingTables:"), value)
}
func (p PLSubmissionConfig) RemoveEntries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeEntries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetRemoveEntries(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRemoveEntries:"), value)
}
func (p PLSubmissionConfig) Request() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("request"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetRequest(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRequest:"), objc.String(value))
}
func (p PLSubmissionConfig) Seed() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("seed"))
	return rv
}
func (p PLSubmissionConfig) SetSeed(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSeed:"), value)
}
func (p PLSubmissionConfig) SignpostAllowlist() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("signpostAllowlist"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetSignpostAllowlist(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSignpostAllowlist:"), value)
}
func (p PLSubmissionConfig) SignpostDisable() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("signpostDisable"))
	return rv
}
func (p PLSubmissionConfig) SetSignpostDisable(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSignpostDisable:"), value)
}
func (p PLSubmissionConfig) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetStartDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStartDate:"), value)
}
func (p PLSubmissionConfig) SubmitBDC() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitBDC"))
	return rv
}
func (p PLSubmissionConfig) SubmitBG() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitBG"))
	return rv
}
func (p PLSubmissionConfig) SubmitCE() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitCE"))
	return rv
}
func (p PLSubmissionConfig) SubmitMSS() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitMSS"))
	return rv
}
func (p PLSubmissionConfig) SubmitPLL() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitPLL"))
	return rv
}
func (p PLSubmissionConfig) SubmitPLLUpgrade() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitPLLUpgrade"))
	return rv
}
func (p PLSubmissionConfig) SubmitReasonType() int16 {
	rv := objc.SendIfResponds[int16](p.ID, objc.Sel("submitReasonType"))
	return rv
}
func (p PLSubmissionConfig) SetSubmitReasonType(value int16) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSubmitReasonType:"), value)
}
func (p PLSubmissionConfig) SubmitSP() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitSP"))
	return rv
}
func (p PLSubmissionConfig) SubmitXC() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitXC"))
	return rv
}
func (p PLSubmissionConfig) SubmittedFilesMask() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("submittedFilesMask"))
	return rv
}
func (p PLSubmissionConfig) TagUUID() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tagUUID"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetTagUUID(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTagUUID:"), objc.String(value))
}
func (p PLSubmissionConfig) TaskingBaselinePercentage() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingBaselinePercentage"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetTaskingBaselinePercentage(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingBaselinePercentage:"), value)
}
func (p PLSubmissionConfig) TaskingBuild() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingBuild"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetTaskingBuild(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingBuild:"), objc.String(value))
}
func (p PLSubmissionConfig) TaskingDeviceModels() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingDeviceModels"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetTaskingDeviceModels(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingDeviceModels:"), objc.String(value))
}
func (p PLSubmissionConfig) TaskingFiles() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingFiles"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetTaskingFiles(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingFiles:"), value)
}
func (p PLSubmissionConfig) TaskingPercentage() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingPercentage"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetTaskingPercentage(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingPercentage:"), value)
}
func (p PLSubmissionConfig) TaskingPopulation() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingPopulation"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetTaskingPopulation(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingPopulation:"), objc.String(value))
}
func (p PLSubmissionConfig) TaskingTableGroups() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingTableGroups"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetTaskingTableGroups(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingTableGroups:"), value)
}
func (p PLSubmissionConfig) TaskingTrials() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingTrials"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetTaskingTrials(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingTrials:"), value)
}
func (p PLSubmissionConfig) TaskingTrialsPercentage() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingTrialsPercentage"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetTaskingTrialsPercentage(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingTrialsPercentage:"), value)
}
func (p PLSubmissionConfig) TaskingType() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingType"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetTaskingType(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingType:"), objc.String(value))
}
func (p PLSubmissionConfig) TrimmingQueries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("trimmingQueries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetTrimmingQueries(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTrimmingQueries:"), value)
}
