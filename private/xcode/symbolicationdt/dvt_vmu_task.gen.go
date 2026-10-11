// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUTask] class.
var (
	_DvtVMUTaskClass     DvtVMUTaskClass
	_DvtVMUTaskClassOnce sync.Once
)

func getDvtVMUTaskClass() DvtVMUTaskClass {
	_DvtVMUTaskClassOnce.Do(func() {
		_DvtVMUTaskClass = DvtVMUTaskClass{class: objc.GetClass("DVT_VMUTask")}
	})
	return _DvtVMUTaskClass
}

// GetDvtVMUTaskClass returns the class object for DVT_VMUTask.
func GetDvtVMUTaskClass() DvtVMUTaskClass {
	return getDvtVMUTaskClass()
}

type DvtVMUTaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUTaskClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUTaskClass) Alloc() DvtVMUTask {
	rv := objc.SendIfResponds[DvtVMUTask](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUTask.CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError]
//   - [DvtVMUTask.TaskPort]
//   - [DvtVMUTask.Pid]
//   - [DvtVMUTask.IsTranslated]
//   - [DvtVMUTask.TaskDyldSharedCacheRange]
//   - [DvtVMUTask.AddressIsInSharedCache]
//   - [DvtVMUTask.RangeIsInSharedCache]
//   - [DvtVMUTask.CreateSymbolicatorWithFlagsAndNotification]
//   - [DvtVMUTask.MemoryCache]
//   - [DvtVMUTask.HasStartedWithErrorString]
//   - [DvtVMUTask.TaskIsSelf]
//   - [DvtVMUTask.IoSurfaceDescriptions]
//   - [DvtVMUTask.ProcessDescription]
//   - [DvtVMUTask.IsCore]
//   - [DvtVMUTask.IsKernel]
//   - [DvtVMUTask.IsExclave]
//   - [DvtVMUTask.IsExclaveCore]
//   - [DvtVMUTask.IsExclaveKit]
//   - [DvtVMUTask.ExclaveType]
//   - [DvtVMUTask.Dealloc]
//   - [DvtVMUTask.InitWithTask]
//   - [DvtVMUTask.InitWithTaskIsGeneratedCorpse]
//   - [DvtVMUTask.InitWithCorePathOriginalBinaryPathsError]
//   - [DvtVMUTask.TaskType]
//   - [DvtVMUTask.CoreFilePath]
//   - [DvtVMUTask.IsGeneratedCorpse]
//   - [DvtVMUTask.IsCorpse]
//   - [DvtVMUTask.IsDebuggable]
//   - [DvtVMUTask.IsRestricted]
type DvtVMUTask struct {
	objectivec.Object
}

// DvtVMUTaskFromID constructs a [DvtVMUTask] from an objc.ID.
func DvtVMUTaskFromID(id objc.ID) DvtVMUTask {
	return DvtVMUTask{objectivec.Object{ID: id}}
}

// DVT_VMUTaskFromID is an alias for [DvtVMUTaskFromID] for cross-framework compatibility.
func DVT_VMUTaskFromID(id objc.ID) DvtVMUTask { return DvtVMUTaskFromID(id) }

// Ensure DvtVMUTask implements IDvtVMUTask.
var _ IDvtVMUTask = DvtVMUTask{}

// An interface definition for the [DvtVMUTask] class.
//
// # Methods
//
//   - [IDvtVMUTask.CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError]
//   - [IDvtVMUTask.TaskPort]
//   - [IDvtVMUTask.Pid]
//   - [IDvtVMUTask.IsTranslated]
//   - [IDvtVMUTask.TaskDyldSharedCacheRange]
//   - [IDvtVMUTask.AddressIsInSharedCache]
//   - [IDvtVMUTask.RangeIsInSharedCache]
//   - [IDvtVMUTask.CreateSymbolicatorWithFlagsAndNotification]
//   - [IDvtVMUTask.MemoryCache]
//   - [IDvtVMUTask.HasStartedWithErrorString]
//   - [IDvtVMUTask.TaskIsSelf]
//   - [IDvtVMUTask.IoSurfaceDescriptions]
//   - [IDvtVMUTask.ProcessDescription]
//   - [IDvtVMUTask.IsCore]
//   - [IDvtVMUTask.IsKernel]
//   - [IDvtVMUTask.IsExclave]
//   - [IDvtVMUTask.IsExclaveCore]
//   - [IDvtVMUTask.IsExclaveKit]
//   - [IDvtVMUTask.ExclaveType]
//   - [IDvtVMUTask.Dealloc]
//   - [IDvtVMUTask.InitWithTask]
//   - [IDvtVMUTask.InitWithTaskIsGeneratedCorpse]
//   - [IDvtVMUTask.InitWithCorePathOriginalBinaryPathsError]
//   - [IDvtVMUTask.TaskType]
//   - [IDvtVMUTask.CoreFilePath]
//   - [IDvtVMUTask.IsGeneratedCorpse]
//   - [IDvtVMUTask.IsCorpse]
//   - [IDvtVMUTask.IsDebuggable]
//   - [IDvtVMUTask.IsRestricted]
type IDvtVMUTask interface {
	objectivec.IObject

	// Topic: Methods

	CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError(options uint32, seconds uint64, ancestor *bool, time uint64) (objectivec.IObject, error)
	TaskPort() uint32
	Pid() int
	IsTranslated() bool
	TaskDyldSharedCacheRange() unsafe.Pointer
	AddressIsInSharedCache(cache uint64) bool
	RangeIsInSharedCache(cache unsafe.Pointer) bool
	CreateSymbolicatorWithFlagsAndNotification(flags uint32, notification unsafe.Pointer) unsafe.Pointer
	MemoryCache() objectivec.IObject
	HasStartedWithErrorString(string_ []objectivec.IObject) bool
	TaskIsSelf() bool
	IoSurfaceDescriptions() objectivec.IObject
	ProcessDescription() objectivec.IObject
	IsCore() bool
	IsKernel() bool
	IsExclave() bool
	IsExclaveCore() bool
	IsExclaveKit() bool
	ExclaveType() uint64
	Dealloc()
	InitWithTask(task uint32) DvtVMUTask
	InitWithTaskIsGeneratedCorpse(task uint32, corpse bool) DvtVMUTask
	InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTask, error)
	TaskType() uint64
	CoreFilePath() string
	IsGeneratedCorpse() bool
	IsCorpse() bool
	IsDebuggable() bool
	IsRestricted() bool
}

// Init initializes the instance.
func (d DvtVMUTask) Init() DvtVMUTask {
	rv := objc.SendIfResponds[DvtVMUTask](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUTask) Autorelease() DvtVMUTask {
	rv := objc.SendIfResponds[DvtVMUTask](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUTask creates a new DvtVMUTask instance.
func NewDvtVMUTask() DvtVMUTask {
	class := getDvtVMUTaskClass()
	rv := objc.SendIfResponds[DvtVMUTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUTaskWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTask, error) {
	var errorPtr objc.ID
	instance := getDvtVMUTaskClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUTask{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUTask{}, objc.ErrInitFailed
	}
	return DvtVMUTaskFromID(rv), nil
}

func NewDVT_VMUTaskWithTask(task uint32) DvtVMUTask {
	instance := getDvtVMUTaskClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUTaskFromID(rv)
}

func NewDVT_VMUTaskWithTaskIsGeneratedCorpse(task uint32, corpse bool) DvtVMUTask {
	instance := getDvtVMUTaskClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:isGeneratedCorpse:"), task, corpse)
	return DvtVMUTaskFromID(rv)
}

func (d DvtVMUTask) CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError(options uint32, seconds uint64, ancestor *bool, time uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("createAnalysisTaskWithOptions:timeLimitInSeconds:outTargetIsAncestor:forkCorpseRetryTime:error:"), options, seconds, ancestor, time, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUTask) TaskPort() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("taskPort"))
	return rv
}
func (d DvtVMUTask) Pid() int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUTask) IsTranslated() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTranslated"))
	return rv
}
func (d DvtVMUTask) TaskDyldSharedCacheRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("taskDyldSharedCacheRange"))
	return rv
}
func (d DvtVMUTask) AddressIsInSharedCache(cache uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("addressIsInSharedCache:"), cache)
	return rv
}
func (d DvtVMUTask) RangeIsInSharedCache(cache unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("rangeIsInSharedCache:"), cache)
	return rv
}
func (d DvtVMUTask) CreateSymbolicatorWithFlagsAndNotification(flags uint32, notification unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("createSymbolicatorWithFlags:andNotification:"), flags, notification)
	return rv
}
func (d DvtVMUTask) MemoryCache() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("memoryCache"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTask) HasStartedWithErrorString(string_ []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasStartedWithErrorString:"), objectivec.IObjectSliceToNSArray(string_))
	return rv
}
func (d DvtVMUTask) TaskIsSelf() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("taskIsSelf"))
	return rv
}
func (d DvtVMUTask) IoSurfaceDescriptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ioSurfaceDescriptions"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTask) ProcessDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processDescription"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTask) IsCore() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCore"))
	return rv
}
func (d DvtVMUTask) IsKernel() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isKernel"))
	return rv
}
func (d DvtVMUTask) IsExclave() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isExclave"))
	return rv
}
func (d DvtVMUTask) IsExclaveCore() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isExclaveCore"))
	return rv
}
func (d DvtVMUTask) IsExclaveKit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isExclaveKit"))
	return rv
}
func (d DvtVMUTask) ExclaveType() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("exclaveType"))
	return rv
}
func (d DvtVMUTask) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUTask) InitWithTask(task uint32) DvtVMUTask {
	rv := objc.SendIfResponds[DvtVMUTask](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (d DvtVMUTask) InitWithTaskIsGeneratedCorpse(task uint32, corpse bool) DvtVMUTask {
	rv := objc.SendIfResponds[DvtVMUTask](d.ID, objc.Sel("initWithTask:isGeneratedCorpse:"), task, corpse)
	return rv
}
func (d DvtVMUTask) InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTask, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DvtVMUTask), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUTaskFromID(rv), nil

}

func (d DvtVMUTask) TaskType() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("taskType"))
	return rv
}
func (d DvtVMUTask) CoreFilePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("coreFilePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTask) IsGeneratedCorpse() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isGeneratedCorpse"))
	return rv
}
func (d DvtVMUTask) IsCorpse() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCorpse"))
	return rv
}
func (d DvtVMUTask) IsDebuggable() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDebuggable"))
	return rv
}
func (d DvtVMUTask) IsRestricted() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRestricted"))
	return rv
}
