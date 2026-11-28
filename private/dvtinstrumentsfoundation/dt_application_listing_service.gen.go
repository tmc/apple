// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTApplicationListingService] class.
var (
	_DTApplicationListingServiceClass     DTApplicationListingServiceClass
	_DTApplicationListingServiceClassOnce sync.Once
)

func getDTApplicationListingServiceClass() DTApplicationListingServiceClass {
	_DTApplicationListingServiceClassOnce.Do(func() {
		_DTApplicationListingServiceClass = DTApplicationListingServiceClass{class: objc.GetClass("DTApplicationListingService")}
	})
	return _DTApplicationListingServiceClass
}

// GetDTApplicationListingServiceClass returns the class object for DTApplicationListingService.
func GetDTApplicationListingServiceClass() DTApplicationListingServiceClass {
	return getDTApplicationListingServiceClass()
}

type DTApplicationListingServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTApplicationListingServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTApplicationListingServiceClass) Alloc() DTApplicationListingService {
	rv := objc.SendIfResponds[DTApplicationListingService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTApplicationListingService._sendNotificationInstall]
//   - [DTApplicationListingService.ApplicationInstalled]
//   - [DTApplicationListingService.ApplicationUninstalled]
//   - [DTApplicationListingService.InstalledApplicationsMatchingRegisterUpdateToken]
//   - [DTApplicationListingService.UnregisterUpdateToken]
//   - [DTApplicationListingService.DebugDescription]
//   - [DTApplicationListingService.Description]
//   - [DTApplicationListingService.Hash]
//   - [DTApplicationListingService.Superclass]
type DTApplicationListingService struct {
	objectivec.Object
}

// DTApplicationListingServiceFromID constructs a [DTApplicationListingService] from an objc.ID.
func DTApplicationListingServiceFromID(id objc.ID) DTApplicationListingService {
	return DTApplicationListingService{objectivec.Object{ID: id}}
}

// NOTE: DTApplicationListingService embeds objectivec.Object because the parent type is
// unavailable, but IDTApplicationListingService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTApplicationListingService] class.
//
// # Methods
//
//   - [IDTApplicationListingService._sendNotificationInstall]
//   - [IDTApplicationListingService.ApplicationInstalled]
//   - [IDTApplicationListingService.ApplicationUninstalled]
//   - [IDTApplicationListingService.InstalledApplicationsMatchingRegisterUpdateToken]
//   - [IDTApplicationListingService.UnregisterUpdateToken]
//   - [IDTApplicationListingService.DebugDescription]
//   - [IDTApplicationListingService.Description]
//   - [IDTApplicationListingService.Hash]
//   - [IDTApplicationListingService.Superclass]
type IDTApplicationListingService interface {
	IDTXService

	// Topic: Methods

	_sendNotificationInstall(notification objectivec.IObject, install bool)
	ApplicationInstalled(installed objectivec.IObject)
	ApplicationUninstalled(uninstalled objectivec.IObject)
	InstalledApplicationsMatchingRegisterUpdateToken(matching objectivec.IObject, token objectivec.IObject) objectivec.IObject
	UnregisterUpdateToken(token objectivec.IObject)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTApplicationListingService) Init() DTApplicationListingService {
	rv := objc.SendIfResponds[DTApplicationListingService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTApplicationListingService) Autorelease() DTApplicationListingService {
	rv := objc.SendIfResponds[DTApplicationListingService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTApplicationListingService creates a new DTApplicationListingService instance.
func NewDTApplicationListingService() DTApplicationListingService {
	class := getDTApplicationListingServiceClass()
	rv := objc.SendIfResponds[DTApplicationListingService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTApplicationListingService) _sendNotificationInstall(notification objectivec.IObject, install bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sendNotification:install:"), notification, install)
}

// SendNotificationInstall is an exported wrapper for the private method _sendNotificationInstall.
func (d DTApplicationListingService) SendNotificationInstall(notification objectivec.IObject, install bool) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sendNotification:install:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sendNotification:install:"}
		return err
	}
	d._sendNotificationInstall(notification, install)
	return nil
}

// CanSendNotificationInstall reports whether the receiver responds to the private selector _sendNotification:install:.
func (d DTApplicationListingService) CanSendNotificationInstall() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sendNotification:install:"))
}
func (d DTApplicationListingService) ApplicationInstalled(installed objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("applicationInstalled:"), installed)
}
func (d DTApplicationListingService) ApplicationUninstalled(uninstalled objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("applicationUninstalled:"), uninstalled)
}
func (d DTApplicationListingService) InstalledApplicationsMatchingRegisterUpdateToken(matching objectivec.IObject, token objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("installedApplicationsMatching:registerUpdateToken:"), matching, token)
	return objectivec.Object{ID: rv}
}
func (d DTApplicationListingService) UnregisterUpdateToken(token objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unregisterUpdateToken:"), token)
}

func (_DTApplicationListingServiceClass DTApplicationListingServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTApplicationListingServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTApplicationListingService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTApplicationListingService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTApplicationListingService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTApplicationListingService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
