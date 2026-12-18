// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUProcInfo] class.
var (
	_DvtVMUProcInfoClass     DvtVMUProcInfoClass
	_DvtVMUProcInfoClassOnce sync.Once
)

func getDvtVMUProcInfoClass() DvtVMUProcInfoClass {
	_DvtVMUProcInfoClassOnce.Do(func() {
		_DvtVMUProcInfoClass = DvtVMUProcInfoClass{class: objc.GetClass("DVT_VMUProcInfo")}
	})
	return _DvtVMUProcInfoClass
}

// GetDvtVMUProcInfoClass returns the class object for DVT_VMUProcInfo.
func GetDvtVMUProcInfoClass() DvtVMUProcInfoClass {
	return getDvtVMUProcInfoClass()
}

type DvtVMUProcInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUProcInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUProcInfoClass) Alloc() DvtVMUProcInfo {
	rv := objc.SendIfResponds[DvtVMUProcInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUProcInfo._infoFromCommandLine]
//   - [DvtVMUProcInfo.Arguments]
//   - [DvtVMUProcInfo.Compare]
//   - [DvtVMUProcInfo.CompareByName]
//   - [DvtVMUProcInfo.CompareByUserAppName]
//   - [DvtVMUProcInfo.CpuType]
//   - [DvtVMUProcInfo.EnvVars]
//   - [DvtVMUProcInfo.FirstArgument]
//   - [DvtVMUProcInfo.IsApp]
//   - [DvtVMUProcInfo.IsCFM]
//   - [DvtVMUProcInfo.IsMachO]
//   - [DvtVMUProcInfo.IsNative]
//   - [DvtVMUProcInfo.IsRunning]
//   - [DvtVMUProcInfo.IsSemiCriticalProcess]
//   - [DvtVMUProcInfo.IsSemiCriticalProcessWithNoTimeLimit]
//   - [DvtVMUProcInfo.IsZombie]
//   - [DvtVMUProcInfo.Name]
//   - [DvtVMUProcInfo.Pid]
//   - [DvtVMUProcInfo.Platform]
//   - [DvtVMUProcInfo.PlatformName]
//   - [DvtVMUProcInfo.Ppid]
//   - [DvtVMUProcInfo.ProcTableName]
//   - [DvtVMUProcInfo.RealAppName]
//   - [DvtVMUProcInfo.RequestedAppName]
//   - [DvtVMUProcInfo.ShouldAnalyzeWithCorpse]
//   - [DvtVMUProcInfo.Signal]
//   - [DvtVMUProcInfo.StartTime]
//   - [DvtVMUProcInfo.Task]
//   - [DvtVMUProcInfo.Terminate]
//   - [DvtVMUProcInfo.Update]
//   - [DvtVMUProcInfo.UserAppName]
//   - [DvtVMUProcInfo.ValueForEnvVar]
//   - [DvtVMUProcInfo.InitWithPid]
//   - [DvtVMUProcInfo.InitWithTask]
//   - [DvtVMUProcInfo.InitWithVMUTask]
type DvtVMUProcInfo struct {
	objectivec.Object
}

// DvtVMUProcInfoFromID constructs a [DvtVMUProcInfo] from an objc.ID.
func DvtVMUProcInfoFromID(id objc.ID) DvtVMUProcInfo {
	return DvtVMUProcInfo{objectivec.Object{ID: id}}
}

// DVT_VMUProcInfoFromID is an alias for [DvtVMUProcInfoFromID] for cross-framework compatibility.
func DVT_VMUProcInfoFromID(id objc.ID) DvtVMUProcInfo { return DvtVMUProcInfoFromID(id) }

// Ensure DvtVMUProcInfo implements IDvtVMUProcInfo.
var _ IDvtVMUProcInfo = DvtVMUProcInfo{}

// An interface definition for the [DvtVMUProcInfo] class.
//
// # Methods
//
//   - [IDvtVMUProcInfo._infoFromCommandLine]
//   - [IDvtVMUProcInfo.Arguments]
//   - [IDvtVMUProcInfo.Compare]
//   - [IDvtVMUProcInfo.CompareByName]
//   - [IDvtVMUProcInfo.CompareByUserAppName]
//   - [IDvtVMUProcInfo.CpuType]
//   - [IDvtVMUProcInfo.EnvVars]
//   - [IDvtVMUProcInfo.FirstArgument]
//   - [IDvtVMUProcInfo.IsApp]
//   - [IDvtVMUProcInfo.IsCFM]
//   - [IDvtVMUProcInfo.IsMachO]
//   - [IDvtVMUProcInfo.IsNative]
//   - [IDvtVMUProcInfo.IsRunning]
//   - [IDvtVMUProcInfo.IsSemiCriticalProcess]
//   - [IDvtVMUProcInfo.IsSemiCriticalProcessWithNoTimeLimit]
//   - [IDvtVMUProcInfo.IsZombie]
//   - [IDvtVMUProcInfo.Name]
//   - [IDvtVMUProcInfo.Pid]
//   - [IDvtVMUProcInfo.Platform]
//   - [IDvtVMUProcInfo.PlatformName]
//   - [IDvtVMUProcInfo.Ppid]
//   - [IDvtVMUProcInfo.ProcTableName]
//   - [IDvtVMUProcInfo.RealAppName]
//   - [IDvtVMUProcInfo.RequestedAppName]
//   - [IDvtVMUProcInfo.ShouldAnalyzeWithCorpse]
//   - [IDvtVMUProcInfo.Signal]
//   - [IDvtVMUProcInfo.StartTime]
//   - [IDvtVMUProcInfo.Task]
//   - [IDvtVMUProcInfo.Terminate]
//   - [IDvtVMUProcInfo.Update]
//   - [IDvtVMUProcInfo.UserAppName]
//   - [IDvtVMUProcInfo.ValueForEnvVar]
//   - [IDvtVMUProcInfo.InitWithPid]
//   - [IDvtVMUProcInfo.InitWithTask]
//   - [IDvtVMUProcInfo.InitWithVMUTask]
type IDvtVMUProcInfo interface {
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
	InitWithPid(pid int32) DvtVMUProcInfo
	InitWithTask(task uint32) DvtVMUProcInfo
	InitWithVMUTask(vMUTask objectivec.IObject) DvtVMUProcInfo
}

// Init initializes the instance.
func (d DvtVMUProcInfo) Init() DvtVMUProcInfo {
	rv := objc.SendIfResponds[DvtVMUProcInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUProcInfo) Autorelease() DvtVMUProcInfo {
	rv := objc.SendIfResponds[DvtVMUProcInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUProcInfo creates a new DvtVMUProcInfo instance.
func NewDvtVMUProcInfo() DvtVMUProcInfo {
	class := getDvtVMUProcInfoClass()
	rv := objc.SendIfResponds[DvtVMUProcInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUProcInfoWithPid(pid int32) DvtVMUProcInfo {
	instance := getDvtVMUProcInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPid:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:"), pid)
	return DvtVMUProcInfoFromID(rv)
}

func NewDvtVMUProcInfoWithTask(task uint32) DvtVMUProcInfo {
	instance := getDvtVMUProcInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUProcInfoFromID(rv)
}

func NewDvtVMUProcInfoWithVMUTask(vMUTask objectivec.IObject) DvtVMUProcInfo {
	instance := getDvtVMUProcInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:"), vMUTask)
	return DvtVMUProcInfoFromID(rv)
}

func (d DvtVMUProcInfo) _infoFromCommandLine(line int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_infoFromCommandLine:"), line)
	return objectivec.Object{ID: rv}
}

// InfoFromCommandLine is an exported wrapper for the private method _infoFromCommandLine.
func (d DvtVMUProcInfo) InfoFromCommandLine(line int32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_infoFromCommandLine:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_infoFromCommandLine:"}
		return nil, err
	}
	return d._infoFromCommandLine(line), nil
}

// CanInfoFromCommandLine reports whether the receiver responds to the private selector _infoFromCommandLine:.
func (d DvtVMUProcInfo) CanInfoFromCommandLine() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_infoFromCommandLine:"))
}
func (d DvtVMUProcInfo) Arguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("arguments"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcInfo) Compare(compare objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("compare:"), compare)
	return rv
}
func (d DvtVMUProcInfo) CompareByName(name objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("compareByName:"), name)
	return rv
}
func (d DvtVMUProcInfo) CompareByUserAppName(name objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("compareByUserAppName:"), name)
	return rv
}
func (d DvtVMUProcInfo) CpuType() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("cpuType"))
	return rv
}
func (d DvtVMUProcInfo) EnvVars() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("envVars"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcInfo) FirstArgument() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("firstArgument"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcInfo) IsApp() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isApp"))
	return rv
}
func (d DvtVMUProcInfo) IsCFM() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCFM"))
	return rv
}
func (d DvtVMUProcInfo) IsMachO() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMachO"))
	return rv
}
func (d DvtVMUProcInfo) IsNative() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isNative"))
	return rv
}
func (d DvtVMUProcInfo) IsRunning() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRunning"))
	return rv
}
func (d DvtVMUProcInfo) IsZombie() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isZombie"))
	return rv
}
func (d DvtVMUProcInfo) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcInfo) Pid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUProcInfo) Platform() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("platform"))
	return rv
}
func (d DvtVMUProcInfo) PlatformName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("platformName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcInfo) Ppid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("ppid"))
	return rv
}
func (d DvtVMUProcInfo) ProcTableName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("procTableName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcInfo) RealAppName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("realAppName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcInfo) RequestedAppName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("requestedAppName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcInfo) Signal(signal int32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("signal:"), signal)
	return rv
}
func (d DvtVMUProcInfo) StartTime() kernel.Timeval {
	rv := objc.SendIfResponds[kernel.Timeval](d.ID, objc.Sel("startTime"))
	return kernel.Timeval(rv)
}
func (d DvtVMUProcInfo) Task() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("task"))
	return rv
}
func (d DvtVMUProcInfo) Terminate() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("terminate"))
	return rv
}
func (d DvtVMUProcInfo) Update() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("update"))
}
func (d DvtVMUProcInfo) UserAppName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("userAppName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcInfo) ValueForEnvVar(var_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("valueForEnvVar:"), var_)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcInfo) InitWithPid(pid int32) DvtVMUProcInfo {
	rv := objc.SendIfResponds[DvtVMUProcInfo](d.ID, objc.Sel("initWithPid:"), pid)
	return rv
}
func (d DvtVMUProcInfo) InitWithTask(task uint32) DvtVMUProcInfo {
	rv := objc.SendIfResponds[DvtVMUProcInfo](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (d DvtVMUProcInfo) InitWithVMUTask(vMUTask objectivec.IObject) DvtVMUProcInfo {
	rv := objc.SendIfResponds[DvtVMUProcInfo](d.ID, objc.Sel("initWithVMUTask:"), vMUTask)
	return rv
}

func (_DvtVMUProcInfoClass DvtVMUProcInfoClass) GetProcessIds() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUProcInfoClass.class), objc.Sel("getProcessIds"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUProcInfoClass DvtVMUProcInfoClass) ProcessParentId(id int32) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_DvtVMUProcInfoClass.class), objc.Sel("processParentId:"), id)
	return rv
}

func (d DvtVMUProcInfo) IsSemiCriticalProcess() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSemiCriticalProcess"))
	return rv
}
func (d DvtVMUProcInfo) IsSemiCriticalProcessWithNoTimeLimit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSemiCriticalProcessWithNoTimeLimit"))
	return rv
}
func (d DvtVMUProcInfo) ShouldAnalyzeWithCorpse() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("shouldAnalyzeWithCorpse"))
	return rv
}
