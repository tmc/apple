// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTActivityTraceTapServiceDelegate] class.
var (
	_DTActivityTraceTapServiceDelegateClass     DTActivityTraceTapServiceDelegateClass
	_DTActivityTraceTapServiceDelegateClassOnce sync.Once
)

func getDTActivityTraceTapServiceDelegateClass() DTActivityTraceTapServiceDelegateClass {
	_DTActivityTraceTapServiceDelegateClassOnce.Do(func() {
		_DTActivityTraceTapServiceDelegateClass = DTActivityTraceTapServiceDelegateClass{class: objc.GetClass("DTActivityTraceTapServiceDelegate")}
	})
	return _DTActivityTraceTapServiceDelegateClass
}

// GetDTActivityTraceTapServiceDelegateClass returns the class object for DTActivityTraceTapServiceDelegate.
func GetDTActivityTraceTapServiceDelegateClass() DTActivityTraceTapServiceDelegateClass {
	return getDTActivityTraceTapServiceDelegateClass()
}

type DTActivityTraceTapServiceDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTActivityTraceTapServiceDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTActivityTraceTapServiceDelegateClass) Alloc() DTActivityTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapServiceDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTActivityTraceTapServiceDelegate.CreateConfigWithPlist]
//   - [DTActivityTraceTapServiceDelegate.DidStop]
//   - [DTActivityTraceTapServiceDelegate.RequiresExpiredPIDCacheForConfig]
//   - [DTActivityTraceTapServiceDelegate.ValidateConfig]
//   - [DTActivityTraceTapServiceDelegate.WillStartWithConfig]
//   - [DTActivityTraceTapServiceDelegate.InitWithMessageSender]
type DTActivityTraceTapServiceDelegate struct {
	objectivec.Object
}

// DTActivityTraceTapServiceDelegateFromID constructs a [DTActivityTraceTapServiceDelegate] from an objc.ID.
func DTActivityTraceTapServiceDelegateFromID(id objc.ID) DTActivityTraceTapServiceDelegate {
	return DTActivityTraceTapServiceDelegate{objectivec.Object{ID: id}}
}

// Ensure DTActivityTraceTapServiceDelegate implements IDTActivityTraceTapServiceDelegate.
var _ IDTActivityTraceTapServiceDelegate = DTActivityTraceTapServiceDelegate{}

// An interface definition for the [DTActivityTraceTapServiceDelegate] class.
//
// # Methods
//
//   - [IDTActivityTraceTapServiceDelegate.CreateConfigWithPlist]
//   - [IDTActivityTraceTapServiceDelegate.DidStop]
//   - [IDTActivityTraceTapServiceDelegate.RequiresExpiredPIDCacheForConfig]
//   - [IDTActivityTraceTapServiceDelegate.ValidateConfig]
//   - [IDTActivityTraceTapServiceDelegate.WillStartWithConfig]
//   - [IDTActivityTraceTapServiceDelegate.InitWithMessageSender]
type IDTActivityTraceTapServiceDelegate interface {
	objectivec.IObject

	// Topic: Methods

	CreateConfigWithPlist(plist objectivec.IObject) objectivec.IObject
	DidStop()
	RequiresExpiredPIDCacheForConfig(config objectivec.IObject) bool
	ValidateConfig(config objectivec.IObject) bool
	WillStartWithConfig(config objectivec.IObject) objectivec.IObject
	InitWithMessageSender(sender objectivec.IObject) DTActivityTraceTapServiceDelegate
}

// Init initializes the instance.
func (d DTActivityTraceTapServiceDelegate) Init() DTActivityTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapServiceDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTActivityTraceTapServiceDelegate) Autorelease() DTActivityTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapServiceDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTActivityTraceTapServiceDelegate creates a new DTActivityTraceTapServiceDelegate instance.
func NewDTActivityTraceTapServiceDelegate() DTActivityTraceTapServiceDelegate {
	class := getDTActivityTraceTapServiceDelegateClass()
	rv := objc.SendIfResponds[DTActivityTraceTapServiceDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTActivityTraceTapServiceDelegateWithMessageSender(sender objectivec.IObject) DTActivityTraceTapServiceDelegate {
	instance := getDTActivityTraceTapServiceDelegateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMessageSender:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTActivityTraceTapServiceDelegate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMessageSender:"), sender)
	return DTActivityTraceTapServiceDelegateFromID(rv)
}

func (d DTActivityTraceTapServiceDelegate) CreateConfigWithPlist(plist objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createConfigWithPlist:"), plist)
	return objectivec.Object{ID: rv}
}
func (d DTActivityTraceTapServiceDelegate) DidStop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("didStop"))
}
func (d DTActivityTraceTapServiceDelegate) RequiresExpiredPIDCacheForConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("requiresExpiredPIDCacheForConfig:"), config)
	return rv
}
func (d DTActivityTraceTapServiceDelegate) ValidateConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("validateConfig:"), config)
	return rv
}
func (d DTActivityTraceTapServiceDelegate) WillStartWithConfig(config objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("willStartWithConfig:"), config)
	return objectivec.Object{ID: rv}
}
func (d DTActivityTraceTapServiceDelegate) InitWithMessageSender(sender objectivec.IObject) DTActivityTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapServiceDelegate](d.ID, objc.Sel("initWithMessageSender:"), sender)
	return rv
}

func (_DTActivityTraceTapServiceDelegateClass DTActivityTraceTapServiceDelegateClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTActivityTraceTapServiceDelegateClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
