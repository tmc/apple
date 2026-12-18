// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYGTMTLCommandQueueInfo] class.
var (
	_DYGTMTLCommandQueueInfoClass     DYGTMTLCommandQueueInfoClass
	_DYGTMTLCommandQueueInfoClassOnce sync.Once
)

func getDYGTMTLCommandQueueInfoClass() DYGTMTLCommandQueueInfoClass {
	_DYGTMTLCommandQueueInfoClassOnce.Do(func() {
		_DYGTMTLCommandQueueInfoClass = DYGTMTLCommandQueueInfoClass{class: objc.GetClass("DYGTMTLCommandQueueInfo")}
	})
	return _DYGTMTLCommandQueueInfoClass
}

// GetDYGTMTLCommandQueueInfoClass returns the class object for DYGTMTLCommandQueueInfo.
func GetDYGTMTLCommandQueueInfoClass() DYGTMTLCommandQueueInfoClass {
	return getDYGTMTLCommandQueueInfoClass()
}

type DYGTMTLCommandQueueInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYGTMTLCommandQueueInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYGTMTLCommandQueueInfoClass) Alloc() DYGTMTLCommandQueueInfo {
	rv := objc.SendIfResponds[DYGTMTLCommandQueueInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYGTMTLCommandQueueInfo.CanBeCaptured]
//   - [DYGTMTLCommandQueueInfo.SetCanBeCaptured]
//   - [DYGTMTLCommandQueueInfo.DeviceAddress]
//   - [DYGTMTLCommandQueueInfo.SetDeviceAddress]
//   - [DYGTMTLCommandQueueInfo.DeviceStreamRef]
//   - [DYGTMTLCommandQueueInfo.SetDeviceStreamRef]
//   - [DYGTMTLCommandQueueInfo.EncodeWithCoder]
//   - [DYGTMTLCommandQueueInfo.IsInternalQueue]
//   - [DYGTMTLCommandQueueInfo.SetIsInternalQueue]
//   - [DYGTMTLCommandQueueInfo.IsOpenGLQueue]
//   - [DYGTMTLCommandQueueInfo.SetIsOpenGLQueue]
//   - [DYGTMTLCommandQueueInfo.Label]
//   - [DYGTMTLCommandQueueInfo.SetLabel]
//   - [DYGTMTLCommandQueueInfo.QueueAddress]
//   - [DYGTMTLCommandQueueInfo.SetQueueAddress]
//   - [DYGTMTLCommandQueueInfo.StreamRef]
//   - [DYGTMTLCommandQueueInfo.SetStreamRef]
//   - [DYGTMTLCommandQueueInfo.ToolsDeviceAddress]
//   - [DYGTMTLCommandQueueInfo.SetToolsDeviceAddress]
//   - [DYGTMTLCommandQueueInfo.ToolsQueueAddress]
//   - [DYGTMTLCommandQueueInfo.SetToolsQueueAddress]
//   - [DYGTMTLCommandQueueInfo.InitWithCoder]
type DYGTMTLCommandQueueInfo struct {
	objectivec.Object
}

// DYGTMTLCommandQueueInfoFromID constructs a [DYGTMTLCommandQueueInfo] from an objc.ID.
func DYGTMTLCommandQueueInfoFromID(id objc.ID) DYGTMTLCommandQueueInfo {
	return DYGTMTLCommandQueueInfo{objectivec.Object{ID: id}}
}

// Ensure DYGTMTLCommandQueueInfo implements IDYGTMTLCommandQueueInfo.
var _ IDYGTMTLCommandQueueInfo = DYGTMTLCommandQueueInfo{}

// An interface definition for the [DYGTMTLCommandQueueInfo] class.
//
// # Methods
//
//   - [IDYGTMTLCommandQueueInfo.CanBeCaptured]
//   - [IDYGTMTLCommandQueueInfo.SetCanBeCaptured]
//   - [IDYGTMTLCommandQueueInfo.DeviceAddress]
//   - [IDYGTMTLCommandQueueInfo.SetDeviceAddress]
//   - [IDYGTMTLCommandQueueInfo.DeviceStreamRef]
//   - [IDYGTMTLCommandQueueInfo.SetDeviceStreamRef]
//   - [IDYGTMTLCommandQueueInfo.EncodeWithCoder]
//   - [IDYGTMTLCommandQueueInfo.IsInternalQueue]
//   - [IDYGTMTLCommandQueueInfo.SetIsInternalQueue]
//   - [IDYGTMTLCommandQueueInfo.IsOpenGLQueue]
//   - [IDYGTMTLCommandQueueInfo.SetIsOpenGLQueue]
//   - [IDYGTMTLCommandQueueInfo.Label]
//   - [IDYGTMTLCommandQueueInfo.SetLabel]
//   - [IDYGTMTLCommandQueueInfo.QueueAddress]
//   - [IDYGTMTLCommandQueueInfo.SetQueueAddress]
//   - [IDYGTMTLCommandQueueInfo.StreamRef]
//   - [IDYGTMTLCommandQueueInfo.SetStreamRef]
//   - [IDYGTMTLCommandQueueInfo.ToolsDeviceAddress]
//   - [IDYGTMTLCommandQueueInfo.SetToolsDeviceAddress]
//   - [IDYGTMTLCommandQueueInfo.ToolsQueueAddress]
//   - [IDYGTMTLCommandQueueInfo.SetToolsQueueAddress]
//   - [IDYGTMTLCommandQueueInfo.InitWithCoder]
type IDYGTMTLCommandQueueInfo interface {
	objectivec.IObject

	// Topic: Methods

	CanBeCaptured() bool
	SetCanBeCaptured(value bool)
	DeviceAddress() uint64
	SetDeviceAddress(value uint64)
	DeviceStreamRef() uint64
	SetDeviceStreamRef(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	IsInternalQueue() bool
	SetIsInternalQueue(value bool)
	IsOpenGLQueue() bool
	SetIsOpenGLQueue(value bool)
	Label() string
	SetLabel(value string)
	QueueAddress() uint64
	SetQueueAddress(value uint64)
	StreamRef() uint64
	SetStreamRef(value uint64)
	ToolsDeviceAddress() uint64
	SetToolsDeviceAddress(value uint64)
	ToolsQueueAddress() uint64
	SetToolsQueueAddress(value uint64)
	InitWithCoder(coder foundation.INSCoder) DYGTMTLCommandQueueInfo
}

// Init initializes the instance.
func (d DYGTMTLCommandQueueInfo) Init() DYGTMTLCommandQueueInfo {
	rv := objc.SendIfResponds[DYGTMTLCommandQueueInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYGTMTLCommandQueueInfo) Autorelease() DYGTMTLCommandQueueInfo {
	rv := objc.SendIfResponds[DYGTMTLCommandQueueInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYGTMTLCommandQueueInfo creates a new DYGTMTLCommandQueueInfo instance.
func NewDYGTMTLCommandQueueInfo() DYGTMTLCommandQueueInfo {
	class := getDYGTMTLCommandQueueInfoClass()
	rv := objc.SendIfResponds[DYGTMTLCommandQueueInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYGTMTLCommandQueueInfoWithCoder(coder objectivec.IObject) DYGTMTLCommandQueueInfo {
	instance := getDYGTMTLCommandQueueInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DYGTMTLCommandQueueInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYGTMTLCommandQueueInfoFromID(rv)
}

func (d DYGTMTLCommandQueueInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYGTMTLCommandQueueInfo) InitWithCoder(coder foundation.INSCoder) DYGTMTLCommandQueueInfo {
	rv := objc.SendIfResponds[DYGTMTLCommandQueueInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYGTMTLCommandQueueInfoClass DYGTMTLCommandQueueInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYGTMTLCommandQueueInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYGTMTLCommandQueueInfo) CanBeCaptured() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("canBeCaptured"))
	return rv
}
func (d DYGTMTLCommandQueueInfo) SetCanBeCaptured(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCanBeCaptured:"), value)
}
func (d DYGTMTLCommandQueueInfo) DeviceAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("deviceAddress"))
	return rv
}
func (d DYGTMTLCommandQueueInfo) SetDeviceAddress(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDeviceAddress:"), value)
}
func (d DYGTMTLCommandQueueInfo) DeviceStreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("deviceStreamRef"))
	return rv
}
func (d DYGTMTLCommandQueueInfo) SetDeviceStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDeviceStreamRef:"), value)
}
func (d DYGTMTLCommandQueueInfo) IsInternalQueue() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isInternalQueue"))
	return rv
}
func (d DYGTMTLCommandQueueInfo) SetIsInternalQueue(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsInternalQueue:"), value)
}
func (d DYGTMTLCommandQueueInfo) IsOpenGLQueue() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isOpenGLQueue"))
	return rv
}
func (d DYGTMTLCommandQueueInfo) SetIsOpenGLQueue(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsOpenGLQueue:"), value)
}
func (d DYGTMTLCommandQueueInfo) Label() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYGTMTLCommandQueueInfo) SetLabel(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (d DYGTMTLCommandQueueInfo) QueueAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("queueAddress"))
	return rv
}
func (d DYGTMTLCommandQueueInfo) SetQueueAddress(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setQueueAddress:"), value)
}
func (d DYGTMTLCommandQueueInfo) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("streamRef"))
	return rv
}
func (d DYGTMTLCommandQueueInfo) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStreamRef:"), value)
}
func (d DYGTMTLCommandQueueInfo) ToolsDeviceAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("toolsDeviceAddress"))
	return rv
}
func (d DYGTMTLCommandQueueInfo) SetToolsDeviceAddress(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setToolsDeviceAddress:"), value)
}
func (d DYGTMTLCommandQueueInfo) ToolsQueueAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("toolsQueueAddress"))
	return rv
}
func (d DYGTMTLCommandQueueInfo) SetToolsQueueAddress(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setToolsQueueAddress:"), value)
}
