// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLProcessInfo] class.
var (
	_PLProcessInfoClass     PLProcessInfoClass
	_PLProcessInfoClassOnce sync.Once
)

func getPLProcessInfoClass() PLProcessInfoClass {
	_PLProcessInfoClassOnce.Do(func() {
		_PLProcessInfoClass = PLProcessInfoClass{class: objc.GetClass("PLProcessInfo")}
	})
	return _PLProcessInfoClass
}

// GetPLProcessInfoClass returns the class object for PLProcessInfo.
func GetPLProcessInfoClass() PLProcessInfoClass {
	return getPLProcessInfoClass()
}

type PLProcessInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLProcessInfoClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLProcessInfoClass) Alloc() PLProcessInfo {
	rv := objc.SendIfResponds[PLProcessInfo](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLProcessInfo.DiffSinceBaseline]
//   - [PLProcessInfo.IsEqualToProcessInfo]
//   - [PLProcessInfo.Pid]
//   - [PLProcessInfo.SetPid]
//   - [PLProcessInfo.PopulateCPUTime]
//   - [PLProcessInfo.ProcessName]
//   - [PLProcessInfo.SetProcessName]
//   - [PLProcessInfo.ThreadNameToInfo]
//   - [PLProcessInfo.SetThreadNameToInfo]
//   - [PLProcessInfo.TotalSystemTime]
//   - [PLProcessInfo.SetTotalSystemTime]
//   - [PLProcessInfo.TotalUserTime]
//   - [PLProcessInfo.SetTotalUserTime]
//   - [PLProcessInfo.InitWithNameAndID]
//   - [PLProcessInfo.InitWithProcessInfo]
type PLProcessInfo struct {
	objectivec.Object
}

// PLProcessInfoFromID constructs a [PLProcessInfo] from an objc.ID.
func PLProcessInfoFromID(id objc.ID) PLProcessInfo {
	return PLProcessInfo{objectivec.Object{ID: id}}
}

// Ensure PLProcessInfo implements IPLProcessInfo.
var _ IPLProcessInfo = PLProcessInfo{}

// An interface definition for the [PLProcessInfo] class.
//
// # Methods
//
//   - [IPLProcessInfo.DiffSinceBaseline]
//   - [IPLProcessInfo.IsEqualToProcessInfo]
//   - [IPLProcessInfo.Pid]
//   - [IPLProcessInfo.SetPid]
//   - [IPLProcessInfo.PopulateCPUTime]
//   - [IPLProcessInfo.ProcessName]
//   - [IPLProcessInfo.SetProcessName]
//   - [IPLProcessInfo.ThreadNameToInfo]
//   - [IPLProcessInfo.SetThreadNameToInfo]
//   - [IPLProcessInfo.TotalSystemTime]
//   - [IPLProcessInfo.SetTotalSystemTime]
//   - [IPLProcessInfo.TotalUserTime]
//   - [IPLProcessInfo.SetTotalUserTime]
//   - [IPLProcessInfo.InitWithNameAndID]
//   - [IPLProcessInfo.InitWithProcessInfo]
type IPLProcessInfo interface {
	objectivec.IObject

	// Topic: Methods

	DiffSinceBaseline(baseline objectivec.IObject) objectivec.IObject
	IsEqualToProcessInfo(info objectivec.IObject) bool
	Pid() int32
	SetPid(value int32)
	PopulateCPUTime()
	ProcessName() string
	SetProcessName(value string)
	ThreadNameToInfo() foundation.INSDictionary
	SetThreadNameToInfo(value foundation.INSDictionary)
	TotalSystemTime() float64
	SetTotalSystemTime(value float64)
	TotalUserTime() float64
	SetTotalUserTime(value float64)
	InitWithNameAndID(name objectivec.IObject, id int32) PLProcessInfo
	InitWithProcessInfo(info objectivec.IObject) PLProcessInfo
}

// Init initializes the instance.
func (p PLProcessInfo) Init() PLProcessInfo {
	rv := objc.SendIfResponds[PLProcessInfo](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLProcessInfo) Autorelease() PLProcessInfo {
	rv := objc.SendIfResponds[PLProcessInfo](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLProcessInfo creates a new PLProcessInfo instance.
func NewPLProcessInfo() PLProcessInfo {
	class := getPLProcessInfoClass()
	rv := objc.SendIfResponds[PLProcessInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLProcessInfoWithNameAndID(name objectivec.IObject, id int32) PLProcessInfo {
	instance := getPLProcessInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:andID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLProcessInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:andID:"), name, id)
	return PLProcessInfoFromID(rv)
}

func NewPLProcessInfoWithProcessInfo(info objectivec.IObject) PLProcessInfo {
	instance := getPLProcessInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProcessInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLProcessInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProcessInfo:"), info)
	return PLProcessInfoFromID(rv)
}

func (p PLProcessInfo) DiffSinceBaseline(baseline objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("diffSinceBaseline:"), baseline)
	return objectivec.Object{ID: rv}
}
func (p PLProcessInfo) IsEqualToProcessInfo(info objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isEqualToProcessInfo:"), info)
	return rv
}
func (p PLProcessInfo) PopulateCPUTime() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("populateCPUTime"))
}
func (p PLProcessInfo) InitWithNameAndID(name objectivec.IObject, id int32) PLProcessInfo {
	rv := objc.SendIfResponds[PLProcessInfo](p.ID, objc.Sel("initWithName:andID:"), name, id)
	return rv
}
func (p PLProcessInfo) InitWithProcessInfo(info objectivec.IObject) PLProcessInfo {
	rv := objc.SendIfResponds[PLProcessInfo](p.ID, objc.Sel("initWithProcessInfo:"), info)
	return rv
}

func (p PLProcessInfo) Pid() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("pid"))
	return rv
}
func (p PLProcessInfo) SetPid(value int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPid:"), value)
}
func (p PLProcessInfo) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLProcessInfo) SetProcessName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setProcessName:"), objc.String(value))
}
func (p PLProcessInfo) ThreadNameToInfo() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("threadNameToInfo"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLProcessInfo) SetThreadNameToInfo(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setThreadNameToInfo:"), value)
}
func (p PLProcessInfo) TotalSystemTime() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("totalSystemTime"))
	return rv
}
func (p PLProcessInfo) SetTotalSystemTime(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTotalSystemTime:"), value)
}
func (p PLProcessInfo) TotalUserTime() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("totalUserTime"))
	return rv
}
func (p PLProcessInfo) SetTotalUserTime(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTotalUserTime:"), value)
}
