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
//   - [PLSubmissionConfig.ContextDictionary]
//   - [PLSubmissionConfig.EmitQueryEvent]
//   - [PLSubmissionConfig.EmitSubmitEvent]
//   - [PLSubmissionConfig.ConditionCheckForEnergy]
//   - [PLSubmissionConfig.ConditionCheckForTaskingType]
//   - [PLSubmissionConfig.ConditionCheckForXcodeUserActions]
//   - [PLSubmissionConfig.EmitTaskingTypeSpecifiedEvent]
//   - [PLSubmissionConfig.GetDateMarker]
//   - [PLSubmissionConfig.GetDateMarkerLegacy]
//   - [PLSubmissionConfig.GetSubmitReasonTypeToCAFieldValue]
//   - [PLSubmissionConfig.GetSubmitReasonTypeToFlushReason]
//   - [PLSubmissionConfig.GetSubmitReasonTypeToReasonLog]
//   - [PLSubmissionConfig.GetSubmitReasonTypeToStorageEventOTAType]
//   - [PLSubmissionConfig.InitializeFilesToBeSubmitted]
//   - [PLSubmissionConfig.IsValidSubmissionFilesMask]
//   - [PLSubmissionConfig.IsValidTaskingBlob]
//   - [PLSubmissionConfig.ReadTaskingDefaults]
//   - [PLSubmissionConfig.ReadTaskingPayloadOverride]
//   - [PLSubmissionConfig.ShouldStartTaskingToday]
//   - [PLSubmissionConfig.ShouldSubmitToday]
//   - [PLSubmissionConfig.SplitBySubmissionType]
//   - [PLSubmissionConfig.SubmissionCategory]
//   - [PLSubmissionConfig.SubmissionMaskToString]
//   - [PLSubmissionConfig.SubmitFileStatsToAnalytics]
//   - [PLSubmissionConfig.InitWithPayload]
//   - [PLSubmissionConfig.InitTagInfoForReasonTypeWithStartDateWithEndDate]
//   - [PLSubmissionConfig.InitWithReasonType]
//   - [PLSubmissionConfig.InitWithReasonTypeDRConfig]
//   - [PLSubmissionConfig.Dice]
//   - [PLSubmissionConfig.SetDice]
//   - [PLSubmissionConfig.TaskingBuild]
//   - [PLSubmissionConfig.SetTaskingBuild]
//   - [PLSubmissionConfig.TaskingPopulation]
//   - [PLSubmissionConfig.SetTaskingPopulation]
//   - [PLSubmissionConfig.TaskingDeviceModels]
//   - [PLSubmissionConfig.SetTaskingDeviceModels]
//   - [PLSubmissionConfig.TaskingPercentage]
//   - [PLSubmissionConfig.SetTaskingPercentage]
//   - [PLSubmissionConfig.IsDRTasking]
//   - [PLSubmissionConfig.SetIsDRTasking]
//   - [PLSubmissionConfig.ConfigUUID]
//   - [PLSubmissionConfig.SetConfigUUID]
//   - [PLSubmissionConfig.ConfigDateReceived]
//   - [PLSubmissionConfig.SetConfigDateReceived]
//   - [PLSubmissionConfig.ConfigDateApplied]
//   - [PLSubmissionConfig.SetConfigDateApplied]
//   - [PLSubmissionConfig.Request]
//   - [PLSubmissionConfig.SetRequest]
//   - [PLSubmissionConfig.Ondemand]
//   - [PLSubmissionConfig.SetOndemand]
//   - [PLSubmissionConfig.CapSize]
//   - [PLSubmissionConfig.SetCapSize]
//   - [PLSubmissionConfig.MssCycleInterval]
//   - [PLSubmissionConfig.SetMssCycleInterval]
//   - [PLSubmissionConfig.PlTaskingTables]
//   - [PLSubmissionConfig.SetPlTaskingTables]
//   - [PLSubmissionConfig.PpsTaskingTables]
//   - [PLSubmissionConfig.SetPpsTaskingTables]
//   - [PLSubmissionConfig.HashEntries]
//   - [PLSubmissionConfig.SetHashEntries]
//   - [PLSubmissionConfig.RemoveEntries]
//   - [PLSubmissionConfig.SetRemoveEntries]
//   - [PLSubmissionConfig.TrimmingQueries]
//   - [PLSubmissionConfig.SetTrimmingQueries]
//   - [PLSubmissionConfig.TaskingType]
//   - [PLSubmissionConfig.SetTaskingType]
//   - [PLSubmissionConfig.DefaultTaskingTypeParameters]
//   - [PLSubmissionConfig.SetDefaultTaskingTypeParameters]
//   - [PLSubmissionConfig.PerModelTaskingTypeParameters]
//   - [PLSubmissionConfig.SetPerModelTaskingTypeParameters]
//   - [PLSubmissionConfig.TaskingFiles]
//   - [PLSubmissionConfig.SetTaskingFiles]
//   - [PLSubmissionConfig.HasFileToSubmit]
//   - [PLSubmissionConfig.SubmitPLL]
//   - [PLSubmissionConfig.SubmitPLLUpgrade]
//   - [PLSubmissionConfig.SubmitMSS]
//   - [PLSubmissionConfig.SubmitSP]
//   - [PLSubmissionConfig.SubmitBDC]
//   - [PLSubmissionConfig.SubmitCE]
//   - [PLSubmissionConfig.SubmitXC]
//   - [PLSubmissionConfig.SubmitBG]
//   - [PLSubmissionConfig.SubmittedFilesMask]
//   - [PLSubmissionConfig.EnableDPUpload]
//   - [PLSubmissionConfig.SetEnableDPUpload]
//   - [PLSubmissionConfig.SignpostDisable]
//   - [PLSubmissionConfig.SetSignpostDisable]
//   - [PLSubmissionConfig.SignpostAllowlist]
//   - [PLSubmissionConfig.SetSignpostAllowlist]
//   - [PLSubmissionConfig.StartDate]
//   - [PLSubmissionConfig.SetStartDate]
//   - [PLSubmissionConfig.EndDate]
//   - [PLSubmissionConfig.SetEndDate]
//   - [PLSubmissionConfig.LastBatteryTimestampSystem]
//   - [PLSubmissionConfig.SetLastBatteryTimestampSystem]
//   - [PLSubmissionConfig.CacheSize]
//   - [PLSubmissionConfig.SetCacheSize]
//   - [PLSubmissionConfig.SubmitReasonType]
//   - [PLSubmissionConfig.SetSubmitReasonType]
//   - [PLSubmissionConfig.TagUUID]
//   - [PLSubmissionConfig.SetTagUUID]
//   - [PLSubmissionConfig.Seed]
//   - [PLSubmissionConfig.SetSeed]
//   - [PLSubmissionConfig.Internal]
//   - [PLSubmissionConfig.SetInternal]
//   - [PLSubmissionConfig.Builds]
//   - [PLSubmissionConfig.SetBuilds]
//   - [PLSubmissionConfig.DeviceModel]
//   - [PLSubmissionConfig.SetDeviceModel]
//   - [PLSubmissionConfig.FilePath]
//   - [PLSubmissionConfig.SetFilePath]
//   - [PLSubmissionConfig.CkTagConfig]
//   - [PLSubmissionConfig.SetCkTagConfig]
//   - [PLSubmissionConfig.BlobFailureReason]
//   - [PLSubmissionConfig.SetBlobFailureReason]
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
//   - [IPLSubmissionConfig.ContextDictionary]
//   - [IPLSubmissionConfig.EmitQueryEvent]
//   - [IPLSubmissionConfig.EmitSubmitEvent]
//   - [IPLSubmissionConfig.ConditionCheckForEnergy]
//   - [IPLSubmissionConfig.ConditionCheckForTaskingType]
//   - [IPLSubmissionConfig.ConditionCheckForXcodeUserActions]
//   - [IPLSubmissionConfig.EmitTaskingTypeSpecifiedEvent]
//   - [IPLSubmissionConfig.GetDateMarker]
//   - [IPLSubmissionConfig.GetDateMarkerLegacy]
//   - [IPLSubmissionConfig.GetSubmitReasonTypeToCAFieldValue]
//   - [IPLSubmissionConfig.GetSubmitReasonTypeToFlushReason]
//   - [IPLSubmissionConfig.GetSubmitReasonTypeToReasonLog]
//   - [IPLSubmissionConfig.GetSubmitReasonTypeToStorageEventOTAType]
//   - [IPLSubmissionConfig.InitializeFilesToBeSubmitted]
//   - [IPLSubmissionConfig.IsValidSubmissionFilesMask]
//   - [IPLSubmissionConfig.IsValidTaskingBlob]
//   - [IPLSubmissionConfig.ReadTaskingDefaults]
//   - [IPLSubmissionConfig.ReadTaskingPayloadOverride]
//   - [IPLSubmissionConfig.ShouldStartTaskingToday]
//   - [IPLSubmissionConfig.ShouldSubmitToday]
//   - [IPLSubmissionConfig.SplitBySubmissionType]
//   - [IPLSubmissionConfig.SubmissionCategory]
//   - [IPLSubmissionConfig.SubmissionMaskToString]
//   - [IPLSubmissionConfig.SubmitFileStatsToAnalytics]
//   - [IPLSubmissionConfig.InitWithPayload]
//   - [IPLSubmissionConfig.InitTagInfoForReasonTypeWithStartDateWithEndDate]
//   - [IPLSubmissionConfig.InitWithReasonType]
//   - [IPLSubmissionConfig.InitWithReasonTypeDRConfig]
//   - [IPLSubmissionConfig.Dice]
//   - [IPLSubmissionConfig.SetDice]
//   - [IPLSubmissionConfig.TaskingBuild]
//   - [IPLSubmissionConfig.SetTaskingBuild]
//   - [IPLSubmissionConfig.TaskingPopulation]
//   - [IPLSubmissionConfig.SetTaskingPopulation]
//   - [IPLSubmissionConfig.TaskingDeviceModels]
//   - [IPLSubmissionConfig.SetTaskingDeviceModels]
//   - [IPLSubmissionConfig.TaskingPercentage]
//   - [IPLSubmissionConfig.SetTaskingPercentage]
//   - [IPLSubmissionConfig.IsDRTasking]
//   - [IPLSubmissionConfig.SetIsDRTasking]
//   - [IPLSubmissionConfig.ConfigUUID]
//   - [IPLSubmissionConfig.SetConfigUUID]
//   - [IPLSubmissionConfig.ConfigDateReceived]
//   - [IPLSubmissionConfig.SetConfigDateReceived]
//   - [IPLSubmissionConfig.ConfigDateApplied]
//   - [IPLSubmissionConfig.SetConfigDateApplied]
//   - [IPLSubmissionConfig.Request]
//   - [IPLSubmissionConfig.SetRequest]
//   - [IPLSubmissionConfig.Ondemand]
//   - [IPLSubmissionConfig.SetOndemand]
//   - [IPLSubmissionConfig.CapSize]
//   - [IPLSubmissionConfig.SetCapSize]
//   - [IPLSubmissionConfig.MssCycleInterval]
//   - [IPLSubmissionConfig.SetMssCycleInterval]
//   - [IPLSubmissionConfig.PlTaskingTables]
//   - [IPLSubmissionConfig.SetPlTaskingTables]
//   - [IPLSubmissionConfig.PpsTaskingTables]
//   - [IPLSubmissionConfig.SetPpsTaskingTables]
//   - [IPLSubmissionConfig.HashEntries]
//   - [IPLSubmissionConfig.SetHashEntries]
//   - [IPLSubmissionConfig.RemoveEntries]
//   - [IPLSubmissionConfig.SetRemoveEntries]
//   - [IPLSubmissionConfig.TrimmingQueries]
//   - [IPLSubmissionConfig.SetTrimmingQueries]
//   - [IPLSubmissionConfig.TaskingType]
//   - [IPLSubmissionConfig.SetTaskingType]
//   - [IPLSubmissionConfig.DefaultTaskingTypeParameters]
//   - [IPLSubmissionConfig.SetDefaultTaskingTypeParameters]
//   - [IPLSubmissionConfig.PerModelTaskingTypeParameters]
//   - [IPLSubmissionConfig.SetPerModelTaskingTypeParameters]
//   - [IPLSubmissionConfig.TaskingFiles]
//   - [IPLSubmissionConfig.SetTaskingFiles]
//   - [IPLSubmissionConfig.HasFileToSubmit]
//   - [IPLSubmissionConfig.SubmitPLL]
//   - [IPLSubmissionConfig.SubmitPLLUpgrade]
//   - [IPLSubmissionConfig.SubmitMSS]
//   - [IPLSubmissionConfig.SubmitSP]
//   - [IPLSubmissionConfig.SubmitBDC]
//   - [IPLSubmissionConfig.SubmitCE]
//   - [IPLSubmissionConfig.SubmitXC]
//   - [IPLSubmissionConfig.SubmitBG]
//   - [IPLSubmissionConfig.SubmittedFilesMask]
//   - [IPLSubmissionConfig.EnableDPUpload]
//   - [IPLSubmissionConfig.SetEnableDPUpload]
//   - [IPLSubmissionConfig.SignpostDisable]
//   - [IPLSubmissionConfig.SetSignpostDisable]
//   - [IPLSubmissionConfig.SignpostAllowlist]
//   - [IPLSubmissionConfig.SetSignpostAllowlist]
//   - [IPLSubmissionConfig.StartDate]
//   - [IPLSubmissionConfig.SetStartDate]
//   - [IPLSubmissionConfig.EndDate]
//   - [IPLSubmissionConfig.SetEndDate]
//   - [IPLSubmissionConfig.LastBatteryTimestampSystem]
//   - [IPLSubmissionConfig.SetLastBatteryTimestampSystem]
//   - [IPLSubmissionConfig.CacheSize]
//   - [IPLSubmissionConfig.SetCacheSize]
//   - [IPLSubmissionConfig.SubmitReasonType]
//   - [IPLSubmissionConfig.SetSubmitReasonType]
//   - [IPLSubmissionConfig.TagUUID]
//   - [IPLSubmissionConfig.SetTagUUID]
//   - [IPLSubmissionConfig.Seed]
//   - [IPLSubmissionConfig.SetSeed]
//   - [IPLSubmissionConfig.Internal]
//   - [IPLSubmissionConfig.SetInternal]
//   - [IPLSubmissionConfig.Builds]
//   - [IPLSubmissionConfig.SetBuilds]
//   - [IPLSubmissionConfig.DeviceModel]
//   - [IPLSubmissionConfig.SetDeviceModel]
//   - [IPLSubmissionConfig.FilePath]
//   - [IPLSubmissionConfig.SetFilePath]
//   - [IPLSubmissionConfig.CkTagConfig]
//   - [IPLSubmissionConfig.SetCkTagConfig]
//   - [IPLSubmissionConfig.BlobFailureReason]
//   - [IPLSubmissionConfig.SetBlobFailureReason]
type IPLSubmissionConfig interface {
	objectivec.IObject

	// Topic: Methods

	ContextDictionary() objectivec.IObject
	EmitQueryEvent(event bool)
	EmitSubmitEvent()
	ConditionCheckForEnergy() bool
	ConditionCheckForTaskingType(type_ objectivec.IObject) bool
	ConditionCheckForXcodeUserActions() bool
	EmitTaskingTypeSpecifiedEvent()
	GetDateMarker() objectivec.IObject
	GetDateMarkerLegacy() objectivec.IObject
	GetSubmitReasonTypeToCAFieldValue() objectivec.IObject
	GetSubmitReasonTypeToFlushReason() objectivec.IObject
	GetSubmitReasonTypeToReasonLog() objectivec.IObject
	GetSubmitReasonTypeToStorageEventOTAType() objectivec.IObject
	InitializeFilesToBeSubmitted() PLSubmissionConfig
	IsValidSubmissionFilesMask() bool
	IsValidTaskingBlob() bool
	ReadTaskingDefaults()
	ReadTaskingPayloadOverride(override objectivec.IObject)
	ShouldStartTaskingToday() bool
	ShouldSubmitToday() bool
	SplitBySubmissionType() objectivec.IObject
	SubmissionCategory() objectivec.IObject
	SubmissionMaskToString() objectivec.IObject
	SubmitFileStatsToAnalytics()
	InitWithPayload(payload objectivec.IObject) PLSubmissionConfig
	InitTagInfoForReasonTypeWithStartDateWithEndDate(type_ int16, date objectivec.IObject, date2 objectivec.IObject) PLSubmissionConfig
	InitWithReasonType(type_ int16) PLSubmissionConfig
	InitWithReasonTypeDRConfig(type_ int16, drconfig objectivec.IObject) PLSubmissionConfig
	Dice() float64
	SetDice(value float64)
	TaskingBuild() string
	SetTaskingBuild(value string)
	TaskingPopulation() string
	SetTaskingPopulation(value string)
	TaskingDeviceModels() string
	SetTaskingDeviceModels(value string)
	TaskingPercentage() foundation.INSDictionary
	SetTaskingPercentage(value foundation.INSDictionary)
	IsDRTasking() bool
	SetIsDRTasking(value bool)
	ConfigUUID() foundation.NSUUID
	SetConfigUUID(value foundation.NSUUID)
	ConfigDateReceived() foundation.NSDate
	SetConfigDateReceived(value foundation.NSDate)
	ConfigDateApplied() foundation.NSDate
	SetConfigDateApplied(value foundation.NSDate)
	Request() string
	SetRequest(value string)
	Ondemand() string
	SetOndemand(value string)
	CapSize() foundation.NSNumber
	SetCapSize(value foundation.NSNumber)
	MssCycleInterval() foundation.NSNumber
	SetMssCycleInterval(value foundation.NSNumber)
	PlTaskingTables() foundation.INSDictionary
	SetPlTaskingTables(value foundation.INSDictionary)
	PpsTaskingTables() foundation.INSDictionary
	SetPpsTaskingTables(value foundation.INSDictionary)
	HashEntries() foundation.INSDictionary
	SetHashEntries(value foundation.INSDictionary)
	RemoveEntries() foundation.INSArray
	SetRemoveEntries(value foundation.INSArray)
	TrimmingQueries() foundation.INSArray
	SetTrimmingQueries(value foundation.INSArray)
	TaskingType() string
	SetTaskingType(value string)
	DefaultTaskingTypeParameters() foundation.INSDictionary
	SetDefaultTaskingTypeParameters(value foundation.INSDictionary)
	PerModelTaskingTypeParameters() foundation.INSDictionary
	SetPerModelTaskingTypeParameters(value foundation.INSDictionary)
	TaskingFiles() foundation.INSArray
	SetTaskingFiles(value foundation.INSArray)
	HasFileToSubmit() bool
	SubmitPLL() bool
	SubmitPLLUpgrade() bool
	SubmitMSS() bool
	SubmitSP() bool
	SubmitBDC() bool
	SubmitCE() bool
	SubmitXC() bool
	SubmitBG() bool
	SubmittedFilesMask() uint64
	EnableDPUpload() bool
	SetEnableDPUpload(value bool)
	SignpostDisable() bool
	SetSignpostDisable(value bool)
	SignpostAllowlist() foundation.INSDictionary
	SetSignpostAllowlist(value foundation.INSDictionary)
	StartDate() foundation.NSDate
	SetStartDate(value foundation.NSDate)
	EndDate() foundation.NSDate
	SetEndDate(value foundation.NSDate)
	LastBatteryTimestampSystem() foundation.NSDate
	SetLastBatteryTimestampSystem(value foundation.NSDate)
	CacheSize() foundation.NSNumber
	SetCacheSize(value foundation.NSNumber)
	SubmitReasonType() int16
	SetSubmitReasonType(value int16)
	TagUUID() string
	SetTagUUID(value string)
	Seed() bool
	SetSeed(value bool)
	Internal() bool
	SetInternal(value bool)
	Builds() foundation.INSArray
	SetBuilds(value foundation.INSArray)
	DeviceModel() string
	SetDeviceModel(value string)
	FilePath() string
	SetFilePath(value string)
	CkTagConfig() foundation.INSDictionary
	SetCkTagConfig(value foundation.INSDictionary)
	BlobFailureReason() string
	SetBlobFailureReason(value string)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPayload:"), payload)
	return PLSubmissionConfigFromID(rv)
}

func NewPLSubmissionConfigWithReasonType(type_ int16) PLSubmissionConfig {
	instance := getPLSubmissionConfigClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithReasonType:"), type_)
	return PLSubmissionConfigFromID(rv)
}

func NewPLSubmissionConfigWithReasonTypeDRConfig(type_ int16, drconfig objectivec.IObject) PLSubmissionConfig {
	instance := getPLSubmissionConfigClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithReasonType:DRConfig:"), type_, drconfig)
	return PLSubmissionConfigFromID(rv)
}

func (p PLSubmissionConfig) ContextDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("contextDictionary"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionConfig) EmitQueryEvent(event bool) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("emitQueryEvent:"), event)
}
func (p PLSubmissionConfig) EmitSubmitEvent() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("emitSubmitEvent"))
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
func (p PLSubmissionConfig) EmitTaskingTypeSpecifiedEvent() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("emitTaskingTypeSpecifiedEvent"))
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
func (p PLSubmissionConfig) InitializeFilesToBeSubmitted() PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](p.ID, objc.Sel("initializeFilesToBeSubmitted"))
	return rv
}
func (p PLSubmissionConfig) IsValidSubmissionFilesMask() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isValidSubmissionFilesMask"))
	return rv
}
func (p PLSubmissionConfig) IsValidTaskingBlob() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isValidTaskingBlob"))
	return rv
}
func (p PLSubmissionConfig) ReadTaskingDefaults() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("readTaskingDefaults"))
}
func (p PLSubmissionConfig) ReadTaskingPayloadOverride(override objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("readTaskingPayloadOverride:"), override)
}
func (p PLSubmissionConfig) ShouldStartTaskingToday() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("shouldStartTaskingToday"))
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
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submitFileStatsToAnalytics"))
}
func (p PLSubmissionConfig) InitWithPayload(payload objectivec.IObject) PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](p.ID, objc.Sel("initWithPayload:"), payload)
	return rv
}
func (p PLSubmissionConfig) InitTagInfoForReasonTypeWithStartDateWithEndDate(type_ int16, date objectivec.IObject, date2 objectivec.IObject) PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](p.ID, objc.Sel("initTagInfoForReasonType:withStartDate:withEndDate:"), type_, date, date2)
	return rv
}
func (p PLSubmissionConfig) InitWithReasonType(type_ int16) PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](p.ID, objc.Sel("initWithReasonType:"), type_)
	return rv
}
func (p PLSubmissionConfig) InitWithReasonTypeDRConfig(type_ int16, drconfig objectivec.IObject) PLSubmissionConfig {
	rv := objc.SendIfResponds[PLSubmissionConfig](p.ID, objc.Sel("initWithReasonType:DRConfig:"), type_, drconfig)
	return rv
}

func (_PLSubmissionConfigClass PLSubmissionConfigClass) InternalSubmissionBehavior() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLSubmissionConfigClass.class), objc.Sel("internalSubmissionBehavior"))
	return rv
}
func (_PLSubmissionConfigClass PLSubmissionConfigClass) ClearTaskingDefaults() {
	objc.SendIfResponds[objc.ID](objc.ID(_PLSubmissionConfigClass.class), objc.Sel("clearTaskingDefaults"))
}
func (_PLSubmissionConfigClass PLSubmissionConfigClass) GetDateMarkerFromSystemDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSubmissionConfigClass.class), objc.Sel("getDateMarkerFromSystemDate:"), date)
	return objectivec.Object{ID: rv}
}
func (_PLSubmissionConfigClass PLSubmissionConfigClass) SubmitTaskingDefaultsCheckStateToCA(ca objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLSubmissionConfigClass.class), objc.Sel("submitTaskingDefaultsCheckStateToCA:"), ca)
}

func (p PLSubmissionConfig) Dice() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("dice"))
	return rv
}
func (p PLSubmissionConfig) SetDice(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDice:"), value)
}
func (p PLSubmissionConfig) TaskingBuild() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingBuild"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetTaskingBuild(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingBuild:"), objc.String(value))
}
func (p PLSubmissionConfig) TaskingPopulation() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingPopulation"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetTaskingPopulation(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingPopulation:"), objc.String(value))
}
func (p PLSubmissionConfig) TaskingDeviceModels() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingDeviceModels"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetTaskingDeviceModels(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingDeviceModels:"), objc.String(value))
}
func (p PLSubmissionConfig) TaskingPercentage() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingPercentage"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetTaskingPercentage(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingPercentage:"), value)
}
func (p PLSubmissionConfig) IsDRTasking() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isDRTasking"))
	return rv
}
func (p PLSubmissionConfig) SetIsDRTasking(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsDRTasking:"), value)
}
func (p PLSubmissionConfig) ConfigUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetConfigUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConfigUUID:"), value)
}
func (p PLSubmissionConfig) ConfigDateReceived() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configDateReceived"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetConfigDateReceived(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConfigDateReceived:"), value)
}
func (p PLSubmissionConfig) ConfigDateApplied() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configDateApplied"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetConfigDateApplied(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConfigDateApplied:"), value)
}
func (p PLSubmissionConfig) Request() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("request"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetRequest(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRequest:"), objc.String(value))
}
func (p PLSubmissionConfig) Ondemand() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("ondemand"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetOndemand(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOndemand:"), objc.String(value))
}
func (p PLSubmissionConfig) CapSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("capSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetCapSize(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCapSize:"), value)
}
func (p PLSubmissionConfig) MssCycleInterval() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("mssCycleInterval"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetMssCycleInterval(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMssCycleInterval:"), value)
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
func (p PLSubmissionConfig) HashEntries() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("hashEntries"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetHashEntries(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHashEntries:"), value)
}
func (p PLSubmissionConfig) RemoveEntries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeEntries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetRemoveEntries(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRemoveEntries:"), value)
}
func (p PLSubmissionConfig) TrimmingQueries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("trimmingQueries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetTrimmingQueries(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTrimmingQueries:"), value)
}
func (p PLSubmissionConfig) TaskingType() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingType"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetTaskingType(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingType:"), objc.String(value))
}
func (p PLSubmissionConfig) DefaultTaskingTypeParameters() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("defaultTaskingTypeParameters"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetDefaultTaskingTypeParameters(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDefaultTaskingTypeParameters:"), value)
}
func (p PLSubmissionConfig) PerModelTaskingTypeParameters() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("perModelTaskingTypeParameters"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetPerModelTaskingTypeParameters(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPerModelTaskingTypeParameters:"), value)
}
func (p PLSubmissionConfig) TaskingFiles() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingFiles"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetTaskingFiles(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingFiles:"), value)
}
func (p PLSubmissionConfig) HasFileToSubmit() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasFileToSubmit"))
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
func (p PLSubmissionConfig) SubmitMSS() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitMSS"))
	return rv
}
func (p PLSubmissionConfig) SubmitSP() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitSP"))
	return rv
}
func (p PLSubmissionConfig) SubmitBDC() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitBDC"))
	return rv
}
func (p PLSubmissionConfig) SubmitCE() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitCE"))
	return rv
}
func (p PLSubmissionConfig) SubmitXC() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitXC"))
	return rv
}
func (p PLSubmissionConfig) SubmitBG() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("submitBG"))
	return rv
}
func (p PLSubmissionConfig) SubmittedFilesMask() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("submittedFilesMask"))
	return rv
}
func (p PLSubmissionConfig) EnableDPUpload() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("enableDPUpload"))
	return rv
}
func (p PLSubmissionConfig) SetEnableDPUpload(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEnableDPUpload:"), value)
}
func (p PLSubmissionConfig) SignpostDisable() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("signpostDisable"))
	return rv
}
func (p PLSubmissionConfig) SetSignpostDisable(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSignpostDisable:"), value)
}
func (p PLSubmissionConfig) SignpostAllowlist() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("signpostAllowlist"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetSignpostAllowlist(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSignpostAllowlist:"), value)
}
func (p PLSubmissionConfig) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetStartDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStartDate:"), value)
}
func (p PLSubmissionConfig) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetEndDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEndDate:"), value)
}
func (p PLSubmissionConfig) LastBatteryTimestampSystem() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastBatteryTimestampSystem"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetLastBatteryTimestampSystem(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastBatteryTimestampSystem:"), value)
}
func (p PLSubmissionConfig) CacheSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cacheSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetCacheSize(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCacheSize:"), value)
}
func (p PLSubmissionConfig) SubmitReasonType() int16 {
	rv := objc.SendIfResponds[int16](p.ID, objc.Sel("submitReasonType"))
	return rv
}
func (p PLSubmissionConfig) SetSubmitReasonType(value int16) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSubmitReasonType:"), value)
}
func (p PLSubmissionConfig) TagUUID() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tagUUID"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetTagUUID(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTagUUID:"), objc.String(value))
}
func (p PLSubmissionConfig) Seed() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("seed"))
	return rv
}
func (p PLSubmissionConfig) SetSeed(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSeed:"), value)
}
func (p PLSubmissionConfig) Internal() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("internal"))
	return rv
}
func (p PLSubmissionConfig) SetInternal(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInternal:"), value)
}
func (p PLSubmissionConfig) Builds() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("builds"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetBuilds(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBuilds:"), value)
}
func (p PLSubmissionConfig) DeviceModel() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deviceModel"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetDeviceModel(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDeviceModel:"), objc.String(value))
}
func (p PLSubmissionConfig) FilePath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filePath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetFilePath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilePath:"), objc.String(value))
}
func (p PLSubmissionConfig) CkTagConfig() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("ckTagConfig"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionConfig) SetCkTagConfig(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCkTagConfig:"), value)
}
func (p PLSubmissionConfig) BlobFailureReason() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("blobFailureReason"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionConfig) SetBlobFailureReason(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBlobFailureReason:"), objc.String(value))
}
