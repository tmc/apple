// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/kernel"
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
//   - [VMUProcInfo._infoFromCommandLine]
//   - [VMUProcInfo.Arguments]
//   - [VMUProcInfo.Compare]
//   - [VMUProcInfo.CompareByName]
//   - [VMUProcInfo.CompareByUserAppName]
//   - [VMUProcInfo.CpuType]
//   - [VMUProcInfo.EnvVars]
//   - [VMUProcInfo.FirstArgument]
//   - [VMUProcInfo.IsApp]
//   - [VMUProcInfo.IsCFM]
//   - [VMUProcInfo.IsMachO]
//   - [VMUProcInfo.IsNative]
//   - [VMUProcInfo.IsRunning]
//   - [VMUProcInfo.IsSemiCriticalProcess]
//   - [VMUProcInfo.IsSemiCriticalProcessWithNoTimeLimit]
//   - [VMUProcInfo.IsZombie]
//   - [VMUProcInfo.Name]
//   - [VMUProcInfo.Pid]
//   - [VMUProcInfo.Platform]
//   - [VMUProcInfo.PlatformName]
//   - [VMUProcInfo.Ppid]
//   - [VMUProcInfo.ProcTableName]
//   - [VMUProcInfo.RealAppName]
//   - [VMUProcInfo.RequestedAppName]
//   - [VMUProcInfo.ShouldAnalyzeWithCorpse]
//   - [VMUProcInfo.Signal]
//   - [VMUProcInfo.StartTime]
//   - [VMUProcInfo.Task]
//   - [VMUProcInfo.Terminate]
//   - [VMUProcInfo.Update]
//   - [VMUProcInfo.UserAppName]
//   - [VMUProcInfo.ValueForEnvVar]
//   - [VMUProcInfo.InitWithPid]
//   - [VMUProcInfo.InitWithTask]
//   - [VMUProcInfo.InitWithVMUTask]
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
//   - [IVMUProcInfo._infoFromCommandLine]
//   - [IVMUProcInfo.Arguments]
//   - [IVMUProcInfo.Compare]
//   - [IVMUProcInfo.CompareByName]
//   - [IVMUProcInfo.CompareByUserAppName]
//   - [IVMUProcInfo.CpuType]
//   - [IVMUProcInfo.EnvVars]
//   - [IVMUProcInfo.FirstArgument]
//   - [IVMUProcInfo.IsApp]
//   - [IVMUProcInfo.IsCFM]
//   - [IVMUProcInfo.IsMachO]
//   - [IVMUProcInfo.IsNative]
//   - [IVMUProcInfo.IsRunning]
//   - [IVMUProcInfo.IsSemiCriticalProcess]
//   - [IVMUProcInfo.IsSemiCriticalProcessWithNoTimeLimit]
//   - [IVMUProcInfo.IsZombie]
//   - [IVMUProcInfo.Name]
//   - [IVMUProcInfo.Pid]
//   - [IVMUProcInfo.Platform]
//   - [IVMUProcInfo.PlatformName]
//   - [IVMUProcInfo.Ppid]
//   - [IVMUProcInfo.ProcTableName]
//   - [IVMUProcInfo.RealAppName]
//   - [IVMUProcInfo.RequestedAppName]
//   - [IVMUProcInfo.ShouldAnalyzeWithCorpse]
//   - [IVMUProcInfo.Signal]
//   - [IVMUProcInfo.StartTime]
//   - [IVMUProcInfo.Task]
//   - [IVMUProcInfo.Terminate]
//   - [IVMUProcInfo.Update]
//   - [IVMUProcInfo.UserAppName]
//   - [IVMUProcInfo.ValueForEnvVar]
//   - [IVMUProcInfo.InitWithPid]
//   - [IVMUProcInfo.InitWithTask]
//   - [IVMUProcInfo.InitWithVMUTask]
type IVMUProcInfo interface {
	objectivec.IObject

	// Topic: Methods

	_infoFromCommandLine(line int32) objectivec.IObject
	Arguments() objectivec.IObject
	Compare(compare objectivec.IObject) int64
	CompareByName(name objectivec.IObject) int64
	CompareByUserAppName(name objectivec.IObject) int64
	CpuType() int32
	EnvVars() objectivec.IObject
	FirstArgument() objectivec.IObject
	IsApp() bool
	IsCFM() bool
	IsMachO() bool
	IsNative() bool
	IsRunning() bool
	IsSemiCriticalProcess() bool
	IsSemiCriticalProcessWithNoTimeLimit() bool
	IsZombie() bool
	Name() objectivec.IObject
	Pid() int32
	Platform() uint32
	PlatformName() objectivec.IObject
	Ppid() int32
	ProcTableName() objectivec.IObject
	RealAppName() objectivec.IObject
	RequestedAppName() objectivec.IObject
	ShouldAnalyzeWithCorpse() bool
	Signal(signal int32) bool
	StartTime() kernel.Timeval
	Task() uint32
	Terminate() bool
	Update()
	UserAppName() objectivec.IObject
	ValueForEnvVar(var_ objectivec.IObject) objectivec.IObject
	InitWithPid(pid int32) VMUProcInfo
	InitWithTask(task uint32) VMUProcInfo
	InitWithVMUTask(vMUTask objectivec.IObject) VMUProcInfo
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

func NewVMUProcInfoWithPid(pid int32) VMUProcInfo {
	instance := getVMUProcInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPid:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:"), pid)
	return VMUProcInfoFromID(rv)
}

func NewVMUProcInfoWithTask(task uint32) VMUProcInfo {
	instance := getVMUProcInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUProcInfoFromID(rv)
}

func NewVMUProcInfoWithVMUTask(vMUTask objectivec.IObject) VMUProcInfo {
	instance := getVMUProcInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:"), vMUTask)
	return VMUProcInfoFromID(rv)
}

func (v VMUProcInfo) _infoFromCommandLine(line int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_infoFromCommandLine:"), line)
	return objectivec.Object{ID: rv}
}

// InfoFromCommandLine is an exported wrapper for the private method _infoFromCommandLine.
func (v VMUProcInfo) InfoFromCommandLine(line int32) (objectivec.IObject, error) {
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
func (v VMUProcInfo) Arguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("arguments"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) Compare(compare objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("compare:"), compare)
	return rv
}
func (v VMUProcInfo) CompareByName(name objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("compareByName:"), name)
	return rv
}
func (v VMUProcInfo) CompareByUserAppName(name objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("compareByUserAppName:"), name)
	return rv
}
func (v VMUProcInfo) CpuType() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("cpuType"))
	return rv
}
func (v VMUProcInfo) EnvVars() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("envVars"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) FirstArgument() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("firstArgument"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) IsApp() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isApp"))
	return rv
}
func (v VMUProcInfo) IsCFM() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isCFM"))
	return rv
}
func (v VMUProcInfo) IsMachO() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isMachO"))
	return rv
}
func (v VMUProcInfo) IsNative() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isNative"))
	return rv
}
func (v VMUProcInfo) IsRunning() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isRunning"))
	return rv
}
func (v VMUProcInfo) IsZombie() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isZombie"))
	return rv
}
func (v VMUProcInfo) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) Pid() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("pid"))
	return rv
}
func (v VMUProcInfo) Platform() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("platform"))
	return rv
}
func (v VMUProcInfo) PlatformName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("platformName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) Ppid() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("ppid"))
	return rv
}
func (v VMUProcInfo) ProcTableName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("procTableName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) RealAppName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("realAppName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) RequestedAppName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("requestedAppName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) Signal(signal int32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("signal:"), signal)
	return rv
}
func (v VMUProcInfo) StartTime() kernel.Timeval {
	rv := objc.SendIfResponds[kernel.Timeval](v.ID, objc.Sel("startTime"))
	return kernel.Timeval(rv)
}
func (v VMUProcInfo) Task() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("task"))
	return rv
}
func (v VMUProcInfo) Terminate() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("terminate"))
	return rv
}
func (v VMUProcInfo) Update() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("update"))
}
func (v VMUProcInfo) UserAppName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("userAppName"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) ValueForEnvVar(var_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("valueForEnvVar:"), var_)
	return objectivec.Object{ID: rv}
}
func (v VMUProcInfo) InitWithPid(pid int32) VMUProcInfo {
	rv := objc.SendIfResponds[VMUProcInfo](v.ID, objc.Sel("initWithPid:"), pid)
	return rv
}
func (v VMUProcInfo) InitWithTask(task uint32) VMUProcInfo {
	rv := objc.SendIfResponds[VMUProcInfo](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (v VMUProcInfo) InitWithVMUTask(vMUTask objectivec.IObject) VMUProcInfo {
	rv := objc.SendIfResponds[VMUProcInfo](v.ID, objc.Sel("initWithVMUTask:"), vMUTask)
	return rv
}

func (_VMUProcInfoClass VMUProcInfoClass) GetProcessIds() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUProcInfoClass.class), objc.Sel("getProcessIds"))
	return objectivec.Object{ID: rv}
}
func (_VMUProcInfoClass VMUProcInfoClass) ProcessParentId(id int32) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_VMUProcInfoClass.class), objc.Sel("processParentId:"), id)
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
func (v VMUProcInfo) ShouldAnalyzeWithCorpse() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("shouldAnalyzeWithCorpse"))
	return rv
}
