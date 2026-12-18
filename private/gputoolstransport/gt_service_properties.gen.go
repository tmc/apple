// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTServiceProperties] class.
var (
	_GTServicePropertiesClass     GTServicePropertiesClass
	_GTServicePropertiesClassOnce sync.Once
)

func getGTServicePropertiesClass() GTServicePropertiesClass {
	_GTServicePropertiesClassOnce.Do(func() {
		_GTServicePropertiesClass = GTServicePropertiesClass{class: objc.GetClass("GTServiceProperties")}
	})
	return _GTServicePropertiesClass
}

// GetGTServicePropertiesClass returns the class object for GTServiceProperties.
func GetGTServicePropertiesClass() GTServicePropertiesClass {
	return getGTServicePropertiesClass()
}

type GTServicePropertiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTServicePropertiesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTServicePropertiesClass) Alloc() GTServiceProperties {
	rv := objc.SendIfResponds[GTServiceProperties](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTServiceProperties.AccessLevel]
//   - [GTServiceProperties.SetAccessLevel]
//   - [GTServiceProperties.DeviceUDID]
//   - [GTServiceProperties.SetDeviceUDID]
//   - [GTServiceProperties.EncodeWithCoder]
//   - [GTServiceProperties.Platform]
//   - [GTServiceProperties.SetPlatform]
//   - [GTServiceProperties.ProtocolName]
//   - [GTServiceProperties.SetProtocolName]
//   - [GTServiceProperties.ServicePort]
//   - [GTServiceProperties.SetServicePort]
//   - [GTServiceProperties.InitWithCoder]
//   - [GTServiceProperties.InitWithProtocol]
//   - [GTServiceProperties.Version]
//   - [GTServiceProperties.SetVersion]
type GTServiceProperties struct {
	objectivec.Object
}

// GTServicePropertiesFromID constructs a [GTServiceProperties] from an objc.ID.
func GTServicePropertiesFromID(id objc.ID) GTServiceProperties {
	return GTServiceProperties{objectivec.Object{ID: id}}
}

// Ensure GTServiceProperties implements IGTServiceProperties.
var _ IGTServiceProperties = GTServiceProperties{}

// An interface definition for the [GTServiceProperties] class.
//
// # Methods
//
//   - [IGTServiceProperties.AccessLevel]
//   - [IGTServiceProperties.SetAccessLevel]
//   - [IGTServiceProperties.DeviceUDID]
//   - [IGTServiceProperties.SetDeviceUDID]
//   - [IGTServiceProperties.EncodeWithCoder]
//   - [IGTServiceProperties.Platform]
//   - [IGTServiceProperties.SetPlatform]
//   - [IGTServiceProperties.ProtocolName]
//   - [IGTServiceProperties.SetProtocolName]
//   - [IGTServiceProperties.ServicePort]
//   - [IGTServiceProperties.SetServicePort]
//   - [IGTServiceProperties.InitWithCoder]
//   - [IGTServiceProperties.InitWithProtocol]
//   - [IGTServiceProperties.Version]
//   - [IGTServiceProperties.SetVersion]
type IGTServiceProperties interface {
	objectivec.IObject

	// Topic: Methods

	AccessLevel() uint64
	SetAccessLevel(value uint64)
	DeviceUDID() string
	SetDeviceUDID(value string)
	EncodeWithCoder(coder foundation.INSCoder)
	Platform() int32
	SetPlatform(value int32)
	ProtocolName() string
	SetProtocolName(value string)
	ServicePort() uint64
	SetServicePort(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTServiceProperties
	InitWithProtocol(protocol_ objectivec.IObject) GTServiceProperties
	Version() uint64
	SetVersion(value uint64)
}

// Init initializes the instance.
func (g GTServiceProperties) Init() GTServiceProperties {
	rv := objc.SendIfResponds[GTServiceProperties](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTServiceProperties) Autorelease() GTServiceProperties {
	rv := objc.SendIfResponds[GTServiceProperties](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTServiceProperties creates a new GTServiceProperties instance.
func NewGTServiceProperties() GTServiceProperties {
	class := getGTServicePropertiesClass()
	rv := objc.SendIfResponds[GTServiceProperties](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTServicePropertiesWithCoder(coder objectivec.IObject) GTServiceProperties {
	instance := getGTServicePropertiesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTServiceProperties{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTServicePropertiesFromID(rv)
}

func NewGTServicePropertiesWithProtocol(protocol_ objectivec.IObject) GTServiceProperties {
	instance := getGTServicePropertiesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProtocol:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTServiceProperties{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProtocol:"), protocol_)
	return GTServicePropertiesFromID(rv)
}

func (g GTServiceProperties) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTServiceProperties) InitWithCoder(coder foundation.INSCoder) GTServiceProperties {
	rv := objc.SendIfResponds[GTServiceProperties](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTServiceProperties) InitWithProtocol(protocol_ objectivec.IObject) GTServiceProperties {
	rv := objc.SendIfResponds[GTServiceProperties](g.ID, objc.Sel("initWithProtocol:"), protocol_)
	return rv
}

func (_GTServicePropertiesClass GTServicePropertiesClass) ProtocolMethods(methods objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTServicePropertiesClass.class), objc.Sel("protocolMethods:"), methods)
	return objectivec.Object{ID: rv}
}
func (_GTServicePropertiesClass GTServicePropertiesClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTServicePropertiesClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTServiceProperties) AccessLevel() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("accessLevel"))
	return rv
}
func (g GTServiceProperties) SetAccessLevel(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAccessLevel:"), value)
}
func (g GTServiceProperties) DeviceUDID() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceUDID"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTServiceProperties) SetDeviceUDID(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceUDID:"), objc.String(value))
}
func (g GTServiceProperties) Platform() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("platform"))
	return rv
}
func (g GTServiceProperties) SetPlatform(value int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPlatform:"), value)
}
func (g GTServiceProperties) ProtocolName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("protocolName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTServiceProperties) SetProtocolName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProtocolName:"), objc.String(value))
}
func (g GTServiceProperties) ServicePort() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("servicePort"))
	return rv
}
func (g GTServiceProperties) SetServicePort(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setServicePort:"), value)
}
func (g GTServiceProperties) Version() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("version"))
	return rv
}
func (g GTServiceProperties) SetVersion(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVersion:"), value)
}
