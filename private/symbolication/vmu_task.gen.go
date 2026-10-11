// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUTask] class.
var (
	_VMUTaskClass     VMUTaskClass
	_VMUTaskClassOnce sync.Once
)

func getVMUTaskClass() VMUTaskClass {
	_VMUTaskClassOnce.Do(func() {
		_VMUTaskClass = VMUTaskClass{class: objc.GetClass("VMUTask")}
	})
	return _VMUTaskClass
}

// GetVMUTaskClass returns the class object for VMUTask.
func GetVMUTaskClass() VMUTaskClass {
	return getVMUTaskClass()
}

type VMUTaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUTaskClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUTaskClass) Alloc() VMUTask {
	rv := objc.SendIfResponds[VMUTask](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUTask.IsTranslated]
//   - [VMUTask.IsKernel]
//   - [VMUTask.MemoryCache]
//   - [VMUTask.Pid]
//   - [VMUTask.TaskPort]
//   - [VMUTask.Dealloc]
//   - [VMUTask.ProcessDescription]
//   - [VMUTask.IsExclave]
//   - [VMUTask.AddressIsInSharedCache]
//   - [VMUTask.CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError]
//   - [VMUTask.CreateSymbolicatorWithFlagsAndNotification]
//   - [VMUTask.ExclaveType]
//   - [VMUTask.HasStartedWithErrorString]
//   - [VMUTask.IoSurfaceDescriptions]
//   - [VMUTask.IsCore]
//   - [VMUTask.IsExclaveCore]
//   - [VMUTask.IsExclaveKit]
//   - [VMUTask.RangeIsInSharedCache]
//   - [VMUTask.TaskDyldSharedCacheRange]
//   - [VMUTask.TaskIsSelf]
//   - [VMUTask.InitWithTask]
//   - [VMUTask.InitWithCorePathOriginalBinaryPathsError]
//   - [VMUTask.InitWithTaskIsGeneratedCorpse]
//   - [VMUTask.TaskType]
//   - [VMUTask.CoreFilePath]
//   - [VMUTask.IsGeneratedCorpse]
//   - [VMUTask.IsCorpse]
//   - [VMUTask.IsDebuggable]
//   - [VMUTask.IsRestricted]
type VMUTask struct {
	objectivec.Object
}

// VMUTaskFromID constructs a [VMUTask] from an objc.ID.
func VMUTaskFromID(id objc.ID) VMUTask {
	return VMUTask{objectivec.Object{ID: id}}
}

// Ensure VMUTask implements IVMUTask.
var _ IVMUTask = VMUTask{}

// An interface definition for the [VMUTask] class.
//
// # Methods
//
//   - [IVMUTask.IsTranslated]
//   - [IVMUTask.IsKernel]
//   - [IVMUTask.MemoryCache]
//   - [IVMUTask.Pid]
//   - [IVMUTask.TaskPort]
//   - [IVMUTask.Dealloc]
//   - [IVMUTask.ProcessDescription]
//   - [IVMUTask.IsExclave]
//   - [IVMUTask.AddressIsInSharedCache]
//   - [IVMUTask.CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError]
//   - [IVMUTask.CreateSymbolicatorWithFlagsAndNotification]
//   - [IVMUTask.ExclaveType]
//   - [IVMUTask.HasStartedWithErrorString]
//   - [IVMUTask.IoSurfaceDescriptions]
//   - [IVMUTask.IsCore]
//   - [IVMUTask.IsExclaveCore]
//   - [IVMUTask.IsExclaveKit]
//   - [IVMUTask.RangeIsInSharedCache]
//   - [IVMUTask.TaskDyldSharedCacheRange]
//   - [IVMUTask.TaskIsSelf]
//   - [IVMUTask.InitWithTask]
//   - [IVMUTask.InitWithCorePathOriginalBinaryPathsError]
//   - [IVMUTask.InitWithTaskIsGeneratedCorpse]
//   - [IVMUTask.TaskType]
//   - [IVMUTask.CoreFilePath]
//   - [IVMUTask.IsGeneratedCorpse]
//   - [IVMUTask.IsCorpse]
//   - [IVMUTask.IsDebuggable]
//   - [IVMUTask.IsRestricted]
type IVMUTask interface {
	objectivec.IObject

	// Topic: Methods

	IsTranslated() bool
	IsKernel() bool
	MemoryCache() objectivec.IObject
	Pid() int
	TaskPort() uint32
	Dealloc()
	ProcessDescription() objectivec.IObject
	IsExclave() bool
	AddressIsInSharedCache(cache uint64) bool
	CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError(options uint32, seconds uint64, ancestor *bool, time uint64) (objectivec.IObject, error)
	CreateSymbolicatorWithFlagsAndNotification(flags uint32, notification unsafe.Pointer) unsafe.Pointer
	ExclaveType() uint64
	HasStartedWithErrorString(string_ []objectivec.IObject) bool
	IoSurfaceDescriptions() objectivec.IObject
	IsCore() bool
	IsExclaveCore() bool
	IsExclaveKit() bool
	RangeIsInSharedCache(cache unsafe.Pointer) bool
	TaskDyldSharedCacheRange() unsafe.Pointer
	TaskIsSelf() bool
	InitWithTask(task uint32) VMUTask
	InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (VMUTask, error)
	InitWithTaskIsGeneratedCorpse(task uint32, corpse bool) VMUTask
	TaskType() uint64
	CoreFilePath() string
	IsGeneratedCorpse() bool
	IsCorpse() bool
	IsDebuggable() bool
	IsRestricted() bool
}

// Init initializes the instance.
func (v VMUTask) Init() VMUTask {
	rv := objc.SendIfResponds[VMUTask](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUTask) Autorelease() VMUTask {
	rv := objc.SendIfResponds[VMUTask](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUTask creates a new VMUTask instance.
func NewVMUTask() VMUTask {
	class := getVMUTaskClass()
	rv := objc.SendIfResponds[VMUTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUTaskWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (VMUTask, error) {
	var errorPtr objc.ID
	instance := getVMUTaskClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUTask{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUTask{}, objc.ErrInitFailed
	}
	return VMUTaskFromID(rv), nil
}

func NewVMUTaskWithTask(task uint32) VMUTask {
	instance := getVMUTaskClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUTaskFromID(rv)
}

func NewVMUTaskWithTaskIsGeneratedCorpse(task uint32, corpse bool) VMUTask {
	instance := getVMUTaskClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:isGeneratedCorpse:"), task, corpse)
	return VMUTaskFromID(rv)
}

func (v VMUTask) IsTranslated() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isTranslated"))
	return rv
}
func (v VMUTask) IsKernel() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isKernel"))
	return rv
}
func (v VMUTask) MemoryCache() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("memoryCache"))
	return objectivec.Object{ID: rv}
}
func (v VMUTask) Pid() int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("pid"))
	return rv
}
func (v VMUTask) TaskPort() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("taskPort"))
	return rv
}
func (v VMUTask) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUTask) ProcessDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processDescription"))
	return objectivec.Object{ID: rv}
}
func (v VMUTask) IsExclave() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isExclave"))
	return rv
}
func (v VMUTask) AddressIsInSharedCache(cache uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("addressIsInSharedCache:"), cache)
	return rv
}
func (v VMUTask) CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError(options uint32, seconds uint64, ancestor *bool, time uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](v.ID, objc.Sel("createAnalysisTaskWithOptions:timeLimitInSeconds:outTargetIsAncestor:forkCorpseRetryTime:error:"), options, seconds, ancestor, time, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (v VMUTask) CreateSymbolicatorWithFlagsAndNotification(flags uint32, notification unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("createSymbolicatorWithFlags:andNotification:"), flags, notification)
	return rv
}
func (v VMUTask) ExclaveType() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("exclaveType"))
	return rv
}
func (v VMUTask) HasStartedWithErrorString(string_ []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasStartedWithErrorString:"), objectivec.IObjectSliceToNSArray(string_))
	return rv
}
func (v VMUTask) IoSurfaceDescriptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ioSurfaceDescriptions"))
	return objectivec.Object{ID: rv}
}
func (v VMUTask) IsCore() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isCore"))
	return rv
}
func (v VMUTask) IsExclaveCore() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isExclaveCore"))
	return rv
}
func (v VMUTask) IsExclaveKit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isExclaveKit"))
	return rv
}
func (v VMUTask) RangeIsInSharedCache(cache unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("rangeIsInSharedCache:"), cache)
	return rv
}
func (v VMUTask) TaskDyldSharedCacheRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("taskDyldSharedCacheRange"))
	return rv
}
func (v VMUTask) TaskIsSelf() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("taskIsSelf"))
	return rv
}
func (v VMUTask) InitWithTask(task uint32) VMUTask {
	rv := objc.SendIfResponds[VMUTask](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (v VMUTask) InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (VMUTask, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](v.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUTask{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUTaskFromID(rv), nil

}
func (v VMUTask) InitWithTaskIsGeneratedCorpse(task uint32, corpse bool) VMUTask {
	rv := objc.SendIfResponds[VMUTask](v.ID, objc.Sel("initWithTask:isGeneratedCorpse:"), task, corpse)
	return rv
}

func (v VMUTask) TaskType() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("taskType"))
	return rv
}
func (v VMUTask) CoreFilePath() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("coreFilePath"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTask) IsGeneratedCorpse() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isGeneratedCorpse"))
	return rv
}
func (v VMUTask) IsCorpse() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isCorpse"))
	return rv
}
func (v VMUTask) IsDebuggable() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isDebuggable"))
	return rv
}
func (v VMUTask) IsRestricted() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isRestricted"))
	return rv
}
