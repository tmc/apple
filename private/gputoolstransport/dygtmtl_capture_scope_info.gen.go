// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYGTMTLCaptureScopeInfo] class.
var (
	_DYGTMTLCaptureScopeInfoClass     DYGTMTLCaptureScopeInfoClass
	_DYGTMTLCaptureScopeInfoClassOnce sync.Once
)

func getDYGTMTLCaptureScopeInfoClass() DYGTMTLCaptureScopeInfoClass {
	_DYGTMTLCaptureScopeInfoClassOnce.Do(func() {
		_DYGTMTLCaptureScopeInfoClass = DYGTMTLCaptureScopeInfoClass{class: objc.GetClass("DYGTMTLCaptureScopeInfo")}
	})
	return _DYGTMTLCaptureScopeInfoClass
}

// GetDYGTMTLCaptureScopeInfoClass returns the class object for DYGTMTLCaptureScopeInfo.
func GetDYGTMTLCaptureScopeInfoClass() DYGTMTLCaptureScopeInfoClass {
	return getDYGTMTLCaptureScopeInfoClass()
}

type DYGTMTLCaptureScopeInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYGTMTLCaptureScopeInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYGTMTLCaptureScopeInfoClass) Alloc() DYGTMTLCaptureScopeInfo {
	rv := objc.SendIfResponds[DYGTMTLCaptureScopeInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYGTMTLCaptureScopeInfo.CommandQueueStreamRef]
//   - [DYGTMTLCaptureScopeInfo.SetCommandQueueStreamRef]
//   - [DYGTMTLCaptureScopeInfo.DeviceAddress]
//   - [DYGTMTLCaptureScopeInfo.SetDeviceAddress]
//   - [DYGTMTLCaptureScopeInfo.DeviceStreamRef]
//   - [DYGTMTLCaptureScopeInfo.SetDeviceStreamRef]
//   - [DYGTMTLCaptureScopeInfo.EncodeWithCoder]
//   - [DYGTMTLCaptureScopeInfo.IsDefaultCapturable]
//   - [DYGTMTLCaptureScopeInfo.SetIsDefaultCapturable]
//   - [DYGTMTLCaptureScopeInfo.Label]
//   - [DYGTMTLCaptureScopeInfo.SetLabel]
//   - [DYGTMTLCaptureScopeInfo.ScopeAddress]
//   - [DYGTMTLCaptureScopeInfo.SetScopeAddress]
//   - [DYGTMTLCaptureScopeInfo.ScopeStreamRef]
//   - [DYGTMTLCaptureScopeInfo.SetScopeStreamRef]
//   - [DYGTMTLCaptureScopeInfo.InitWithCoder]
type DYGTMTLCaptureScopeInfo struct {
	objectivec.Object
}

// DYGTMTLCaptureScopeInfoFromID constructs a [DYGTMTLCaptureScopeInfo] from an objc.ID.
func DYGTMTLCaptureScopeInfoFromID(id objc.ID) DYGTMTLCaptureScopeInfo {
	return DYGTMTLCaptureScopeInfo{objectivec.Object{ID: id}}
}

// Ensure DYGTMTLCaptureScopeInfo implements IDYGTMTLCaptureScopeInfo.
var _ IDYGTMTLCaptureScopeInfo = DYGTMTLCaptureScopeInfo{}

// An interface definition for the [DYGTMTLCaptureScopeInfo] class.
//
// # Methods
//
//   - [IDYGTMTLCaptureScopeInfo.CommandQueueStreamRef]
//   - [IDYGTMTLCaptureScopeInfo.SetCommandQueueStreamRef]
//   - [IDYGTMTLCaptureScopeInfo.DeviceAddress]
//   - [IDYGTMTLCaptureScopeInfo.SetDeviceAddress]
//   - [IDYGTMTLCaptureScopeInfo.DeviceStreamRef]
//   - [IDYGTMTLCaptureScopeInfo.SetDeviceStreamRef]
//   - [IDYGTMTLCaptureScopeInfo.EncodeWithCoder]
//   - [IDYGTMTLCaptureScopeInfo.IsDefaultCapturable]
//   - [IDYGTMTLCaptureScopeInfo.SetIsDefaultCapturable]
//   - [IDYGTMTLCaptureScopeInfo.Label]
//   - [IDYGTMTLCaptureScopeInfo.SetLabel]
//   - [IDYGTMTLCaptureScopeInfo.ScopeAddress]
//   - [IDYGTMTLCaptureScopeInfo.SetScopeAddress]
//   - [IDYGTMTLCaptureScopeInfo.ScopeStreamRef]
//   - [IDYGTMTLCaptureScopeInfo.SetScopeStreamRef]
//   - [IDYGTMTLCaptureScopeInfo.InitWithCoder]
type IDYGTMTLCaptureScopeInfo interface {
	objectivec.IObject

	// Topic: Methods

	CommandQueueStreamRef() uint64
	SetCommandQueueStreamRef(value uint64)
	DeviceAddress() uint64
	SetDeviceAddress(value uint64)
	DeviceStreamRef() uint64
	SetDeviceStreamRef(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	IsDefaultCapturable() bool
	SetIsDefaultCapturable(value bool)
	Label() string
	SetLabel(value string)
	ScopeAddress() uint64
	SetScopeAddress(value uint64)
	ScopeStreamRef() uint64
	SetScopeStreamRef(value uint64)
	InitWithCoder(coder foundation.INSCoder) DYGTMTLCaptureScopeInfo
}

// Init initializes the instance.
func (d DYGTMTLCaptureScopeInfo) Init() DYGTMTLCaptureScopeInfo {
	rv := objc.SendIfResponds[DYGTMTLCaptureScopeInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYGTMTLCaptureScopeInfo) Autorelease() DYGTMTLCaptureScopeInfo {
	rv := objc.SendIfResponds[DYGTMTLCaptureScopeInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYGTMTLCaptureScopeInfo creates a new DYGTMTLCaptureScopeInfo instance.
func NewDYGTMTLCaptureScopeInfo() DYGTMTLCaptureScopeInfo {
	class := getDYGTMTLCaptureScopeInfoClass()
	rv := objc.SendIfResponds[DYGTMTLCaptureScopeInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYGTMTLCaptureScopeInfoWithCoder(coder objectivec.IObject) DYGTMTLCaptureScopeInfo {
	instance := getDYGTMTLCaptureScopeInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DYGTMTLCaptureScopeInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYGTMTLCaptureScopeInfoFromID(rv)
}

func (d DYGTMTLCaptureScopeInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYGTMTLCaptureScopeInfo) InitWithCoder(coder foundation.INSCoder) DYGTMTLCaptureScopeInfo {
	rv := objc.SendIfResponds[DYGTMTLCaptureScopeInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYGTMTLCaptureScopeInfoClass DYGTMTLCaptureScopeInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYGTMTLCaptureScopeInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYGTMTLCaptureScopeInfo) CommandQueueStreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("commandQueueStreamRef"))
	return rv
}
func (d DYGTMTLCaptureScopeInfo) SetCommandQueueStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCommandQueueStreamRef:"), value)
}
func (d DYGTMTLCaptureScopeInfo) DeviceAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("deviceAddress"))
	return rv
}
func (d DYGTMTLCaptureScopeInfo) SetDeviceAddress(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDeviceAddress:"), value)
}
func (d DYGTMTLCaptureScopeInfo) DeviceStreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("deviceStreamRef"))
	return rv
}
func (d DYGTMTLCaptureScopeInfo) SetDeviceStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDeviceStreamRef:"), value)
}
func (d DYGTMTLCaptureScopeInfo) IsDefaultCapturable() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDefaultCapturable"))
	return rv
}
func (d DYGTMTLCaptureScopeInfo) SetIsDefaultCapturable(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsDefaultCapturable:"), value)
}
func (d DYGTMTLCaptureScopeInfo) Label() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYGTMTLCaptureScopeInfo) SetLabel(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (d DYGTMTLCaptureScopeInfo) ScopeAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("scopeAddress"))
	return rv
}
func (d DYGTMTLCaptureScopeInfo) SetScopeAddress(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScopeAddress:"), value)
}
func (d DYGTMTLCaptureScopeInfo) ScopeStreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("scopeStreamRef"))
	return rv
}
func (d DYGTMTLCaptureScopeInfo) SetScopeStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScopeStreamRef:"), value)
}
