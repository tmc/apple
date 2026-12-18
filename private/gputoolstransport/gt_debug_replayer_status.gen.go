// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugReplayerStatus] class.
var (
	_GTDebugReplayerStatusClass     GTDebugReplayerStatusClass
	_GTDebugReplayerStatusClassOnce sync.Once
)

func getGTDebugReplayerStatusClass() GTDebugReplayerStatusClass {
	_GTDebugReplayerStatusClassOnce.Do(func() {
		_GTDebugReplayerStatusClass = GTDebugReplayerStatusClass{class: objc.GetClass("GTDebugReplayerStatus")}
	})
	return _GTDebugReplayerStatusClass
}

// GetGTDebugReplayerStatusClass returns the class object for GTDebugReplayerStatus.
func GetGTDebugReplayerStatusClass() GTDebugReplayerStatusClass {
	return getGTDebugReplayerStatusClass()
}

type GTDebugReplayerStatusClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugReplayerStatusClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugReplayerStatusClass) Alloc() GTDebugReplayerStatus {
	rv := objc.SendIfResponds[GTDebugReplayerStatus](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugReplayerStatus.DeviceModel]
//   - [GTDebugReplayerStatus.SetDeviceModel]
//   - [GTDebugReplayerStatus.DeviceName]
//   - [GTDebugReplayerStatus.SetDeviceName]
//   - [GTDebugReplayerStatus.EncodeWithCoder]
//   - [GTDebugReplayerStatus.Message]
//   - [GTDebugReplayerStatus.SetMessage]
//   - [GTDebugReplayerStatus.State]
//   - [GTDebugReplayerStatus.SetState]
//   - [GTDebugReplayerStatus.InitWithCoder]
type GTDebugReplayerStatus struct {
	objectivec.Object
}

// GTDebugReplayerStatusFromID constructs a [GTDebugReplayerStatus] from an objc.ID.
func GTDebugReplayerStatusFromID(id objc.ID) GTDebugReplayerStatus {
	return GTDebugReplayerStatus{objectivec.Object{ID: id}}
}

// Ensure GTDebugReplayerStatus implements IGTDebugReplayerStatus.
var _ IGTDebugReplayerStatus = GTDebugReplayerStatus{}

// An interface definition for the [GTDebugReplayerStatus] class.
//
// # Methods
//
//   - [IGTDebugReplayerStatus.DeviceModel]
//   - [IGTDebugReplayerStatus.SetDeviceModel]
//   - [IGTDebugReplayerStatus.DeviceName]
//   - [IGTDebugReplayerStatus.SetDeviceName]
//   - [IGTDebugReplayerStatus.EncodeWithCoder]
//   - [IGTDebugReplayerStatus.Message]
//   - [IGTDebugReplayerStatus.SetMessage]
//   - [IGTDebugReplayerStatus.State]
//   - [IGTDebugReplayerStatus.SetState]
//   - [IGTDebugReplayerStatus.InitWithCoder]
type IGTDebugReplayerStatus interface {
	objectivec.IObject

	// Topic: Methods

	DeviceModel() string
	SetDeviceModel(value string)
	DeviceName() string
	SetDeviceName(value string)
	EncodeWithCoder(coder foundation.INSCoder)
	Message() string
	SetMessage(value string)
	State() int64
	SetState(value int64)
	InitWithCoder(coder foundation.INSCoder) GTDebugReplayerStatus
}

// Init initializes the instance.
func (g GTDebugReplayerStatus) Init() GTDebugReplayerStatus {
	rv := objc.SendIfResponds[GTDebugReplayerStatus](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugReplayerStatus) Autorelease() GTDebugReplayerStatus {
	rv := objc.SendIfResponds[GTDebugReplayerStatus](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugReplayerStatus creates a new GTDebugReplayerStatus instance.
func NewGTDebugReplayerStatus() GTDebugReplayerStatus {
	class := getGTDebugReplayerStatusClass()
	rv := objc.SendIfResponds[GTDebugReplayerStatus](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugReplayerStatusWithCoder(coder objectivec.IObject) GTDebugReplayerStatus {
	instance := getGTDebugReplayerStatusClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugReplayerStatus{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugReplayerStatusFromID(rv)
}

func (g GTDebugReplayerStatus) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugReplayerStatus) InitWithCoder(coder foundation.INSCoder) GTDebugReplayerStatus {
	rv := objc.SendIfResponds[GTDebugReplayerStatus](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugReplayerStatusClass GTDebugReplayerStatusClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugReplayerStatusClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugReplayerStatus) DeviceModel() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceModel"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugReplayerStatus) SetDeviceModel(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceModel:"), objc.String(value))
}
func (g GTDebugReplayerStatus) DeviceName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugReplayerStatus) SetDeviceName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceName:"), objc.String(value))
}
func (g GTDebugReplayerStatus) Message() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("message"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugReplayerStatus) SetMessage(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMessage:"), objc.String(value))
}
func (g GTDebugReplayerStatus) State() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("state"))
	return rv
}
func (g GTDebugReplayerStatus) SetState(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setState:"), value)
}
