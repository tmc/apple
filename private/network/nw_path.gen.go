// Code generated from Apple documentation for Network. DO NOT EDIT.

package network

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NWPath] class.
var (
	_NWPathClass     NWPathClass
	_NWPathClassOnce sync.Once
)

func getNWPathClass() NWPathClass {
	_NWPathClassOnce.Do(func() {
		_NWPathClass = NWPathClass{class: objc.GetClass("NWPath")}
	})
	return _NWPathClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetNWPathClass returns the class object for NWPath.
func GetNWPathClass() NWPathClass {
	return getNWPathClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type NWPathClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (nc NWPathClass) Class() objc.Class {
	return nc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (nc NWPathClass) Alloc() NWPath {
	rv := objc.SendIfResponds[NWPath](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [NWPath.AdvertiseDescriptor]
//   - [NWPath.BrowseDescriptor]
//   - [NWPath.CPath]
//   - [NWPath.ClientID]
//   - [NWPath.ConnectedInterface]
//   - [NWPath.CopyDNSSearchDomains]
//   - [NWPath.CopyDNSServerEndpoints]
//   - [NWPath.CopyDNSServersStrings]
//   - [NWPath.CopyDataFromNetworkAgentWithDomainType]
//   - [NWPath.CopyFlowDivertToken]
//   - [NWPath.CreateProtocolBufferObject]
//   - [NWPath.DelegateInterface]
//   - [NWPath.DerivedParameters]
//   - [NWPath.DescriptionWithIndentShowFullContent]
//   - [NWPath.DnsSearchDomains]
//   - [NWPath.DnsServers]
//   - [NWPath.DnsServersAsStrings]
//   - [NWPath.DnsServiceID]
//   - [NWPath.EffectiveLocalEndpoint]
//   - [NWPath.EffectiveRemoteEndpoint]
//   - [NWPath.Endpoint]
//   - [NWPath.FallbackEligible]
//   - [NWPath.FallbackInterface]
//   - [NWPath.FallbackInterfaceIndex]
//   - [NWPath.FallbackIsOpportunistic]
//   - [NWPath.FallbackIsPreferred]
//   - [NWPath.FallbackIsWeak]
//   - [NWPath.FilterControlUnit]
//   - [NWPath.FlowDivertAggregateUnit]
//   - [NWPath.FlowDivertControlUnit]
//   - [NWPath.Flows]
//   - [NWPath.Gateways]
//   - [NWPath.GenericNetworkAgentsWithDomainType]
//   - [NWPath.GroupMembers]
//   - [NWPath.HasAdvertiseDescriptor]
//   - [NWPath.HasApplicationLevelFirewall]
//   - [NWPath.HasBrowseDescriptor]
//   - [NWPath.HasCustomPFRules]
//   - [NWPath.HasKernelExtensionFilter]
//   - [NWPath.HasParentalControls]
//   - [NWPath.HasProxySettings]
//   - [NWPath.HasUnsatisfiedFallbackAgent]
//   - [NWPath.InactiveNetworkAgentUUIDsOnlyVoluntary]
//   - [NWPath.Interface]
//   - [NWPath.InternalPath]
//   - [NWPath.IsEqualToPath]
//   - [NWPath.IsLinkQualityAbort]
//   - [NWPath.IsListenerInterfaceSpecific]
//   - [NWPath.IsUltraConstrained]
//   - [NWPath.MaximumDatagramSize]
//   - [NWPath.Mtu]
//   - [NWPath.NetworkAgentsOfType]
//   - [NWPath.OverrideDNSSearchDomains]
//   - [NWPath.OverrideDNSServers]
//   - [NWPath.OverrideDNSServersAsStrings]
//   - [NWPath.Parameters]
//   - [NWPath.PolicyID]
//   - [NWPath.PrivateDescription]
//   - [NWPath.ProxySettings]
//   - [NWPath.Reason]
//   - [NWPath.ReasonDescription]
//   - [NWPath.ScopedInterface]
//   - [NWPath.SecondsSinceInterfaceChange]
//   - [NWPath.ShouldProbeConnectivity]
//   - [NWPath.Status]
//   - [NWPath.StatusAsString]
//   - [NWPath.SupportsDNS]
//   - [NWPath.SupportsIPv4]
//   - [NWPath.SupportsIPv6]
//   - [NWPath.UnsatisfiedVoluntaryAgentMatchesAddressTriggerImmediately]
//   - [NWPath.UsesCompanion]
//   - [NWPath.UsesInterfaceType]
//   - [NWPath.UsesNetworkAgent]
//   - [NWPath.UsesNetworkAgentType]
//   - [NWPath.InitWithPath]
//   - [NWPath.IsConstrained]
//   - [NWPath.IsDirect]
//   - [NWPath.IsEligibleForCrazyIvan46]
//   - [NWPath.IsExpensive]
//   - [NWPath.IsFiltered]
//   - [NWPath.IsFlowDivert]
//   - [NWPath.IsListener]
//   - [NWPath.IsLocal]
//   - [NWPath.IsPerAppVPN]
//   - [NWPath.IsRoaming]
//   - [NWPath.IsViable]
type NWPath struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NWPathFromID constructs a [NWPath] from an objc.ID.
func NWPathFromID(id objc.ID) NWPath {
	return NWPath{objectivec.Object{ID: id}}
}

// Ensure NWPath implements INWPath.
var _ INWPath = NWPath{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [NWPath] class.
//
// # Methods
//
//   - [INWPath.AdvertiseDescriptor]
//   - [INWPath.BrowseDescriptor]
//   - [INWPath.CPath]
//   - [INWPath.ClientID]
//   - [INWPath.ConnectedInterface]
//   - [INWPath.CopyDNSSearchDomains]
//   - [INWPath.CopyDNSServerEndpoints]
//   - [INWPath.CopyDNSServersStrings]
//   - [INWPath.CopyDataFromNetworkAgentWithDomainType]
//   - [INWPath.CopyFlowDivertToken]
//   - [INWPath.CreateProtocolBufferObject]
//   - [INWPath.DelegateInterface]
//   - [INWPath.DerivedParameters]
//   - [INWPath.DescriptionWithIndentShowFullContent]
//   - [INWPath.DnsSearchDomains]
//   - [INWPath.DnsServers]
//   - [INWPath.DnsServersAsStrings]
//   - [INWPath.DnsServiceID]
//   - [INWPath.EffectiveLocalEndpoint]
//   - [INWPath.EffectiveRemoteEndpoint]
//   - [INWPath.Endpoint]
//   - [INWPath.FallbackEligible]
//   - [INWPath.FallbackInterface]
//   - [INWPath.FallbackInterfaceIndex]
//   - [INWPath.FallbackIsOpportunistic]
//   - [INWPath.FallbackIsPreferred]
//   - [INWPath.FallbackIsWeak]
//   - [INWPath.FilterControlUnit]
//   - [INWPath.FlowDivertAggregateUnit]
//   - [INWPath.FlowDivertControlUnit]
//   - [INWPath.Flows]
//   - [INWPath.Gateways]
//   - [INWPath.GenericNetworkAgentsWithDomainType]
//   - [INWPath.GroupMembers]
//   - [INWPath.HasAdvertiseDescriptor]
//   - [INWPath.HasApplicationLevelFirewall]
//   - [INWPath.HasBrowseDescriptor]
//   - [INWPath.HasCustomPFRules]
//   - [INWPath.HasKernelExtensionFilter]
//   - [INWPath.HasParentalControls]
//   - [INWPath.HasProxySettings]
//   - [INWPath.HasUnsatisfiedFallbackAgent]
//   - [INWPath.InactiveNetworkAgentUUIDsOnlyVoluntary]
//   - [INWPath.Interface]
//   - [INWPath.InternalPath]
//   - [INWPath.IsEqualToPath]
//   - [INWPath.IsLinkQualityAbort]
//   - [INWPath.IsListenerInterfaceSpecific]
//   - [INWPath.IsUltraConstrained]
//   - [INWPath.MaximumDatagramSize]
//   - [INWPath.Mtu]
//   - [INWPath.NetworkAgentsOfType]
//   - [INWPath.OverrideDNSSearchDomains]
//   - [INWPath.OverrideDNSServers]
//   - [INWPath.OverrideDNSServersAsStrings]
//   - [INWPath.Parameters]
//   - [INWPath.PolicyID]
//   - [INWPath.PrivateDescription]
//   - [INWPath.ProxySettings]
//   - [INWPath.Reason]
//   - [INWPath.ReasonDescription]
//   - [INWPath.ScopedInterface]
//   - [INWPath.SecondsSinceInterfaceChange]
//   - [INWPath.ShouldProbeConnectivity]
//   - [INWPath.Status]
//   - [INWPath.StatusAsString]
//   - [INWPath.SupportsDNS]
//   - [INWPath.SupportsIPv4]
//   - [INWPath.SupportsIPv6]
//   - [INWPath.UnsatisfiedVoluntaryAgentMatchesAddressTriggerImmediately]
//   - [INWPath.UsesCompanion]
//   - [INWPath.UsesInterfaceType]
//   - [INWPath.UsesNetworkAgent]
//   - [INWPath.UsesNetworkAgentType]
//   - [INWPath.InitWithPath]
//   - [INWPath.IsConstrained]
//   - [INWPath.IsDirect]
//   - [INWPath.IsEligibleForCrazyIvan46]
//   - [INWPath.IsExpensive]
//   - [INWPath.IsFiltered]
//   - [INWPath.IsFlowDivert]
//   - [INWPath.IsListener]
//   - [INWPath.IsLocal]
//   - [INWPath.IsPerAppVPN]
//   - [INWPath.IsRoaming]
//   - [INWPath.IsViable]
type INWPath interface {
	objectivec.IObject

	// Topic: Methods

	AdvertiseDescriptor() INWAdvertiseDescriptor
	BrowseDescriptor() INWBrowseDescriptor
	CPath() objectivec.Object
	ClientID() foundation.NSUUID
	ConnectedInterface() INWInterface
	CopyDNSSearchDomains(domains bool) objectivec.IObject
	CopyDNSServerEndpoints(endpoints bool) objectivec.IObject
	CopyDNSServersStrings(strings objectivec.IObject) objectivec.IObject
	CopyDataFromNetworkAgentWithDomainType(domain objectivec.IObject, type_ objectivec.IObject) objectivec.IObject
	CopyFlowDivertToken() objectivec.IObject
	CreateProtocolBufferObject() objectivec.IObject
	DelegateInterface() objectivec.IObject
	DerivedParameters() INWParameters
	DescriptionWithIndentShowFullContent(indent int32, content bool) objectivec.IObject
	DnsSearchDomains() foundation.INSArray
	DnsServers() foundation.INSArray
	DnsServersAsStrings() foundation.INSArray
	DnsServiceID() int32
	EffectiveLocalEndpoint() INWEndpoint
	EffectiveRemoteEndpoint() INWEndpoint
	Endpoint() INWEndpoint
	FallbackEligible() bool
	FallbackInterface() INWInterface
	FallbackInterfaceIndex() uint32
	FallbackIsOpportunistic() bool
	FallbackIsPreferred() bool
	FallbackIsWeak() bool
	FilterControlUnit() uint32
	FlowDivertAggregateUnit() uint32
	FlowDivertControlUnit() uint32
	Flows() foundation.INSArray
	Gateways() foundation.INSArray
	GenericNetworkAgentsWithDomainType(domain objectivec.IObject, type_ objectivec.IObject) objectivec.IObject
	GroupMembers() foundation.INSArray
	HasAdvertiseDescriptor() bool
	HasApplicationLevelFirewall() bool
	HasBrowseDescriptor() bool
	HasCustomPFRules() bool
	HasKernelExtensionFilter() bool
	HasParentalControls() bool
	HasProxySettings() bool
	HasUnsatisfiedFallbackAgent() bool
	InactiveNetworkAgentUUIDsOnlyVoluntary(voluntary bool) objectivec.IObject
	Interface() INWInterface
	InternalPath() objectivec.Object
	IsEqualToPath(path objectivec.IObject) bool
	IsLinkQualityAbort() bool
	IsListenerInterfaceSpecific() bool
	IsUltraConstrained() bool
	MaximumDatagramSize() int64
	Mtu() int64
	NetworkAgentsOfType(type_ objc.Class) objectivec.IObject
	OverrideDNSSearchDomains() foundation.INSArray
	OverrideDNSServers() foundation.INSArray
	OverrideDNSServersAsStrings() foundation.INSArray
	Parameters() INWParameters
	PolicyID() uint32
	PrivateDescription() string
	ProxySettings() foundation.INSArray
	Reason() int64
	ReasonDescription() string
	ScopedInterface() INWInterface
	SecondsSinceInterfaceChange() uint64
	ShouldProbeConnectivity() bool
	Status() int64
	StatusAsString() string
	SupportsDNS() bool
	SupportsIPv4() bool
	SupportsIPv6() bool
	UnsatisfiedVoluntaryAgentMatchesAddressTriggerImmediately(address objectivec.IObject) (bool, bool)
	UsesCompanion() bool
	UsesInterfaceType(type_ int64) bool
	UsesNetworkAgent(agent objectivec.IObject) bool
	UsesNetworkAgentType(type_ objc.Class) bool
	InitWithPath(path objectivec.IObject) NWPath
	IsConstrained() bool
	IsDirect() bool
	IsEligibleForCrazyIvan46() bool
	IsExpensive() bool
	IsFiltered() bool
	IsFlowDivert() bool
	IsListener() bool
	IsLocal() bool
	IsPerAppVPN() bool
	IsRoaming() bool
	IsViable() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (n NWPath) Init() NWPath {
	rv := objc.SendIfResponds[NWPath](n.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (n NWPath) Autorelease() NWPath {
	rv := objc.SendIfResponds[NWPath](n.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewNWPath creates a new NWPath instance.
func NewNWPath() NWPath {
	class := getNWPathClass()
	rv := objc.SendIfResponds[NWPath](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWPathWithPath(path objectivec.IObject) NWPath {
	instance := getNWPathClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWPath{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPath:"), path)
	return NWPathFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) CopyDNSSearchDomains(domains bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyDNSSearchDomains:"), domains)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) CopyDNSServerEndpoints(endpoints bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyDNSServerEndpoints:"), endpoints)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) CopyDNSServersStrings(strings objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyDNSServersStrings:"), strings)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) CopyDataFromNetworkAgentWithDomainType(domain objectivec.IObject, type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyDataFromNetworkAgentWithDomain:type:"), domain, type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) CopyFlowDivertToken() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyFlowDivertToken"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) CreateProtocolBufferObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("createProtocolBufferObject"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) DelegateInterface() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("delegateInterface"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) DescriptionWithIndentShowFullContent(indent int32, content bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("descriptionWithIndent:showFullContent:"), indent, content)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) GenericNetworkAgentsWithDomainType(domain objectivec.IObject, type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("genericNetworkAgentsWithDomain:type:"), domain, type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) HasUnsatisfiedFallbackAgent() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasUnsatisfiedFallbackAgent"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) InactiveNetworkAgentUUIDsOnlyVoluntary(voluntary bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("inactiveNetworkAgentUUIDsOnlyVoluntary:"), voluntary)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsEqualToPath(path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isEqualToPath:"), path)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsLinkQualityAbort() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isLinkQualityAbort"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsListenerInterfaceSpecific() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isListenerInterfaceSpecific"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsUltraConstrained() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isUltraConstrained"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) NetworkAgentsOfType(type_ objc.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("networkAgentsOfType:"), type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) ShouldProbeConnectivity() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("shouldProbeConnectivity"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) UnsatisfiedVoluntaryAgentMatchesAddressTriggerImmediately(address objectivec.IObject) (bool, bool) {
	var immediately bool
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("unsatisfiedVoluntaryAgentMatchesAddress:triggerImmediately:"), address, unsafe.Pointer(&immediately))
	return immediately, rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) UsesCompanion() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("usesCompanion"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) UsesInterfaceType(type_ int64) bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("usesInterfaceType:"), type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) UsesNetworkAgent(agent objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("usesNetworkAgent:"), agent)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) UsesNetworkAgentType(type_ objc.Class) bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("usesNetworkAgentType:"), type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) InitWithPath(path objectivec.IObject) NWPath {
	rv := objc.SendIfResponds[NWPath](n.ID, objc.Sel("initWithPath:"), path)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWPathClass NWPathClass) AllClientIDs() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWPathClass.class), objc.Sel("allClientIDs"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWPathClass NWPathClass) CreateStringFromStatus(status int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWPathClass.class), objc.Sel("createStringFromStatus:"), status)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWPathClass NWPathClass) PathForClientID(id objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWPathClass.class), objc.Sel("pathForClientID:"), id)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWPathClass NWPathClass) PathForClientIDParametersTLVPathResultTLV(id objectivec.IObject, tlv objectivec.IObject, tlv2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWPathClass.class), objc.Sel("pathForClientID:parametersTLV:pathResultTLV:"), id, tlv, tlv2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWPathClass NWPathClass) PathWithProtocolBufferData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWPathClass.class), objc.Sel("pathWithProtocolBufferData:"), data)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) AdvertiseDescriptor() INWAdvertiseDescriptor {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("advertiseDescriptor"))
	return NWAdvertiseDescriptorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) BrowseDescriptor() INWBrowseDescriptor {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("browseDescriptor"))
	return NWBrowseDescriptorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) CPath() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("cPath"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) ClientID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("clientID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) ConnectedInterface() INWInterface {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("connectedInterface"))
	return NWInterfaceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsConstrained() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isConstrained"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) DerivedParameters() INWParameters {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("derivedParameters"))
	return NWParametersFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsDirect() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isDirect"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) DnsSearchDomains() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("dnsSearchDomains"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) DnsServers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("dnsServers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) DnsServersAsStrings() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("dnsServersAsStrings"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) DnsServiceID() int32 {
	rv := objc.SendIfResponds[int32](n.ID, objc.Sel("dnsServiceID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) EffectiveLocalEndpoint() INWEndpoint {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("effectiveLocalEndpoint"))
	return NWEndpointFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) EffectiveRemoteEndpoint() INWEndpoint {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("effectiveRemoteEndpoint"))
	return NWEndpointFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsEligibleForCrazyIvan46() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isEligibleForCrazyIvan46"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) Endpoint() INWEndpoint {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("endpoint"))
	return NWEndpointFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsExpensive() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isExpensive"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) FallbackEligible() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("fallbackEligible"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) FallbackInterface() INWInterface {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("fallbackInterface"))
	return NWInterfaceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) FallbackInterfaceIndex() uint32 {
	rv := objc.SendIfResponds[uint32](n.ID, objc.Sel("fallbackInterfaceIndex"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) FallbackIsOpportunistic() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("fallbackIsOpportunistic"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) FallbackIsPreferred() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("fallbackIsPreferred"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) FallbackIsWeak() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("fallbackIsWeak"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) FilterControlUnit() uint32 {
	rv := objc.SendIfResponds[uint32](n.ID, objc.Sel("filterControlUnit"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsFiltered() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isFiltered"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsFlowDivert() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isFlowDivert"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) FlowDivertAggregateUnit() uint32 {
	rv := objc.SendIfResponds[uint32](n.ID, objc.Sel("flowDivertAggregateUnit"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) FlowDivertControlUnit() uint32 {
	rv := objc.SendIfResponds[uint32](n.ID, objc.Sel("flowDivertControlUnit"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) Flows() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("flows"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) Gateways() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("gateways"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) GroupMembers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("groupMembers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) HasAdvertiseDescriptor() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasAdvertiseDescriptor"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) HasApplicationLevelFirewall() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasApplicationLevelFirewall"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) HasBrowseDescriptor() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasBrowseDescriptor"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) HasCustomPFRules() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasCustomPFRules"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) HasKernelExtensionFilter() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasKernelExtensionFilter"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) HasParentalControls() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasParentalControls"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) HasProxySettings() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasProxySettings"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) Interface() INWInterface {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("interface"))
	return NWInterfaceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) InternalPath() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("internalPath"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsListener() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isListener"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsLocal() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isLocal"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) MaximumDatagramSize() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("maximumDatagramSize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) Mtu() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("mtu"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) OverrideDNSSearchDomains() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("overrideDNSSearchDomains"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) OverrideDNSServers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("overrideDNSServers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) OverrideDNSServersAsStrings() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("overrideDNSServersAsStrings"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) Parameters() INWParameters {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("parameters"))
	return NWParametersFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsPerAppVPN() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isPerAppVPN"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) PolicyID() uint32 {
	rv := objc.SendIfResponds[uint32](n.ID, objc.Sel("policyID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) PrivateDescription() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("privateDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) ProxySettings() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("proxySettings"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) Reason() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("reason"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) ReasonDescription() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("reasonDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsRoaming() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isRoaming"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) ScopedInterface() INWInterface {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("scopedInterface"))
	return NWInterfaceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) SecondsSinceInterfaceChange() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("secondsSinceInterfaceChange"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) Status() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("status"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) StatusAsString() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("statusAsString"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) SupportsDNS() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("supportsDNS"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) SupportsIPv4() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("supportsIPv4"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) SupportsIPv6() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("supportsIPv6"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWPath) IsViable() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isViable"))
	return rv
}
