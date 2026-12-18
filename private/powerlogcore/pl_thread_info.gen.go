// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLThreadInfo] class.
var (
	_PLThreadInfoClass     PLThreadInfoClass
	_PLThreadInfoClassOnce sync.Once
)

func getPLThreadInfoClass() PLThreadInfoClass {
	_PLThreadInfoClassOnce.Do(func() {
		_PLThreadInfoClass = PLThreadInfoClass{class: objc.GetClass("PLThreadInfo")}
	})
	return _PLThreadInfoClass
}

// GetPLThreadInfoClass returns the class object for PLThreadInfo.
func GetPLThreadInfoClass() PLThreadInfoClass {
	return getPLThreadInfoClass()
}

type PLThreadInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLThreadInfoClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLThreadInfoClass) Alloc() PLThreadInfo {
	rv := objc.SendIfResponds[PLThreadInfo](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLThreadInfo.DiffSinceBaseline]
//   - [PLThreadInfo.IsEqualToThreadInfo]
//   - [PLThreadInfo.IsNamed]
//   - [PLThreadInfo.SetIsNamed]
//   - [PLThreadInfo.SystemTime]
//   - [PLThreadInfo.SetSystemTime]
//   - [PLThreadInfo.ThreadID]
//   - [PLThreadInfo.SetThreadID]
//   - [PLThreadInfo.ThreadName]
//   - [PLThreadInfo.SetThreadName]
//   - [PLThreadInfo.UserTime]
//   - [PLThreadInfo.SetUserTime]
//   - [PLThreadInfo.InitWithThreadInProcess]
type PLThreadInfo struct {
	objectivec.Object
}

// PLThreadInfoFromID constructs a [PLThreadInfo] from an objc.ID.
func PLThreadInfoFromID(id objc.ID) PLThreadInfo {
	return PLThreadInfo{objectivec.Object{ID: id}}
}

// Ensure PLThreadInfo implements IPLThreadInfo.
var _ IPLThreadInfo = PLThreadInfo{}

// An interface definition for the [PLThreadInfo] class.
//
// # Methods
//
//   - [IPLThreadInfo.DiffSinceBaseline]
//   - [IPLThreadInfo.IsEqualToThreadInfo]
//   - [IPLThreadInfo.IsNamed]
//   - [IPLThreadInfo.SetIsNamed]
//   - [IPLThreadInfo.SystemTime]
//   - [IPLThreadInfo.SetSystemTime]
//   - [IPLThreadInfo.ThreadID]
//   - [IPLThreadInfo.SetThreadID]
//   - [IPLThreadInfo.ThreadName]
//   - [IPLThreadInfo.SetThreadName]
//   - [IPLThreadInfo.UserTime]
//   - [IPLThreadInfo.SetUserTime]
//   - [IPLThreadInfo.InitWithThreadInProcess]
type IPLThreadInfo interface {
	objectivec.IObject

	// Topic: Methods

	DiffSinceBaseline(baseline objectivec.IObject) objectivec.IObject
	IsEqualToThreadInfo(info objectivec.IObject) bool
	IsNamed() bool
	SetIsNamed(value bool)
	SystemTime() float64
	SetSystemTime(value float64)
	ThreadID() uint64
	SetThreadID(value uint64)
	ThreadName() string
	SetThreadName(value string)
	UserTime() float64
	SetUserTime(value float64)
	InitWithThreadInProcess(thread uint64, process int32) PLThreadInfo
}

// Init initializes the instance.
func (p PLThreadInfo) Init() PLThreadInfo {
	rv := objc.SendIfResponds[PLThreadInfo](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLThreadInfo) Autorelease() PLThreadInfo {
	rv := objc.SendIfResponds[PLThreadInfo](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLThreadInfo creates a new PLThreadInfo instance.
func NewPLThreadInfo() PLThreadInfo {
	class := getPLThreadInfoClass()
	rv := objc.SendIfResponds[PLThreadInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLThreadInfoWithThreadInProcess(thread uint64, process int32) PLThreadInfo {
	instance := getPLThreadInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithThread:inProcess:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLThreadInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithThread:inProcess:"), thread, process)
	return PLThreadInfoFromID(rv)
}

func (p PLThreadInfo) DiffSinceBaseline(baseline objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("diffSinceBaseline:"), baseline)
	return objectivec.Object{ID: rv}
}
func (p PLThreadInfo) IsEqualToThreadInfo(info objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isEqualToThreadInfo:"), info)
	return rv
}
func (p PLThreadInfo) InitWithThreadInProcess(thread uint64, process int32) PLThreadInfo {
	rv := objc.SendIfResponds[PLThreadInfo](p.ID, objc.Sel("initWithThread:inProcess:"), thread, process)
	return rv
}

func (p PLThreadInfo) IsNamed() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isNamed"))
	return rv
}
func (p PLThreadInfo) SetIsNamed(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsNamed:"), value)
}
func (p PLThreadInfo) SystemTime() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("systemTime"))
	return rv
}
func (p PLThreadInfo) SetSystemTime(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSystemTime:"), value)
}
func (p PLThreadInfo) ThreadID() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("threadID"))
	return rv
}
func (p PLThreadInfo) SetThreadID(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setThreadID:"), value)
}
func (p PLThreadInfo) ThreadName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("threadName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLThreadInfo) SetThreadName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setThreadName:"), objc.String(value))
}
func (p PLThreadInfo) UserTime() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("userTime"))
	return rv
}
func (p PLThreadInfo) SetUserTime(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setUserTime:"), value)
}
