// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [DvtVMUTask.AddressIsInSharedCache]
//   - [DvtVMUTask.CoreFilePath]
//   - [DvtVMUTask.CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError]
//   - [DvtVMUTask.CreateSymbolicatorWithFlagsAndNotification]
//   - [DvtVMUTask.ExclaveType]
//   - [DvtVMUTask.HasStartedWithErrorString]
//   - [DvtVMUTask.IoSurfaceDescriptions]
//   - [DvtVMUTask.IsCore]
//   - [DvtVMUTask.IsCorpse]
//   - [DvtVMUTask.IsDebuggable]
//   - [DvtVMUTask.IsExclave]
//   - [DvtVMUTask.IsExclaveCore]
//   - [DvtVMUTask.IsExclaveKit]
//   - [DvtVMUTask.IsGeneratedCorpse]
//   - [DvtVMUTask.IsKernel]
//   - [DvtVMUTask.IsRestricted]
//   - [DvtVMUTask.IsSimulator]
//   - [DvtVMUTask.IsTranslated]
//   - [DvtVMUTask.MemoryCache]
//   - [DvtVMUTask.Pid]
//   - [DvtVMUTask.ProcessDescription]
//   - [DvtVMUTask.RangeIsInSharedCache]
//   - [DvtVMUTask.TaskDyldSharedCacheRange]
//   - [DvtVMUTask.TaskIsSelf]
//   - [DvtVMUTask.TaskPort]
//   - [DvtVMUTask.TaskType]
//   - [DvtVMUTask.InitWithCorePathOriginalBinaryPathsError]
//   - [DvtVMUTask.InitWithTask]
//   - [DvtVMUTask.InitWithTaskIsGeneratedCorpse]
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
//   - [IDvtVMUTask.AddressIsInSharedCache]
//   - [IDvtVMUTask.CoreFilePath]
//   - [IDvtVMUTask.CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError]
//   - [IDvtVMUTask.CreateSymbolicatorWithFlagsAndNotification]
//   - [IDvtVMUTask.ExclaveType]
//   - [IDvtVMUTask.HasStartedWithErrorString]
//   - [IDvtVMUTask.IoSurfaceDescriptions]
//   - [IDvtVMUTask.IsCore]
//   - [IDvtVMUTask.IsCorpse]
//   - [IDvtVMUTask.IsDebuggable]
//   - [IDvtVMUTask.IsExclave]
//   - [IDvtVMUTask.IsExclaveCore]
//   - [IDvtVMUTask.IsExclaveKit]
//   - [IDvtVMUTask.IsGeneratedCorpse]
//   - [IDvtVMUTask.IsKernel]
//   - [IDvtVMUTask.IsRestricted]
//   - [IDvtVMUTask.IsSimulator]
//   - [IDvtVMUTask.IsTranslated]
//   - [IDvtVMUTask.MemoryCache]
//   - [IDvtVMUTask.Pid]
//   - [IDvtVMUTask.ProcessDescription]
//   - [IDvtVMUTask.RangeIsInSharedCache]
//   - [IDvtVMUTask.TaskDyldSharedCacheRange]
//   - [IDvtVMUTask.TaskIsSelf]
//   - [IDvtVMUTask.TaskPort]
//   - [IDvtVMUTask.TaskType]
//   - [IDvtVMUTask.InitWithCorePathOriginalBinaryPathsError]
//   - [IDvtVMUTask.InitWithTask]
//   - [IDvtVMUTask.InitWithTaskIsGeneratedCorpse]
type IDvtVMUTask interface {
	objectivec.IObject

	// Topic: Methods

	AddressIsInSharedCache(cache uint64) bool
	CoreFilePath() string
	CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError(options uint32, seconds uint64, ancestor *bool, time uint64) (objectivec.IObject, error)
	CreateSymbolicatorWithFlagsAndNotification(flags uint32, notification VoidHandler) CSTypeRef
	ExclaveType() uint64
	HasStartedWithErrorString(string_ *objc.ID) bool
	IoSurfaceDescriptions() objectivec.IObject
	IsCore() bool
	IsCorpse() bool
	IsDebuggable() bool
	IsExclave() bool
	IsExclaveCore() bool
	IsExclaveKit() bool
	IsGeneratedCorpse() bool
	IsKernel() bool
	IsRestricted() bool
	IsSimulator() bool
	IsTranslated() bool
	MemoryCache() objectivec.IObject
	Pid() int32
	ProcessDescription() objectivec.IObject
	RangeIsInSharedCache(cache VMURange) bool
	TaskDyldSharedCacheRange() VMURange
	TaskIsSelf() bool
	TaskPort() uint32
	TaskType() uint64
	InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTask, error)
	InitWithTask(task uint32) DvtVMUTask
	InitWithTaskIsGeneratedCorpse(task uint32, corpse bool) DvtVMUTask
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

func NewDvtVMUTaskWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTask, error) {
	var errorPtr objc.ID
	instance := getDvtVMUTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTask{}, &objc.UnrecognizedSelectorError{Selector: "initWithCorePath:originalBinaryPaths:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUTask{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUTask{}, objc.ErrInitFailed
	}
	return DvtVMUTaskFromID(rv), nil
}

func NewDvtVMUTaskWithTask(task uint32) DvtVMUTask {
	instance := getDvtVMUTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUTaskFromID(rv)
}

func NewDvtVMUTaskWithTaskIsGeneratedCorpse(task uint32, corpse bool) DvtVMUTask {
	instance := getDvtVMUTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:isGeneratedCorpse:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:isGeneratedCorpse:"), task, corpse)
	return DvtVMUTaskFromID(rv)
}

func (d DvtVMUTask) AddressIsInSharedCache(cache uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("addressIsInSharedCache:"), cache)
	return rv
}
func (d DvtVMUTask) CreateAnalysisTaskWithOptionsTimeLimitInSecondsOutTargetIsAncestorForkCorpseRetryTimeError(options uint32, seconds uint64, ancestor *bool, time uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createAnalysisTaskWithOptions:timeLimitInSeconds:outTargetIsAncestor:forkCorpseRetryTime:error:"), options, seconds, ancestor, time, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUTask) CreateSymbolicatorWithFlagsAndNotification(flags uint32, notification VoidHandler) CSTypeRef {
	_block1, _cleanup1 := NewVoidBlock(notification)
	defer _cleanup1()
	rv := objc.SendIfResponds[CSTypeRef](d.ID, objc.Sel("createSymbolicatorWithFlags:andNotification:"), flags, _block1)
	return CSTypeRef(rv)
}
func (d DvtVMUTask) ExclaveType() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("exclaveType"))
	return rv
}
func (d DvtVMUTask) HasStartedWithErrorString(string_ *objc.ID) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasStartedWithErrorString:"), unsafe.Pointer(string_))
	return rv
}
func (d DvtVMUTask) IoSurfaceDescriptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ioSurfaceDescriptions"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTask) IsCore() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCore"))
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
func (d DvtVMUTask) IsKernel() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isKernel"))
	return rv
}
func (d DvtVMUTask) IsTranslated() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTranslated"))
	return rv
}
func (d DvtVMUTask) MemoryCache() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("memoryCache"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTask) Pid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUTask) ProcessDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processDescription"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTask) RangeIsInSharedCache(cache VMURange) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("rangeIsInSharedCache:"), cache)
	return rv
}
func (d DvtVMUTask) TaskDyldSharedCacheRange() VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("taskDyldSharedCacheRange"))
	return VMURange(rv)
}
func (d DvtVMUTask) TaskIsSelf() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("taskIsSelf"))
	return rv
}
func (d DvtVMUTask) TaskPort() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("taskPort"))
	return rv
}
func (d DvtVMUTask) InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTask, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(DvtVMUTask), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUTaskFromID(rv), nil

}
func (d DvtVMUTask) InitWithTask(task uint32) DvtVMUTask {
	rv := objc.SendIfResponds[DvtVMUTask](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (d DvtVMUTask) InitWithTaskIsGeneratedCorpse(task uint32, corpse bool) DvtVMUTask {
	rv := objc.SendIfResponds[DvtVMUTask](d.ID, objc.Sel("initWithTask:isGeneratedCorpse:"), task, corpse)
	return rv
}

func (d DvtVMUTask) CoreFilePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("coreFilePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTask) IsCorpse() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCorpse"))
	return rv
}
func (d DvtVMUTask) IsDebuggable() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDebuggable"))
	return rv
}
func (d DvtVMUTask) IsGeneratedCorpse() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isGeneratedCorpse"))
	return rv
}
func (d DvtVMUTask) IsRestricted() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRestricted"))
	return rv
}
func (d DvtVMUTask) IsSimulator() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSimulator"))
	return rv
}
func (d DvtVMUTask) TaskType() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("taskType"))
	return rv
}

// CreateSymbolicatorWithFlagsAndNotificationSync is a synchronous wrapper around [DvtVMUTask.CreateSymbolicatorWithFlagsAndNotification].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTask) CreateSymbolicatorWithFlagsAndNotificationSync(ctx context.Context, flags uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.CreateSymbolicatorWithFlagsAndNotification(flags, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
