// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugSessionConfig] class.
var (
	_GTDebugSessionConfigClass     GTDebugSessionConfigClass
	_GTDebugSessionConfigClassOnce sync.Once
)

func getGTDebugSessionConfigClass() GTDebugSessionConfigClass {
	_GTDebugSessionConfigClassOnce.Do(func() {
		_GTDebugSessionConfigClass = GTDebugSessionConfigClass{class: objc.GetClass("GTDebugSessionConfig")}
	})
	return _GTDebugSessionConfigClass
}

// GetGTDebugSessionConfigClass returns the class object for GTDebugSessionConfig.
func GetGTDebugSessionConfigClass() GTDebugSessionConfigClass {
	return getGTDebugSessionConfigClass()
}

type GTDebugSessionConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugSessionConfigClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugSessionConfigClass) Alloc() GTDebugSessionConfig {
	rv := objc.SendIfResponds[GTDebugSessionConfig](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugSessionConfig.DeviceModel]
//   - [GTDebugSessionConfig.SetDeviceModel]
//   - [GTDebugSessionConfig.DeviceName]
//   - [GTDebugSessionConfig.SetDeviceName]
//   - [GTDebugSessionConfig.DeviceUDID]
//   - [GTDebugSessionConfig.SetDeviceUDID]
//   - [GTDebugSessionConfig.EncodeWithCoder]
//   - [GTDebugSessionConfig.IdleTimeout]
//   - [GTDebugSessionConfig.SetIdleTimeout]
//   - [GTDebugSessionConfig.TraceURL]
//   - [GTDebugSessionConfig.SetTraceURL]
//   - [GTDebugSessionConfig.InitWithCoder]
type GTDebugSessionConfig struct {
	objectivec.Object
}

// GTDebugSessionConfigFromID constructs a [GTDebugSessionConfig] from an objc.ID.
func GTDebugSessionConfigFromID(id objc.ID) GTDebugSessionConfig {
	return GTDebugSessionConfig{objectivec.Object{ID: id}}
}

// Ensure GTDebugSessionConfig implements IGTDebugSessionConfig.
var _ IGTDebugSessionConfig = GTDebugSessionConfig{}

// An interface definition for the [GTDebugSessionConfig] class.
//
// # Methods
//
//   - [IGTDebugSessionConfig.DeviceModel]
//   - [IGTDebugSessionConfig.SetDeviceModel]
//   - [IGTDebugSessionConfig.DeviceName]
//   - [IGTDebugSessionConfig.SetDeviceName]
//   - [IGTDebugSessionConfig.DeviceUDID]
//   - [IGTDebugSessionConfig.SetDeviceUDID]
//   - [IGTDebugSessionConfig.EncodeWithCoder]
//   - [IGTDebugSessionConfig.IdleTimeout]
//   - [IGTDebugSessionConfig.SetIdleTimeout]
//   - [IGTDebugSessionConfig.TraceURL]
//   - [IGTDebugSessionConfig.SetTraceURL]
//   - [IGTDebugSessionConfig.InitWithCoder]
type IGTDebugSessionConfig interface {
	objectivec.IObject

	// Topic: Methods

	DeviceModel() string
	SetDeviceModel(value string)
	DeviceName() string
	SetDeviceName(value string)
	DeviceUDID() string
	SetDeviceUDID(value string)
	EncodeWithCoder(coder foundation.INSCoder)
	IdleTimeout() float64
	SetIdleTimeout(value float64)
	TraceURL() foundation.NSURL
	SetTraceURL(value foundation.NSURL)
	InitWithCoder(coder foundation.INSCoder) GTDebugSessionConfig
}

// Init initializes the instance.
func (g GTDebugSessionConfig) Init() GTDebugSessionConfig {
	rv := objc.SendIfResponds[GTDebugSessionConfig](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugSessionConfig) Autorelease() GTDebugSessionConfig {
	rv := objc.SendIfResponds[GTDebugSessionConfig](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugSessionConfig creates a new GTDebugSessionConfig instance.
func NewGTDebugSessionConfig() GTDebugSessionConfig {
	class := getGTDebugSessionConfigClass()
	rv := objc.SendIfResponds[GTDebugSessionConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugSessionConfigWithCoder(coder objectivec.IObject) GTDebugSessionConfig {
	instance := getGTDebugSessionConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugSessionConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugSessionConfigFromID(rv)
}

func (g GTDebugSessionConfig) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugSessionConfig) InitWithCoder(coder foundation.INSCoder) GTDebugSessionConfig {
	rv := objc.SendIfResponds[GTDebugSessionConfig](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugSessionConfigClass GTDebugSessionConfigClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugSessionConfigClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugSessionConfig) DeviceModel() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceModel"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugSessionConfig) SetDeviceModel(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceModel:"), objc.String(value))
}
func (g GTDebugSessionConfig) DeviceName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugSessionConfig) SetDeviceName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceName:"), objc.String(value))
}
func (g GTDebugSessionConfig) DeviceUDID() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceUDID"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugSessionConfig) SetDeviceUDID(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceUDID:"), objc.String(value))
}
func (g GTDebugSessionConfig) IdleTimeout() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("idleTimeout"))
	return rv
}
func (g GTDebugSessionConfig) SetIdleTimeout(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIdleTimeout:"), value)
}
func (g GTDebugSessionConfig) TraceURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("traceURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTDebugSessionConfig) SetTraceURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTraceURL:"), value)
}
