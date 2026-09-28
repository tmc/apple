// Code generated from Apple documentation for ImageCaptureCore. DO NOT EDIT.

package imagecapturecore

import (
	"fmt"

	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Methods for detecting cameras, getting metadata and thumbnails, handling access and capability changes, and performing other actions on connected cameras.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate
type ICCameraDeviceDelegate interface {
	objectivec.IObject
	ICDeviceDelegate

	// Tells the client that the camera device is done enumerating its content and is ready to receive requests.
	//
	// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/deviceDidBecomeReady(withCompleteContentCatalog:)
	DeviceDidBecomeReadyWithCompleteContentCatalog(device IICCameraDevice)

	// Tells the client when objects are added to the device.
	//
	// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didAdd:)-8oukd
	CameraDeviceDidAddItems(camera IICCameraDevice, items []ICCameraItem)

	// Tells the client when objects are removed from the device.
	//
	// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didRemove:)-4m5al
	CameraDeviceDidRemoveItems(camera IICCameraDevice, items []ICCameraItem)

	// Tells the client when one or more objects are renamed on the device.
	//
	// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didRenameItems:)
	CameraDeviceDidRenameItems(camera IICCameraDevice, items []ICCameraItem)

	// Tells the client when the metadata requested for an item on a camera is available.
	//
	// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didReceiveMetadata:for:error:)
	CameraDeviceDidReceiveMetadataForItemError(camera IICCameraDevice, metadata foundation.INSDictionary, item IICCameraItem, error_ foundation.NSError)

	// Tells the client when the requested thumbnail is available.
	//
	// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didReceiveThumbnail:for:error:)
	CameraDeviceDidReceiveThumbnailForItemError(camera IICCameraDevice, thumbnail coregraphics.CGImageRef, item IICCameraItem, error_ foundation.NSError)

	// Tells the client when a capability of a camera changes.
	//
	// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDeviceDidChangeCapability(_:)
	CameraDeviceDidChangeCapability(camera IICCameraDevice)

	// Tells the client when an Apple device has been locked, and media is unavailable until the restriction has been removed.
	//
	// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDeviceDidEnableAccessRestriction(_:)
	CameraDeviceDidEnableAccessRestriction(device IICDevice)

	// Tells the client when an Apple device has been unlocked, paired to the host, and media is available.
	//
	// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDeviceDidRemoveAccessRestriction(_:)
	CameraDeviceDidRemoveAccessRestriction(device IICDevice)

	// Tells the client about a PTP event.
	//
	// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didReceivePTPEvent:)
	CameraDeviceDidReceivePTPEvent(camera IICCameraDevice, eventData foundation.NSData)
}

// ICCameraDeviceDelegateObject wraps an existing Objective-C object that conforms to the ICCameraDeviceDelegate protocol.
type ICCameraDeviceDelegateObject struct {
	objectivec.Object
}

func (o ICCameraDeviceDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// ICCameraDeviceDelegateObjectFromID constructs a [ICCameraDeviceDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func ICCameraDeviceDelegateObjectFromID(id objc.ID) ICCameraDeviceDelegateObject {
	return ICCameraDeviceDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the client that the camera device is done enumerating its content and
// is ready to receive requests.
//
// # Discussion
//
// You must open a session on the device before you can enumerate its content
// and make it ready to receive requests.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/deviceDidBecomeReady(withCompleteContentCatalog:)
func (o ICCameraDeviceDelegateObject) DeviceDidBecomeReadyWithCompleteContentCatalog(device IICCameraDevice) {
	objc.Send[struct{}](o.ID, objc.Sel("deviceDidBecomeReadyWithCompleteContentCatalog:"), device)
}

// Tells the client when objects are added to the device.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didAdd:)-8oukd
func (o ICCameraDeviceDelegateObject) CameraDeviceDidAddItems(camera IICCameraDevice, items []ICCameraItem) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didAddItems:"), camera, items)
}

// Tells the client when objects are removed from the device.
//
// # Discussion
//
// The objects in items are instances of the ICCameraFile class.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didRemove:)-4m5al
func (o ICCameraDeviceDelegateObject) CameraDeviceDidRemoveItems(camera IICCameraDevice, items []ICCameraItem) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didRemoveItems:"), camera, items)
}

// Tells the client when one or more objects are renamed on the device.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didRenameItems:)
func (o ICCameraDeviceDelegateObject) CameraDeviceDidRenameItems(camera IICCameraDevice, items []ICCameraItem) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didRenameItems:"), camera, items)
}

// Tells the client when the metadata requested for an item on a camera is
// available.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didReceiveMetadata:for:error:)
func (o ICCameraDeviceDelegateObject) CameraDeviceDidReceiveMetadataForItemError(camera IICCameraDevice, metadata foundation.INSDictionary, item IICCameraItem, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didReceiveMetadata:forItem:error:"), camera, metadata, item, error_)
}

// Tells the client when the requested thumbnail is available.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didReceiveThumbnail:for:error:)
func (o ICCameraDeviceDelegateObject) CameraDeviceDidReceiveThumbnailForItemError(camera IICCameraDevice, thumbnail coregraphics.CGImageRef, item IICCameraItem, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didReceiveThumbnail:forItem:error:"), camera, thumbnail, item, error_)
}

// Tells the client when a capability of a camera changes.
//
// # Discussion
//
// For more information about device capabilities, see [ICDeviceCapability].
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDeviceDidChangeCapability(_:)
func (o ICCameraDeviceDelegateObject) CameraDeviceDidChangeCapability(camera IICCameraDevice) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDeviceDidChangeCapability:"), camera)
}

// Tells the client when an Apple device has been locked, and media is
// unavailable until the restriction has been removed.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDeviceDidEnableAccessRestriction(_:)
func (o ICCameraDeviceDelegateObject) CameraDeviceDidEnableAccessRestriction(device IICDevice) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDeviceDidEnableAccessRestriction:"), device)
}

// Tells the client when an Apple device has been unlocked, paired to the
// host, and media is available.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDeviceDidRemoveAccessRestriction(_:)
func (o ICCameraDeviceDelegateObject) CameraDeviceDidRemoveAccessRestriction(device IICDevice) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDeviceDidRemoveAccessRestriction:"), device)
}

// Tells the client about a PTP event.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didReceivePTPEvent:)
func (o ICCameraDeviceDelegateObject) CameraDeviceDidReceivePTPEvent(camera IICCameraDevice, eventData foundation.NSData) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didReceivePTPEvent:"), camera, eventData)
}

// Tells the client when an object is added to the device.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didAdd:)-9pnzo
func (o ICCameraDeviceDelegateObject) CameraDeviceDidAddItem(camera IICCameraDevice, item IICCameraItem) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didAddItem:"), camera, item)
}

// Tells the client when the camera completes a delete operation.
//
// # Discussion
//
// Initiate a delete operation using [ICCameraDevice.RequestDeleteFiles].
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didCompleteDeleteFilesWithError:)
func (o ICCameraDeviceDelegateObject) CameraDeviceDidCompleteDeleteFilesWithError(camera IICCameraDevice, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didCompleteDeleteFilesWithError:"), camera, error_)
}

// Tells the client when an object is removed from the device.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didRemove:)-9rz34
func (o ICCameraDeviceDelegateObject) CameraDeviceDidRemoveItem(camera IICCameraDevice, item IICCameraItem) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didRemoveItem:"), camera, item)
}

// Tells the client when the camera is about to execute queued requests for
// the metadata of a specific item.
//
// # Discussion
//
// If the request is no longer needed—for example, if the item is no longer
// displayed on the screen—the client can cancel sending a request to the
// camera, speeding up the execution queue.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:shouldGetMetadataOf:)
func (o ICCameraDeviceDelegateObject) CameraDeviceShouldGetMetadataOfItem(cameraDevice IICCameraDevice, item IICCameraItem) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("cameraDevice:shouldGetMetadataOfItem:"), cameraDevice, item)
	return rv
}

// Tells the client when the metadata requested for an item on a camera is
// available.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didReceiveMetadataFor:)
func (o ICCameraDeviceDelegateObject) CameraDeviceDidReceiveMetadataForItem(camera IICCameraDevice, item IICCameraItem) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didReceiveMetadataForItem:"), camera, item)
}

// Tells the client when the requested thumbnail is available.
//
// # Discussion
//
// This method is deprecated. Use
// [CameraDeviceDidReceiveThumbnailForItemError] instead.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:didReceiveThumbnailFor:)
func (o ICCameraDeviceDelegateObject) CameraDeviceDidReceiveThumbnailForItem(camera IICCameraDevice, item IICCameraItem) {
	objc.Send[struct{}](o.ID, objc.Sel("cameraDevice:didReceiveThumbnailForItem:"), camera, item)
}

// Tells the client when the camera is about to execute queued requests for
// the thumbnail of a specific item.
//
// # Discussion
//
// If the request is no longer needed—for example, if the item is no longer
// displayed on the screen—the client can cancel sending a request to the
// camera, speeding up the execution queue.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICCameraDeviceDelegate/cameraDevice(_:shouldGetThumbnailOf:)
func (o ICCameraDeviceDelegateObject) CameraDeviceShouldGetThumbnailOfItem(cameraDevice IICCameraDevice, item IICCameraItem) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("cameraDevice:shouldGetThumbnailOfItem:"), cameraDevice, item)
	return rv
}

// Tells the delegate when a session is opened on a device.
//
// # Discussion
//
// This message completes the process initiated by the message
// “requestOpenSession” sent to the device object.
//
// Execution of the delegate callback occurs on the main thread.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICDeviceDelegate/device(_:didOpenSessionWithError:)
func (o ICCameraDeviceDelegateObject) DeviceDidOpenSessionWithError(device IICDevice, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("device:didOpenSessionWithError:"), device, error_)
}

// Tells the delegate when a session is closed on a device.
//
// # Discussion
//
// This message completes the process initiated by the message
// “requestCloseSession” sent to the device object. This message is also
// sent if the device module in control of the device ceases to control the
// device.
//
// Execution of the delegate callback occurs on the main thread.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICDeviceDelegate/device(_:didCloseSessionWithError:)
func (o ICCameraDeviceDelegateObject) DeviceDidCloseSessionWithError(device IICDevice, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("device:didCloseSessionWithError:"), device, error_)
}

// Tells the delegate that a device has been removed.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICDeviceDelegate/didRemove(_:)
func (o ICCameraDeviceDelegateObject) DidRemoveDevice(device IICDevice) {
	objc.Send[struct{}](o.ID, objc.Sel("didRemoveDevice:"), device)
}

// Tells the delegate when the device is ready to receive requests.
//
// # Discussion
//
// Execution of the delegate callback occurs on the main thread.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICDeviceDelegate/deviceDidBecomeReady(_:)
func (o ICCameraDeviceDelegateObject) DeviceDidBecomeReady(device IICDevice) {
	objc.Send[struct{}](o.ID, objc.Sel("deviceDidBecomeReady:"), device)
}

// Tells the delegate when status information is received from a device.
//
// # Discussion
//
// The ‘status’ dictionary contains two keys, ICStatusNotificationKey and
// ICLocalizedStatusNotificationKey, which are defined above. Status
// information keys are located in their respective ICDevice type class
// header.
//
// Execution of the delegate callback occurs on the main thread.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICDeviceDelegate/device(_:didReceiveStatusInformation:)
func (o ICCameraDeviceDelegateObject) DeviceDidReceiveStatusInformation(device IICDevice, status foundation.INSDictionary) {
	objc.Send[struct{}](o.ID, objc.Sel("device:didReceiveStatusInformation:"), device, status)
}

// Tells the delegate when a device encounters an error.
//
// # Discussion
//
// Execution of the delegate callback occurs on the main thread.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICDeviceDelegate/device(_:didEncounterError:)
func (o ICCameraDeviceDelegateObject) DeviceDidEncounterError(device IICDevice, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("device:didEncounterError:"), device, error_)
}

// Tells the delegate when the ejection is complete.
//
// # Discussion
//
// Execution of the delegate callback occurs on the main thread.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICDeviceDelegate/device(_:didEjectWithError:)
func (o ICCameraDeviceDelegateObject) DeviceDidEjectWithError(device IICDevice, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("device:didEjectWithError:"), device, error_)
}

// Tells the delegate when the name of a device changes.
//
// # Discussion
//
// This happens if the device module overrides the default name of the device
// reported by the device’s transport layer, or if the name of the
// filesystem volume mounted by the device is changed by the user.
//
// Execution of the delegate callback occurs on the main thread.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICDeviceDelegate/deviceDidChangeName(_:)
func (o ICCameraDeviceDelegateObject) DeviceDidChangeName(device IICDevice) {
	objc.Send[struct{}](o.ID, objc.Sel("deviceDidChangeName:"), device)
}

// Tells the delegate when the sharing state of a device changes.
//
// # Discussion
//
// Any Image Capture client application can choose to share the device over
// the network using the sharing or webSharing facility in Image Capture.
//
// Execution of the delegate callback occurs on the main thread.
//
// See: https://developer.apple.com/documentation/ImageCaptureCore/ICDeviceDelegate/deviceDidChangeSharingState(_:)
func (o ICCameraDeviceDelegateObject) DeviceDidChangeSharingState(device IICDevice) {
	objc.Send[struct{}](o.ID, objc.Sel("deviceDidChangeSharingState:"), device)
}

// ICCameraDeviceDelegateConfig holds optional typed callbacks for [ICCameraDeviceDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/imagecapturecore/iccameradevicedelegate
type ICCameraDeviceDelegateConfig struct {

	// Removing Objects
	// CameraDeviceDidCompleteDeleteFilesWithError — Tells the client when the camera completes a delete operation.
	CameraDeviceDidCompleteDeleteFilesWithError func(camera ICCameraDevice, error_ foundation.NSError)

	// Responding to Capability Changes
	// CameraDeviceDidChangeCapability — Tells the client when a capability of a camera changes.
	CameraDeviceDidChangeCapability func(camera ICCameraDevice)

	// Responding to Access Restrictions
	// CameraDeviceDidEnableAccessRestriction — Tells the client when an Apple device has been locked, and media is unavailable until the restriction has been removed.
	CameraDeviceDidEnableAccessRestriction func(device ICDevice)
	// CameraDeviceDidRemoveAccessRestriction — Tells the client when an Apple device has been unlocked, paired to the host, and media is available.
	CameraDeviceDidRemoveAccessRestriction func(device ICDevice)

	// Responding to PTP Events
	// CameraDeviceDidReceivePTPEvent — Tells the client about a PTP event.
	CameraDeviceDidReceivePTPEvent func(camera ICCameraDevice, eventData foundation.NSData)

	// Other Methods
	// DeviceDidBecomeReadyWithCompleteContentCatalog — Tells the client that the camera device is done enumerating its content and is ready to receive requests.
	DeviceDidBecomeReadyWithCompleteContentCatalog func(device ICCameraDevice)
	// CameraDeviceDidReceiveMetadataForItemError — Tells the client when the metadata requested for an item on a camera is available.
	CameraDeviceDidReceiveMetadataForItemError func(camera ICCameraDevice, metadata foundation.INSDictionary, item ICCameraItem, error_ foundation.NSError)
	// CameraDeviceDidAddItem — Tells the client when an object is added to the device.
	CameraDeviceDidAddItem func(camera ICCameraDevice, item ICCameraItem)
	// CameraDeviceDidRemoveItem — Tells the client when an object is removed from the device.
	CameraDeviceDidRemoveItem func(camera ICCameraDevice, item ICCameraItem)
	// CameraDeviceShouldGetMetadataOfItem — Tells the client when the camera is about to execute queued requests for the metadata of a specific item.
	CameraDeviceShouldGetMetadataOfItem func(cameraDevice ICCameraDevice, item ICCameraItem) bool
	// CameraDeviceDidReceiveMetadataForItem — Tells the client when the metadata requested for an item on a camera is available.
	CameraDeviceDidReceiveMetadataForItem func(camera ICCameraDevice, item ICCameraItem)
	// CameraDeviceDidReceiveThumbnailForItem — Tells the client when the requested thumbnail is available.
	CameraDeviceDidReceiveThumbnailForItem func(camera ICCameraDevice, item ICCameraItem)
	// CameraDeviceShouldGetThumbnailOfItem — Tells the client when the camera is about to execute queued requests for the thumbnail of a specific item.
	CameraDeviceShouldGetThumbnailOfItem func(cameraDevice ICCameraDevice, item ICCameraItem) bool
}

// NewICCameraDeviceDelegate creates an Objective-C object implementing the [ICCameraDeviceDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [ICCameraDeviceDelegateObject] satisfies the [ICCameraDeviceDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/imagecapturecore/iccameradevicedelegate
func NewICCameraDeviceDelegate(config ICCameraDeviceDelegateConfig) ICCameraDeviceDelegateObject {
	instance, err := delegateClassICCameraDeviceDelegate.New(&config, []bool{
		config.DeviceDidBecomeReadyWithCompleteContentCatalog != nil,
		config.CameraDeviceDidReceiveMetadataForItemError != nil,
		config.CameraDeviceDidChangeCapability != nil,
		config.CameraDeviceDidEnableAccessRestriction != nil,
		config.CameraDeviceDidRemoveAccessRestriction != nil,
		config.CameraDeviceDidReceivePTPEvent != nil,
		config.CameraDeviceDidAddItem != nil,
		config.CameraDeviceDidCompleteDeleteFilesWithError != nil,
		config.CameraDeviceDidRemoveItem != nil,
		config.CameraDeviceShouldGetMetadataOfItem != nil,
		config.CameraDeviceDidReceiveMetadataForItem != nil,
		config.CameraDeviceDidReceiveThumbnailForItem != nil,
		config.CameraDeviceShouldGetThumbnailOfItem != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewICCameraDeviceDelegate: %v", err))
	}
	return ICCameraDeviceDelegateObjectFromID(instance)
}

// delegateClassICCameraDeviceDelegate holds the Objective-C classes behind
// [NewICCameraDeviceDelegate]. Its methods are shared by every object and find the
// object's [ICCameraDeviceDelegateConfig] with [objc.DelegateConfig].
var delegateClassICCameraDeviceDelegate = objc.NewDelegateClass("ICCameraDeviceDelegate",
	objc.DelegateMethod{
		Selector: "deviceDidBecomeReadyWithCompleteContentCatalog:",
		Fn: func(self objc.ID, _cmd objc.SEL, deviceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeviceDidBecomeReadyWithCompleteContentCatalog == nil {
				return
			}
			fn := _delegateConfig.DeviceDidBecomeReadyWithCompleteContentCatalog
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "deviceDidBecomeReadyWithCompleteContentCatalog:")
				}
			}()
			device := ICCameraDeviceFromID(deviceID)
			fn(device)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDevice:didReceiveMetadata:forItem:error:",
		Fn: func(self objc.ID, _cmd objc.SEL, cameraID objc.ID, metadataID objc.ID, itemID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceDidReceiveMetadataForItemError == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceDidReceiveMetadataForItemError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDevice:didReceiveMetadata:forItem:error:")
				}
			}()
			camera := ICCameraDeviceFromID(cameraID)
			metadata := foundation.NSDictionaryFromID(metadataID)
			item := ICCameraItemFromID(itemID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(camera, metadata, item, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDeviceDidChangeCapability:",
		Fn: func(self objc.ID, _cmd objc.SEL, cameraID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceDidChangeCapability == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceDidChangeCapability
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDeviceDidChangeCapability:")
				}
			}()
			camera := ICCameraDeviceFromID(cameraID)
			fn(camera)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDeviceDidEnableAccessRestriction:",
		Fn: func(self objc.ID, _cmd objc.SEL, deviceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceDidEnableAccessRestriction == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceDidEnableAccessRestriction
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDeviceDidEnableAccessRestriction:")
				}
			}()
			device := ICDeviceFromID(deviceID)
			fn(device)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDeviceDidRemoveAccessRestriction:",
		Fn: func(self objc.ID, _cmd objc.SEL, deviceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceDidRemoveAccessRestriction == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceDidRemoveAccessRestriction
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDeviceDidRemoveAccessRestriction:")
				}
			}()
			device := ICDeviceFromID(deviceID)
			fn(device)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDevice:didReceivePTPEvent:",
		Fn: func(self objc.ID, _cmd objc.SEL, cameraID objc.ID, eventDataID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceDidReceivePTPEvent == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceDidReceivePTPEvent
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDevice:didReceivePTPEvent:")
				}
			}()
			camera := ICCameraDeviceFromID(cameraID)
			eventData := foundation.NSDataFromID(eventDataID)
			fn(camera, eventData)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDevice:didAddItem:",
		Fn: func(self objc.ID, _cmd objc.SEL, cameraID objc.ID, itemID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceDidAddItem == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceDidAddItem
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDevice:didAddItem:")
				}
			}()
			camera := ICCameraDeviceFromID(cameraID)
			item := ICCameraItemFromID(itemID)
			fn(camera, item)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDevice:didCompleteDeleteFilesWithError:",
		Fn: func(self objc.ID, _cmd objc.SEL, cameraID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceDidCompleteDeleteFilesWithError == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceDidCompleteDeleteFilesWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDevice:didCompleteDeleteFilesWithError:")
				}
			}()
			camera := ICCameraDeviceFromID(cameraID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(camera, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDevice:didRemoveItem:",
		Fn: func(self objc.ID, _cmd objc.SEL, cameraID objc.ID, itemID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceDidRemoveItem == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceDidRemoveItem
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDevice:didRemoveItem:")
				}
			}()
			camera := ICCameraDeviceFromID(cameraID)
			item := ICCameraItemFromID(itemID)
			fn(camera, item)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDevice:shouldGetMetadataOfItem:",
		Fn: func(self objc.ID, _cmd objc.SEL, cameraDeviceID objc.ID, itemID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceShouldGetMetadataOfItem == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceShouldGetMetadataOfItem
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDevice:shouldGetMetadataOfItem:")
				}
			}()
			cameraDevice := ICCameraDeviceFromID(cameraDeviceID)
			item := ICCameraItemFromID(itemID)
			_delegateResult = fn(cameraDevice, item)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDevice:didReceiveMetadataForItem:",
		Fn: func(self objc.ID, _cmd objc.SEL, cameraID objc.ID, itemID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceDidReceiveMetadataForItem == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceDidReceiveMetadataForItem
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDevice:didReceiveMetadataForItem:")
				}
			}()
			camera := ICCameraDeviceFromID(cameraID)
			item := ICCameraItemFromID(itemID)
			fn(camera, item)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDevice:didReceiveThumbnailForItem:",
		Fn: func(self objc.ID, _cmd objc.SEL, cameraID objc.ID, itemID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceDidReceiveThumbnailForItem == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceDidReceiveThumbnailForItem
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDevice:didReceiveThumbnailForItem:")
				}
			}()
			camera := ICCameraDeviceFromID(cameraID)
			item := ICCameraItemFromID(itemID)
			fn(camera, item)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cameraDevice:shouldGetThumbnailOfItem:",
		Fn: func(self objc.ID, _cmd objc.SEL, cameraDeviceID objc.ID, itemID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*ICCameraDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CameraDeviceShouldGetThumbnailOfItem == nil {
				return
			}
			fn := _delegateConfig.CameraDeviceShouldGetThumbnailOfItem
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("ICCameraDeviceDelegate", "cameraDevice:shouldGetThumbnailOfItem:")
				}
			}()
			cameraDevice := ICCameraDeviceFromID(cameraDeviceID)
			item := ICCameraItemFromID(itemID)
			_delegateResult = fn(cameraDevice, item)
			_delegateDone = true
			return _delegateResult
		},
	},
)
