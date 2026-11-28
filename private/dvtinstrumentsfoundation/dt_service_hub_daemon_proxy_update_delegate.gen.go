// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTServiceHubDaemonProxyUpdateDelegate] class.
var (
	_DTServiceHubDaemonProxyUpdateDelegateClass     DTServiceHubDaemonProxyUpdateDelegateClass
	_DTServiceHubDaemonProxyUpdateDelegateClassOnce sync.Once
)

func getDTServiceHubDaemonProxyUpdateDelegateClass() DTServiceHubDaemonProxyUpdateDelegateClass {
	_DTServiceHubDaemonProxyUpdateDelegateClassOnce.Do(func() {
		_DTServiceHubDaemonProxyUpdateDelegateClass = DTServiceHubDaemonProxyUpdateDelegateClass{class: objc.GetClass("DTServiceHubDaemonProxyUpdateDelegate")}
	})
	return _DTServiceHubDaemonProxyUpdateDelegateClass
}

// GetDTServiceHubDaemonProxyUpdateDelegateClass returns the class object for DTServiceHubDaemonProxyUpdateDelegate.
func GetDTServiceHubDaemonProxyUpdateDelegateClass() DTServiceHubDaemonProxyUpdateDelegateClass {
	return getDTServiceHubDaemonProxyUpdateDelegateClass()
}

type DTServiceHubDaemonProxyUpdateDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTServiceHubDaemonProxyUpdateDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTServiceHubDaemonProxyUpdateDelegateClass) Alloc() DTServiceHubDaemonProxyUpdateDelegate {
	rv := objc.SendIfResponds[DTServiceHubDaemonProxyUpdateDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTServiceHubDaemonProxyUpdateDelegate.Channel]
//   - [DTServiceHubDaemonProxyUpdateDelegate.SetChannel]
//   - [DTServiceHubDaemonProxyUpdateDelegate.RefreshContentsForDataTypeUserInfo]
//   - [DTServiceHubDaemonProxyUpdateDelegate.DebugDescription]
//   - [DTServiceHubDaemonProxyUpdateDelegate.Description]
//   - [DTServiceHubDaemonProxyUpdateDelegate.Hash]
//   - [DTServiceHubDaemonProxyUpdateDelegate.Superclass]
type DTServiceHubDaemonProxyUpdateDelegate struct {
	objectivec.Object
}

// DTServiceHubDaemonProxyUpdateDelegateFromID constructs a [DTServiceHubDaemonProxyUpdateDelegate] from an objc.ID.
func DTServiceHubDaemonProxyUpdateDelegateFromID(id objc.ID) DTServiceHubDaemonProxyUpdateDelegate {
	return DTServiceHubDaemonProxyUpdateDelegate{objectivec.Object{ID: id}}
}

// Ensure DTServiceHubDaemonProxyUpdateDelegate implements IDTServiceHubDaemonProxyUpdateDelegate.
var _ IDTServiceHubDaemonProxyUpdateDelegate = DTServiceHubDaemonProxyUpdateDelegate{}

// An interface definition for the [DTServiceHubDaemonProxyUpdateDelegate] class.
//
// # Methods
//
//   - [IDTServiceHubDaemonProxyUpdateDelegate.Channel]
//   - [IDTServiceHubDaemonProxyUpdateDelegate.SetChannel]
//   - [IDTServiceHubDaemonProxyUpdateDelegate.RefreshContentsForDataTypeUserInfo]
//   - [IDTServiceHubDaemonProxyUpdateDelegate.DebugDescription]
//   - [IDTServiceHubDaemonProxyUpdateDelegate.Description]
//   - [IDTServiceHubDaemonProxyUpdateDelegate.Hash]
//   - [IDTServiceHubDaemonProxyUpdateDelegate.Superclass]
type IDTServiceHubDaemonProxyUpdateDelegate interface {
	objectivec.IObject

	// Topic: Methods

	Channel() unsafe.Pointer
	SetChannel(value unsafe.Pointer)
	RefreshContentsForDataTypeUserInfo(type_ uint32, info objectivec.IObject)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTServiceHubDaemonProxyUpdateDelegate) Init() DTServiceHubDaemonProxyUpdateDelegate {
	rv := objc.SendIfResponds[DTServiceHubDaemonProxyUpdateDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTServiceHubDaemonProxyUpdateDelegate) Autorelease() DTServiceHubDaemonProxyUpdateDelegate {
	rv := objc.SendIfResponds[DTServiceHubDaemonProxyUpdateDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTServiceHubDaemonProxyUpdateDelegate creates a new DTServiceHubDaemonProxyUpdateDelegate instance.
func NewDTServiceHubDaemonProxyUpdateDelegate() DTServiceHubDaemonProxyUpdateDelegate {
	class := getDTServiceHubDaemonProxyUpdateDelegateClass()
	rv := objc.SendIfResponds[DTServiceHubDaemonProxyUpdateDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTServiceHubDaemonProxyUpdateDelegate) RefreshContentsForDataTypeUserInfo(type_ uint32, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("refreshContentsForDataType:userInfo:"), type_, info)
}

func (d DTServiceHubDaemonProxyUpdateDelegate) Channel() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("channel"))
	return rv
}
func (d DTServiceHubDaemonProxyUpdateDelegate) SetChannel(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setChannel:"), value)
}
func (d DTServiceHubDaemonProxyUpdateDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTServiceHubDaemonProxyUpdateDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTServiceHubDaemonProxyUpdateDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTServiceHubDaemonProxyUpdateDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
