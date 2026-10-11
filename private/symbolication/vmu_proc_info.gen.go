// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUProcInfo] class.
var (
	_VMUProcInfoClass     VMUProcInfoClass
	_VMUProcInfoClassOnce sync.Once
)

func getVMUProcInfoClass() VMUProcInfoClass {
	_VMUProcInfoClassOnce.Do(func() {
		_VMUProcInfoClass = VMUProcInfoClass{class: objc.GetClass("VMUProcInfo")}
	})
	return _VMUProcInfoClass
}

// GetVMUProcInfoClass returns the class object for VMUProcInfo.
func GetVMUProcInfoClass() VMUProcInfoClass {
	return getVMUProcInfoClass()
}

type VMUProcInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUProcInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUProcInfoClass) Alloc() VMUProcInfo {
	rv := objc.SendIfResponds[VMUProcInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUProcInfo.Ppid]
//   - [VMUProcInfo.IsZombie]
//   - [VMUProcInfo.Signal]
//   - [VMUProcInfo.CompareByUserAppName]
//   - [VMUProcInfo.UserAppName]
//   - [VMUProcInfo._infoFromCommandLine]
//   - [VMUProcInfo.FirstArgument]
//   - [VMUProcInfo.IsRunning]
//   - [VMUProcInfo.PlatformName]
//   - [VMUProcInfo.Arguments]
//   - [VMUProcInfo.IsMachO]
//   - [VMUProcInfo.CompareByName]
//   - [VMUProcInfo.IsNative]
//   - [VMUProcInfo.IsApp]
//   - [VMUProcInfo.Name]
//   - [VMUProcInfo.StartTime]
//   - [VMUProcInfo.Terminate]
//   - [VMUProcInfo.Platform]
//   - [VMUProcInfo.EnvVars]
//   - [VMUProcInfo.Compare]
//   - [VMUProcInfo.ProcTableName]
//   - [VMUProcInfo.Task]
//   - [VMUProcInfo.RequestedAppName]
//   - [VMUProcInfo.IsCFM]
//   - [VMUProcInfo.RealAppName]
//   - [VMUProcInfo.CpuType]
//   - [VMUProcInfo.ValueForEnvVar]
//   - [VMUProcInfo.Pid]
//   - [VMUProcInfo.Dealloc]
//   - [VMUProcInfo.Update]
//   - [VMUProcInfo.InitWithPid]
//   - [VMUProcInfo.InitWithVMUTask]
//   - [VMUProcInfo.InitWithTask]
//   - [VMUProcInfo.ShouldAnalyzeWithCorpse]
//   - [VMUProcInfo.IsSemiCriticalProcess]
//   - [VMUProcInfo.IsSemiCriticalProcessWithNoTimeLimit]
type VMUProcInfo struct {
	objectivec.Object
}

// VMUProcInfoFromID constructs a [VMUProcInfo] from an objc.ID.
func VMUProcInfoFromID(id objc.ID) VMUProcInfo {
	return VMUProcInfo{objectivec.Object{ID: id}}
}

// Ensure VMUProcInfo implements IVMUProcInfo.
var _ IVMUProcInfo = VMUProcInfo{}

// An interface definition for the [VMUProcInfo] class.
//
// # Methods
//
//   - [IVMUProcInfo.Ppid]
//   - [IVMUProcInfo.IsZombie]
//   - [IVMUProcInfo.Signal]
//   - [IVMUProcInfo.CompareByUserAppName]
//   - [IVMUProcInfo.UserAppName]
//   - [IVMUProcInfo._infoFromCommandLine]
//   - [IVMUProcInfo.FirstArgument]
//   - [IVMUProcInfo.IsRunning]
//   - [IVMUProcInfo.PlatformName]
//   - [IVMUProcInfo.Arguments]
//   - [IVMUProcInfo.IsMachO]
//   - [IVMUProcInfo.CompareByName]
//   - [IVMUProcInfo.IsNative]
//   - [IVMUProcInfo.IsApp]
//   - [IVMUProcInfo.Name]
//   - [IVMUProcInfo.StartTime]
//   - [IVMUProcInfo.Terminate]
//   - [IVMUProcInfo.Platform]
//   - [IVMUProcInfo.EnvVars]
//   - [IVMUProcInfo.Compare]
//   - [IVMUProcInfo.ProcTableName]
//   - [IVMUProcInfo.Task]
//   - [IVMUProcInfo.RequestedAppName]
//   - [IVMUProcInfo.IsCFM]
//   - [IVMUProcInfo.RealAppName]
//   - [IVMUProcInfo.CpuType]
//   - [IVMUProcInfo.ValueForEnvVar]
//   - [IVMUProcInfo.Pid]
//   - [IVMUProcInfo.Dealloc]
//   - [IVMUProcInfo.Update]
//   - [IVMUProcInfo.InitWithPid]
//   - [IVMUProcInfo.InitWithVMUTask]
//   - [IVMUProcInfo.InitWithTask]
//   - [IVMUProcInfo.ShouldAnalyzeWithCorpse]
//   - [IVMUProcInfo.IsSemiCriticalProcess]
//   - [IVMUProcInfo.IsSemiCriticalProcessWithNoTimeLimit]
type IVMUProcInfo interface {
	objectivec.IObject

	// Topic: Methods

	Ppid() int
	IsZombie() bool
	Signal(signal int) bool
	CompareByUserAppName(name objectivec.IObject) int64
	UserAppName() objectivec.IObject
	_infoFromCommandLine(line int) objectivec.IObject
	FirstArgument() objectivec.IObject
	IsRunning() bool
	PlatformName() objectivec.IObject
	Arguments() objectivec.IObject
	IsMachO() bool
	CompareByName(name objectivec.IObject) int64
	IsNative() bool
	IsApp() bool
	Name() objectivec.IObject
	StartTime() unsafe.Pointer
	Terminate() bool
	Platform() uint32
	EnvVars() objectivec.IObject
	Compare(compare objectivec.IObject) int64
	ProcTableName() objectivec.IObject
	Task() uint32
	RequestedAppName() objectivec.IObject
	IsCFM() bool
	RealAppName() objectivec.IObject
	CpuType() int
	ValueForEnvVar(var_ objectivec.IObject) objectivec.IObject
	Pid() int
	Dealloc()
	Update()
	InitWithPid(pid int) VMUProcInfo
	InitWithVMUTask(vmutask objectivec.IObject) VMUProcInfo
	InitWithTask(task uint32) VMUProcInfo
	ShouldAnalyzeWithCorpse() bool
	IsSemiCriticalProcess() bool
	IsSemiCriticalProcessWithNoTimeLimit() bool
}

// Init initializes the instance.
func (v VMUProcInfo) Init() VMUProcInfo {
	rv := objc.SendIfResponds[VMUProcInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUProcInfo) Autorelease() VMUProcInfo {
	rv := objc.SendIfResponds[VMUProcInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUProcInfo creates a new VMUProcInfo instance.
func NewVMUProcInfo() VMUProcInfo {
	class := getVMUProcInfoClass()
	rv := objc.SendIfResponds[VMUProcInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUProcInfoWithPid(pid int) VMUProcInfo {
	instance := getVMUProcInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:"), pid)
	return VMUProcInfoFromID(rv)
}

func NewVMUProcInfoWithTask(task uint32) VMUProcInfo {
	instance := getVMUProcInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUProcInfoFromID(rv)
}

func NewVMUProcInfoWithVMUTask(vmutask objectivec.IObject) VMUProcInfo {
	instance := getVMUProcInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:"), vmutask)
	return VMUProcInfoFromID(rv)
}

func (v VMUProcInfo) Ppid() int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("ppid"))
	return rv
}
func (v VMUProcInfo) IsZombie() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isZombie"))
	return rv
}
func (v VMUProcInfo) Signal(signal int) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("signal:"), signal)
	return rv
}
func (v VMUProcInfo) CompareByUserAppName(name objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("compareByUserAppName:"), name)
	return rv
}
func (v VMUProcInfo) UserAppName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("userAppName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) _infoFromCommandLine(line int) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_infoFromCommandLine:"), line)
	return objectivec.Object{ID: rv}
}

// InfoFromCommandLine is an exported wrapper for the private method _infoFromCommandLine.
func (v VMUProcInfo) InfoFromCommandLine(line int) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_infoFromCommandLine:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_infoFromCommandLine:"}
		return nil, err
	}
	return v._infoFromCommandLine(line), nil
}

// CanInfoFromCommandLine reports whether the receiver responds to the private selector _infoFromCommandLine:.
func (v VMUProcInfo) CanInfoFromCommandLine() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_infoFromCommandLine:"))
}
func (v VMUProcInfo) FirstArgument() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("firstArgument"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) IsRunning() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isRunning"))
	return rv
}
func (v VMUProcInfo) PlatformName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("platformName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) Arguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("arguments"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) IsMachO() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isMachO"))
	return rv
}
func (v VMUProcInfo) CompareByName(name objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("compareByName:"), name)
	return rv
}
func (v VMUProcInfo) IsNative() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isNative"))
	return rv
}
func (v VMUProcInfo) IsApp() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isApp"))
	return rv
}
func (v VMUProcInfo) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) StartTime() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("startTime"))
	return rv
}
func (v VMUProcInfo) Terminate() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("terminate"))
	return rv
}
func (v VMUProcInfo) Platform() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("platform"))
	return rv
}
func (v VMUProcInfo) EnvVars() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("envVars"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) Compare(compare objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("compare:"), compare)
	return rv
}
func (v VMUProcInfo) ProcTableName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("procTableName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) Task() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("task"))
	return rv
}
func (v VMUProcInfo) RequestedAppName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("requestedAppName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) IsCFM() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isCFM"))
	return rv
}
func (v VMUProcInfo) RealAppName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("realAppName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) CpuType() int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("cpuType"))
	return rv
}
func (v VMUProcInfo) ValueForEnvVar(var_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("valueForEnvVar:"), var_)
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) Pid() int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("pid"))
	return rv
}
func (v VMUProcInfo) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUProcInfo) Update() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("update"))
}
func (v VMUProcInfo) InitWithPid(pid int) VMUProcInfo {
	rv := objc.SendIfResponds[VMUProcInfo](v.ID, objc.Sel("initWithPid:"), pid)
	return rv
}
func (v VMUProcInfo) InitWithVMUTask(vmutask objectivec.IObject) VMUProcInfo {
	rv := objc.SendIfResponds[VMUProcInfo](v.ID, objc.Sel("initWithVMUTask:"), vmutask)
	return rv
}
func (v VMUProcInfo) InitWithTask(task uint32) VMUProcInfo {
	rv := objc.SendIfResponds[VMUProcInfo](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}

func (_VMUProcInfoClass VMUProcInfoClass) GetProcessIds() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUProcInfoClass.class), objc.Sel("getProcessIds"))
	return objectivec.Object{ID: rv}
}
func (_VMUProcInfoClass VMUProcInfoClass) ProcessParentId(id int) int {
	rv := objc.SendIfResponds[int](objc.ID(_VMUProcInfoClass.class), objc.Sel("processParentId:"), id)
	return rv
}

func (v VMUProcInfo) ShouldAnalyzeWithCorpse() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("shouldAnalyzeWithCorpse"))
	return rv
}
func (v VMUProcInfo) IsSemiCriticalProcess() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isSemiCriticalProcess"))
	return rv
}
func (v VMUProcInfo) IsSemiCriticalProcessWithNoTimeLimit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isSemiCriticalProcessWithNoTimeLimit"))
	return rv
}
