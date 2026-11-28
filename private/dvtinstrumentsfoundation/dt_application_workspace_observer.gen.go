// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTApplicationWorkspaceObserver] class.
var (
	_DTApplicationWorkspaceObserverClass     DTApplicationWorkspaceObserverClass
	_DTApplicationWorkspaceObserverClassOnce sync.Once
)

func getDTApplicationWorkspaceObserverClass() DTApplicationWorkspaceObserverClass {
	_DTApplicationWorkspaceObserverClassOnce.Do(func() {
		_DTApplicationWorkspaceObserverClass = DTApplicationWorkspaceObserverClass{class: objc.GetClass("DTApplicationWorkspaceObserver")}
	})
	return _DTApplicationWorkspaceObserverClass
}

// GetDTApplicationWorkspaceObserverClass returns the class object for DTApplicationWorkspaceObserver.
func GetDTApplicationWorkspaceObserverClass() DTApplicationWorkspaceObserverClass {
	return getDTApplicationWorkspaceObserverClass()
}

type DTApplicationWorkspaceObserverClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTApplicationWorkspaceObserverClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTApplicationWorkspaceObserverClass) Alloc() DTApplicationWorkspaceObserver {
	rv := objc.SendIfResponds[DTApplicationWorkspaceObserver](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTApplicationWorkspaceObserver._notifyWithApplicationProxyAddition]
//   - [DTApplicationWorkspaceObserver._notifyWithDictionaryRepresentationAddition]
//   - [DTApplicationWorkspaceObserver._unregisterNotificationTokenInternal]
//   - [DTApplicationWorkspaceObserver.ApplicationsDidInstall]
//   - [DTApplicationWorkspaceObserver.ApplicationsDidUninstall]
//   - [DTApplicationWorkspaceObserver.RegisterNotificationTokenObserverQuery]
//   - [DTApplicationWorkspaceObserver.UnregisterNotificationTokenObserver]
//   - [DTApplicationWorkspaceObserver.DebugDescription]
//   - [DTApplicationWorkspaceObserver.Description]
//   - [DTApplicationWorkspaceObserver.Hash]
//   - [DTApplicationWorkspaceObserver.Superclass]
type DTApplicationWorkspaceObserver struct {
	objectivec.Object
}

// DTApplicationWorkspaceObserverFromID constructs a [DTApplicationWorkspaceObserver] from an objc.ID.
func DTApplicationWorkspaceObserverFromID(id objc.ID) DTApplicationWorkspaceObserver {
	return DTApplicationWorkspaceObserver{objectivec.Object{ID: id}}
}

// Ensure DTApplicationWorkspaceObserver implements IDTApplicationWorkspaceObserver.
var _ IDTApplicationWorkspaceObserver = DTApplicationWorkspaceObserver{}

// An interface definition for the [DTApplicationWorkspaceObserver] class.
//
// # Methods
//
//   - [IDTApplicationWorkspaceObserver._notifyWithApplicationProxyAddition]
//   - [IDTApplicationWorkspaceObserver._notifyWithDictionaryRepresentationAddition]
//   - [IDTApplicationWorkspaceObserver._unregisterNotificationTokenInternal]
//   - [IDTApplicationWorkspaceObserver.ApplicationsDidInstall]
//   - [IDTApplicationWorkspaceObserver.ApplicationsDidUninstall]
//   - [IDTApplicationWorkspaceObserver.RegisterNotificationTokenObserverQuery]
//   - [IDTApplicationWorkspaceObserver.UnregisterNotificationTokenObserver]
//   - [IDTApplicationWorkspaceObserver.DebugDescription]
//   - [IDTApplicationWorkspaceObserver.Description]
//   - [IDTApplicationWorkspaceObserver.Hash]
//   - [IDTApplicationWorkspaceObserver.Superclass]
type IDTApplicationWorkspaceObserver interface {
	objectivec.IObject

	// Topic: Methods

	_notifyWithApplicationProxyAddition(proxy objectivec.IObject, addition bool)
	_notifyWithDictionaryRepresentationAddition(representation objectivec.IObject, addition bool)
	_unregisterNotificationTokenInternal(internal objectivec.IObject)
	ApplicationsDidInstall(install objectivec.IObject)
	ApplicationsDidUninstall(uninstall objectivec.IObject)
	RegisterNotificationTokenObserverQuery(token objectivec.IObject, observer objectivec.IObject, query objectivec.IObject) objectivec.IObject
	UnregisterNotificationTokenObserver(token objectivec.IObject, observer objectivec.IObject)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTApplicationWorkspaceObserver) Init() DTApplicationWorkspaceObserver {
	rv := objc.SendIfResponds[DTApplicationWorkspaceObserver](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTApplicationWorkspaceObserver) Autorelease() DTApplicationWorkspaceObserver {
	rv := objc.SendIfResponds[DTApplicationWorkspaceObserver](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTApplicationWorkspaceObserver creates a new DTApplicationWorkspaceObserver instance.
func NewDTApplicationWorkspaceObserver() DTApplicationWorkspaceObserver {
	class := getDTApplicationWorkspaceObserverClass()
	rv := objc.SendIfResponds[DTApplicationWorkspaceObserver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTApplicationWorkspaceObserver) _notifyWithApplicationProxyAddition(proxy objectivec.IObject, addition bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_notifyWithApplicationProxy:addition:"), proxy, addition)
}

// NotifyWithApplicationProxyAddition is an exported wrapper for the private method _notifyWithApplicationProxyAddition.
func (d DTApplicationWorkspaceObserver) NotifyWithApplicationProxyAddition(proxy objectivec.IObject, addition bool) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_notifyWithApplicationProxy:addition:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_notifyWithApplicationProxy:addition:"}
		return err
	}
	d._notifyWithApplicationProxyAddition(proxy, addition)
	return nil
}

// CanNotifyWithApplicationProxyAddition reports whether the receiver responds to the private selector _notifyWithApplicationProxy:addition:.
func (d DTApplicationWorkspaceObserver) CanNotifyWithApplicationProxyAddition() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_notifyWithApplicationProxy:addition:"))
}
func (d DTApplicationWorkspaceObserver) _notifyWithDictionaryRepresentationAddition(representation objectivec.IObject, addition bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_notifyWithDictionaryRepresentation:addition:"), representation, addition)
}

// NotifyWithDictionaryRepresentationAddition is an exported wrapper for the private method _notifyWithDictionaryRepresentationAddition.
func (d DTApplicationWorkspaceObserver) NotifyWithDictionaryRepresentationAddition(representation objectivec.IObject, addition bool) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_notifyWithDictionaryRepresentation:addition:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_notifyWithDictionaryRepresentation:addition:"}
		return err
	}
	d._notifyWithDictionaryRepresentationAddition(representation, addition)
	return nil
}

// CanNotifyWithDictionaryRepresentationAddition reports whether the receiver responds to the private selector _notifyWithDictionaryRepresentation:addition:.
func (d DTApplicationWorkspaceObserver) CanNotifyWithDictionaryRepresentationAddition() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_notifyWithDictionaryRepresentation:addition:"))
}
func (d DTApplicationWorkspaceObserver) _unregisterNotificationTokenInternal(internal objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_unregisterNotificationTokenInternal:"), internal)
}

// UnregisterNotificationTokenInternal is an exported wrapper for the private method _unregisterNotificationTokenInternal.
func (d DTApplicationWorkspaceObserver) UnregisterNotificationTokenInternal(internal objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_unregisterNotificationTokenInternal:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unregisterNotificationTokenInternal:"}
		return err
	}
	d._unregisterNotificationTokenInternal(internal)
	return nil
}

// CanUnregisterNotificationTokenInternal reports whether the receiver responds to the private selector _unregisterNotificationTokenInternal:.
func (d DTApplicationWorkspaceObserver) CanUnregisterNotificationTokenInternal() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_unregisterNotificationTokenInternal:"))
}
func (d DTApplicationWorkspaceObserver) ApplicationsDidInstall(install objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("applicationsDidInstall:"), install)
}
func (d DTApplicationWorkspaceObserver) ApplicationsDidUninstall(uninstall objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("applicationsDidUninstall:"), uninstall)
}
func (d DTApplicationWorkspaceObserver) RegisterNotificationTokenObserverQuery(token objectivec.IObject, observer objectivec.IObject, query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("registerNotificationToken:observer:query:"), token, observer, query)
	return objectivec.Object{ID: rv}
}
func (d DTApplicationWorkspaceObserver) UnregisterNotificationTokenObserver(token objectivec.IObject, observer objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unregisterNotificationToken:observer:"), token, observer)
}

func (_DTApplicationWorkspaceObserverClass DTApplicationWorkspaceObserverClass) SharedInstance() DTApplicationWorkspaceObserver {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTApplicationWorkspaceObserverClass.class), objc.Sel("sharedInstance"))
	return DTApplicationWorkspaceObserverFromID(rv)
}

func (d DTApplicationWorkspaceObserver) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTApplicationWorkspaceObserver) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTApplicationWorkspaceObserver) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTApplicationWorkspaceObserver) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
