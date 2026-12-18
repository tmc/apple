// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYGTCAMetalLayerInfo] class.
var (
	_DYGTCAMetalLayerInfoClass     DYGTCAMetalLayerInfoClass
	_DYGTCAMetalLayerInfoClassOnce sync.Once
)

func getDYGTCAMetalLayerInfoClass() DYGTCAMetalLayerInfoClass {
	_DYGTCAMetalLayerInfoClassOnce.Do(func() {
		_DYGTCAMetalLayerInfoClass = DYGTCAMetalLayerInfoClass{class: objc.GetClass("DYGTCAMetalLayerInfo")}
	})
	return _DYGTCAMetalLayerInfoClass
}

// GetDYGTCAMetalLayerInfoClass returns the class object for DYGTCAMetalLayerInfo.
func GetDYGTCAMetalLayerInfoClass() DYGTCAMetalLayerInfoClass {
	return getDYGTCAMetalLayerInfoClass()
}

type DYGTCAMetalLayerInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYGTCAMetalLayerInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYGTCAMetalLayerInfoClass) Alloc() DYGTCAMetalLayerInfo {
	rv := objc.SendIfResponds[DYGTCAMetalLayerInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYGTCAMetalLayerInfo.DeviceAddress]
//   - [DYGTCAMetalLayerInfo.SetDeviceAddress]
//   - [DYGTCAMetalLayerInfo.DeviceStreamRef]
//   - [DYGTCAMetalLayerInfo.SetDeviceStreamRef]
//   - [DYGTCAMetalLayerInfo.EncodeWithCoder]
//   - [DYGTCAMetalLayerInfo.Frame]
//   - [DYGTCAMetalLayerInfo.SetFrame]
//   - [DYGTCAMetalLayerInfo.LayerAddress]
//   - [DYGTCAMetalLayerInfo.SetLayerAddress]
//   - [DYGTCAMetalLayerInfo.LayerStreamRef]
//   - [DYGTCAMetalLayerInfo.SetLayerStreamRef]
//   - [DYGTCAMetalLayerInfo.Name]
//   - [DYGTCAMetalLayerInfo.SetName]
//   - [DYGTCAMetalLayerInfo.InitWithCoder]
type DYGTCAMetalLayerInfo struct {
	objectivec.Object
}

// DYGTCAMetalLayerInfoFromID constructs a [DYGTCAMetalLayerInfo] from an objc.ID.
func DYGTCAMetalLayerInfoFromID(id objc.ID) DYGTCAMetalLayerInfo {
	return DYGTCAMetalLayerInfo{objectivec.Object{ID: id}}
}

// Ensure DYGTCAMetalLayerInfo implements IDYGTCAMetalLayerInfo.
var _ IDYGTCAMetalLayerInfo = DYGTCAMetalLayerInfo{}

// An interface definition for the [DYGTCAMetalLayerInfo] class.
//
// # Methods
//
//   - [IDYGTCAMetalLayerInfo.DeviceAddress]
//   - [IDYGTCAMetalLayerInfo.SetDeviceAddress]
//   - [IDYGTCAMetalLayerInfo.DeviceStreamRef]
//   - [IDYGTCAMetalLayerInfo.SetDeviceStreamRef]
//   - [IDYGTCAMetalLayerInfo.EncodeWithCoder]
//   - [IDYGTCAMetalLayerInfo.Frame]
//   - [IDYGTCAMetalLayerInfo.SetFrame]
//   - [IDYGTCAMetalLayerInfo.LayerAddress]
//   - [IDYGTCAMetalLayerInfo.SetLayerAddress]
//   - [IDYGTCAMetalLayerInfo.LayerStreamRef]
//   - [IDYGTCAMetalLayerInfo.SetLayerStreamRef]
//   - [IDYGTCAMetalLayerInfo.Name]
//   - [IDYGTCAMetalLayerInfo.SetName]
//   - [IDYGTCAMetalLayerInfo.InitWithCoder]
type IDYGTCAMetalLayerInfo interface {
	objectivec.IObject

	// Topic: Methods

	DeviceAddress() uint64
	SetDeviceAddress(value uint64)
	DeviceStreamRef() uint64
	SetDeviceStreamRef(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	Frame() corefoundation.CGRect
	SetFrame(value corefoundation.CGRect)
	LayerAddress() uint64
	SetLayerAddress(value uint64)
	LayerStreamRef() uint64
	SetLayerStreamRef(value uint64)
	Name() string
	SetName(value string)
	InitWithCoder(coder foundation.INSCoder) DYGTCAMetalLayerInfo
}

// Init initializes the instance.
func (d DYGTCAMetalLayerInfo) Init() DYGTCAMetalLayerInfo {
	rv := objc.SendIfResponds[DYGTCAMetalLayerInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYGTCAMetalLayerInfo) Autorelease() DYGTCAMetalLayerInfo {
	rv := objc.SendIfResponds[DYGTCAMetalLayerInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYGTCAMetalLayerInfo creates a new DYGTCAMetalLayerInfo instance.
func NewDYGTCAMetalLayerInfo() DYGTCAMetalLayerInfo {
	class := getDYGTCAMetalLayerInfoClass()
	rv := objc.SendIfResponds[DYGTCAMetalLayerInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYGTCAMetalLayerInfoWithCoder(coder objectivec.IObject) DYGTCAMetalLayerInfo {
	instance := getDYGTCAMetalLayerInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DYGTCAMetalLayerInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYGTCAMetalLayerInfoFromID(rv)
}

func (d DYGTCAMetalLayerInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYGTCAMetalLayerInfo) InitWithCoder(coder foundation.INSCoder) DYGTCAMetalLayerInfo {
	rv := objc.SendIfResponds[DYGTCAMetalLayerInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYGTCAMetalLayerInfoClass DYGTCAMetalLayerInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYGTCAMetalLayerInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYGTCAMetalLayerInfo) DeviceAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("deviceAddress"))
	return rv
}
func (d DYGTCAMetalLayerInfo) SetDeviceAddress(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDeviceAddress:"), value)
}
func (d DYGTCAMetalLayerInfo) DeviceStreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("deviceStreamRef"))
	return rv
}
func (d DYGTCAMetalLayerInfo) SetDeviceStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDeviceStreamRef:"), value)
}
func (d DYGTCAMetalLayerInfo) Frame() corefoundation.CGRect {
	rv := objc.SendIfResponds[corefoundation.CGRect](d.ID, objc.Sel("frame"))
	return corefoundation.CGRect(rv)
}
func (d DYGTCAMetalLayerInfo) SetFrame(value corefoundation.CGRect) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFrame:"), value)
}
func (d DYGTCAMetalLayerInfo) LayerAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("layerAddress"))
	return rv
}
func (d DYGTCAMetalLayerInfo) SetLayerAddress(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLayerAddress:"), value)
}
func (d DYGTCAMetalLayerInfo) LayerStreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("layerStreamRef"))
	return rv
}
func (d DYGTCAMetalLayerInfo) SetLayerStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLayerStreamRef:"), value)
}
func (d DYGTCAMetalLayerInfo) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYGTCAMetalLayerInfo) SetName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}
