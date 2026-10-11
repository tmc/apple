// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivityLog] class.
var (
	_GTMTLReplayActivityLogClass     GTMTLReplayActivityLogClass
	_GTMTLReplayActivityLogClassOnce sync.Once
)

func getGTMTLReplayActivityLogClass() GTMTLReplayActivityLogClass {
	_GTMTLReplayActivityLogClassOnce.Do(func() {
		_GTMTLReplayActivityLogClass = GTMTLReplayActivityLogClass{class: objc.GetClass("GTMTLReplayActivityLog")}
	})
	return _GTMTLReplayActivityLogClass
}

// GetGTMTLReplayActivityLogClass returns the class object for GTMTLReplayActivityLog.
func GetGTMTLReplayActivityLogClass() GTMTLReplayActivityLogClass {
	return getGTMTLReplayActivityLogClass()
}

type GTMTLReplayActivityLogClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityLogClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityLogClass) Alloc() GTMTLReplayActivityLog {
	rv := objc.SendIfResponds[GTMTLReplayActivityLog](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayActivityLog.EnterActivity]
//   - [GTMTLReplayActivityLog.EnterArgumentBufferDownload]
//   - [GTMTLReplayActivityLog.EnterArgumentBufferUpload]
//   - [GTMTLReplayActivityLog.EnterCollectCountersStatLocationsWithIndex]
//   - [GTMTLReplayActivityLog.EnterDebugFuncStopFromIndexToIndex]
//   - [GTMTLReplayActivityLog.EnterDisplayAttachmentAtIndex]
//   - [GTMTLReplayActivityLog.EnterHarvestResourceObjectWithAttributes]
//   - [GTMTLReplayActivityLog.EnterLoadArchiveWithPath]
//   - [GTMTLReplayActivityLog.EnterMessage]
//   - [GTMTLReplayActivityLog.EnterOptimizeRestores]
//   - [GTMTLReplayActivityLog.EnterPerformFrameTimingForIndex]
//   - [GTMTLReplayActivityLog.EnterRestoreCommandBufferAtIndex]
//   - [GTMTLReplayActivityLog.EnterRestoreResourcesCount]
//   - [GTMTLReplayActivityLog.EnterRewind]
//   - [GTMTLReplayActivityLog.GetBreadcrumbSummary]
//   - [GTMTLReplayActivityLog.GetBreadcrumbsAsJSON]
//   - [GTMTLReplayActivityLog.LeaveActivity]
//   - [GTMTLReplayActivityLog.LogActivitiesToFile]
//   - [GTMTLReplayActivityLog.LogCommandBufferAtIndex]
//   - [GTMTLReplayActivityLog.LogCommandBufferWithKey]
//   - [GTMTLReplayActivityLog.LogMTL4QueueCommitOptionsAtIndex]
//   - [GTMTLReplayActivityLog.LogMTL4QueueCommitOptionsWithKeys]
//   - [GTMTLReplayActivityLog.LogSharedCommandBuffer]
//   - [GTMTLReplayActivityLog.InitWithLog]
//   - [GTMTLReplayActivityLog.InitWithValue]
//   - [GTMTLReplayActivityLog.GputracePath]
type GTMTLReplayActivityLog struct {
	objectivec.Object
}

// GTMTLReplayActivityLogFromID constructs a [GTMTLReplayActivityLog] from an objc.ID.
func GTMTLReplayActivityLogFromID(id objc.ID) GTMTLReplayActivityLog {
	return GTMTLReplayActivityLog{objectivec.Object{ID: id}}
}

// Ensure GTMTLReplayActivityLog implements IGTMTLReplayActivityLog.
var _ IGTMTLReplayActivityLog = GTMTLReplayActivityLog{}

// An interface definition for the [GTMTLReplayActivityLog] class.
//
// # Methods
//
//   - [IGTMTLReplayActivityLog.EnterActivity]
//   - [IGTMTLReplayActivityLog.EnterArgumentBufferDownload]
//   - [IGTMTLReplayActivityLog.EnterArgumentBufferUpload]
//   - [IGTMTLReplayActivityLog.EnterCollectCountersStatLocationsWithIndex]
//   - [IGTMTLReplayActivityLog.EnterDebugFuncStopFromIndexToIndex]
//   - [IGTMTLReplayActivityLog.EnterDisplayAttachmentAtIndex]
//   - [IGTMTLReplayActivityLog.EnterHarvestResourceObjectWithAttributes]
//   - [IGTMTLReplayActivityLog.EnterLoadArchiveWithPath]
//   - [IGTMTLReplayActivityLog.EnterMessage]
//   - [IGTMTLReplayActivityLog.EnterOptimizeRestores]
//   - [IGTMTLReplayActivityLog.EnterPerformFrameTimingForIndex]
//   - [IGTMTLReplayActivityLog.EnterRestoreCommandBufferAtIndex]
//   - [IGTMTLReplayActivityLog.EnterRestoreResourcesCount]
//   - [IGTMTLReplayActivityLog.EnterRewind]
//   - [IGTMTLReplayActivityLog.GetBreadcrumbSummary]
//   - [IGTMTLReplayActivityLog.GetBreadcrumbsAsJSON]
//   - [IGTMTLReplayActivityLog.LeaveActivity]
//   - [IGTMTLReplayActivityLog.LogActivitiesToFile]
//   - [IGTMTLReplayActivityLog.LogCommandBufferAtIndex]
//   - [IGTMTLReplayActivityLog.LogCommandBufferWithKey]
//   - [IGTMTLReplayActivityLog.LogMTL4QueueCommitOptionsAtIndex]
//   - [IGTMTLReplayActivityLog.LogMTL4QueueCommitOptionsWithKeys]
//   - [IGTMTLReplayActivityLog.LogSharedCommandBuffer]
//   - [IGTMTLReplayActivityLog.InitWithLog]
//   - [IGTMTLReplayActivityLog.InitWithValue]
//   - [IGTMTLReplayActivityLog.GputracePath]
type IGTMTLReplayActivityLog interface {
	objectivec.IObject

	// Topic: Methods

	EnterActivity(activity objectivec.IObject)
	EnterArgumentBufferDownload()
	EnterArgumentBufferUpload()
	EnterCollectCountersStatLocationsWithIndex(counters objectivec.IObject, locations uint64, index uint64)
	EnterDebugFuncStopFromIndexToIndex(index unsafe.Pointer, index2 unsafe.Pointer)
	EnterDisplayAttachmentAtIndex(index unsafe.Pointer)
	EnterHarvestResourceObjectWithAttributes(attributes objectivec.IObject)
	EnterLoadArchiveWithPath(path objectivec.IObject)
	EnterMessage(message objectivec.IObject)
	EnterOptimizeRestores()
	EnterPerformFrameTimingForIndex(index int)
	EnterRestoreCommandBufferAtIndex(index uint32)
	EnterRestoreResourcesCount(resources *kernel.ID, count int)
	EnterRewind()
	GetBreadcrumbSummary() objectivec.IObject
	GetBreadcrumbsAsJSON() objectivec.IObject
	LeaveActivity()
	LogActivitiesToFile(file objectivec.IObject)
	LogCommandBufferAtIndex(buffer objectivec.IObject, index uint32)
	LogCommandBufferWithKey(buffer objectivec.IObject, key uint64)
	LogMTL4QueueCommitOptionsAtIndex(queue objectivec.IObject, commit objectivec.IObject, options objectivec.IObject, index uint32)
	LogMTL4QueueCommitOptionsWithKeys(queue objectivec.IObject, commit objectivec.IObject, options objectivec.IObject, keys objectivec.IObject)
	LogSharedCommandBuffer(buffer objectivec.IObject)
	InitWithLog(log objectivec.IObject) GTMTLReplayActivityLog
	InitWithValue(init_ bool) GTMTLReplayActivityLog
	GputracePath() string
}

// Init initializes the instance.
func (g GTMTLReplayActivityLog) Init() GTMTLReplayActivityLog {
	rv := objc.SendIfResponds[GTMTLReplayActivityLog](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivityLog) Autorelease() GTMTLReplayActivityLog {
	rv := objc.SendIfResponds[GTMTLReplayActivityLog](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivityLog creates a new GTMTLReplayActivityLog instance.
func NewGTMTLReplayActivityLog() GTMTLReplayActivityLog {
	class := getGTMTLReplayActivityLogClass()
	rv := objc.SendIfResponds[GTMTLReplayActivityLog](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityLogWithLog(log objectivec.IObject) GTMTLReplayActivityLog {
	instance := getGTMTLReplayActivityLogClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLog:"), log)
	return GTMTLReplayActivityLogFromID(rv)
}

func NewGTMTLReplayActivityLogWithValue(init_ bool) GTMTLReplayActivityLog {
	instance := getGTMTLReplayActivityLogClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:"), init_)
	return GTMTLReplayActivityLogFromID(rv)
}

func (g GTMTLReplayActivityLog) EnterActivity(activity objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterActivity:"), activity)
}
func (g GTMTLReplayActivityLog) EnterArgumentBufferDownload() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterArgumentBufferDownload"))
}
func (g GTMTLReplayActivityLog) EnterArgumentBufferUpload() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterArgumentBufferUpload"))
}
func (g GTMTLReplayActivityLog) EnterCollectCountersStatLocationsWithIndex(counters objectivec.IObject, locations uint64, index uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterCollectCounters:statLocations:withIndex:"), counters, locations, index)
}
func (g GTMTLReplayActivityLog) EnterDebugFuncStopFromIndexToIndex(index unsafe.Pointer, index2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterDebugFuncStopFromIndex:toIndex:"), index, index2)
}
func (g GTMTLReplayActivityLog) EnterDisplayAttachmentAtIndex(index unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterDisplayAttachmentAtIndex:"), index)
}
func (g GTMTLReplayActivityLog) EnterHarvestResourceObjectWithAttributes(attributes objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterHarvestResourceObjectWithAttributes:"), attributes)
}
func (g GTMTLReplayActivityLog) EnterLoadArchiveWithPath(path objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterLoadArchiveWithPath:"), path)
}
func (g GTMTLReplayActivityLog) EnterMessage(message objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterMessage:"), message)
}
func (g GTMTLReplayActivityLog) EnterOptimizeRestores() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterOptimizeRestores"))
}
func (g GTMTLReplayActivityLog) EnterPerformFrameTimingForIndex(index int) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterPerformFrameTimingForIndex:"), index)
}
func (g GTMTLReplayActivityLog) EnterRestoreCommandBufferAtIndex(index uint32) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterRestoreCommandBufferAtIndex:"), index)
}
func (g GTMTLReplayActivityLog) EnterRestoreResourcesCount(resources *kernel.ID, count int) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterRestoreResources:count:"), objc.CArray(resources), count)
}
func (g GTMTLReplayActivityLog) EnterRewind() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enterRewind"))
}
func (g GTMTLReplayActivityLog) GetBreadcrumbSummary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getBreadcrumbSummary"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayActivityLog) GetBreadcrumbsAsJSON() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getBreadcrumbsAsJSON"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayActivityLog) LeaveActivity() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("leaveActivity"))
}
func (g GTMTLReplayActivityLog) LogActivitiesToFile(file objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("logActivitiesToFile:"), file)
}
func (g GTMTLReplayActivityLog) LogCommandBufferAtIndex(buffer objectivec.IObject, index uint32) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("logCommandBuffer:atIndex:"), buffer, index)
}
func (g GTMTLReplayActivityLog) LogCommandBufferWithKey(buffer objectivec.IObject, key uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("logCommandBuffer:withKey:"), buffer, key)
}
func (g GTMTLReplayActivityLog) LogMTL4QueueCommitOptionsAtIndex(queue objectivec.IObject, commit objectivec.IObject, options objectivec.IObject, index uint32) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("logMTL4Queue:commit:options:atIndex:"), queue, commit, options, index)
}
func (g GTMTLReplayActivityLog) LogMTL4QueueCommitOptionsWithKeys(queue objectivec.IObject, commit objectivec.IObject, options objectivec.IObject, keys objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("logMTL4Queue:commit:options:withKeys:"), queue, commit, options, keys)
}
func (g GTMTLReplayActivityLog) LogSharedCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("logSharedCommandBuffer:"), buffer)
}
func (g GTMTLReplayActivityLog) InitWithLog(log objectivec.IObject) GTMTLReplayActivityLog {
	rv := objc.SendIfResponds[GTMTLReplayActivityLog](g.ID, objc.Sel("initWithLog:"), log)
	return rv
}
func (g GTMTLReplayActivityLog) InitWithValue(init_ bool) GTMTLReplayActivityLog {
	rv := objc.SendIfResponds[GTMTLReplayActivityLog](g.ID, objc.Sel("init:"), init_)
	return rv
}

func (g GTMTLReplayActivityLog) GputracePath() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("gputracePath"))
	return foundation.NSStringFromID(rv).String()
}
