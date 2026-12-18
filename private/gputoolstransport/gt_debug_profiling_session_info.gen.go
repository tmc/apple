// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugProfilingSessionInfo] class.
var (
	_GTDebugProfilingSessionInfoClass     GTDebugProfilingSessionInfoClass
	_GTDebugProfilingSessionInfoClassOnce sync.Once
)

func getGTDebugProfilingSessionInfoClass() GTDebugProfilingSessionInfoClass {
	_GTDebugProfilingSessionInfoClassOnce.Do(func() {
		_GTDebugProfilingSessionInfoClass = GTDebugProfilingSessionInfoClass{class: objc.GetClass("GTDebugProfilingSessionInfo")}
	})
	return _GTDebugProfilingSessionInfoClass
}

// GetGTDebugProfilingSessionInfoClass returns the class object for GTDebugProfilingSessionInfo.
func GetGTDebugProfilingSessionInfoClass() GTDebugProfilingSessionInfoClass {
	return getGTDebugProfilingSessionInfoClass()
}

type GTDebugProfilingSessionInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugProfilingSessionInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugProfilingSessionInfoClass) Alloc() GTDebugProfilingSessionInfo {
	rv := objc.SendIfResponds[GTDebugProfilingSessionInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugProfilingSessionInfo.EncodeWithCoder]
//   - [GTDebugProfilingSessionInfo.ExecMode]
//   - [GTDebugProfilingSessionInfo.SetExecMode]
//   - [GTDebugProfilingSessionInfo.GpuState]
//   - [GTDebugProfilingSessionInfo.SetGpuState]
//   - [GTDebugProfilingSessionInfo.SessionDescription]
//   - [GTDebugProfilingSessionInfo.SetSessionDescription]
//   - [GTDebugProfilingSessionInfo.Timestamp]
//   - [GTDebugProfilingSessionInfo.SetTimestamp]
//   - [GTDebugProfilingSessionInfo.InitWithCoder]
type GTDebugProfilingSessionInfo struct {
	objectivec.Object
}

// GTDebugProfilingSessionInfoFromID constructs a [GTDebugProfilingSessionInfo] from an objc.ID.
func GTDebugProfilingSessionInfoFromID(id objc.ID) GTDebugProfilingSessionInfo {
	return GTDebugProfilingSessionInfo{objectivec.Object{ID: id}}
}

// Ensure GTDebugProfilingSessionInfo implements IGTDebugProfilingSessionInfo.
var _ IGTDebugProfilingSessionInfo = GTDebugProfilingSessionInfo{}

// An interface definition for the [GTDebugProfilingSessionInfo] class.
//
// # Methods
//
//   - [IGTDebugProfilingSessionInfo.EncodeWithCoder]
//   - [IGTDebugProfilingSessionInfo.ExecMode]
//   - [IGTDebugProfilingSessionInfo.SetExecMode]
//   - [IGTDebugProfilingSessionInfo.GpuState]
//   - [IGTDebugProfilingSessionInfo.SetGpuState]
//   - [IGTDebugProfilingSessionInfo.SessionDescription]
//   - [IGTDebugProfilingSessionInfo.SetSessionDescription]
//   - [IGTDebugProfilingSessionInfo.Timestamp]
//   - [IGTDebugProfilingSessionInfo.SetTimestamp]
//   - [IGTDebugProfilingSessionInfo.InitWithCoder]
type IGTDebugProfilingSessionInfo interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	ExecMode() int64
	SetExecMode(value int64)
	GpuState() int64
	SetGpuState(value int64)
	SessionDescription() string
	SetSessionDescription(value string)
	Timestamp() float64
	SetTimestamp(value float64)
	InitWithCoder(coder foundation.INSCoder) GTDebugProfilingSessionInfo
}

// Init initializes the instance.
func (g GTDebugProfilingSessionInfo) Init() GTDebugProfilingSessionInfo {
	rv := objc.SendIfResponds[GTDebugProfilingSessionInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugProfilingSessionInfo) Autorelease() GTDebugProfilingSessionInfo {
	rv := objc.SendIfResponds[GTDebugProfilingSessionInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugProfilingSessionInfo creates a new GTDebugProfilingSessionInfo instance.
func NewGTDebugProfilingSessionInfo() GTDebugProfilingSessionInfo {
	class := getGTDebugProfilingSessionInfoClass()
	rv := objc.SendIfResponds[GTDebugProfilingSessionInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugProfilingSessionInfoWithCoder(coder objectivec.IObject) GTDebugProfilingSessionInfo {
	instance := getGTDebugProfilingSessionInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugProfilingSessionInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugProfilingSessionInfoFromID(rv)
}

func (g GTDebugProfilingSessionInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugProfilingSessionInfo) InitWithCoder(coder foundation.INSCoder) GTDebugProfilingSessionInfo {
	rv := objc.SendIfResponds[GTDebugProfilingSessionInfo](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugProfilingSessionInfoClass GTDebugProfilingSessionInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugProfilingSessionInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugProfilingSessionInfo) ExecMode() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("execMode"))
	return rv
}
func (g GTDebugProfilingSessionInfo) SetExecMode(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExecMode:"), value)
}
func (g GTDebugProfilingSessionInfo) GpuState() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("gpuState"))
	return rv
}
func (g GTDebugProfilingSessionInfo) SetGpuState(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGpuState:"), value)
}
func (g GTDebugProfilingSessionInfo) SessionDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sessionDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugProfilingSessionInfo) SetSessionDescription(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionDescription:"), objc.String(value))
}
func (g GTDebugProfilingSessionInfo) Timestamp() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("timestamp"))
	return rv
}
func (g GTDebugProfilingSessionInfo) SetTimestamp(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTimestamp:"), value)
}
