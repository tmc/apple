// Code generated from Apple documentation for Network. DO NOT EDIT.

package network

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NWInterface] class.
var (
	_NWInterfaceClass     NWInterfaceClass
	_NWInterfaceClassOnce sync.Once
)

func getNWInterfaceClass() NWInterfaceClass {
	_NWInterfaceClassOnce.Do(func() {
		_NWInterfaceClass = NWInterfaceClass{class: objc.GetClass("NWInterface")}
	})
	return _NWInterfaceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetNWInterfaceClass returns the class object for NWInterface.
func GetNWInterfaceClass() NWInterfaceClass {
	return getNWInterfaceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type NWInterfaceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (nc NWInterfaceClass) Class() objc.Class {
	return nc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (nc NWInterfaceClass) Alloc() NWInterface {
	rv := objc.SendIfResponds[NWInterface](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [NWInterface.CInterface]
//   - [NWInterface.CopyLocalAddressForDefaultIPv4]
//   - [NWInterface.CopyLocalAddressForDefaultIPv6]
//   - [NWInterface.CopyLocalAddressForRemoteAddress]
//   - [NWInterface.CreateProtocolBufferObject]
//   - [NWInterface.DelegateInterface]
//   - [NWInterface.DescriptionWithIndentShowFullContent]
//   - [NWInterface.EncodeWithCoder]
//   - [NWInterface.Generation]
//   - [NWInterface.HasDNS]
//   - [NWInterface.HasNAT64]
//   - [NWInterface.InterfaceIndex]
//   - [NWInterface.InterfaceName]
//   - [NWInterface.InternalInterface]
//   - [NWInterface.SetInternalInterface]
//   - [NWInterface.Ipv4Broadcast]
//   - [NWInterface.Ipv4Netmask]
//   - [NWInterface.IsDeepEqual]
//   - [NWInterface.IsShallowEqual]
//   - [NWInterface.IsUltraConstrained]
//   - [NWInterface.Mtu]
//   - [NWInterface.PrivateDescription]
//   - [NWInterface.Subtype]
//   - [NWInterface.SupportsMulticast]
//   - [NWInterface.Type]
//   - [NWInterface.TypeString]
//   - [NWInterface.InitWithCoder]
//   - [NWInterface.InitWithInterface]
//   - [NWInterface.InitWithInterfaceIndex]
//   - [NWInterface.InitWithInterfaceIndexInterfaceName]
//   - [NWInterface.InitWithInterfaceName]
//   - [NWInterface.IsConstrained]
//   - [NWInterface.IsExpensive]
//   - [NWInterface.IsIPv4Routable]
//   - [NWInterface.IsIPv6Routable]
type NWInterface struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NWInterfaceFromID constructs a [NWInterface] from an objc.ID.
func NWInterfaceFromID(id objc.ID) NWInterface {
	return NWInterface{objectivec.Object{ID: id}}
}

// Ensure NWInterface implements INWInterface.
var _ INWInterface = NWInterface{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [NWInterface] class.
//
// # Methods
//
//   - [INWInterface.CInterface]
//   - [INWInterface.CopyLocalAddressForDefaultIPv4]
//   - [INWInterface.CopyLocalAddressForDefaultIPv6]
//   - [INWInterface.CopyLocalAddressForRemoteAddress]
//   - [INWInterface.CreateProtocolBufferObject]
//   - [INWInterface.DelegateInterface]
//   - [INWInterface.DescriptionWithIndentShowFullContent]
//   - [INWInterface.EncodeWithCoder]
//   - [INWInterface.Generation]
//   - [INWInterface.HasDNS]
//   - [INWInterface.HasNAT64]
//   - [INWInterface.InterfaceIndex]
//   - [INWInterface.InterfaceName]
//   - [INWInterface.InternalInterface]
//   - [INWInterface.SetInternalInterface]
//   - [INWInterface.Ipv4Broadcast]
//   - [INWInterface.Ipv4Netmask]
//   - [INWInterface.IsDeepEqual]
//   - [INWInterface.IsShallowEqual]
//   - [INWInterface.IsUltraConstrained]
//   - [INWInterface.Mtu]
//   - [INWInterface.PrivateDescription]
//   - [INWInterface.Subtype]
//   - [INWInterface.SupportsMulticast]
//   - [INWInterface.Type]
//   - [INWInterface.TypeString]
//   - [INWInterface.InitWithCoder]
//   - [INWInterface.InitWithInterface]
//   - [INWInterface.InitWithInterfaceIndex]
//   - [INWInterface.InitWithInterfaceIndexInterfaceName]
//   - [INWInterface.InitWithInterfaceName]
//   - [INWInterface.IsConstrained]
//   - [INWInterface.IsExpensive]
//   - [INWInterface.IsIPv4Routable]
//   - [INWInterface.IsIPv6Routable]
type INWInterface interface {
	objectivec.IObject

	// Topic: Methods

	CInterface() objectivec.Object
	CopyLocalAddressForDefaultIPv4() objectivec.IObject
	CopyLocalAddressForDefaultIPv6() objectivec.IObject
	CopyLocalAddressForRemoteAddress(address objectivec.IObject) objectivec.IObject
	CreateProtocolBufferObject() objectivec.IObject
	DelegateInterface() INWInterface
	DescriptionWithIndentShowFullContent(indent int32, content bool) objectivec.IObject
	EncodeWithCoder(coder foundation.INSCoder)
	Generation() uint64
	HasDNS() bool
	HasNAT64() bool
	InterfaceIndex() uint64
	InterfaceName() string
	InternalInterface() objectivec.Object
	SetInternalInterface(value objectivec.Object)
	Ipv4Broadcast() objectivec.IObject
	Ipv4Netmask() objectivec.IObject
	IsDeepEqual(equal objectivec.IObject) bool
	IsShallowEqual(equal objectivec.IObject) bool
	IsUltraConstrained() bool
	Mtu() int64
	PrivateDescription() string
	Subtype() int64
	SupportsMulticast() bool
	Type() int64
	TypeString() string
	InitWithCoder(coder foundation.INSCoder) NWInterface
	InitWithInterface(interface_ objectivec.IObject) NWInterface
	InitWithInterfaceIndex(index uint64) NWInterface
	InitWithInterfaceIndexInterfaceName(index uint64, name objectivec.IObject) NWInterface
	InitWithInterfaceName(name objectivec.IObject) NWInterface
	IsConstrained() bool
	IsExpensive() bool
	IsIPv4Routable() bool
	IsIPv6Routable() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (n NWInterface) Init() NWInterface {
	rv := objc.SendIfResponds[NWInterface](n.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (n NWInterface) Autorelease() NWInterface {
	rv := objc.SendIfResponds[NWInterface](n.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewNWInterface creates a new NWInterface instance.
func NewNWInterface() NWInterface {
	class := getNWInterfaceClass()
	rv := objc.SendIfResponds[NWInterface](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWInterfaceWithCoder(coder objectivec.IObject) NWInterface {
	instance := getNWInterfaceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWInterface{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NWInterfaceFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWInterfaceWithInterface(interface_ objectivec.IObject) NWInterface {
	instance := getNWInterfaceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterface:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWInterface{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterface:"), interface_)
	return NWInterfaceFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWInterfaceWithInterfaceIndex(index uint64) NWInterface {
	instance := getNWInterfaceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterfaceIndex:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWInterface{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterfaceIndex:"), index)
	return NWInterfaceFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWInterfaceWithInterfaceIndexInterfaceName(index uint64, name objectivec.IObject) NWInterface {
	instance := getNWInterfaceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterfaceIndex:interfaceName:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWInterface{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterfaceIndex:interfaceName:"), index, name)
	return NWInterfaceFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWInterfaceWithInterfaceName(name objectivec.IObject) NWInterface {
	instance := getNWInterfaceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterfaceName:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWInterface{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterfaceName:"), name)
	return NWInterfaceFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) CopyLocalAddressForDefaultIPv4() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyLocalAddressForDefaultIPv4"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) CopyLocalAddressForDefaultIPv6() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyLocalAddressForDefaultIPv6"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) CopyLocalAddressForRemoteAddress(address objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyLocalAddressForRemoteAddress:"), address)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) CreateProtocolBufferObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("createProtocolBufferObject"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) DescriptionWithIndentShowFullContent(indent int32, content bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("descriptionWithIndent:showFullContent:"), indent, content)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("encodeWithCoder:"), coder)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) Ipv4Broadcast() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("ipv4Broadcast"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) Ipv4Netmask() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("ipv4Netmask"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) IsDeepEqual(equal objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isDeepEqual:"), equal)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) IsShallowEqual(equal objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isShallowEqual:"), equal)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) IsUltraConstrained() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isUltraConstrained"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) InitWithCoder(coder foundation.INSCoder) NWInterface {
	rv := objc.SendIfResponds[NWInterface](n.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) InitWithInterface(interface_ objectivec.IObject) NWInterface {
	rv := objc.SendIfResponds[NWInterface](n.ID, objc.Sel("initWithInterface:"), interface_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) InitWithInterfaceIndex(index uint64) NWInterface {
	rv := objc.SendIfResponds[NWInterface](n.ID, objc.Sel("initWithInterfaceIndex:"), index)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) InitWithInterfaceIndexInterfaceName(index uint64, name objectivec.IObject) NWInterface {
	rv := objc.SendIfResponds[NWInterface](n.ID, objc.Sel("initWithInterfaceIndex:interfaceName:"), index, name)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) InitWithInterfaceName(name objectivec.IObject) NWInterface {
	rv := objc.SendIfResponds[NWInterface](n.ID, objc.Sel("initWithInterfaceName:"), name)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWInterfaceClass NWInterfaceClass) DescriptionForSubtype(subtype int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWInterfaceClass.class), objc.Sel("descriptionForSubtype:"), subtype)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWInterfaceClass NWInterfaceClass) DescriptionForType(type_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWInterfaceClass.class), objc.Sel("descriptionForType:"), type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWInterfaceClass NWInterfaceClass) InterfaceWithProtocolBufferData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWInterfaceClass.class), objc.Sel("interfaceWithProtocolBufferData:"), data)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWInterfaceClass NWInterfaceClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_NWInterfaceClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) CInterface() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("cInterface"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) IsConstrained() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isConstrained"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) DelegateInterface() INWInterface {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("delegateInterface"))
	return NWInterfaceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) IsExpensive() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isExpensive"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) Generation() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("generation"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) HasDNS() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasDNS"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) HasNAT64() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasNAT64"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) InterfaceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("interfaceIndex"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) InterfaceName() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("interfaceName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) InternalInterface() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("internalInterface"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) SetInternalInterface(value objectivec.Object) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInternalInterface:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) IsIPv4Routable() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isIPv4Routable"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) IsIPv6Routable() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isIPv6Routable"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) Mtu() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("mtu"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) PrivateDescription() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("privateDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) Subtype() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("subtype"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) SupportsMulticast() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("supportsMulticast"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) Type() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("type"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWInterface) TypeString() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("typeString"))
	return foundation.NSStringFromID(rv).String()
}
