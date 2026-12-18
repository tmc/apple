// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTBAServerInfo] class.
var (
	_DTBAServerInfoClass     DTBAServerInfoClass
	_DTBAServerInfoClassOnce sync.Once
)

func getDTBAServerInfoClass() DTBAServerInfoClass {
	_DTBAServerInfoClassOnce.Do(func() {
		_DTBAServerInfoClass = DTBAServerInfoClass{class: objc.GetClass("DTBAServerInfo")}
	})
	return _DTBAServerInfoClass
}

// GetDTBAServerInfoClass returns the class object for DTBAServerInfo.
func GetDTBAServerInfoClass() DTBAServerInfoClass {
	return getDTBAServerInfoClass()
}

type DTBAServerInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTBAServerInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTBAServerInfoClass) Alloc() DTBAServerInfo {
	rv := objc.SendIfResponds[DTBAServerInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTBAServerInfo.EncodeWithCoder]
//   - [DTBAServerInfo.Password]
//   - [DTBAServerInfo.Port]
//   - [DTBAServerInfo.User]
//   - [DTBAServerInfo.InitWithCoder]
//   - [DTBAServerInfo.InitWithPortUserPassword]
type DTBAServerInfo struct {
	objectivec.Object
}

// DTBAServerInfoFromID constructs a [DTBAServerInfo] from an objc.ID.
func DTBAServerInfoFromID(id objc.ID) DTBAServerInfo {
	return DTBAServerInfo{objectivec.Object{ID: id}}
}

// Ensure DTBAServerInfo implements IDTBAServerInfo.
var _ IDTBAServerInfo = DTBAServerInfo{}

// An interface definition for the [DTBAServerInfo] class.
//
// # Methods
//
//   - [IDTBAServerInfo.EncodeWithCoder]
//   - [IDTBAServerInfo.Password]
//   - [IDTBAServerInfo.Port]
//   - [IDTBAServerInfo.User]
//   - [IDTBAServerInfo.InitWithCoder]
//   - [IDTBAServerInfo.InitWithPortUserPassword]
type IDTBAServerInfo interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Password() string
	Port() uint16
	User() string
	InitWithCoder(coder foundation.INSCoder) DTBAServerInfo
	InitWithPortUserPassword(port uint16, user objectivec.IObject, password objectivec.IObject) DTBAServerInfo
}

// Init initializes the instance.
func (d DTBAServerInfo) Init() DTBAServerInfo {
	rv := objc.SendIfResponds[DTBAServerInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTBAServerInfo) Autorelease() DTBAServerInfo {
	rv := objc.SendIfResponds[DTBAServerInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTBAServerInfo creates a new DTBAServerInfo instance.
func NewDTBAServerInfo() DTBAServerInfo {
	class := getDTBAServerInfoClass()
	rv := objc.SendIfResponds[DTBAServerInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTBAServerInfoWithCoder(coder objectivec.IObject) DTBAServerInfo {
	instance := getDTBAServerInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTBAServerInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTBAServerInfoFromID(rv)
}

func NewDTBAServerInfoWithPortUserPassword(port uint16, user objectivec.IObject, password objectivec.IObject) DTBAServerInfo {
	instance := getDTBAServerInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPort:user:password:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTBAServerInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPort:user:password:"), port, user, password)
	return DTBAServerInfoFromID(rv)
}

func (d DTBAServerInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DTBAServerInfo) InitWithCoder(coder foundation.INSCoder) DTBAServerInfo {
	rv := objc.SendIfResponds[DTBAServerInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (d DTBAServerInfo) InitWithPortUserPassword(port uint16, user objectivec.IObject, password objectivec.IObject) DTBAServerInfo {
	rv := objc.SendIfResponds[DTBAServerInfo](d.ID, objc.Sel("initWithPort:user:password:"), port, user, password)
	return rv
}

func (_DTBAServerInfoClass DTBAServerInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTBAServerInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DTBAServerInfo) Password() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("password"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTBAServerInfo) Port() uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("port"))
	return rv
}
func (d DTBAServerInfo) User() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("user"))
	return foundation.NSStringFromID(rv).String()
}
