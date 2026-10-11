// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTLaunchRequest] class.
var (
	_GTLaunchRequestClass     GTLaunchRequestClass
	_GTLaunchRequestClassOnce sync.Once
)

func getGTLaunchRequestClass() GTLaunchRequestClass {
	_GTLaunchRequestClassOnce.Do(func() {
		_GTLaunchRequestClass = GTLaunchRequestClass{class: objc.GetClass("GTLaunchRequest")}
	})
	return _GTLaunchRequestClass
}

// GetGTLaunchRequestClass returns the class object for GTLaunchRequest.
func GetGTLaunchRequestClass() GTLaunchRequestClass {
	return getGTLaunchRequestClass()
}

type GTLaunchRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTLaunchRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTLaunchRequestClass) Alloc() GTLaunchRequest {
	rv := objc.SendIfResponds[GTLaunchRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTLaunchRequest.EncodeWithCoder]
//   - [GTLaunchRequest.InitWithCoder]
//   - [GTLaunchRequest.Environment]
//   - [GTLaunchRequest.SetEnvironment]
//   - [GTLaunchRequest.Arguments]
//   - [GTLaunchRequest.SetArguments]
//   - [GTLaunchRequest.DeviceUDID]
//   - [GTLaunchRequest.SetDeviceUDID]
//   - [GTLaunchRequest.SessionUUID]
//   - [GTLaunchRequest.SetSessionUUID]
//   - [GTLaunchRequest.PreferXPCService]
//   - [GTLaunchRequest.SetPreferXPCService]
//   - [GTLaunchRequest.DisableDisplay]
//   - [GTLaunchRequest.SetDisableDisplay]
type GTLaunchRequest struct {
	objectivec.Object
}

// GTLaunchRequestFromID constructs a [GTLaunchRequest] from an objc.ID.
func GTLaunchRequestFromID(id objc.ID) GTLaunchRequest {
	return GTLaunchRequest{objectivec.Object{ID: id}}
}

// Ensure GTLaunchRequest implements IGTLaunchRequest.
var _ IGTLaunchRequest = GTLaunchRequest{}

// An interface definition for the [GTLaunchRequest] class.
//
// # Methods
//
//   - [IGTLaunchRequest.EncodeWithCoder]
//   - [IGTLaunchRequest.InitWithCoder]
//   - [IGTLaunchRequest.Environment]
//   - [IGTLaunchRequest.SetEnvironment]
//   - [IGTLaunchRequest.Arguments]
//   - [IGTLaunchRequest.SetArguments]
//   - [IGTLaunchRequest.DeviceUDID]
//   - [IGTLaunchRequest.SetDeviceUDID]
//   - [IGTLaunchRequest.SessionUUID]
//   - [IGTLaunchRequest.SetSessionUUID]
//   - [IGTLaunchRequest.PreferXPCService]
//   - [IGTLaunchRequest.SetPreferXPCService]
//   - [IGTLaunchRequest.DisableDisplay]
//   - [IGTLaunchRequest.SetDisableDisplay]
type IGTLaunchRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) GTLaunchRequest
	Environment() foundation.INSDictionary
	SetEnvironment(value foundation.INSDictionary)
	Arguments() foundation.INSArray
	SetArguments(value foundation.INSArray)
	DeviceUDID() string
	SetDeviceUDID(value string)
	SessionUUID() foundation.NSUUID
	SetSessionUUID(value foundation.NSUUID)
	PreferXPCService() bool
	SetPreferXPCService(value bool)
	DisableDisplay() bool
	SetDisableDisplay(value bool)
}

// Init initializes the instance.
func (g GTLaunchRequest) Init() GTLaunchRequest {
	rv := objc.SendIfResponds[GTLaunchRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTLaunchRequest) Autorelease() GTLaunchRequest {
	rv := objc.SendIfResponds[GTLaunchRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTLaunchRequest creates a new GTLaunchRequest instance.
func NewGTLaunchRequest() GTLaunchRequest {
	class := getGTLaunchRequestClass()
	rv := objc.SendIfResponds[GTLaunchRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTLaunchRequestWithCoder(coder objectivec.IObject) GTLaunchRequest {
	instance := getGTLaunchRequestClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTLaunchRequestFromID(rv)
}

func (g GTLaunchRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTLaunchRequest) InitWithCoder(coder foundation.INSCoder) GTLaunchRequest {
	rv := objc.SendIfResponds[GTLaunchRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTLaunchRequestClass GTLaunchRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTLaunchRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTLaunchRequest) Environment() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("environment"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTLaunchRequest) SetEnvironment(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnvironment:"), value)
}
func (g GTLaunchRequest) Arguments() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("arguments"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTLaunchRequest) SetArguments(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setArguments:"), value)
}
func (g GTLaunchRequest) DeviceUDID() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceUDID"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTLaunchRequest) SetDeviceUDID(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceUDID:"), objc.String(value))
}
func (g GTLaunchRequest) SessionUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sessionUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (g GTLaunchRequest) SetSessionUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionUUID:"), value)
}
func (g GTLaunchRequest) PreferXPCService() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("preferXPCService"))
	return rv
}
func (g GTLaunchRequest) SetPreferXPCService(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreferXPCService:"), value)
}
func (g GTLaunchRequest) DisableDisplay() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("disableDisplay"))
	return rv
}
func (g GTLaunchRequest) SetDisableDisplay(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDisableDisplay:"), value)
}
