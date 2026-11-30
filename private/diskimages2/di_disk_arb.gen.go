// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DIDiskArb] class.
var (
	_DIDiskArbClass     DIDiskArbClass
	_DIDiskArbClassOnce sync.Once
)

func getDIDiskArbClass() DIDiskArbClass {
	_DIDiskArbClassOnce.Do(func() {
		_DIDiskArbClass = DIDiskArbClass{class: objc.GetClass("DIDiskArb")}
	})
	return _DIDiskArbClass
}

// GetDIDiskArbClass returns the class object for DIDiskArb.
func GetDIDiskArbClass() DIDiskArbClass {
	return getDIDiskArbClass()
}

type DIDiskArbClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DIDiskArbClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DIDiskArbClass) Alloc() DIDiskArb {
	rv := objc.SendIfResponds[DIDiskArb](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DIDiskArb.AddDisappearedCallbackWithMountPointShadowMountPointsDelegate]
//   - [DIDiskArb.CallbackReached]
//   - [DIDiskArb.SetCallbackReached]
//   - [DIDiskArb.CopyDescriptionWithBSDName]
//   - [DIDiskArb.DaSession]
//   - [DIDiskArb.SetDaSession]
//   - [DIDiskArb.Delegate]
//   - [DIDiskArb.SetDelegate]
//   - [DIDiskArb.DiskTracker]
//   - [DIDiskArb.SetDiskTracker]
//   - [DIDiskArb.EjectWithBSDNameError]
//   - [DIDiskArb.InputMountedOnURL]
//   - [DIDiskArb.SetInputMountedOnURL]
//   - [DIDiskArb.IsMountCompleteWithExpectedCountDiskTracker]
//   - [DIDiskArb.MountWithDeviceNameArgsFilesystemMountURLError]
//   - [DIDiskArb.OnDiskDisappearedWithDisk]
//   - [DIDiskArb.OperationError]
//   - [DIDiskArb.SetOperationError]
//   - [DIDiskArb.RegisterDiskTrackingCallbacksWithDiskTracker]
//   - [DIDiskArb.ShadowMountedOnURLs]
//   - [DIDiskArb.SetShadowMountedOnURLs]
//   - [DIDiskArb.Stop]
//   - [DIDiskArb.UnmountWithMountPointError]
//   - [DIDiskArb.UnregisterDiskTrackingCallbacks]
//   - [DIDiskArb.WaitForDAIdleWithError]
//   - [DIDiskArb.WaitForDAMountWithExpectedCountDiskTracker]
//   - [DIDiskArb.InitWithError]
type DIDiskArb struct {
	objectivec.Object
}

// DIDiskArbFromID constructs a [DIDiskArb] from an objc.ID.
func DIDiskArbFromID(id objc.ID) DIDiskArb {
	return DIDiskArb{objectivec.Object{ID: id}}
}

// Ensure DIDiskArb implements IDIDiskArb.
var _ IDIDiskArb = DIDiskArb{}

// An interface definition for the [DIDiskArb] class.
//
// # Methods
//
//   - [IDIDiskArb.AddDisappearedCallbackWithMountPointShadowMountPointsDelegate]
//   - [IDIDiskArb.CallbackReached]
//   - [IDIDiskArb.SetCallbackReached]
//   - [IDIDiskArb.CopyDescriptionWithBSDName]
//   - [IDIDiskArb.DaSession]
//   - [IDIDiskArb.SetDaSession]
//   - [IDIDiskArb.Delegate]
//   - [IDIDiskArb.SetDelegate]
//   - [IDIDiskArb.DiskTracker]
//   - [IDIDiskArb.SetDiskTracker]
//   - [IDIDiskArb.EjectWithBSDNameError]
//   - [IDIDiskArb.InputMountedOnURL]
//   - [IDIDiskArb.SetInputMountedOnURL]
//   - [IDIDiskArb.IsMountCompleteWithExpectedCountDiskTracker]
//   - [IDIDiskArb.MountWithDeviceNameArgsFilesystemMountURLError]
//   - [IDIDiskArb.OnDiskDisappearedWithDisk]
//   - [IDIDiskArb.OperationError]
//   - [IDIDiskArb.SetOperationError]
//   - [IDIDiskArb.RegisterDiskTrackingCallbacksWithDiskTracker]
//   - [IDIDiskArb.ShadowMountedOnURLs]
//   - [IDIDiskArb.SetShadowMountedOnURLs]
//   - [IDIDiskArb.Stop]
//   - [IDIDiskArb.UnmountWithMountPointError]
//   - [IDIDiskArb.UnregisterDiskTrackingCallbacks]
//   - [IDIDiskArb.WaitForDAIdleWithError]
//   - [IDIDiskArb.WaitForDAMountWithExpectedCountDiskTracker]
//   - [IDIDiskArb.InitWithError]
type IDIDiskArb interface {
	objectivec.IObject

	// Topic: Methods

	AddDisappearedCallbackWithMountPointShadowMountPointsDelegate(point objectivec.IObject, points objectivec.IObject, delegate objectivec.IObject)
	CallbackReached() bool
	SetCallbackReached(value bool)
	CopyDescriptionWithBSDName(bSDName objectivec.IObject) objectivec.IObject
	DaSession() DASessionRef
	SetDaSession(value DASessionRef)
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	DiskTracker() IDIDiskMountTracker
	SetDiskTracker(value IDIDiskMountTracker)
	EjectWithBSDNameError(bSDName objectivec.IObject) (bool, error)
	InputMountedOnURL() foundation.NSURL
	SetInputMountedOnURL(value foundation.NSURL)
	IsMountCompleteWithExpectedCountDiskTracker(count objectivec.IObject, tracker objectivec.IObject) bool
	MountWithDeviceNameArgsFilesystemMountURLError(name objectivec.IObject, args objectivec.IObject, filesystem objectivec.IObject, url foundation.NSURL) (bool, error)
	OnDiskDisappearedWithDisk(disk DADiskRef)
	OperationError() foundation.NSError
	SetOperationError(value foundation.NSError)
	RegisterDiskTrackingCallbacksWithDiskTracker(tracker objectivec.IObject)
	ShadowMountedOnURLs() foundation.INSArray
	SetShadowMountedOnURLs(value foundation.INSArray)
	Stop()
	UnmountWithMountPointError(point objectivec.IObject) (bool, error)
	UnregisterDiskTrackingCallbacks()
	WaitForDAIdleWithError() (bool, error)
	WaitForDAMountWithExpectedCountDiskTracker(count objectivec.IObject, tracker objectivec.IObject)
	InitWithError() (DIDiskArb, error)
}

// Init initializes the instance.
func (d DIDiskArb) Init() DIDiskArb {
	rv := objc.SendIfResponds[DIDiskArb](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DIDiskArb) Autorelease() DIDiskArb {
	rv := objc.SendIfResponds[DIDiskArb](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDIDiskArb creates a new DIDiskArb instance.
func NewDIDiskArb() DIDiskArb {
	class := getDIDiskArbClass()
	rv := objc.SendIfResponds[DIDiskArb](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDIDiskArbWithError() (DIDiskArb, error) {
	var errorPtr objc.ID
	instance := getDIDiskArbClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIDiskArb{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIDiskArb{}, objc.ErrInitFailed
	}
	return DIDiskArbFromID(rv), nil
}

func (d DIDiskArb) AddDisappearedCallbackWithMountPointShadowMountPointsDelegate(point objectivec.IObject, points objectivec.IObject, delegate objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addDisappearedCallbackWithMountPoint:shadowMountPoints:delegate:"), point, points, delegate)
}
func (d DIDiskArb) CopyDescriptionWithBSDName(bSDName objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("copyDescriptionWithBSDName:"), bSDName)
	return objectivec.Object{ID: rv}
}
func (d DIDiskArb) EjectWithBSDNameError(bSDName objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("ejectWithBSDName:error:"), bSDName, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("ejectWithBSDName:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIDiskArb) IsMountCompleteWithExpectedCountDiskTracker(count objectivec.IObject, tracker objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMountCompleteWithExpectedCount:diskTracker:"), count, tracker)
	return rv
}
func (d DIDiskArb) MountWithDeviceNameArgsFilesystemMountURLError(name objectivec.IObject, args objectivec.IObject, filesystem objectivec.IObject, url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("mountWithDeviceName:args:filesystem:mountURL:error:"), name, args, filesystem, url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("mountWithDeviceName:args:filesystem:mountURL:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIDiskArb) OnDiskDisappearedWithDisk(disk DADiskRef) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("onDiskDisappearedWithDisk:"), disk)
}
func (d DIDiskArb) RegisterDiskTrackingCallbacksWithDiskTracker(tracker objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("registerDiskTrackingCallbacksWithDiskTracker:"), tracker)
}
func (d DIDiskArb) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DIDiskArb) UnmountWithMountPointError(point objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("unmountWithMountPoint:error:"), point, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("unmountWithMountPoint:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIDiskArb) UnregisterDiskTrackingCallbacks() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unregisterDiskTrackingCallbacks"))
}
func (d DIDiskArb) WaitForDAIdleWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("waitForDAIdleWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("waitForDAIdleWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIDiskArb) WaitForDAMountWithExpectedCountDiskTracker(count objectivec.IObject, tracker objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("waitForDAMountWithExpectedCount:diskTracker:"), count, tracker)
}
func (d DIDiskArb) InitWithError() (DIDiskArb, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIDiskArb{}, foundation.NSErrorFrom(errorPtr)
	}
	return DIDiskArbFromID(rv), nil

}

func (_DIDiskArbClass DIDiskArbClass) DiskArbWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DIDiskArbClass.class), objc.Sel("diskArbWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (d DIDiskArb) CallbackReached() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("callbackReached"))
	return rv
}
func (d DIDiskArb) SetCallbackReached(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCallbackReached:"), value)
}
func (d DIDiskArb) DaSession() DASessionRef {
	rv := objc.SendIfResponds[DASessionRef](d.ID, objc.Sel("daSession"))
	return DASessionRef(rv)
}
func (d DIDiskArb) SetDaSession(value DASessionRef) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDaSession:"), value)
}
func (d DIDiskArb) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("delegate"))
	return rv
}
func (d DIDiskArb) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegate:"), value)
}
func (d DIDiskArb) DiskTracker() IDIDiskMountTracker {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("diskTracker"))
	return DIDiskMountTrackerFromID(objc.ID(rv))
}
func (d DIDiskArb) SetDiskTracker(value IDIDiskMountTracker) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDiskTracker:"), value)
}
func (d DIDiskArb) InputMountedOnURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("inputMountedOnURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (d DIDiskArb) SetInputMountedOnURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInputMountedOnURL:"), value)
}
func (d DIDiskArb) OperationError() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("operationError"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (d DIDiskArb) SetOperationError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOperationError:"), value)
}
func (d DIDiskArb) ShadowMountedOnURLs() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shadowMountedOnURLs"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DIDiskArb) SetShadowMountedOnURLs(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShadowMountedOnURLs:"), value)
}
