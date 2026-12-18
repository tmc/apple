// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKTraceTapServiceDelegate] class.
var (
	_DTKTraceTapServiceDelegateClass     DTKTraceTapServiceDelegateClass
	_DTKTraceTapServiceDelegateClassOnce sync.Once
)

func getDTKTraceTapServiceDelegateClass() DTKTraceTapServiceDelegateClass {
	_DTKTraceTapServiceDelegateClassOnce.Do(func() {
		_DTKTraceTapServiceDelegateClass = DTKTraceTapServiceDelegateClass{class: objc.GetClass("DTKTraceTapServiceDelegate")}
	})
	return _DTKTraceTapServiceDelegateClass
}

// GetDTKTraceTapServiceDelegateClass returns the class object for DTKTraceTapServiceDelegate.
func GetDTKTraceTapServiceDelegateClass() DTKTraceTapServiceDelegateClass {
	return getDTKTraceTapServiceDelegateClass()
}

type DTKTraceTapServiceDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapServiceDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapServiceDelegateClass) Alloc() DTKTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTKTraceTapServiceDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceTapServiceDelegate.CreateConfigWithPlist]
//   - [DTKTraceTapServiceDelegate.DidStop]
//   - [DTKTraceTapServiceDelegate.RequiresExpiredPIDCacheForConfig]
//   - [DTKTraceTapServiceDelegate.WillStartWithConfig]
//   - [DTKTraceTapServiceDelegate.InitWithMessageSender]
type DTKTraceTapServiceDelegate struct {
	objectivec.Object
}

// DTKTraceTapServiceDelegateFromID constructs a [DTKTraceTapServiceDelegate] from an objc.ID.
func DTKTraceTapServiceDelegateFromID(id objc.ID) DTKTraceTapServiceDelegate {
	return DTKTraceTapServiceDelegate{objectivec.Object{ID: id}}
}

// Ensure DTKTraceTapServiceDelegate implements IDTKTraceTapServiceDelegate.
var _ IDTKTraceTapServiceDelegate = DTKTraceTapServiceDelegate{}

// An interface definition for the [DTKTraceTapServiceDelegate] class.
//
// # Methods
//
//   - [IDTKTraceTapServiceDelegate.CreateConfigWithPlist]
//   - [IDTKTraceTapServiceDelegate.DidStop]
//   - [IDTKTraceTapServiceDelegate.RequiresExpiredPIDCacheForConfig]
//   - [IDTKTraceTapServiceDelegate.WillStartWithConfig]
//   - [IDTKTraceTapServiceDelegate.InitWithMessageSender]
type IDTKTraceTapServiceDelegate interface {
	objectivec.IObject

	// Topic: Methods

	CreateConfigWithPlist(plist objectivec.IObject) objectivec.IObject
	DidStop()
	RequiresExpiredPIDCacheForConfig(config objectivec.IObject) bool
	WillStartWithConfig(config objectivec.IObject) objectivec.IObject
	InitWithMessageSender(sender objectivec.IObject) DTKTraceTapServiceDelegate
}

// Init initializes the instance.
func (d DTKTraceTapServiceDelegate) Init() DTKTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTKTraceTapServiceDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapServiceDelegate) Autorelease() DTKTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTKTraceTapServiceDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapServiceDelegate creates a new DTKTraceTapServiceDelegate instance.
func NewDTKTraceTapServiceDelegate() DTKTraceTapServiceDelegate {
	class := getDTKTraceTapServiceDelegateClass()
	rv := objc.SendIfResponds[DTKTraceTapServiceDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKTraceTapServiceDelegateWithMessageSender(sender objectivec.IObject) DTKTraceTapServiceDelegate {
	instance := getDTKTraceTapServiceDelegateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMessageSender:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKTraceTapServiceDelegate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMessageSender:"), sender)
	return DTKTraceTapServiceDelegateFromID(rv)
}

func (d DTKTraceTapServiceDelegate) CreateConfigWithPlist(plist objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createConfigWithPlist:"), plist)
	return objectivec.Object{ID: rv}
}
func (d DTKTraceTapServiceDelegate) DidStop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("didStop"))
}
func (d DTKTraceTapServiceDelegate) RequiresExpiredPIDCacheForConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("requiresExpiredPIDCacheForConfig:"), config)
	return rv
}
func (d DTKTraceTapServiceDelegate) WillStartWithConfig(config objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("willStartWithConfig:"), config)
	return objectivec.Object{ID: rv}
}
func (d DTKTraceTapServiceDelegate) InitWithMessageSender(sender objectivec.IObject) DTKTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTKTraceTapServiceDelegate](d.ID, objc.Sel("initWithMessageSender:"), sender)
	return rv
}

func (_DTKTraceTapServiceDelegateClass DTKTraceTapServiceDelegateClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTKTraceTapServiceDelegateClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
