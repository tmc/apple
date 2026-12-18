// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonTapServiceDelegate] class.
var (
	_DTSysmonTapServiceDelegateClass     DTSysmonTapServiceDelegateClass
	_DTSysmonTapServiceDelegateClassOnce sync.Once
)

func getDTSysmonTapServiceDelegateClass() DTSysmonTapServiceDelegateClass {
	_DTSysmonTapServiceDelegateClassOnce.Do(func() {
		_DTSysmonTapServiceDelegateClass = DTSysmonTapServiceDelegateClass{class: objc.GetClass("DTSysmonTapServiceDelegate")}
	})
	return _DTSysmonTapServiceDelegateClass
}

// GetDTSysmonTapServiceDelegateClass returns the class object for DTSysmonTapServiceDelegate.
func GetDTSysmonTapServiceDelegateClass() DTSysmonTapServiceDelegateClass {
	return getDTSysmonTapServiceDelegateClass()
}

type DTSysmonTapServiceDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonTapServiceDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonTapServiceDelegateClass) Alloc() DTSysmonTapServiceDelegate {
	rv := objc.SendIfResponds[DTSysmonTapServiceDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonTapServiceDelegate.CreateConfigWithPlist]
//   - [DTSysmonTapServiceDelegate.DidStop]
//   - [DTSysmonTapServiceDelegate.RequiresExpiredPIDCacheForConfig]
//   - [DTSysmonTapServiceDelegate.WillStartWithConfig]
//   - [DTSysmonTapServiceDelegate.InitWithMessageSender]
type DTSysmonTapServiceDelegate struct {
	objectivec.Object
}

// DTSysmonTapServiceDelegateFromID constructs a [DTSysmonTapServiceDelegate] from an objc.ID.
func DTSysmonTapServiceDelegateFromID(id objc.ID) DTSysmonTapServiceDelegate {
	return DTSysmonTapServiceDelegate{objectivec.Object{ID: id}}
}

// Ensure DTSysmonTapServiceDelegate implements IDTSysmonTapServiceDelegate.
var _ IDTSysmonTapServiceDelegate = DTSysmonTapServiceDelegate{}

// An interface definition for the [DTSysmonTapServiceDelegate] class.
//
// # Methods
//
//   - [IDTSysmonTapServiceDelegate.CreateConfigWithPlist]
//   - [IDTSysmonTapServiceDelegate.DidStop]
//   - [IDTSysmonTapServiceDelegate.RequiresExpiredPIDCacheForConfig]
//   - [IDTSysmonTapServiceDelegate.WillStartWithConfig]
//   - [IDTSysmonTapServiceDelegate.InitWithMessageSender]
type IDTSysmonTapServiceDelegate interface {
	objectivec.IObject

	// Topic: Methods

	CreateConfigWithPlist(plist objectivec.IObject) objectivec.IObject
	DidStop()
	RequiresExpiredPIDCacheForConfig(config objectivec.IObject) bool
	WillStartWithConfig(config objectivec.IObject) objectivec.IObject
	InitWithMessageSender(sender objectivec.IObject) DTSysmonTapServiceDelegate
}

// Init initializes the instance.
func (d DTSysmonTapServiceDelegate) Init() DTSysmonTapServiceDelegate {
	rv := objc.SendIfResponds[DTSysmonTapServiceDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonTapServiceDelegate) Autorelease() DTSysmonTapServiceDelegate {
	rv := objc.SendIfResponds[DTSysmonTapServiceDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonTapServiceDelegate creates a new DTSysmonTapServiceDelegate instance.
func NewDTSysmonTapServiceDelegate() DTSysmonTapServiceDelegate {
	class := getDTSysmonTapServiceDelegateClass()
	rv := objc.SendIfResponds[DTSysmonTapServiceDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTSysmonTapServiceDelegateWithMessageSender(sender objectivec.IObject) DTSysmonTapServiceDelegate {
	instance := getDTSysmonTapServiceDelegateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMessageSender:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTSysmonTapServiceDelegate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMessageSender:"), sender)
	return DTSysmonTapServiceDelegateFromID(rv)
}

func (d DTSysmonTapServiceDelegate) CreateConfigWithPlist(plist objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createConfigWithPlist:"), plist)
	return objectivec.Object{ID: rv}
}
func (d DTSysmonTapServiceDelegate) DidStop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("didStop"))
}
func (d DTSysmonTapServiceDelegate) RequiresExpiredPIDCacheForConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("requiresExpiredPIDCacheForConfig:"), config)
	return rv
}
func (d DTSysmonTapServiceDelegate) WillStartWithConfig(config objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("willStartWithConfig:"), config)
	return objectivec.Object{ID: rv}
}
func (d DTSysmonTapServiceDelegate) InitWithMessageSender(sender objectivec.IObject) DTSysmonTapServiceDelegate {
	rv := objc.SendIfResponds[DTSysmonTapServiceDelegate](d.ID, objc.Sel("initWithMessageSender:"), sender)
	return rv
}

func (_DTSysmonTapServiceDelegateClass DTSysmonTapServiceDelegateClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTSysmonTapServiceDelegateClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
