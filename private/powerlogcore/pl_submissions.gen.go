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
//   - [PLSubmissions.TaskingTypeSpecified]
//   - [PLSubmissions.GenerateOTASubmissionAndSendTaskingEndSubmission]
//   - [PLSubmissions.LogTaskingTablesTurnedOn]
//   - [PLSubmissions.HandleXPCActivityCallback]
//   - [PLSubmissions.RejectTaskingDRConfig]
//   - [PLSubmissions.WorkQueue]
//   - [PLSubmissions.SubmitWithTaskingConfig]
//   - [PLSubmissions.SetupDRTasking]
//   - [PLSubmissions.TaskingCleanup]
//   - [PLSubmissions.LogTaskingStatusWithAction]
//   - [PLSubmissions.DeferXPCActivity]
//   - [PLSubmissions.SubmitReasonForToday]
//   - [PLSubmissions.GetLastBatteryTimestampSystem]
//   - [PLSubmissions.ClearTaskingDRConfig]
//   - [PLSubmissions.EnableHangtracer]
//   - [PLSubmissions.TaskingBlobDRExists]
//   - [PLSubmissions.RegisterUploadSchedulingActivity]
//   - [PLSubmissions.RemoveFileAtPath]
//   - [PLSubmissions.GeneratePLLSubmissionWithPayload]
//   - [PLSubmissions.CreateWatchdogForSubmissionActivity]
//   - [PLSubmissions.GetCurrentDRConfig]
//   - [PLSubmissions.SubmitRecordToDiagnosticPipelineWithConfig]
//   - [PLSubmissions.EmitCollisionEvent]
//   - [PLSubmissions.StopDRTasking]
//   - [PLSubmissions.SendSubmissionIssueSignature]
//   - [PLSubmissions.TaskingModeSetup]
//   - [PLSubmissions.LogOTAStatus]
//   - [PLSubmissions.FullModeSubmissionBehavior]
//   - [PLSubmissions.StopWatchdogForSubmissionActivity]
//   - [PLSubmissions.EnqueueSubmissionRecord]
//   - [PLSubmissions.CleanupTemporarySubmissionFilesForTag]
//   - [PLSubmissions.ConfigFromMonitor]
//   - [PLSubmissions.EmitBlobDetectedEvent]
//   - [PLSubmissions.CheckTaskingCompletionStatus]
//   - [PLSubmissions.PerformSubmission]
//   - [PLSubmissions.AttemptToUnregisterUploadSchedulingActivity]
//   - [PLSubmissions.LogSubmissionStateToAnalytics]
//   - [PLSubmissions.DisableHangtracer]
//   - [PLSubmissions.LogTaskingStatusWithActionWithTables]
//   - [PLSubmissions.TaskingBlobLegacyExists]
//   - [PLSubmissions.TaskingBlobExists]
//   - [PLSubmissions.InternalSubmissionBehavior]
//   - [PLSubmissions.SubmitRecordWithActivity]
//   - [PLSubmissions.PrepareAndEnqueueSubmissionFilesWithConfig]
//   - [PLSubmissions.GenerateMSSSubmissionWithPayload]
//   - [PLSubmissions.EmitBlobVerifiedEvent]
//   - [PLSubmissions.PersistSubmissionInfo]
//   - [PLSubmissions.TaskingModeSafeguard]
//   - [PLSubmissions.EnqueueFileForUpload]
//   - [PLSubmissions.FinishXPCActivity]
//   - [PLSubmissions.HandleDRConfigUpdateError]
//   - [PLSubmissions.RemoveFileAtURL]
//   - [PLSubmissions.FileCleanupWithRecord]
//   - [PLSubmissions.InitSubmissionQueue]
//   - [PLSubmissions.Connection]
//   - [PLSubmissions.SetConnection]
//   - [PLSubmissions.Request]
//   - [PLSubmissions.SetRequest]
//   - [PLSubmissions.FilterQuery]
//   - [PLSubmissions.SetFilterQuery]
//   - [PLSubmissions.OnDemandTasking]
//   - [PLSubmissions.SetOnDemandTasking]
//   - [PLSubmissions.CapValue]
//   - [PLSubmissions.SetCapValue]
//   - [PLSubmissions.TaskingMonitor]
//   - [PLSubmissions.SetTaskingMonitor]
//   - [PLSubmissions.StorageOperator]
//   - [PLSubmissions.SetStorageOperator]
//   - [PLSubmissions.XpcActivityStarted]
//   - [PLSubmissions.SetXpcActivityStarted]
//   - [PLSubmissions.SubmissionQueue]
//   - [PLSubmissions.SetSubmissionQueue]
//   - [PLSubmissions.LastXPCActivityTimestamp]
//   - [PLSubmissions.SetLastXPCActivityTimestamp]
//   - [PLSubmissions.XpcActivityDelay]
//   - [PLSubmissions.SetXpcActivityDelay]
//   - [PLSubmissions.TaskingStarted]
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
//   - [IPLSubmissions.TaskingTypeSpecified]
//   - [IPLSubmissions.GenerateOTASubmissionAndSendTaskingEndSubmission]
//   - [IPLSubmissions.LogTaskingTablesTurnedOn]
//   - [IPLSubmissions.HandleXPCActivityCallback]
//   - [IPLSubmissions.RejectTaskingDRConfig]
//   - [IPLSubmissions.WorkQueue]
//   - [IPLSubmissions.SubmitWithTaskingConfig]
//   - [IPLSubmissions.SetupDRTasking]
//   - [IPLSubmissions.TaskingCleanup]
//   - [IPLSubmissions.LogTaskingStatusWithAction]
//   - [IPLSubmissions.DeferXPCActivity]
//   - [IPLSubmissions.SubmitReasonForToday]
//   - [IPLSubmissions.GetLastBatteryTimestampSystem]
//   - [IPLSubmissions.ClearTaskingDRConfig]
//   - [IPLSubmissions.EnableHangtracer]
//   - [IPLSubmissions.TaskingBlobDRExists]
//   - [IPLSubmissions.RegisterUploadSchedulingActivity]
//   - [IPLSubmissions.RemoveFileAtPath]
//   - [IPLSubmissions.GeneratePLLSubmissionWithPayload]
//   - [IPLSubmissions.CreateWatchdogForSubmissionActivity]
//   - [IPLSubmissions.GetCurrentDRConfig]
//   - [IPLSubmissions.SubmitRecordToDiagnosticPipelineWithConfig]
//   - [IPLSubmissions.EmitCollisionEvent]
//   - [IPLSubmissions.StopDRTasking]
//   - [IPLSubmissions.SendSubmissionIssueSignature]
//   - [IPLSubmissions.TaskingModeSetup]
//   - [IPLSubmissions.LogOTAStatus]
//   - [IPLSubmissions.FullModeSubmissionBehavior]
//   - [IPLSubmissions.StopWatchdogForSubmissionActivity]
//   - [IPLSubmissions.EnqueueSubmissionRecord]
//   - [IPLSubmissions.CleanupTemporarySubmissionFilesForTag]
//   - [IPLSubmissions.ConfigFromMonitor]
//   - [IPLSubmissions.EmitBlobDetectedEvent]
//   - [IPLSubmissions.CheckTaskingCompletionStatus]
//   - [IPLSubmissions.PerformSubmission]
//   - [IPLSubmissions.AttemptToUnregisterUploadSchedulingActivity]
//   - [IPLSubmissions.LogSubmissionStateToAnalytics]
//   - [IPLSubmissions.DisableHangtracer]
//   - [IPLSubmissions.LogTaskingStatusWithActionWithTables]
//   - [IPLSubmissions.TaskingBlobLegacyExists]
//   - [IPLSubmissions.TaskingBlobExists]
//   - [IPLSubmissions.InternalSubmissionBehavior]
//   - [IPLSubmissions.SubmitRecordWithActivity]
//   - [IPLSubmissions.PrepareAndEnqueueSubmissionFilesWithConfig]
//   - [IPLSubmissions.GenerateMSSSubmissionWithPayload]
//   - [IPLSubmissions.EmitBlobVerifiedEvent]
//   - [IPLSubmissions.PersistSubmissionInfo]
//   - [IPLSubmissions.TaskingModeSafeguard]
//   - [IPLSubmissions.EnqueueFileForUpload]
//   - [IPLSubmissions.FinishXPCActivity]
//   - [IPLSubmissions.HandleDRConfigUpdateError]
//   - [IPLSubmissions.RemoveFileAtURL]
//   - [IPLSubmissions.FileCleanupWithRecord]
//   - [IPLSubmissions.InitSubmissionQueue]
//   - [IPLSubmissions.Connection]
//   - [IPLSubmissions.SetConnection]
//   - [IPLSubmissions.Request]
//   - [IPLSubmissions.SetRequest]
//   - [IPLSubmissions.FilterQuery]
//   - [IPLSubmissions.SetFilterQuery]
//   - [IPLSubmissions.OnDemandTasking]
//   - [IPLSubmissions.SetOnDemandTasking]
//   - [IPLSubmissions.CapValue]
//   - [IPLSubmissions.SetCapValue]
//   - [IPLSubmissions.TaskingMonitor]
//   - [IPLSubmissions.SetTaskingMonitor]
//   - [IPLSubmissions.StorageOperator]
//   - [IPLSubmissions.SetStorageOperator]
//   - [IPLSubmissions.XpcActivityStarted]
//   - [IPLSubmissions.SetXpcActivityStarted]
//   - [IPLSubmissions.SubmissionQueue]
//   - [IPLSubmissions.SetSubmissionQueue]
//   - [IPLSubmissions.LastXPCActivityTimestamp]
//   - [IPLSubmissions.SetLastXPCActivityTimestamp]
//   - [IPLSubmissions.XpcActivityDelay]
//   - [IPLSubmissions.SetXpcActivityDelay]
//   - [IPLSubmissions.TaskingStarted]
type IPLSubmissions interface {
	objectivec.IObject

	// Topic: Methods

	TaskingTypeSpecified() bool
	GenerateOTASubmissionAndSendTaskingEndSubmission(submission bool)
	LogTaskingTablesTurnedOn(on objectivec.IObject)
	HandleXPCActivityCallback(callback objectivec.IObject)
	RejectTaskingDRConfig()
	WorkQueue() objectivec.IObject
	SubmitWithTaskingConfig(config objectivec.IObject)
	SetupDRTasking()
	TaskingCleanup()
	LogTaskingStatusWithAction(status int, action int)
	DeferXPCActivity(xpcactivity objectivec.IObject)
	SubmitReasonForToday() int16
	GetLastBatteryTimestampSystem() objectivec.IObject
	ClearTaskingDRConfig()
	EnableHangtracer()
	TaskingBlobDRExists() bool
	RegisterUploadSchedulingActivity()
	RemoveFileAtPath(path objectivec.IObject)
	GeneratePLLSubmissionWithPayload(payload objectivec.IObject)
	CreateWatchdogForSubmissionActivity(activity objectivec.IObject) objectivec.IObject
	GetCurrentDRConfig() objectivec.IObject
	SubmitRecordToDiagnosticPipelineWithConfig(pipeline objectivec.IObject, config objectivec.IObject)
	EmitCollisionEvent(event objectivec.IObject)
	StopDRTasking()
	SendSubmissionIssueSignature(signature objectivec.IObject)
	TaskingModeSetup()
	LogOTAStatus(otastatus objectivec.IObject)
	FullModeSubmissionBehavior() bool
	StopWatchdogForSubmissionActivity(activity objectivec.IObject)
	EnqueueSubmissionRecord(record objectivec.IObject)
	CleanupTemporarySubmissionFilesForTag(tag objectivec.IObject)
	ConfigFromMonitor(monitor objectivec.IObject) objectivec.IObject
	EmitBlobDetectedEvent(event objectivec.IObject)
	CheckTaskingCompletionStatus() int
	PerformSubmission(submission objectivec.IObject)
	AttemptToUnregisterUploadSchedulingActivity()
	LogSubmissionStateToAnalytics(analytics objectivec.IObject)
	DisableHangtracer()
	LogTaskingStatusWithActionWithTables(status int, action int, tables objectivec.IObject)
	TaskingBlobLegacyExists() bool
	TaskingBlobExists() bool
	InternalSubmissionBehavior() bool
	SubmitRecordWithActivity(record objectivec.IObject, activity objectivec.IObject)
	PrepareAndEnqueueSubmissionFilesWithConfig(config objectivec.IObject)
	GenerateMSSSubmissionWithPayload(payload objectivec.IObject) objectivec.IObject
	EmitBlobVerifiedEvent(event objectivec.IObject)
	PersistSubmissionInfo(info objectivec.IObject)
	TaskingModeSafeguard()
	EnqueueFileForUpload(upload objectivec.IObject) objectivec.IObject
	FinishXPCActivity(xpcactivity objectivec.IObject)
	HandleDRConfigUpdateError(update objectivec.IObject, error_ objectivec.IObject)
	RemoveFileAtURL(url foundation.NSURL)
	FileCleanupWithRecord(record objectivec.IObject)
	InitSubmissionQueue() PLSubmissions
	Connection() IPLSQLiteConnection
	SetConnection(value IPLSQLiteConnection)
	Request() string
	SetRequest(value string)
	FilterQuery() string
	SetFilterQuery(value string)
	OnDemandTasking() string
	SetOnDemandTasking(value string)
	CapValue() foundation.NSNumber
	SetCapValue(value foundation.NSNumber)
	TaskingMonitor() unsafe.Pointer
	SetTaskingMonitor(value unsafe.Pointer)
	StorageOperator() IPLStorageOperator
	SetStorageOperator(value IPLStorageOperator)
	XpcActivityStarted() bool
	SetXpcActivityStarted(value bool)
	SubmissionQueue() foundation.INSArray
	SetSubmissionQueue(value foundation.INSArray)
	LastXPCActivityTimestamp() float64
	SetLastXPCActivityTimestamp(value float64)
	XpcActivityDelay() float64
	SetXpcActivityDelay(value float64)
	TaskingStarted() bool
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

func (p PLSubmissions) TaskingTypeSpecified() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingTypeSpecified"))
	return rv
}
func (p PLSubmissions) GenerateOTASubmissionAndSendTaskingEndSubmission(submission bool) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("generateOTASubmissionAndSendTaskingEndSubmission:"), submission)
}
func (p PLSubmissions) LogTaskingTablesTurnedOn(on objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logTaskingTablesTurnedOn:"), on)
}
func (p PLSubmissions) HandleXPCActivityCallback(callback objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("handleXPCActivityCallback:"), callback)
}
func (p PLSubmissions) RejectTaskingDRConfig() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("rejectTaskingDRConfig"))
}
func (p PLSubmissions) WorkQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) SubmitWithTaskingConfig(config objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submitWithTaskingConfig:"), config)
}
func (p PLSubmissions) SetupDRTasking() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupDRTasking"))
}
func (p PLSubmissions) TaskingCleanup() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingCleanup"))
}
func (p PLSubmissions) LogTaskingStatusWithAction(status int, action int) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logTaskingStatus:withAction:"), status, action)
}
func (p PLSubmissions) DeferXPCActivity(xpcactivity objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deferXPCActivity:"), xpcactivity)
}
func (p PLSubmissions) SubmitReasonForToday() int16 {
	rv := objc.SendIfResponds[int16](p.ID, objc.Sel("submitReasonForToday"))
	return rv
}
func (p PLSubmissions) GetLastBatteryTimestampSystem() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getLastBatteryTimestampSystem"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) ClearTaskingDRConfig() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("clearTaskingDRConfig"))
}
func (p PLSubmissions) EnableHangtracer() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enableHangtracer"))
}
func (p PLSubmissions) TaskingBlobDRExists() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingBlobDRExists"))
	return rv
}
func (p PLSubmissions) RegisterUploadSchedulingActivity() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registerUploadSchedulingActivity"))
}
func (p PLSubmissions) RemoveFileAtPath(path objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeFileAtPath:"), path)
}
func (p PLSubmissions) GeneratePLLSubmissionWithPayload(payload objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("generatePLLSubmissionWithPayload:"), payload)
}
func (p PLSubmissions) CreateWatchdogForSubmissionActivity(activity objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("createWatchdogForSubmissionActivity:"), activity)
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) GetCurrentDRConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getCurrentDRConfig"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) SubmitRecordToDiagnosticPipelineWithConfig(pipeline objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submitRecordToDiagnosticPipeline:withConfig:"), pipeline, config)
}
func (p PLSubmissions) EmitCollisionEvent(event objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("emitCollisionEvent:"), event)
}
func (p PLSubmissions) StopDRTasking() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stopDRTasking"))
}
func (p PLSubmissions) SendSubmissionIssueSignature(signature objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sendSubmissionIssueSignature:"), signature)
}
func (p PLSubmissions) TaskingModeSetup() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingModeSetup"))
}
func (p PLSubmissions) LogOTAStatus(otastatus objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logOTAStatus:"), otastatus)
}
func (p PLSubmissions) FullModeSubmissionBehavior() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("fullModeSubmissionBehavior"))
	return rv
}
func (p PLSubmissions) StopWatchdogForSubmissionActivity(activity objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stopWatchdogForSubmissionActivity:"), activity)
}
func (p PLSubmissions) EnqueueSubmissionRecord(record objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enqueueSubmissionRecord:"), record)
}
func (p PLSubmissions) CleanupTemporarySubmissionFilesForTag(tag objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cleanupTemporarySubmissionFilesForTag:"), tag)
}
func (p PLSubmissions) ConfigFromMonitor(monitor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configFromMonitor:"), monitor)
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) EmitBlobDetectedEvent(event objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("emitBlobDetectedEvent:"), event)
}
func (p PLSubmissions) CheckTaskingCompletionStatus() int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("checkTaskingCompletionStatus"))
	return rv
}
func (p PLSubmissions) PerformSubmission(submission objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("performSubmission:"), submission)
}
func (p PLSubmissions) AttemptToUnregisterUploadSchedulingActivity() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("attemptToUnregisterUploadSchedulingActivity"))
}
func (p PLSubmissions) LogSubmissionStateToAnalytics(analytics objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logSubmissionStateToAnalytics:"), analytics)
}
func (p PLSubmissions) DisableHangtracer() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("disableHangtracer"))
}
func (p PLSubmissions) LogTaskingStatusWithActionWithTables(status int, action int, tables objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logTaskingStatus:withAction:withTables:"), status, action, tables)
}
func (p PLSubmissions) TaskingBlobLegacyExists() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingBlobLegacyExists"))
	return rv
}
func (p PLSubmissions) TaskingBlobExists() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingBlobExists"))
	return rv
}
func (p PLSubmissions) InternalSubmissionBehavior() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("internalSubmissionBehavior"))
	return rv
}
func (p PLSubmissions) SubmitRecordWithActivity(record objectivec.IObject, activity objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submitRecord:withActivity:"), record, activity)
}
func (p PLSubmissions) PrepareAndEnqueueSubmissionFilesWithConfig(config objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("prepareAndEnqueueSubmissionFilesWithConfig:"), config)
}
func (p PLSubmissions) GenerateMSSSubmissionWithPayload(payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("generateMSSSubmissionWithPayload:"), payload)
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) EmitBlobVerifiedEvent(event objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("emitBlobVerifiedEvent:"), event)
}
func (p PLSubmissions) PersistSubmissionInfo(info objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("persistSubmissionInfo:"), info)
}
func (p PLSubmissions) TaskingModeSafeguard() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingModeSafeguard"))
}
func (p PLSubmissions) EnqueueFileForUpload(upload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enqueueFileForUpload:"), upload)
	return objectivec.Object{ID: rv}
}
func (p PLSubmissions) FinishXPCActivity(xpcactivity objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("finishXPCActivity:"), xpcactivity)
}
func (p PLSubmissions) HandleDRConfigUpdateError(update objectivec.IObject, error_ objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("handleDRConfigUpdate:error:"), update, error_)
}
func (p PLSubmissions) RemoveFileAtURL(url foundation.NSURL) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeFileAtURL:"), url)
}
func (p PLSubmissions) FileCleanupWithRecord(record objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fileCleanupWithRecord:"), record)
}
func (p PLSubmissions) InitSubmissionQueue() PLSubmissions {
	rv := objc.SendIfResponds[PLSubmissions](p.ID, objc.Sel("initSubmissionQueue"))
	return rv
}

func (_PLSubmissionsClass PLSubmissionsClass) SharedInstance() PLSubmissions {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSubmissionsClass.class), objc.Sel("sharedInstance"))
	return PLSubmissionsFromID(rv)
}

func (p PLSubmissions) Connection() IPLSQLiteConnection {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connection"))
	return PLSQLiteConnectionFromID(objc.ID(rv))
}
func (p PLSubmissions) SetConnection(value IPLSQLiteConnection) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnection:"), value)
}
func (p PLSubmissions) Request() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("request"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissions) SetRequest(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRequest:"), objc.String(value))
}
func (p PLSubmissions) FilterQuery() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filterQuery"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissions) SetFilterQuery(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilterQuery:"), objc.String(value))
}
func (p PLSubmissions) OnDemandTasking() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("onDemandTasking"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissions) SetOnDemandTasking(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOnDemandTasking:"), objc.String(value))
}
func (p PLSubmissions) CapValue() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("capValue"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLSubmissions) SetCapValue(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCapValue:"), value)
}
func (p PLSubmissions) TaskingMonitor() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("taskingMonitor"))
	return rv
}
func (p PLSubmissions) SetTaskingMonitor(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingMonitor:"), value)
}
func (p PLSubmissions) StorageOperator() IPLStorageOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageOperator"))
	return PLStorageOperatorFromID(objc.ID(rv))
}
func (p PLSubmissions) SetStorageOperator(value IPLStorageOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageOperator:"), value)
}
func (p PLSubmissions) XpcActivityStarted() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("xpcActivityStarted"))
	return rv
}
func (p PLSubmissions) SetXpcActivityStarted(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setXpcActivityStarted:"), value)
}
func (p PLSubmissions) SubmissionQueue() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submissionQueue"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLSubmissions) SetSubmissionQueue(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSubmissionQueue:"), value)
}
func (p PLSubmissions) LastXPCActivityTimestamp() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("lastXPCActivityTimestamp"))
	return rv
}
func (p PLSubmissions) SetLastXPCActivityTimestamp(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastXPCActivityTimestamp:"), value)
}
func (p PLSubmissions) XpcActivityDelay() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("xpcActivityDelay"))
	return rv
}
func (p PLSubmissions) SetXpcActivityDelay(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setXpcActivityDelay:"), value)
}
func (p PLSubmissions) TaskingStarted() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("taskingStarted"))
	return rv
}
