// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCPluginRemoteInputHost] class.
var (
	_AVVCPluginRemoteInputHostClass     AVVCPluginRemoteInputHostClass
	_AVVCPluginRemoteInputHostClassOnce sync.Once
)

func getAVVCPluginRemoteInputHostClass() AVVCPluginRemoteInputHostClass {
	_AVVCPluginRemoteInputHostClassOnce.Do(func() {
		_AVVCPluginRemoteInputHostClass = AVVCPluginRemoteInputHostClass{class: objc.GetClass("AVVCPluginRemoteInputHost")}
	})
	return _AVVCPluginRemoteInputHostClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCPluginRemoteInputHostClass returns the class object for AVVCPluginRemoteInputHost.
func GetAVVCPluginRemoteInputHostClass() AVVCPluginRemoteInputHostClass {
	return getAVVCPluginRemoteInputHostClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCPluginRemoteInputHostClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCPluginRemoteInputHostClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCPluginRemoteInputHostClass) Alloc() AVVCPluginRemoteInputHost {
	rv := objc.SendIfResponds[AVVCPluginRemoteInputHost](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCPluginRemoteInputHost.AllBundles]
//   - [AVVCPluginRemoteInputHost.FindDeviceWithIdentifier]
//   - [AVVCPluginRemoteInputHost.FindFirstBluetoothDevice]
//   - [AVVCPluginRemoteInputHost.InputPluginDidPublishDevice]
//   - [AVVCPluginRemoteInputHost.InputPluginDidUnpublishDevice]
//   - [AVVCPluginRemoteInputHost.InvalidatePlugins]
//   - [AVVCPluginRemoteInputHost.MMotherController]
//   - [AVVCPluginRemoteInputHost.SetMMotherController]
//   - [AVVCPluginRemoteInputHost.MockPluginEndpoint]
//   - [AVVCPluginRemoteInputHost.SetParentVoiceController]
type AVVCPluginRemoteInputHost struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCPluginRemoteInputHostFromID constructs a [AVVCPluginRemoteInputHost] from an objc.ID.
func AVVCPluginRemoteInputHostFromID(id objc.ID) AVVCPluginRemoteInputHost {
	return AVVCPluginRemoteInputHost{objectivec.Object{ID: id}}
}

// Ensure AVVCPluginRemoteInputHost implements IAVVCPluginRemoteInputHost.
var _ IAVVCPluginRemoteInputHost = AVVCPluginRemoteInputHost{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCPluginRemoteInputHost] class.
//
// # Methods
//
//   - [IAVVCPluginRemoteInputHost.AllBundles]
//   - [IAVVCPluginRemoteInputHost.FindDeviceWithIdentifier]
//   - [IAVVCPluginRemoteInputHost.FindFirstBluetoothDevice]
//   - [IAVVCPluginRemoteInputHost.InputPluginDidPublishDevice]
//   - [IAVVCPluginRemoteInputHost.InputPluginDidUnpublishDevice]
//   - [IAVVCPluginRemoteInputHost.InvalidatePlugins]
//   - [IAVVCPluginRemoteInputHost.MMotherController]
//   - [IAVVCPluginRemoteInputHost.SetMMotherController]
//   - [IAVVCPluginRemoteInputHost.MockPluginEndpoint]
//   - [IAVVCPluginRemoteInputHost.SetParentVoiceController]
type IAVVCPluginRemoteInputHost interface {
	objectivec.IObject

	// Topic: Methods

	AllBundles(bundles *objc.ID) objectivec.IObject
	FindDeviceWithIdentifier(identifier objectivec.IObject) objectivec.IObject
	FindFirstBluetoothDevice() objectivec.IObject
	InputPluginDidPublishDevice(plugin objectivec.IObject, device objectivec.IObject)
	InputPluginDidUnpublishDevice(plugin objectivec.IObject, device objectivec.IObject)
	InvalidatePlugins()
	MMotherController() IAVVoiceController
	SetMMotherController(value IAVVoiceController)
	MockPluginEndpoint() objectivec.IObject
	SetParentVoiceController(controller objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCPluginRemoteInputHost) Init() AVVCPluginRemoteInputHost {
	rv := objc.SendIfResponds[AVVCPluginRemoteInputHost](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCPluginRemoteInputHost) Autorelease() AVVCPluginRemoteInputHost {
	rv := objc.SendIfResponds[AVVCPluginRemoteInputHost](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCPluginRemoteInputHost creates a new AVVCPluginRemoteInputHost instance.
func NewAVVCPluginRemoteInputHost() AVVCPluginRemoteInputHost {
	class := getAVVCPluginRemoteInputHostClass()
	rv := objc.SendIfResponds[AVVCPluginRemoteInputHost](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCPluginRemoteInputHost) AllBundles(bundles *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("allBundles:"), unsafe.Pointer(bundles))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCPluginRemoteInputHost) FindDeviceWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("findDeviceWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCPluginRemoteInputHost) FindFirstBluetoothDevice() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("findFirstBluetoothDevice"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCPluginRemoteInputHost) InputPluginDidPublishDevice(plugin objectivec.IObject, device objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("inputPlugin:didPublishDevice:"), plugin, device)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCPluginRemoteInputHost) InputPluginDidUnpublishDevice(plugin objectivec.IObject, device objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("inputPlugin:didUnpublishDevice:"), plugin, device)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCPluginRemoteInputHost) InvalidatePlugins() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("invalidatePlugins"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCPluginRemoteInputHost) MockPluginEndpoint() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("mockPluginEndpoint"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCPluginRemoteInputHost) SetParentVoiceController(controller objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setParentVoiceController:"), controller)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCPluginRemoteInputHost) MMotherController() IAVVoiceController {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("mMotherController"))
	return AVVoiceControllerFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCPluginRemoteInputHost) SetMMotherController(value IAVVoiceController) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setMMotherController:"), value)
}
