// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissions] class.
var (
	_PLSubmissionsClass     PLSubmissionsClass
	_PLSubmissionsClassOnce sync.Once
)

func getPLSubmissionsClass() PLSubmissionsClass {
	_PLSubmissionsClassOnce.Do(func() {
		_PLSubmissionsClass = PLSubmissionsClass{class: objc.GetClass("PLSubmissions")}
	})
	return _PLSubmissionsClass
}

// GetPLSubmissionsClass returns the class object for PLSubmissions.
func GetPLSubmissionsClass() PLSubmissionsClass {
	return getPLSubmissionsClass()
}

type PLSubmissionsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionsClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionsClass) Alloc() PLSubmissions {
	rv := objc.SendIfResponds[PLSubmissions](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissions.AttemptToUnregisterUploadSchedulingActivity]
//   - [PLSubmissions.CapValue]
//   - [PLSubmissions.SetCapValue]
//   - [PLSubmissions.CheckTaskingCompletionStatus]
//   - [PLSubmissions.CleanupTemporarySubmissionFilesForTag]
//   - [PLSubmissions.ClearTaskingDRConfig]
//   - [PLSubmissions.ConfigFromMonitor]
//   - [PLSubmissions.Connection]
//   - [PLSubmissions.SetConnection]
//   - [PLSubmissions.CreateWatchdogForSubmissionActivity]
//   - [PLSubmissions.DeferXPCActivity]
//   - [PLSubmissions.DisableHangtracer]
//   - [PLSubmissions.EmitBlobDetectedEvent]
//   - [PLSubmissions.EmitBlobVerifiedEvent]
//   - [PLSubmissions.EmitCollisionEvent]
//   - [PLSubmissions.EnableHangtracer]
//   - [PLSubmissions.EnqueueFileForUpload]
//   - [PLSubmissions.EnqueueSubmissionRecord]
//   - [PLSubmissions.FileCleanupWithRecord]
//   - [PLSubmissions.FilterQuery]
//   - [PLSubmissions.SetFilterQuery]
//   - [PLSubmissions.FinishXPCActivity]
//   - [PLSubmissions.FullModeSubmissionBehavior]
//   - [PLSubmissions.GenerateMSSSubmissionWithPayload]
//   - [PLSubmissions.GenerateOTASubmissionAndSendTaskingEndSubmission]
//   - [PLSubmissions.GeneratePLLSubmissionWithPayload]
//   - [PLSubmissions.GetCurrentDRConfig]
//   - [PLSubmissions.GetLastBatteryTimestampSystem]
//   - [PLSubmissions.HandleDRConfigUpdateError]
//   - [PLSubmissions.HandleXPCActivityCallback]
//   - [PLSubmissions.InternalSubmissionBehavior]
//   - [PLSubmissions.LastXPCActivityTimestamp]
//   - [PLSubmissions.SetLastXPCActivityTimestamp]
//   - [PLSubmissions.LogOTAStatus]
//   - [PLSubmissions.LogSubmissionStateToAnalytics]
//   - [PLSubmissions.LogTaskingStatusWithAction]
//   - [PLSubmissions.LogTaskingStatusWithActionWithTables]
//   - [PLSubmissions.LogTaskingTablesTurnedOn]
//   - [PLSubmissions.OnDemandTasking]
//   - [PLSubmissions.SetOnDemandTasking]
//   - [PLSubmissions.PerformSubmission]
//   - [PLSubmissions.PersistSubmissionInfo]
//   - [PLSubmissions.PrepareAndEnqueueSubmissionFilesWithConfig]
//   - [PLSubmissions.RegisterUploadSchedulingActivity]
//   - [PLSubmissions.RejectTaskingDRConfig]
//   - [PLSubmissions.RemoveFileAtPath]
//   - [PLSubmissions.RemoveFileAtURL]
//   - [PLSubmissions.Request]
//   - [PLSubmissions.SetRequest]
//   - [PLSubmissions.SendSubmissionIssueSignature]
//   - [PLSubmissions.SetupDRTasking]
//   - [PLSubmissions.ShouldNotifyTaskingReceivedAndCompletedForConfig]
//   - [PLSubmissions.StopDRTasking]
//   - [PLSubmissions.StopWatchdogForSubmissionActivity]
//   - [PLSubmissions.StorageOperator]
//   - [PLSubmissions.SetStorageOperator]
//   - [PLSubmissions.SubmissionQueue]
//   - [PLSubmissions.SetSubmissionQueue]
//   - [PLSubmissions.SubmitReasonForToday]
//   - [PLSubmissions.SubmitRecordWithActivity]
//   - [PLSubmissions.SubmitRecordToDiagnosticPipelineWithConfig]
//   - [PLSubmissions.SubmitWithTaskingConfig]
//   - [PLSubmissions.TaskingBlobDRExists]
//   - [PLSubmissions.TaskingBlobExists]
//   - [PLSubmissions.TaskingBlobHasTrialsConfiguration]
//   - [PLSubmissions.TaskingBlobLegacyExists]
//   - [PLSubmissions.TaskingCleanup]
//   - [PLSubmissions.TaskingModeSafeguard]
//   - [PLSubmissions.TaskingModeSetup]
//   - [PLSubmissions.TaskingMonitor]
//   - [PLSubmissions.SetTaskingMonitor]
//   - [PLSubmissions.TaskingStarted]
//   - [PLSubmissions.TaskingTypeSpecified]
//   - [PLSubmissions.WorkQueue]
//   - [PLSubmissions.XpcActivityDelay]
//   - [PLSubmissions.SetXpcActivityDelay]
//   - [PLSubmissions.XpcActivityStarted]
//   - [PLSubmissions.SetXpcActivityStarted]
//   - [PLSubmissions.InitSubmissionQueue]
type PLSubmissions struct {
	objectivec.Object
}

// PLSubmissionsFromID constructs a [PLSubmissions] from an objc.ID.
func PLSubmissionsFromID(id objc.ID) PLSubmissions {
	return PLSubmissions{objectivec.Object{ID: id}}
}

// Ensure PLSubmissions implements IPLSubmissions.
var _ IPLSubmissions = PLSubmissions{}

// An interface definition for the [PLSubmissions] class.
//
// # Methods
//
//   - [IPLSubmissions.AttemptToUnregisterUploadSchedulingActivity]
//   - [IPLSubmissions.CapValue]
//   - [IPLSubmissions.SetCapValue]
//   - [IPLSubmissions.CheckTaskingCompletionStatus]
//   - [IPLSubmissions.CleanupTemporarySubmissionFilesForTag]
//   - [IPLSubmissions.ClearTaskingDRConfig]
//   - [IPLSubmissions.ConfigFromMonitor]
//   - [IPLSubmissions.Connection]
//   - [IPLSubmissions.SetConnection]
//   - [IPLSubmissions.CreateWatchdogForSubmissionActivity]
//   - [IPLSubmissions.DeferXPCActivity]
//   - [IPLSubmissions.DisableHangtracer]
//   - [IPLSubmissions.EmitBlobDetectedEvent]
//   - [IPLSubmissions.EmitBlobVerifiedEvent]
//   - [IPLSubmissions.EmitCollisionEvent]
//   - [IPLSubmissions.EnableHangtracer]
//   - [IPLSubmissions.EnqueueFileForUpload]
//   - [IPLSubmissions.EnqueueSubmissionRecord]
//   - [IPLSubmissions.FileCleanupWithRecord]
//   - [IPLSubmissions.FilterQuery]
//   - [IPLSubmissions.SetFilterQuery]
//   - [IPLSubmissions.FinishXPCActivity]
//   - [IPLSubmissions.FullModeSubmissionBehavior]
//   - [IPLSubmissions.GenerateMSSSubmissionWithPayload]
//   - [IPLSubmissions.GenerateOTASubmissionAndSendTaskingEndSubmission]
//   - [IPLSubmissions.GeneratePLLSubmissionWithPayload]
//   - [IPLSubmissions.GetCurrentDRConfig]
//   - [IPLSubmissions.GetLastBatteryTimestampSystem]
//   - [IPLSubmissions.HandleDRConfigUpdateError]
//   - [IPLSubmissions.HandleXPCActivityCallback]
//   - [IPLSubmissions.InternalSubmissionBehavior]
//   - [IPLSubmissions.LastXPCActivityTimestamp]
//   - [IPLSubmissions.SetLastXPCActivityTimestamp]
//   - [IPLSubmissions.LogOTAStatus]
//   - [IPLSubmissions.LogSubmissionStateToAnalytics]
//   - [IPLSubmissions.LogTaskingStatusWithAction]
//   - [IPLSubmissions.LogTaskingStatusWithActionWithTables]
//   - [IPLSubmissions.LogTaskingTablesTurnedOn]
//   - [IPLSubmissions.OnDemandTasking]
//   - [IPLSubmissions.SetOnDemandTasking]
//   - [IPLSubmissions.PerformSubmission]
//   - [IPLSubmissions.PersistSubmissionInfo]
//   - [IPLSubmissions.PrepareAndEnqueueSubmissionFilesWithConfig]
//   - [IPLSubmissions.RegisterUploadSchedulingActivity]
//   - [IPLSubmissions.RejectTaskingDRConfig]
//   - [IPLSubmissions.RemoveFileAtPath]
//   - [IPLSubmissions.RemoveFileAtURL]
//   - [IPLSubmissions.Request]
//   - [IPLSubmissions.SetRequest]
//   - [IPLSubmissions.SendSubmissionIssueSignature]
//   - [IPLSubmissions.SetupDRTasking]
//   - [IPLSubmissions.ShouldNotifyTaskingReceivedAndCompletedForConfig]
//   - [IPLSubmissions.StopDRTasking]
//   - [IPLSubmissions.StopWatchdogForSubmissionActivity]
//   - [IPLSubmissions.StorageOperator]
//   - [IPLSubmissions.SetStorageOperator]
//   - [IPLSubmissions.SubmissionQueue]
//   - [IPLSubmissions.SetSubmissionQueue]
//   - [IPLSubmissions.SubmitReasonForToday]
//   - [IPLSubmissions.SubmitRecordWithActivity]
//   - [IPLSubmissions.SubmitRecordToDiagnosticPipelineWithConfig]
//   - [IPLSubmissions.SubmitWithTaskingConfig]
//   - [IPLSubmissions.TaskingBlobDRExists]
//   - [IPLSubmissions.TaskingBlobExists]
//   - [IPLSubmissions.TaskingBlobHasTrialsConfiguration]
//   - [IPLSubmissions.TaskingBlobLegacyExists]
//   - [IPLSubmissions.TaskingCleanup]
//   - [IPLSubmissions.TaskingModeSafeguard]
//   - [IPLSubmissions.TaskingModeSetup]
//   - [IPLSubmissions.TaskingMonitor]
//   - [IPLSubmissions.SetTaskingMonitor]
//   - [IPLSubmissions.TaskingStarted]
//   - [IPLSubmissions.TaskingTypeSpecified]
//   - [IPLSubmissions.WorkQueue]
//   - [IPLSubmissions.XpcActivityDelay]
//   - [IPLSubmissions.SetXpcActivityDelay]
//   - [IPLSubmissions.XpcActivityStarted]
//   - [IPLSubmissions.SetXpcActivityStarted]
//   - [IPLSubmissions.InitSubmissionQueue]
type IPLSubmissions interface {
	objectivec.IObject

	// Topic: Methods

	AttemptToUnregisterUploadSchedulingActivity()
	CapValue() foundation.NSNumber
	SetCapValue(value foundation.NSNumber)
	CheckTaskingCompletionStatus() int32
	CleanupTemporarySubmissionFilesForTag(tag objectivec.IObject)
	ClearTaskingDRConfig()
	ConfigFromMonitor(monitor objectivec.IObject) objectivec.IObject
	Connection() IPLSQLiteConnection
	SetConnection(value IPLSQLiteConnection)
	CreateWatchdogForSubmissionActivity(activity objectivec.IObject) objectivec.IObject
	DeferXPCActivity(xPCActivity objectivec.IObject)
	DisableHangtracer()
	EmitBlobDetectedEvent(event objectivec.IObject)
	EmitBlobVerifiedEvent(event objectivec.IObject)
	EmitCollisionEvent(event objectivec.IObject)
	EnableHangtracer()
	EnqueueFileForUpload(upload objectivec.IObject) objectivec.IObject
	EnqueueSubmissionRecord(record objectivec.IObject)
	FileCleanupWithRecord(record objectivec.IObject)
	FilterQuery() string
	SetFilterQuery(value string)
	FinishXPCActivity(xPCActivity objectivec.IObject)
	FullModeSubmissionBehavior() bool
	GenerateMSSSubmissionWithPayload(payload objectivec.IObject) objectivec.IObject
	GenerateOTASubmissionAndSendTaskingEndSubmission(submission bool)
	GeneratePLLSubmissionWithPayload(payload objectivec.IObject)
	GetCurrentDRConfig() objectivec.IObject
	GetLastBatteryTimestampSystem() objectivec.IObject
	HandleDRConfigUpdateError(update objectivec.IObject, error_ objectivec.IObject)
	HandleXPCActivityCallback(callback objectivec.IObject)
	InternalSubmissionBehavior() bool
	LastXPCActivityTimestamp() float64
	SetLastXPCActivityTimestamp(value float64)
	LogOTAStatus(oTAStatus objectivec.IObject)
	LogSubmissionStateToAnalytics(analytics objectivec.IObject)
	LogTaskingStatusWithAction(status int32, action int32)
	LogTaskingStatusWithActionWithTables(status int32, action int32, tables objectivec.IObject)
	LogTaskingTablesTurnedOn(on objectivec.IObject)
	OnDemandTasking() string
	SetOnDemandTasking(value string)
	PerformSubmission(submission objectivec.IObject)
	PersistSubmissionInfo(info objectivec.IObject)
	PrepareAndEnqueueSubmissionFilesWithConfig(config objectivec.IObject)
	RegisterUploadSchedulingActivity()
	RejectTaskingDRConfig()
	RemoveFileAtPath(path objectivec.IObject)
	RemoveFileAtURL(url foundation.NSURL)
	Request() string
	SetRequest(value string)
	SendSubmissionIssueSignature(signature objectivec.IObject)
	SetupDRTasking()
	ShouldNotifyTaskingReceivedAndCompletedForConfig(config objectivec.IObject) bool
	StopDRTasking()
	StopWatchdogForSubmissionActivity(activity objectivec.IObject)
	StorageOperator() IPLStorageOperator
	SetStorageOperator(value IPLStorageOperator)
	SubmissionQueue() foundation.INSArray
	SetSubmissionQueue(value foundation.INSArray)
	SubmitReasonForToday() int16
	SubmitRecordWithActivity(record objectivec.IObject, activity objectivec.IObject)
	SubmitRecordToDiagnosticPipelineWithConfig(pipeline objectivec.IObject, config objectivec.IObject)
	SubmitWithTaskingConfig(config objectivec.IObject)
	TaskingBlobDRExists() bool
	TaskingBlobExists() bool
	TaskingBlobHasTrialsConfiguration() bool
	TaskingBlobLegacyExists() bool
	TaskingCleanup()
	TaskingModeSafeguard()
	TaskingModeSetup()
	TaskingMonitor() unsafe.Pointer
	SetTaskingMonitor(value unsafe.Pointer)
	TaskingStarted() bool
	TaskingTypeSpecified() bool
	WorkQueue() objectivec.IObject
	XpcActivityDelay() float64
	SetXpcActivityDelay(value float64)
	XpcActivityStarted() bool
	SetXpcActivityStarted(value bool)
	InitSubmissionQueue()
}

// Init initializes the instance.
func (p PLSubmissions) Init() PLSubmissions {
	rv := objc.SendIfResponds[PLSubmissions](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissions) Autorelease() PLSubmissions {
	rv := objc.SendIfResponds[PLSubmissions](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissions creates a new PLSubmissions instance.
func NewPLSubmissions() PLSubmissions {
	class := getPLSubmissionsClass()
	rv := objc.SendIfResponds[PLSubmissions](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLSubmissions) AttemptToUnregisterUploadSchedulingActivity() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("attemptToUnregisterUploadSchedulingActivity"))
}
func (p PLSubmissions) CheckTaskingCompletionStatus() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("checkTaskingCompletionStatus"))
	return rv
}
func (p PLSubmissions) CleanupTemporarySubmissionFilesForTag(tag objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("cleanupTemporarySubmissionFilesForTag:"), tag)
}
func (p PLSubmissions) ClearTaskingDRConfig() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("clearTaskingDRConfig"))
}
func (p PLSubmissions) ConfigFromMonitor(monitor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configFromMonitor:"), monitor)
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) CreateWatchdogForSubmissionActivity(activity objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("createWatchdogForSubmissionActivity:"), activity)
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) DeferXPCActivity(xPCActivity objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deferXPCActivity:"), xPCActivity)
}
func (p PLSubmissions) DisableHangtracer() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("disableHangtracer"))
}
func (p PLSubmissions) EmitBlobDetectedEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitBlobDetectedEvent:"), event)
}
func (p PLSubmissions) EmitBlobVerifiedEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitBlobVerifiedEvent:"), event)
}
func (p PLSubmissions) EmitCollisionEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitCollisionEvent:"), event)
}
func (p PLSubmissions) EnableHangtracer() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enableHangtracer"))
}
func (p PLSubmissions) EnqueueFileForUpload(upload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enqueueFileForUpload:"), upload)
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) EnqueueSubmissionRecord(record objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enqueueSubmissionRecord:"), record)
}
func (p PLSubmissions) FileCleanupWithRecord(record objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("fileCleanupWithRecord:"), record)
}
func (p PLSubmissions) FinishXPCActivity(xPCActivity objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("finishXPCActivity:"), xPCActivity)
}
func (p PLSubmissions) FullModeSubmissionBehavior() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("fullModeSubmissionBehavior"))
	return rv
}
func (p PLSubmissions) GenerateMSSSubmissionWithPayload(payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("generateMSSSubmissionWithPayload:"), payload)
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) GenerateOTASubmissionAndSendTaskingEndSubmission(submission bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("generateOTASubmissionAndSendTaskingEndSubmission:"), submission)
}
func (p PLSubmissions) GeneratePLLSubmissionWithPayload(payload objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("generatePLLSubmissionWithPayload:"), payload)
}
func (p PLSubmissions) GetCurrentDRConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getCurrentDRConfig"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) GetLastBatteryTimestampSystem() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getLastBatteryTimestampSystem"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) HandleDRConfigUpdateError(update objectivec.IObject, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleDRConfigUpdate:error:"), update, error_)
}
func (p PLSubmissions) HandleXPCActivityCallback(callback objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleXPCActivityCallback:"), callback)
}
func (p PLSubmissions) InternalSubmissionBehavior() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("internalSubmissionBehavior"))
	return rv
}
func (p PLSubmissions) LogOTAStatus(oTAStatus objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logOTAStatus:"), oTAStatus)
}
func (p PLSubmissions) LogSubmissionStateToAnalytics(analytics objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logSubmissionStateToAnalytics:"), analytics)
}
func (p PLSubmissions) LogTaskingStatusWithAction(status int32, action int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logTaskingStatus:withAction:"), status, action)
}
func (p PLSubmissions) LogTaskingStatusWithActionWithTables(status int32, action int32, tables objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logTaskingStatus:withAction:withTables:"), status, action, tables)
}
func (p PLSubmissions) LogTaskingTablesTurnedOn(on objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logTaskingTablesTurnedOn:"), on)
}
func (p PLSubmissions) PerformSubmission(submission objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("performSubmission:"), submission)
}
func (p PLSubmissions) PersistSubmissionInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("persistSubmissionInfo:"), info)
}
func (p PLSubmissions) PrepareAndEnqueueSubmissionFilesWithConfig(config objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("prepareAndEnqueueSubmissionFilesWithConfig:"), config)
}
func (p PLSubmissions) RegisterUploadSchedulingActivity() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("registerUploadSchedulingActivity"))
}
func (p PLSubmissions) RejectTaskingDRConfig() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("rejectTaskingDRConfig"))
}
func (p PLSubmissions) RemoveFileAtPath(path objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("removeFileAtPath:"), path)
}
func (p PLSubmissions) RemoveFileAtURL(url foundation.NSURL) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("removeFileAtURL:"), url)
}
func (p PLSubmissions) SendSubmissionIssueSignature(signature objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("sendSubmissionIssueSignature:"), signature)
}
func (p PLSubmissions) SetupDRTasking() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupDRTasking"))
}
func (p PLSubmissions) ShouldNotifyTaskingReceivedAndCompletedForConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("shouldNotifyTaskingReceivedAndCompletedForConfig:"), config)
	return rv
}
func (p PLSubmissions) StopDRTasking() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("stopDRTasking"))
}
func (p PLSubmissions) StopWatchdogForSubmissionActivity(activity objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("stopWatchdogForSubmissionActivity:"), activity)
}
func (p PLSubmissions) SubmitReasonForToday() int16 {
	rv := objc.SendIfResponds[int16](p.ID, objc.Sel("submitReasonForToday"))
	return rv
}
func (p PLSubmissions) SubmitRecordWithActivity(record objectivec.IObject, activity objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("submitRecord:withActivity:"), record, activity)
}
func (p PLSubmissions) SubmitRecordToDiagnosticPipelineWithConfig(pipeline objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("submitRecordToDiagnosticPipeline:withConfig:"), pipeline, config)
}
func (p PLSubmissions) SubmitWithTaskingConfig(config objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("submitWithTaskingConfig:"), config)
}
func (p PLSubmissions) TaskingBlobDRExists() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingBlobDRExists"))
	return rv
}
func (p PLSubmissions) TaskingBlobExists() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingBlobExists"))
	return rv
}
func (p PLSubmissions) TaskingBlobHasTrialsConfiguration() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingBlobHasTrialsConfiguration"))
	return rv
}
func (p PLSubmissions) TaskingBlobLegacyExists() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingBlobLegacyExists"))
	return rv
}
func (p PLSubmissions) TaskingCleanup() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("taskingCleanup"))
}
func (p PLSubmissions) TaskingModeSafeguard() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("taskingModeSafeguard"))
}
func (p PLSubmissions) TaskingModeSetup() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("taskingModeSetup"))
}
func (p PLSubmissions) TaskingTypeSpecified() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingTypeSpecified"))
	return rv
}
func (p PLSubmissions) WorkQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) InitSubmissionQueue() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initSubmissionQueue"))
}

func (_PLSubmissionsClass PLSubmissionsClass) SharedInstance() PLSubmissions {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSubmissionsClass.class), objc.Sel("sharedInstance"))
	return PLSubmissionsFromID(rv)
}

func (p PLSubmissions) CapValue() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("capValue"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLSubmissions) SetCapValue(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCapValue:"), value)
}
func (p PLSubmissions) Connection() IPLSQLiteConnection {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connection"))
	return PLSQLiteConnectionFromID(objc.ID(rv))
}
func (p PLSubmissions) SetConnection(value IPLSQLiteConnection) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnection:"), value)
}
func (p PLSubmissions) FilterQuery() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filterQuery"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissions) SetFilterQuery(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilterQuery:"), objc.String(value))
}
func (p PLSubmissions) LastXPCActivityTimestamp() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("lastXPCActivityTimestamp"))
	return rv
}
func (p PLSubmissions) SetLastXPCActivityTimestamp(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastXPCActivityTimestamp:"), value)
}
func (p PLSubmissions) OnDemandTasking() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("onDemandTasking"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissions) SetOnDemandTasking(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOnDemandTasking:"), objc.String(value))
}
func (p PLSubmissions) Request() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("request"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissions) SetRequest(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRequest:"), objc.String(value))
}
func (p PLSubmissions) StorageOperator() IPLStorageOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageOperator"))
	return PLStorageOperatorFromID(objc.ID(rv))
}
func (p PLSubmissions) SetStorageOperator(value IPLStorageOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageOperator:"), value)
}
func (p PLSubmissions) SubmissionQueue() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submissionQueue"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissions) SetSubmissionQueue(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSubmissionQueue:"), value)
}
func (p PLSubmissions) TaskingMonitor() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("taskingMonitor"))
	return rv
}
func (p PLSubmissions) SetTaskingMonitor(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingMonitor:"), value)
}
func (p PLSubmissions) TaskingStarted() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingStarted"))
	return rv
}
func (p PLSubmissions) XpcActivityDelay() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("xpcActivityDelay"))
	return rv
}
func (p PLSubmissions) SetXpcActivityDelay(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setXpcActivityDelay:"), value)
}
func (p PLSubmissions) XpcActivityStarted() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("xpcActivityStarted"))
	return rv
}
func (p PLSubmissions) SetXpcActivityStarted(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setXpcActivityStarted:"), value)
}
