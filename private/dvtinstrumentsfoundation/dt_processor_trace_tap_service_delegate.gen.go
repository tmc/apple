// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTProcessorTraceTapServiceDelegate] class.
var (
	_DTProcessorTraceTapServiceDelegateClass     DTProcessorTraceTapServiceDelegateClass
	_DTProcessorTraceTapServiceDelegateClassOnce sync.Once
)

func getDTProcessorTraceTapServiceDelegateClass() DTProcessorTraceTapServiceDelegateClass {
	_DTProcessorTraceTapServiceDelegateClassOnce.Do(func() {
		_DTProcessorTraceTapServiceDelegateClass = DTProcessorTraceTapServiceDelegateClass{class: objc.GetClass("DTProcessorTraceTapServiceDelegate")}
	})
	return _DTProcessorTraceTapServiceDelegateClass
}

// GetDTProcessorTraceTapServiceDelegateClass returns the class object for DTProcessorTraceTapServiceDelegate.
func GetDTProcessorTraceTapServiceDelegateClass() DTProcessorTraceTapServiceDelegateClass {
	return getDTProcessorTraceTapServiceDelegateClass()
}

type DTProcessorTraceTapServiceDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessorTraceTapServiceDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessorTraceTapServiceDelegateClass) Alloc() DTProcessorTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapServiceDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTProcessorTraceTapServiceDelegate.CreateConfigWithPlist]
//   - [DTProcessorTraceTapServiceDelegate.DidStop]
//   - [DTProcessorTraceTapServiceDelegate.RequiresExpiredPIDCacheForConfig]
//   - [DTProcessorTraceTapServiceDelegate.WillStartWithConfig]
//   - [DTProcessorTraceTapServiceDelegate.InitWithMessageSender]
type DTProcessorTraceTapServiceDelegate struct {
	objectivec.Object
}

// DTProcessorTraceTapServiceDelegateFromID constructs a [DTProcessorTraceTapServiceDelegate] from an objc.ID.
func DTProcessorTraceTapServiceDelegateFromID(id objc.ID) DTProcessorTraceTapServiceDelegate {
	return DTProcessorTraceTapServiceDelegate{objectivec.Object{ID: id}}
}

// Ensure DTProcessorTraceTapServiceDelegate implements IDTProcessorTraceTapServiceDelegate.
var _ IDTProcessorTraceTapServiceDelegate = DTProcessorTraceTapServiceDelegate{}

// An interface definition for the [DTProcessorTraceTapServiceDelegate] class.
//
// # Methods
//
//   - [IDTProcessorTraceTapServiceDelegate.CreateConfigWithPlist]
//   - [IDTProcessorTraceTapServiceDelegate.DidStop]
//   - [IDTProcessorTraceTapServiceDelegate.RequiresExpiredPIDCacheForConfig]
//   - [IDTProcessorTraceTapServiceDelegate.WillStartWithConfig]
//   - [IDTProcessorTraceTapServiceDelegate.InitWithMessageSender]
type IDTProcessorTraceTapServiceDelegate interface {
	objectivec.IObject

	// Topic: Methods

	CreateConfigWithPlist(plist objectivec.IObject) objectivec.IObject
	DidStop()
	RequiresExpiredPIDCacheForConfig(config objectivec.IObject) bool
	WillStartWithConfig(config objectivec.IObject) objectivec.IObject
	InitWithMessageSender(sender objectivec.IObject) DTProcessorTraceTapServiceDelegate
}

// Init initializes the instance.
func (d DTProcessorTraceTapServiceDelegate) Init() DTProcessorTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapServiceDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessorTraceTapServiceDelegate) Autorelease() DTProcessorTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapServiceDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessorTraceTapServiceDelegate creates a new DTProcessorTraceTapServiceDelegate instance.
func NewDTProcessorTraceTapServiceDelegate() DTProcessorTraceTapServiceDelegate {
	class := getDTProcessorTraceTapServiceDelegateClass()
	rv := objc.SendIfResponds[DTProcessorTraceTapServiceDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTProcessorTraceTapServiceDelegateWithMessageSender(sender objectivec.IObject) DTProcessorTraceTapServiceDelegate {
	instance := getDTProcessorTraceTapServiceDelegateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMessageSender:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessorTraceTapServiceDelegate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMessageSender:"), sender)
	return DTProcessorTraceTapServiceDelegateFromID(rv)
}

func (d DTProcessorTraceTapServiceDelegate) CreateConfigWithPlist(plist objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createConfigWithPlist:"), plist)
	return objectivec.Object{ID: rv}
}
func (d DTProcessorTraceTapServiceDelegate) DidStop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("didStop"))
}
func (d DTProcessorTraceTapServiceDelegate) RequiresExpiredPIDCacheForConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("requiresExpiredPIDCacheForConfig:"), config)
	return rv
}
func (d DTProcessorTraceTapServiceDelegate) WillStartWithConfig(config objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("willStartWithConfig:"), config)
	return objectivec.Object{ID: rv}
}
func (d DTProcessorTraceTapServiceDelegate) InitWithMessageSender(sender objectivec.IObject) DTProcessorTraceTapServiceDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapServiceDelegate](d.ID, objc.Sel("initWithMessageSender:"), sender)
	return rv
}

func (_DTProcessorTraceTapServiceDelegateClass DTProcessorTraceTapServiceDelegateClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTProcessorTraceTapServiceDelegateClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
