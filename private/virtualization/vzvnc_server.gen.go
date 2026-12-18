// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZVNCServer] class.
var (
	_VZVNCServerClass     VZVNCServerClass
	_VZVNCServerClassOnce sync.Once
)

func getVZVNCServerClass() VZVNCServerClass {
	_VZVNCServerClassOnce.Do(func() {
		_VZVNCServerClass = VZVNCServerClass{class: objc.GetClass("_VZVNCServer")}
	})
	return _VZVNCServerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVNCServerClass returns the class object for _VZVNCServer.
func GetVZVNCServerClass() VZVNCServerClass {
	return getVZVNCServerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVNCServerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVNCServerClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVNCServerClass) Alloc() VZVNCServer {
	rv := objc.SendIfResponds[VZVNCServer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVNCServer.FramebufferDidUpdateGraphicsOrientation]
//   - [VZVNCServer.FramebufferDidUpdateColorSpace]
//   - [VZVNCServer.Delegate]
//   - [VZVNCServer.SetDelegate]
//   - [VZVNCServer.GraphicsDisplay]
//   - [VZVNCServer.SetGraphicsDisplay]
//   - [VZVNCServer.Port]
//   - [VZVNCServer.Queue]
//   - [VZVNCServer.SecurityConfiguration]
//   - [VZVNCServer.Start]
//   - [VZVNCServer.State]
//   - [VZVNCServer.SetState]
//   - [VZVNCServer.Stop]
//   - [VZVNCServer.VirtualMachine]
//   - [VZVNCServer.SetVirtualMachine]
//   - [VZVNCServer.InitWithBonjourServiceName]
//   - [VZVNCServer.InitWithBonjourServiceNameQueue]
//   - [VZVNCServer.InitWithBonjourServiceNameQueueSecurityConfiguration]
//   - [VZVNCServer.InitWithPort]
//   - [VZVNCServer.InitWithPortQueue]
//   - [VZVNCServer.InitWithPortQueueSecurityConfiguration]
//   - [VZVNCServer.DebugDescription]
//   - [VZVNCServer.Description]
//   - [VZVNCServer.Hash]
//   - [VZVNCServer.Superclass]
type VZVNCServer struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVNCServerFromID constructs a [VZVNCServer] from an objc.ID.
func VZVNCServerFromID(id objc.ID) VZVNCServer {
	return VZVNCServer{objectivec.Object{ID: id}}
}

// Ensure VZVNCServer implements IVZVNCServer.
var _ IVZVNCServer = VZVNCServer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVNCServer] class.
//
// # Methods
//
//   - [IVZVNCServer.FramebufferDidUpdateGraphicsOrientation]
//   - [IVZVNCServer.FramebufferDidUpdateColorSpace]
//   - [IVZVNCServer.Delegate]
//   - [IVZVNCServer.SetDelegate]
//   - [IVZVNCServer.GraphicsDisplay]
//   - [IVZVNCServer.SetGraphicsDisplay]
//   - [IVZVNCServer.Port]
//   - [IVZVNCServer.Queue]
//   - [IVZVNCServer.SecurityConfiguration]
//   - [IVZVNCServer.Start]
//   - [IVZVNCServer.State]
//   - [IVZVNCServer.SetState]
//   - [IVZVNCServer.Stop]
//   - [IVZVNCServer.VirtualMachine]
//   - [IVZVNCServer.SetVirtualMachine]
//   - [IVZVNCServer.InitWithBonjourServiceName]
//   - [IVZVNCServer.InitWithBonjourServiceNameQueue]
//   - [IVZVNCServer.InitWithBonjourServiceNameQueueSecurityConfiguration]
//   - [IVZVNCServer.InitWithPort]
//   - [IVZVNCServer.InitWithPortQueue]
//   - [IVZVNCServer.InitWithPortQueueSecurityConfiguration]
//   - [IVZVNCServer.DebugDescription]
//   - [IVZVNCServer.Description]
//   - [IVZVNCServer.Hash]
//   - [IVZVNCServer.Superclass]
type IVZVNCServer interface {
	objectivec.IObject

	// Topic: Methods

	FramebufferDidUpdateGraphicsOrientation(framebuffer objectivec.IObject, orientation int64)
	FramebufferDidUpdateColorSpace(space objectivec.IObject)
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	GraphicsDisplay() publicapi.IVZGraphicsDisplay
	SetGraphicsDisplay(value publicapi.IVZGraphicsDisplay)
	Port() uint16
	Queue() objectivec.Object
	SecurityConfiguration() IVZVNCSecurityConfiguration
	Start()
	State() int64
	SetState(value int64)
	Stop()
	VirtualMachine() publicapi.IVZVirtualMachine
	SetVirtualMachine(value publicapi.IVZVirtualMachine)
	InitWithBonjourServiceName(name objectivec.IObject) VZVNCServer
	InitWithBonjourServiceNameQueue(name objectivec.IObject, queue objectivec.IObject) VZVNCServer
	InitWithBonjourServiceNameQueueSecurityConfiguration(name objectivec.IObject, queue objectivec.IObject, configuration objectivec.IObject) VZVNCServer
	InitWithPort(port uint16) VZVNCServer
	InitWithPortQueue(port uint16, queue objectivec.IObject) VZVNCServer
	InitWithPortQueueSecurityConfiguration(port uint16, queue objectivec.IObject, configuration objectivec.IObject) VZVNCServer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVNCServer) Init() VZVNCServer {
	rv := objc.SendIfResponds[VZVNCServer](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVNCServer) Autorelease() VZVNCServer {
	rv := objc.SendIfResponds[VZVNCServer](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVNCServer creates a new VZVNCServer instance.
func NewVZVNCServer() VZVNCServer {
	class := getVZVNCServerClass()
	rv := objc.SendIfResponds[VZVNCServer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVNCServerWithBonjourServiceName(name objectivec.IObject) VZVNCServer {
	instance := getVZVNCServerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBonjourServiceName:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVNCServer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBonjourServiceName:"), name)
	return VZVNCServerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVNCServerWithBonjourServiceNameQueue(name objectivec.IObject, queue objectivec.IObject) VZVNCServer {
	instance := getVZVNCServerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBonjourServiceName:queue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVNCServer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBonjourServiceName:queue:"), name, queue)
	return VZVNCServerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVNCServerWithBonjourServiceNameQueueSecurityConfiguration(name objectivec.IObject, queue objectivec.IObject, configuration objectivec.IObject) VZVNCServer {
	instance := getVZVNCServerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBonjourServiceName:queue:securityConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVNCServer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBonjourServiceName:queue:securityConfiguration:"), name, queue, configuration)
	return VZVNCServerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVNCServerWithPort(port uint16) VZVNCServer {
	instance := getVZVNCServerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPort:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVNCServer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPort:"), port)
	return VZVNCServerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVNCServerWithPortQueue(port uint16, queue objectivec.IObject) VZVNCServer {
	instance := getVZVNCServerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPort:queue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVNCServer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPort:queue:"), port, queue)
	return VZVNCServerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVNCServerWithPortQueueSecurityConfiguration(port uint16, queue objectivec.IObject, configuration objectivec.IObject) VZVNCServer {
	instance := getVZVNCServerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPort:queue:securityConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVNCServer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPort:queue:securityConfiguration:"), port, queue, configuration)
	return VZVNCServerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) FramebufferDidUpdateGraphicsOrientation(framebuffer objectivec.IObject, orientation int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("framebuffer:didUpdateGraphicsOrientation:"), framebuffer, orientation)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) FramebufferDidUpdateColorSpace(space objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("framebufferDidUpdateColorSpace:"), space)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) Start() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("start"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) Stop() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("stop"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) InitWithBonjourServiceName(name objectivec.IObject) VZVNCServer {
	rv := objc.SendIfResponds[VZVNCServer](v.ID, objc.Sel("initWithBonjourServiceName:"), name)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) InitWithBonjourServiceNameQueue(name objectivec.IObject, queue objectivec.IObject) VZVNCServer {
	rv := objc.SendIfResponds[VZVNCServer](v.ID, objc.Sel("initWithBonjourServiceName:queue:"), name, queue)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) InitWithBonjourServiceNameQueueSecurityConfiguration(name objectivec.IObject, queue objectivec.IObject, configuration objectivec.IObject) VZVNCServer {
	rv := objc.SendIfResponds[VZVNCServer](v.ID, objc.Sel("initWithBonjourServiceName:queue:securityConfiguration:"), name, queue, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) InitWithPort(port uint16) VZVNCServer {
	rv := objc.SendIfResponds[VZVNCServer](v.ID, objc.Sel("initWithPort:"), port)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) InitWithPortQueue(port uint16, queue objectivec.IObject) VZVNCServer {
	rv := objc.SendIfResponds[VZVNCServer](v.ID, objc.Sel("initWithPort:queue:"), port, queue)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) InitWithPortQueueSecurityConfiguration(port uint16, queue objectivec.IObject, configuration objectivec.IObject) VZVNCServer {
	rv := objc.SendIfResponds[VZVNCServer](v.ID, objc.Sel("initWithPort:queue:securityConfiguration:"), port, queue, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("delegate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDelegate:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) GraphicsDisplay() publicapi.IVZGraphicsDisplay {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("graphicsDisplay"))
	return publicapi.VZGraphicsDisplayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) SetGraphicsDisplay(value publicapi.IVZGraphicsDisplay) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setGraphicsDisplay:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) Port() uint16 {
	rv := objc.SendIfResponds[uint16](v.ID, objc.Sel("port"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) Queue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("queue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) SecurityConfiguration() IVZVNCSecurityConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("securityConfiguration"))
	return VZVNCSecurityConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) State() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("state"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) SetState(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setState:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) VirtualMachine() publicapi.IVZVirtualMachine {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("virtualMachine"))
	return publicapi.VZVirtualMachineFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCServer) SetVirtualMachine(value publicapi.IVZVirtualMachine) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVirtualMachine:"), value)
}
