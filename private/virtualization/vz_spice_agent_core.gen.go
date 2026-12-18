// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZSpiceAgentCore] class.
var (
	_VZSpiceAgentCoreClass     VZSpiceAgentCoreClass
	_VZSpiceAgentCoreClassOnce sync.Once
)

func getVZSpiceAgentCoreClass() VZSpiceAgentCoreClass {
	_VZSpiceAgentCoreClassOnce.Do(func() {
		_VZSpiceAgentCoreClass = VZSpiceAgentCoreClass{class: objc.GetClass("_VZSpiceAgentCore")}
	})
	return _VZSpiceAgentCoreClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSpiceAgentCoreClass returns the class object for _VZSpiceAgentCore.
func GetVZSpiceAgentCoreClass() VZSpiceAgentCoreClass {
	return getVZSpiceAgentCoreClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSpiceAgentCoreClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSpiceAgentCoreClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSpiceAgentCoreClass) Alloc() VZSpiceAgentCore {
	rv := objc.SendIfResponds[VZSpiceAgentCore](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZSpiceAgentCore.DidClosePort]
//   - [VZSpiceAgentCore.DidOpenPort]
//   - [VZSpiceAgentCore.IsValid]
//   - [VZSpiceAgentCore.PasteboardItemProvideDataForType]
//   - [VZSpiceAgentCore.Pause]
//   - [VZSpiceAgentCore.Resume]
//   - [VZSpiceAgentCore.Stop]
//   - [VZSpiceAgentCore.InitWithPasteboardQueueCapabilitiesInputOutput]
//   - [VZSpiceAgentCore.DebugDescription]
//   - [VZSpiceAgentCore.Description]
//   - [VZSpiceAgentCore.Hash]
//   - [VZSpiceAgentCore.Superclass]
type VZSpiceAgentCore struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSpiceAgentCoreFromID constructs a [VZSpiceAgentCore] from an objc.ID.
func VZSpiceAgentCoreFromID(id objc.ID) VZSpiceAgentCore {
	return VZSpiceAgentCore{objectivec.Object{ID: id}}
}

// Ensure VZSpiceAgentCore implements IVZSpiceAgentCore.
var _ IVZSpiceAgentCore = VZSpiceAgentCore{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSpiceAgentCore] class.
//
// # Methods
//
//   - [IVZSpiceAgentCore.DidClosePort]
//   - [IVZSpiceAgentCore.DidOpenPort]
//   - [IVZSpiceAgentCore.IsValid]
//   - [IVZSpiceAgentCore.PasteboardItemProvideDataForType]
//   - [IVZSpiceAgentCore.Pause]
//   - [IVZSpiceAgentCore.Resume]
//   - [IVZSpiceAgentCore.Stop]
//   - [IVZSpiceAgentCore.InitWithPasteboardQueueCapabilitiesInputOutput]
//   - [IVZSpiceAgentCore.DebugDescription]
//   - [IVZSpiceAgentCore.Description]
//   - [IVZSpiceAgentCore.Hash]
//   - [IVZSpiceAgentCore.Superclass]
type IVZSpiceAgentCore interface {
	objectivec.IObject

	// Topic: Methods

	DidClosePort()
	DidOpenPort()
	IsValid() bool
	PasteboardItemProvideDataForType(pasteboard objectivec.IObject, item objectivec.IObject, type_ objectivec.IObject)
	Pause()
	Resume()
	Stop()
	InitWithPasteboardQueueCapabilitiesInputOutput(pasteboard objectivec.IObject, queue dispatch.Queue, capabilities objectivec.IObject, input *FileDescriptor, output *FileDescriptor) VZSpiceAgentCore
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSpiceAgentCore) Init() VZSpiceAgentCore {
	rv := objc.SendIfResponds[VZSpiceAgentCore](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSpiceAgentCore) Autorelease() VZSpiceAgentCore {
	rv := objc.SendIfResponds[VZSpiceAgentCore](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSpiceAgentCore creates a new VZSpiceAgentCore instance.
func NewVZSpiceAgentCore() VZSpiceAgentCore {
	class := getVZSpiceAgentCoreClass()
	rv := objc.SendIfResponds[VZSpiceAgentCore](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZSpiceAgentCoreWithPasteboardQueueCapabilitiesInputOutput(pasteboard objectivec.IObject, queue dispatch.Queue, capabilities objectivec.IObject, input *FileDescriptor, output *FileDescriptor) VZSpiceAgentCore {
	instance := getVZSpiceAgentCoreClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPasteboard:queue:capabilities:input:output:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZSpiceAgentCore{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPasteboard:queue:capabilities:input:output:"), pasteboard, uintptr(queue.Handle()), capabilities, unsafe.Pointer(input), unsafe.Pointer(output))
	return VZSpiceAgentCoreFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) DidClosePort() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("didClosePort"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) DidOpenPort() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("didOpenPort"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) IsValid() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isValid"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) PasteboardItemProvideDataForType(pasteboard objectivec.IObject, item objectivec.IObject, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("pasteboard:item:provideDataForType:"), pasteboard, item, type_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) Pause() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("pause"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) Resume() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("resume"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) Stop() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("stop"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) InitWithPasteboardQueueCapabilitiesInputOutput(pasteboard objectivec.IObject, queue dispatch.Queue, capabilities objectivec.IObject, input *FileDescriptor, output *FileDescriptor) VZSpiceAgentCore {
	rv := objc.SendIfResponds[VZSpiceAgentCore](v.ID, objc.Sel("initWithPasteboard:queue:capabilities:input:output:"), pasteboard, uintptr(queue.Handle()), capabilities, unsafe.Pointer(input), unsafe.Pointer(output))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCore) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
