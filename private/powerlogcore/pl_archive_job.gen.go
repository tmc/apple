// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLArchiveJob] class.
var (
	_PLArchiveJobClass     PLArchiveJobClass
	_PLArchiveJobClassOnce sync.Once
)

func getPLArchiveJobClass() PLArchiveJobClass {
	_PLArchiveJobClassOnce.Do(func() {
		_PLArchiveJobClass = PLArchiveJobClass{class: objc.GetClass("PLArchiveJob")}
	})
	return _PLArchiveJobClass
}

// GetPLArchiveJobClass returns the class object for PLArchiveJob.
func GetPLArchiveJobClass() PLArchiveJobClass {
	return getPLArchiveJobClass()
}

type PLArchiveJobClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLArchiveJobClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLArchiveJobClass) Alloc() PLArchiveJob {
	rv := objc.SendIfResponds[PLArchiveJob](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLArchiveJob.Run]
//   - [PLArchiveJob.Recover]
//   - [PLArchiveJob.RecoverCompress]
//   - [PLArchiveJob.RecoverCopy]
//   - [PLArchiveJob.RecoverTrim]
//   - [PLArchiveJob.StageCompress]
//   - [PLArchiveJob.StageCopy]
//   - [PLArchiveJob.StageRemove]
//   - [PLArchiveJob.StageStart]
//   - [PLArchiveJob.StageTrim]
//   - [PLArchiveJob.StartWatchdog]
//   - [PLArchiveJob.StopWatchdog]
//   - [PLArchiveJob.InitWithManagerAndArchiveEntry]
//   - [PLArchiveJob.Watchdog]
//   - [PLArchiveJob.SetWatchdog]
//   - [PLArchiveJob.Manager]
//   - [PLArchiveJob.SetManager]
//   - [PLArchiveJob.ArchiveEntry]
//   - [PLArchiveJob.SetArchiveEntry]
//   - [PLArchiveJob.Stage]
//   - [PLArchiveJob.SetStage]
//   - [PLArchiveJob.NumAttempts]
//   - [PLArchiveJob.SetNumAttempts]
type PLArchiveJob struct {
	objectivec.Object
}

// PLArchiveJobFromID constructs a [PLArchiveJob] from an objc.ID.
func PLArchiveJobFromID(id objc.ID) PLArchiveJob {
	return PLArchiveJob{objectivec.Object{ID: id}}
}

// Ensure PLArchiveJob implements IPLArchiveJob.
var _ IPLArchiveJob = PLArchiveJob{}

// An interface definition for the [PLArchiveJob] class.
//
// # Methods
//
//   - [IPLArchiveJob.Run]
//   - [IPLArchiveJob.Recover]
//   - [IPLArchiveJob.RecoverCompress]
//   - [IPLArchiveJob.RecoverCopy]
//   - [IPLArchiveJob.RecoverTrim]
//   - [IPLArchiveJob.StageCompress]
//   - [IPLArchiveJob.StageCopy]
//   - [IPLArchiveJob.StageRemove]
//   - [IPLArchiveJob.StageStart]
//   - [IPLArchiveJob.StageTrim]
//   - [IPLArchiveJob.StartWatchdog]
//   - [IPLArchiveJob.StopWatchdog]
//   - [IPLArchiveJob.InitWithManagerAndArchiveEntry]
//   - [IPLArchiveJob.Watchdog]
//   - [IPLArchiveJob.SetWatchdog]
//   - [IPLArchiveJob.Manager]
//   - [IPLArchiveJob.SetManager]
//   - [IPLArchiveJob.ArchiveEntry]
//   - [IPLArchiveJob.SetArchiveEntry]
//   - [IPLArchiveJob.Stage]
//   - [IPLArchiveJob.SetStage]
//   - [IPLArchiveJob.NumAttempts]
//   - [IPLArchiveJob.SetNumAttempts]
type IPLArchiveJob interface {
	objectivec.IObject

	// Topic: Methods

	Run()
	Recover()
	RecoverCompress()
	RecoverCopy()
	RecoverTrim()
	StageCompress()
	StageCopy()
	StageRemove()
	StageStart()
	StageTrim()
	StartWatchdog()
	StopWatchdog()
	InitWithManagerAndArchiveEntry(manager objectivec.IObject, entry objectivec.IObject) PLArchiveJob
	Watchdog() IPLTimer
	SetWatchdog(value IPLTimer)
	Manager() unsafe.Pointer
	SetManager(value unsafe.Pointer)
	ArchiveEntry() IPLArchiveEntry
	SetArchiveEntry(value IPLArchiveEntry)
	Stage() int64
	SetStage(value int64)
	NumAttempts() uint64
	SetNumAttempts(value uint64)
}

// Init initializes the instance.
func (p PLArchiveJob) Init() PLArchiveJob {
	rv := objc.SendIfResponds[PLArchiveJob](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLArchiveJob) Autorelease() PLArchiveJob {
	rv := objc.SendIfResponds[PLArchiveJob](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLArchiveJob creates a new PLArchiveJob instance.
func NewPLArchiveJob() PLArchiveJob {
	class := getPLArchiveJobClass()
	rv := objc.SendIfResponds[PLArchiveJob](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLArchiveJobWithManagerAndArchiveEntry(manager objectivec.IObject, entry objectivec.IObject) PLArchiveJob {
	instance := getPLArchiveJobClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithManager:andArchiveEntry:"), manager, entry)
	return PLArchiveJobFromID(rv)
}

func (p PLArchiveJob) Run() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("run"))
}
func (p PLArchiveJob) Recover() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("recover"))
}
func (p PLArchiveJob) RecoverCompress() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("recoverCompress"))
}
func (p PLArchiveJob) RecoverCopy() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("recoverCopy"))
}
func (p PLArchiveJob) RecoverTrim() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("recoverTrim"))
}
func (p PLArchiveJob) StageCompress() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stageCompress"))
}
func (p PLArchiveJob) StageCopy() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stageCopy"))
}
func (p PLArchiveJob) StageRemove() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stageRemove"))
}
func (p PLArchiveJob) StageStart() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stageStart"))
}
func (p PLArchiveJob) StageTrim() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stageTrim"))
}
func (p PLArchiveJob) StartWatchdog() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startWatchdog"))
}
func (p PLArchiveJob) StopWatchdog() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stopWatchdog"))
}
func (p PLArchiveJob) InitWithManagerAndArchiveEntry(manager objectivec.IObject, entry objectivec.IObject) PLArchiveJob {
	rv := objc.SendIfResponds[PLArchiveJob](p.ID, objc.Sel("initWithManager:andArchiveEntry:"), manager, entry)
	return rv
}

func (_PLArchiveJobClass PLArchiveJobClass) StorageQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveJobClass.class), objc.Sel("storageQueue"))
	return objectivec.Object{ID: rv}
}
func (_PLArchiveJobClass PLArchiveJobClass) RecoverSelectorForStage(stage int64) objectivec.SEL {
	rv := objc.SendIfResponds[objc.SEL](objc.ID(_PLArchiveJobClass.class), objc.Sel("recoverSelectorForStage:"), stage)
	return objectivec.SEL(rv)
}
func (_PLArchiveJobClass PLArchiveJobClass) RunSelectorForStage(stage int64) objectivec.SEL {
	rv := objc.SendIfResponds[objc.SEL](objc.ID(_PLArchiveJobClass.class), objc.Sel("runSelectorForStage:"), stage)
	return objectivec.SEL(rv)
}

func (p PLArchiveJob) Watchdog() IPLTimer {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("watchdog"))
	return PLTimerFromID(objc.ID(rv))
}
func (p PLArchiveJob) SetWatchdog(value IPLTimer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWatchdog:"), value)
}
func (p PLArchiveJob) Manager() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("manager"))
	return rv
}
func (p PLArchiveJob) SetManager(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setManager:"), value)
}
func (p PLArchiveJob) ArchiveEntry() IPLArchiveEntry {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("archiveEntry"))
	return PLArchiveEntryFromID(objc.ID(rv))
}
func (p PLArchiveJob) SetArchiveEntry(value IPLArchiveEntry) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setArchiveEntry:"), value)
}
func (p PLArchiveJob) Stage() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("stage"))
	return rv
}
func (p PLArchiveJob) SetStage(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStage:"), value)
}
func (p PLArchiveJob) NumAttempts() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("numAttempts"))
	return rv
}
func (p PLArchiveJob) SetNumAttempts(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setNumAttempts:"), value)
}
