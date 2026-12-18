// Code generated from Apple documentation for Network. DO NOT EDIT.

package network

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NWParameters] class.
var (
	_NWParametersClass     NWParametersClass
	_NWParametersClassOnce sync.Once
)

func getNWParametersClass() NWParametersClass {
	_NWParametersClassOnce.Do(func() {
		_NWParametersClass = NWParametersClass{class: objc.GetClass("NWParameters")}
	})
	return _NWParametersClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetNWParametersClass returns the class object for NWParameters.
func GetNWParametersClass() NWParametersClass {
	return getNWParametersClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type NWParametersClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (nc NWParametersClass) Class() objc.Class {
	return nc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (nc NWParametersClass) Alloc() NWParameters {
	rv := objc.SendIfResponds[NWParameters](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [NWParameters.SSLCipherSuites]
//   - [NWParameters.SetSSLCipherSuites]
//   - [NWParameters.SSLCipherSuitesInternal]
//   - [NWParameters.SetSSLCipherSuitesInternal]
//   - [NWParameters.TLSSessionID]
//   - [NWParameters.SetTLSSessionID]
//   - [NWParameters.Account]
//   - [NWParameters.SetAccount]
//   - [NWParameters.AllowDuplicateStateUpdates]
//   - [NWParameters.SetAllowDuplicateStateUpdates]
//   - [NWParameters.AllowJoiningConnectedFd]
//   - [NWParameters.SetAllowJoiningConnectedFd]
//   - [NWParameters.AllowSocketAccess]
//   - [NWParameters.SetAllowSocketAccess]
//   - [NWParameters.AllowUnusableAddresses]
//   - [NWParameters.SetAllowUnusableAddresses]
//   - [NWParameters.AttachProtocolListener]
//   - [NWParameters.SetAttachProtocolListener]
//   - [NWParameters.AvoidNetworkAgentWithDomainType]
//   - [NWParameters.AvoidNetworkAgentWithUUID]
//   - [NWParameters.CopyCParameters]
//   - [NWParameters.CopyEffectiveAuditToken]
//   - [NWParameters.CopyRequiredAgentsDescription]
//   - [NWParameters.CreateProtocolBufferObject]
//   - [NWParameters.DataMode]
//   - [NWParameters.SetDataMode]
//   - [NWParameters.DescriptionWithIndentShowFullContent]
//   - [NWParameters.DisableNagleAlgorithm]
//   - [NWParameters.SetDisableNagleAlgorithm]
//   - [NWParameters.EffectiveBundleID]
//   - [NWParameters.SetEffectiveBundleID]
//   - [NWParameters.EffectiveProcessUUID]
//   - [NWParameters.SetEffectiveProcessUUID]
//   - [NWParameters.EnableTFO]
//   - [NWParameters.SetEnableTFO]
//   - [NWParameters.EnableTFONoCookie]
//   - [NWParameters.SetEnableTFONoCookie]
//   - [NWParameters.EnableTLS]
//   - [NWParameters.SetEnableTLS]
//   - [NWParameters.EncodeWithCoder]
//   - [NWParameters.FastOpenForceEnable]
//   - [NWParameters.SetFastOpenForceEnable]
//   - [NWParameters.HasDelegatedPIDForOriginatingPID]
//   - [NWParameters.HasDelegatedProcessUUID]
//   - [NWParameters.HasNonEmptyProxyConfiguration]
//   - [NWParameters.HasPreferredNetworkAgents]
//   - [NWParameters.HasProhibitedNetworkAgents]
//   - [NWParameters.HasRequiredNetworkAgents]
//   - [NWParameters.HttpsProxyIsOpaque]
//   - [NWParameters.SetHttpsProxyIsOpaque]
//   - [NWParameters.HttpsProxyOverTLS]
//   - [NWParameters.SetHttpsProxyOverTLS]
//   - [NWParameters.IgnoreResolverStats]
//   - [NWParameters.SetIgnoreResolverStats]
//   - [NWParameters.Indefinite]
//   - [NWParameters.SetIndefinite]
//   - [NWParameters.InternalParameters]
//   - [NWParameters.SetInternalParameters]
//   - [NWParameters.IpProtocol]
//   - [NWParameters.KeepAlive]
//   - [NWParameters.SetKeepAlive]
//   - [NWParameters.KeepAliveIdleTime]
//   - [NWParameters.SetKeepAliveIdleTime]
//   - [NWParameters.KeepAliveInterval]
//   - [NWParameters.SetKeepAliveInterval]
//   - [NWParameters.KeepAliveOffload]
//   - [NWParameters.SetKeepAliveOffload]
//   - [NWParameters.LocalAddress]
//   - [NWParameters.SetLocalAddress]
//   - [NWParameters.MaximumSSLProtocolVersion]
//   - [NWParameters.SetMaximumSSLProtocolVersion]
//   - [NWParameters.MaximumSSLProtocolVersionInternal]
//   - [NWParameters.SetMaximumSSLProtocolVersionInternal]
//   - [NWParameters.Metadata]
//   - [NWParameters.SetMetadata]
//   - [NWParameters.MinimumSSLProtocolVersion]
//   - [NWParameters.SetMinimumSSLProtocolVersion]
//   - [NWParameters.MinimumSSLProtocolVersionInternal]
//   - [NWParameters.SetMinimumSSLProtocolVersionInternal]
//   - [NWParameters.Multipath]
//   - [NWParameters.SetMultipath]
//   - [NWParameters.MultipathForceEnable]
//   - [NWParameters.SetMultipathForceEnable]
//   - [NWParameters.MultipathService]
//   - [NWParameters.SetMultipathService]
//   - [NWParameters.NoProxy]
//   - [NWParameters.SetNoProxy]
//   - [NWParameters.ParentID]
//   - [NWParameters.SetParentID]
//   - [NWParameters.ParentIDs]
//   - [NWParameters.Pid]
//   - [NWParameters.SetPid]
//   - [NWParameters.PreferNetworkAgentWithDomainType]
//   - [NWParameters.PreferNetworkAgentWithUUID]
//   - [NWParameters.PreferNoProxy]
//   - [NWParameters.SetPreferNoProxy]
//   - [NWParameters.PrivateDescription]
//   - [NWParameters.ProcessUUID]
//   - [NWParameters.SetProcessUUID]
//   - [NWParameters.ProhibitCellular]
//   - [NWParameters.ProhibitConstrainedPaths]
//   - [NWParameters.SetProhibitConstrainedPaths]
//   - [NWParameters.ProhibitExpensivePaths]
//   - [NWParameters.SetProhibitExpensivePaths]
//   - [NWParameters.ProhibitFallback]
//   - [NWParameters.SetProhibitFallback]
//   - [NWParameters.ProhibitInterface]
//   - [NWParameters.ProhibitInterfaceSubtype]
//   - [NWParameters.ProhibitInterfaceType]
//   - [NWParameters.ProhibitJoiningProtocols]
//   - [NWParameters.SetProhibitJoiningProtocols]
//   - [NWParameters.ProhibitNetworkAgentWithUUID]
//   - [NWParameters.ProhibitNetworkAgentsWithDomainType]
//   - [NWParameters.ProhibitRoaming]
//   - [NWParameters.SetProhibitRoaming]
//   - [NWParameters.ProtocolTransforms]
//   - [NWParameters.SetProtocolTransforms]
//   - [NWParameters.ProxyConfiguration]
//   - [NWParameters.SetProxyConfiguration]
//   - [NWParameters.ReduceBuffering]
//   - [NWParameters.SetReduceBuffering]
//   - [NWParameters.RequireNetworkAgentWithDomainType]
//   - [NWParameters.RequireNetworkAgentWithUUID]
//   - [NWParameters.RequiredAddressFamily]
//   - [NWParameters.SetRequiredAddressFamily]
//   - [NWParameters.RequiredCompanionProxyInterfaceType]
//   - [NWParameters.SetRequiredCompanionProxyInterfaceType]
//   - [NWParameters.RequiredInterface]
//   - [NWParameters.SetRequiredInterface]
//   - [NWParameters.RequiredInterfaceSubtype]
//   - [NWParameters.SetRequiredInterfaceSubtype]
//   - [NWParameters.RequiredInterfaceType]
//   - [NWParameters.SetRequiredInterfaceType]
//   - [NWParameters.ResolvePTR]
//   - [NWParameters.SetResolvePTR]
//   - [NWParameters.ReuseLocalAddress]
//   - [NWParameters.SetReuseLocalAddress]
//   - [NWParameters.SanitizedURL]
//   - [NWParameters.SetInitialDataPayload]
//   - [NWParameters.SetSourceApplicationWithBundleID]
//   - [NWParameters.TlsVersionWithSSLProtocol]
//   - [NWParameters.TrafficClass]
//   - [NWParameters.SetTrafficClass]
//   - [NWParameters.TransportProtocol]
//   - [NWParameters.TrustInvalidCertificates]
//   - [NWParameters.SetTrustInvalidCertificates]
//   - [NWParameters.Uid]
//   - [NWParameters.SetUid]
//   - [NWParameters.Url]
//   - [NWParameters.SetUrl]
//   - [NWParameters.UseAWDL]
//   - [NWParameters.SetUseAWDL]
//   - [NWParameters.UseLongOutstandingQueries]
//   - [NWParameters.SetUseLongOutstandingQueries]
//   - [NWParameters.UseP2P]
//   - [NWParameters.SetUseP2P]
//   - [NWParameters.InitWithCoder]
//   - [NWParameters.InitWithParameters]
//   - [NWParameters.IsDiscretionary]
//   - [NWParameters.SetDiscretionary]
//   - [NWParameters.IsDryRun]
//   - [NWParameters.IsValid]
type NWParameters struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NWParametersFromID constructs a [NWParameters] from an objc.ID.
func NWParametersFromID(id objc.ID) NWParameters {
	return NWParameters{objectivec.Object{ID: id}}
}

// Ensure NWParameters implements INWParameters.
var _ INWParameters = NWParameters{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [NWParameters] class.
//
// # Methods
//
//   - [INWParameters.SSLCipherSuites]
//   - [INWParameters.SetSSLCipherSuites]
//   - [INWParameters.SSLCipherSuitesInternal]
//   - [INWParameters.SetSSLCipherSuitesInternal]
//   - [INWParameters.TLSSessionID]
//   - [INWParameters.SetTLSSessionID]
//   - [INWParameters.Account]
//   - [INWParameters.SetAccount]
//   - [INWParameters.AllowDuplicateStateUpdates]
//   - [INWParameters.SetAllowDuplicateStateUpdates]
//   - [INWParameters.AllowJoiningConnectedFd]
//   - [INWParameters.SetAllowJoiningConnectedFd]
//   - [INWParameters.AllowSocketAccess]
//   - [INWParameters.SetAllowSocketAccess]
//   - [INWParameters.AllowUnusableAddresses]
//   - [INWParameters.SetAllowUnusableAddresses]
//   - [INWParameters.AttachProtocolListener]
//   - [INWParameters.SetAttachProtocolListener]
//   - [INWParameters.AvoidNetworkAgentWithDomainType]
//   - [INWParameters.AvoidNetworkAgentWithUUID]
//   - [INWParameters.CopyCParameters]
//   - [INWParameters.CopyEffectiveAuditToken]
//   - [INWParameters.CopyRequiredAgentsDescription]
//   - [INWParameters.CreateProtocolBufferObject]
//   - [INWParameters.DataMode]
//   - [INWParameters.SetDataMode]
//   - [INWParameters.DescriptionWithIndentShowFullContent]
//   - [INWParameters.DisableNagleAlgorithm]
//   - [INWParameters.SetDisableNagleAlgorithm]
//   - [INWParameters.EffectiveBundleID]
//   - [INWParameters.SetEffectiveBundleID]
//   - [INWParameters.EffectiveProcessUUID]
//   - [INWParameters.SetEffectiveProcessUUID]
//   - [INWParameters.EnableTFO]
//   - [INWParameters.SetEnableTFO]
//   - [INWParameters.EnableTFONoCookie]
//   - [INWParameters.SetEnableTFONoCookie]
//   - [INWParameters.EnableTLS]
//   - [INWParameters.SetEnableTLS]
//   - [INWParameters.EncodeWithCoder]
//   - [INWParameters.FastOpenForceEnable]
//   - [INWParameters.SetFastOpenForceEnable]
//   - [INWParameters.HasDelegatedPIDForOriginatingPID]
//   - [INWParameters.HasDelegatedProcessUUID]
//   - [INWParameters.HasNonEmptyProxyConfiguration]
//   - [INWParameters.HasPreferredNetworkAgents]
//   - [INWParameters.HasProhibitedNetworkAgents]
//   - [INWParameters.HasRequiredNetworkAgents]
//   - [INWParameters.HttpsProxyIsOpaque]
//   - [INWParameters.SetHttpsProxyIsOpaque]
//   - [INWParameters.HttpsProxyOverTLS]
//   - [INWParameters.SetHttpsProxyOverTLS]
//   - [INWParameters.IgnoreResolverStats]
//   - [INWParameters.SetIgnoreResolverStats]
//   - [INWParameters.Indefinite]
//   - [INWParameters.SetIndefinite]
//   - [INWParameters.InternalParameters]
//   - [INWParameters.SetInternalParameters]
//   - [INWParameters.IpProtocol]
//   - [INWParameters.KeepAlive]
//   - [INWParameters.SetKeepAlive]
//   - [INWParameters.KeepAliveIdleTime]
//   - [INWParameters.SetKeepAliveIdleTime]
//   - [INWParameters.KeepAliveInterval]
//   - [INWParameters.SetKeepAliveInterval]
//   - [INWParameters.KeepAliveOffload]
//   - [INWParameters.SetKeepAliveOffload]
//   - [INWParameters.LocalAddress]
//   - [INWParameters.SetLocalAddress]
//   - [INWParameters.MaximumSSLProtocolVersion]
//   - [INWParameters.SetMaximumSSLProtocolVersion]
//   - [INWParameters.MaximumSSLProtocolVersionInternal]
//   - [INWParameters.SetMaximumSSLProtocolVersionInternal]
//   - [INWParameters.Metadata]
//   - [INWParameters.SetMetadata]
//   - [INWParameters.MinimumSSLProtocolVersion]
//   - [INWParameters.SetMinimumSSLProtocolVersion]
//   - [INWParameters.MinimumSSLProtocolVersionInternal]
//   - [INWParameters.SetMinimumSSLProtocolVersionInternal]
//   - [INWParameters.Multipath]
//   - [INWParameters.SetMultipath]
//   - [INWParameters.MultipathForceEnable]
//   - [INWParameters.SetMultipathForceEnable]
//   - [INWParameters.MultipathService]
//   - [INWParameters.SetMultipathService]
//   - [INWParameters.NoProxy]
//   - [INWParameters.SetNoProxy]
//   - [INWParameters.ParentID]
//   - [INWParameters.SetParentID]
//   - [INWParameters.ParentIDs]
//   - [INWParameters.Pid]
//   - [INWParameters.SetPid]
//   - [INWParameters.PreferNetworkAgentWithDomainType]
//   - [INWParameters.PreferNetworkAgentWithUUID]
//   - [INWParameters.PreferNoProxy]
//   - [INWParameters.SetPreferNoProxy]
//   - [INWParameters.PrivateDescription]
//   - [INWParameters.ProcessUUID]
//   - [INWParameters.SetProcessUUID]
//   - [INWParameters.ProhibitCellular]
//   - [INWParameters.ProhibitConstrainedPaths]
//   - [INWParameters.SetProhibitConstrainedPaths]
//   - [INWParameters.ProhibitExpensivePaths]
//   - [INWParameters.SetProhibitExpensivePaths]
//   - [INWParameters.ProhibitFallback]
//   - [INWParameters.SetProhibitFallback]
//   - [INWParameters.ProhibitInterface]
//   - [INWParameters.ProhibitInterfaceSubtype]
//   - [INWParameters.ProhibitInterfaceType]
//   - [INWParameters.ProhibitJoiningProtocols]
//   - [INWParameters.SetProhibitJoiningProtocols]
//   - [INWParameters.ProhibitNetworkAgentWithUUID]
//   - [INWParameters.ProhibitNetworkAgentsWithDomainType]
//   - [INWParameters.ProhibitRoaming]
//   - [INWParameters.SetProhibitRoaming]
//   - [INWParameters.ProtocolTransforms]
//   - [INWParameters.SetProtocolTransforms]
//   - [INWParameters.ProxyConfiguration]
//   - [INWParameters.SetProxyConfiguration]
//   - [INWParameters.ReduceBuffering]
//   - [INWParameters.SetReduceBuffering]
//   - [INWParameters.RequireNetworkAgentWithDomainType]
//   - [INWParameters.RequireNetworkAgentWithUUID]
//   - [INWParameters.RequiredAddressFamily]
//   - [INWParameters.SetRequiredAddressFamily]
//   - [INWParameters.RequiredCompanionProxyInterfaceType]
//   - [INWParameters.SetRequiredCompanionProxyInterfaceType]
//   - [INWParameters.RequiredInterface]
//   - [INWParameters.SetRequiredInterface]
//   - [INWParameters.RequiredInterfaceSubtype]
//   - [INWParameters.SetRequiredInterfaceSubtype]
//   - [INWParameters.RequiredInterfaceType]
//   - [INWParameters.SetRequiredInterfaceType]
//   - [INWParameters.ResolvePTR]
//   - [INWParameters.SetResolvePTR]
//   - [INWParameters.ReuseLocalAddress]
//   - [INWParameters.SetReuseLocalAddress]
//   - [INWParameters.SanitizedURL]
//   - [INWParameters.SetInitialDataPayload]
//   - [INWParameters.SetSourceApplicationWithBundleID]
//   - [INWParameters.TlsVersionWithSSLProtocol]
//   - [INWParameters.TrafficClass]
//   - [INWParameters.SetTrafficClass]
//   - [INWParameters.TransportProtocol]
//   - [INWParameters.TrustInvalidCertificates]
//   - [INWParameters.SetTrustInvalidCertificates]
//   - [INWParameters.Uid]
//   - [INWParameters.SetUid]
//   - [INWParameters.Url]
//   - [INWParameters.SetUrl]
//   - [INWParameters.UseAWDL]
//   - [INWParameters.SetUseAWDL]
//   - [INWParameters.UseLongOutstandingQueries]
//   - [INWParameters.SetUseLongOutstandingQueries]
//   - [INWParameters.UseP2P]
//   - [INWParameters.SetUseP2P]
//   - [INWParameters.InitWithCoder]
//   - [INWParameters.InitWithParameters]
//   - [INWParameters.IsDiscretionary]
//   - [INWParameters.SetDiscretionary]
//   - [INWParameters.IsDryRun]
//   - [INWParameters.IsValid]
type INWParameters interface {
	objectivec.IObject

	// Topic: Methods

	SSLCipherSuites() foundation.INSSet
	SetSSLCipherSuites(value foundation.INSSet)
	SSLCipherSuitesInternal() foundation.INSSet
	SetSSLCipherSuitesInternal(value foundation.INSSet)
	TLSSessionID() foundation.NSData
	SetTLSSessionID(value foundation.NSData)
	Account() string
	SetAccount(value string)
	AllowDuplicateStateUpdates() bool
	SetAllowDuplicateStateUpdates(value bool)
	AllowJoiningConnectedFd() bool
	SetAllowJoiningConnectedFd(value bool)
	AllowSocketAccess() bool
	SetAllowSocketAccess(value bool)
	AllowUnusableAddresses() bool
	SetAllowUnusableAddresses(value bool)
	AttachProtocolListener() bool
	SetAttachProtocolListener(value bool)
	AvoidNetworkAgentWithDomainType(domain objectivec.IObject, type_ objectivec.IObject)
	AvoidNetworkAgentWithUUID(uuid objectivec.IObject)
	CopyCParameters() objectivec.IObject
	CopyEffectiveAuditToken(token unsafe.Pointer) bool
	CopyRequiredAgentsDescription() objectivec.IObject
	CreateProtocolBufferObject() objectivec.IObject
	DataMode() uint64
	SetDataMode(value uint64)
	DescriptionWithIndentShowFullContent(indent int32, content bool) objectivec.IObject
	DisableNagleAlgorithm() bool
	SetDisableNagleAlgorithm(value bool)
	EffectiveBundleID() string
	SetEffectiveBundleID(value string)
	EffectiveProcessUUID() foundation.NSUUID
	SetEffectiveProcessUUID(value foundation.NSUUID)
	EnableTFO() bool
	SetEnableTFO(value bool)
	EnableTFONoCookie() bool
	SetEnableTFONoCookie(value bool)
	EnableTLS() bool
	SetEnableTLS(value bool)
	EncodeWithCoder(coder foundation.INSCoder)
	FastOpenForceEnable() bool
	SetFastOpenForceEnable(value bool)
	HasDelegatedPIDForOriginatingPID(pid int32) bool
	HasDelegatedProcessUUID() bool
	HasNonEmptyProxyConfiguration() bool
	HasPreferredNetworkAgents() bool
	HasProhibitedNetworkAgents() bool
	HasRequiredNetworkAgents() bool
	HttpsProxyIsOpaque() bool
	SetHttpsProxyIsOpaque(value bool)
	HttpsProxyOverTLS() bool
	SetHttpsProxyOverTLS(value bool)
	IgnoreResolverStats() bool
	SetIgnoreResolverStats(value bool)
	Indefinite() bool
	SetIndefinite(value bool)
	InternalParameters() objectivec.Object
	SetInternalParameters(value objectivec.Object)
	IpProtocol() byte
	KeepAlive() bool
	SetKeepAlive(value bool)
	KeepAliveIdleTime() uint64
	SetKeepAliveIdleTime(value uint64)
	KeepAliveInterval() uint64
	SetKeepAliveInterval(value uint64)
	KeepAliveOffload() bool
	SetKeepAliveOffload(value bool)
	LocalAddress() unsafe.Pointer
	SetLocalAddress(value unsafe.Pointer)
	MaximumSSLProtocolVersion() uint64
	SetMaximumSSLProtocolVersion(value uint64)
	MaximumSSLProtocolVersionInternal() uint64
	SetMaximumSSLProtocolVersionInternal(value uint64)
	Metadata() foundation.NSData
	SetMetadata(value foundation.NSData)
	MinimumSSLProtocolVersion() uint64
	SetMinimumSSLProtocolVersion(value uint64)
	MinimumSSLProtocolVersionInternal() uint64
	SetMinimumSSLProtocolVersionInternal(value uint64)
	Multipath() bool
	SetMultipath(value bool)
	MultipathForceEnable() bool
	SetMultipathForceEnable(value bool)
	MultipathService() int32
	SetMultipathService(value int32)
	NoProxy() bool
	SetNoProxy(value bool)
	ParentID() foundation.NSUUID
	SetParentID(value foundation.NSUUID)
	ParentIDs() foundation.INSArray
	Pid() int32
	SetPid(value int32)
	PreferNetworkAgentWithDomainType(domain objectivec.IObject, type_ objectivec.IObject)
	PreferNetworkAgentWithUUID(uuid objectivec.IObject)
	PreferNoProxy() bool
	SetPreferNoProxy(value bool)
	PrivateDescription() string
	ProcessUUID() foundation.NSUUID
	SetProcessUUID(value foundation.NSUUID)
	ProhibitCellular() bool
	ProhibitConstrainedPaths() bool
	SetProhibitConstrainedPaths(value bool)
	ProhibitExpensivePaths() bool
	SetProhibitExpensivePaths(value bool)
	ProhibitFallback() bool
	SetProhibitFallback(value bool)
	ProhibitInterface(interface_ objectivec.IObject)
	ProhibitInterfaceSubtype(subtype int64)
	ProhibitInterfaceType(type_ int64)
	ProhibitJoiningProtocols() bool
	SetProhibitJoiningProtocols(value bool)
	ProhibitNetworkAgentWithUUID(uuid objectivec.IObject)
	ProhibitNetworkAgentsWithDomainType(domain objectivec.IObject, type_ objectivec.IObject)
	ProhibitRoaming() bool
	SetProhibitRoaming(value bool)
	ProtocolTransforms() foundation.INSArray
	SetProtocolTransforms(value foundation.INSArray)
	ProxyConfiguration() foundation.INSDictionary
	SetProxyConfiguration(value foundation.INSDictionary)
	ReduceBuffering() bool
	SetReduceBuffering(value bool)
	RequireNetworkAgentWithDomainType(domain objectivec.IObject, type_ objectivec.IObject)
	RequireNetworkAgentWithUUID(uuid objectivec.IObject)
	RequiredAddressFamily() byte
	SetRequiredAddressFamily(value byte)
	RequiredCompanionProxyInterfaceType() int64
	SetRequiredCompanionProxyInterfaceType(value int64)
	RequiredInterface() INWInterface
	SetRequiredInterface(value INWInterface)
	RequiredInterfaceSubtype() int64
	SetRequiredInterfaceSubtype(value int64)
	RequiredInterfaceType() int64
	SetRequiredInterfaceType(value int64)
	ResolvePTR() bool
	SetResolvePTR(value bool)
	ReuseLocalAddress() bool
	SetReuseLocalAddress(value bool)
	SanitizedURL() foundation.NSURL
	SetInitialDataPayload(payload objectivec.IObject)
	SetSourceApplicationWithBundleID(id objectivec.IObject)
	TlsVersionWithSSLProtocol(sSLProtocol int32) uint16
	TrafficClass() uint64
	SetTrafficClass(value uint64)
	TransportProtocol() byte
	TrustInvalidCertificates() bool
	SetTrustInvalidCertificates(value bool)
	Uid() uint32
	SetUid(value uint32)
	Url() foundation.NSURL
	SetUrl(value foundation.NSURL)
	UseAWDL() bool
	SetUseAWDL(value bool)
	UseLongOutstandingQueries() bool
	SetUseLongOutstandingQueries(value bool)
	UseP2P() bool
	SetUseP2P(value bool)
	InitWithCoder(coder foundation.INSCoder) NWParameters
	InitWithParameters(parameters objectivec.IObject) NWParameters
	IsDiscretionary() bool
	SetDiscretionary(value bool)
	IsDryRun() bool
	IsValid() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (n NWParameters) Init() NWParameters {
	rv := objc.SendIfResponds[NWParameters](n.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (n NWParameters) Autorelease() NWParameters {
	rv := objc.SendIfResponds[NWParameters](n.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewNWParameters creates a new NWParameters instance.
func NewNWParameters() NWParameters {
	class := getNWParametersClass()
	rv := objc.SendIfResponds[NWParameters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWParametersWithCoder(coder objectivec.IObject) NWParameters {
	instance := getNWParametersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWParameters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NWParametersFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWParametersWithParameters(parameters objectivec.IObject) NWParameters {
	instance := getNWParametersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWParameters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return NWParametersFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) AvoidNetworkAgentWithDomainType(domain objectivec.IObject, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("avoidNetworkAgentWithDomain:type:"), domain, type_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) AvoidNetworkAgentWithUUID(uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("avoidNetworkAgentWithUUID:"), uuid)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) CopyCParameters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyCParameters"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) CopyEffectiveAuditToken(token unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("copyEffectiveAuditToken:"), token)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) CopyRequiredAgentsDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyRequiredAgentsDescription"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) CreateProtocolBufferObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("createProtocolBufferObject"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) DescriptionWithIndentShowFullContent(indent int32, content bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("descriptionWithIndent:showFullContent:"), indent, content)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("encodeWithCoder:"), coder)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) HasDelegatedPIDForOriginatingPID(pid int32) bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasDelegatedPIDForOriginatingPID:"), pid)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) HasDelegatedProcessUUID() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasDelegatedProcessUUID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) HasNonEmptyProxyConfiguration() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasNonEmptyProxyConfiguration"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) HasPreferredNetworkAgents() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasPreferredNetworkAgents"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) HasProhibitedNetworkAgents() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasProhibitedNetworkAgents"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) HasRequiredNetworkAgents() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasRequiredNetworkAgents"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) PreferNetworkAgentWithDomainType(domain objectivec.IObject, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("preferNetworkAgentWithDomain:type:"), domain, type_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) PreferNetworkAgentWithUUID(uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("preferNetworkAgentWithUUID:"), uuid)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitInterface(interface_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("prohibitInterface:"), interface_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitInterfaceSubtype(subtype int64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("prohibitInterfaceSubtype:"), subtype)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitInterfaceType(type_ int64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("prohibitInterfaceType:"), type_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitNetworkAgentWithUUID(uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("prohibitNetworkAgentWithUUID:"), uuid)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitNetworkAgentsWithDomainType(domain objectivec.IObject, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("prohibitNetworkAgentsWithDomain:type:"), domain, type_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) RequireNetworkAgentWithDomainType(domain objectivec.IObject, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("requireNetworkAgentWithDomain:type:"), domain, type_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) RequireNetworkAgentWithUUID(uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("requireNetworkAgentWithUUID:"), uuid)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetInitialDataPayload(payload objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInitialDataPayload:"), payload)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetSourceApplicationWithBundleID(id objectivec.IObject) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setSourceApplicationWithBundleID:"), id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) TlsVersionWithSSLProtocol(sSLProtocol int32) uint16 {
	rv := objc.SendIfResponds[uint16](n.ID, objc.Sel("tlsVersionWithSSLProtocol:"), sSLProtocol)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) InitWithCoder(coder foundation.INSCoder) NWParameters {
	rv := objc.SendIfResponds[NWParameters](n.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) InitWithParameters(parameters objectivec.IObject) NWParameters {
	rv := objc.SendIfResponds[NWParameters](n.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWParametersClass NWParametersClass) ParametersWithCParameters(cParameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWParametersClass.class), objc.Sel("parametersWithCParameters:"), cParameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWParametersClass NWParametersClass) ParametersWithProtocolBufferData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWParametersClass.class), objc.Sel("parametersWithProtocolBufferData:"), data)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWParametersClass NWParametersClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_NWParametersClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SSLCipherSuites() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("SSLCipherSuites"))
	return foundation.NSSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetSSLCipherSuites(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setSSLCipherSuites:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SSLCipherSuitesInternal() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("SSLCipherSuitesInternal"))
	return foundation.NSSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetSSLCipherSuitesInternal(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setSSLCipherSuitesInternal:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) TLSSessionID() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("TLSSessionID"))
	return foundation.NSDataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetTLSSessionID(value foundation.NSData) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setTLSSessionID:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) Account() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("account"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetAccount(value string) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setAccount:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) AllowDuplicateStateUpdates() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("allowDuplicateStateUpdates"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetAllowDuplicateStateUpdates(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setAllowDuplicateStateUpdates:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) AllowJoiningConnectedFd() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("allowJoiningConnectedFd"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetAllowJoiningConnectedFd(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setAllowJoiningConnectedFd:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) AllowSocketAccess() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("allowSocketAccess"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetAllowSocketAccess(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setAllowSocketAccess:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) AllowUnusableAddresses() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("allowUnusableAddresses"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetAllowUnusableAddresses(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setAllowUnusableAddresses:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) AttachProtocolListener() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("attachProtocolListener"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetAttachProtocolListener(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setAttachProtocolListener:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) DataMode() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("dataMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetDataMode(value uint64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setDataMode:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) DisableNagleAlgorithm() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("disableNagleAlgorithm"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetDisableNagleAlgorithm(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setDisableNagleAlgorithm:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) IsDiscretionary() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isDiscretionary"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetDiscretionary(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setDiscretionary:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) IsDryRun() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isDryRun"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) EffectiveBundleID() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("effectiveBundleID"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetEffectiveBundleID(value string) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setEffectiveBundleID:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) EffectiveProcessUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("effectiveProcessUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetEffectiveProcessUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setEffectiveProcessUUID:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) EnableTFO() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("enableTFO"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetEnableTFO(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setEnableTFO:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) EnableTFONoCookie() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("enableTFONoCookie"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetEnableTFONoCookie(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setEnableTFONoCookie:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) EnableTLS() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("enableTLS"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetEnableTLS(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setEnableTLS:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) FastOpenForceEnable() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("fastOpenForceEnable"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetFastOpenForceEnable(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setFastOpenForceEnable:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) HttpsProxyIsOpaque() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("httpsProxyIsOpaque"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetHttpsProxyIsOpaque(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setHttpsProxyIsOpaque:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) HttpsProxyOverTLS() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("httpsProxyOverTLS"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetHttpsProxyOverTLS(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setHttpsProxyOverTLS:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) IgnoreResolverStats() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("ignoreResolverStats"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetIgnoreResolverStats(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setIgnoreResolverStats:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) Indefinite() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("indefinite"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetIndefinite(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setIndefinite:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) InternalParameters() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("internalParameters"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetInternalParameters(value objectivec.Object) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInternalParameters:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) IpProtocol() byte {
	rv := objc.SendIfResponds[byte](n.ID, objc.Sel("ipProtocol"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) KeepAlive() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("keepAlive"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetKeepAlive(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setKeepAlive:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) KeepAliveIdleTime() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("keepAliveIdleTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetKeepAliveIdleTime(value uint64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setKeepAliveIdleTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) KeepAliveInterval() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("keepAliveInterval"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetKeepAliveInterval(value uint64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setKeepAliveInterval:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) KeepAliveOffload() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("keepAliveOffload"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetKeepAliveOffload(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setKeepAliveOffload:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) LocalAddress() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](n.ID, objc.Sel("localAddress"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetLocalAddress(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setLocalAddress:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) MaximumSSLProtocolVersion() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("maximumSSLProtocolVersion"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetMaximumSSLProtocolVersion(value uint64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setMaximumSSLProtocolVersion:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) MaximumSSLProtocolVersionInternal() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("maximumSSLProtocolVersionInternal"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetMaximumSSLProtocolVersionInternal(value uint64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setMaximumSSLProtocolVersionInternal:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) Metadata() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("metadata"))
	return foundation.NSDataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetMetadata(value foundation.NSData) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setMetadata:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) MinimumSSLProtocolVersion() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("minimumSSLProtocolVersion"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetMinimumSSLProtocolVersion(value uint64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setMinimumSSLProtocolVersion:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) MinimumSSLProtocolVersionInternal() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("minimumSSLProtocolVersionInternal"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetMinimumSSLProtocolVersionInternal(value uint64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setMinimumSSLProtocolVersionInternal:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) Multipath() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("multipath"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetMultipath(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setMultipath:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) MultipathForceEnable() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("multipathForceEnable"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetMultipathForceEnable(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setMultipathForceEnable:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) MultipathService() int32 {
	rv := objc.SendIfResponds[int32](n.ID, objc.Sel("multipathService"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetMultipathService(value int32) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setMultipathService:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) NoProxy() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("noProxy"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetNoProxy(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setNoProxy:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ParentID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("parentID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetParentID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setParentID:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ParentIDs() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("parentIDs"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) Pid() int32 {
	rv := objc.SendIfResponds[int32](n.ID, objc.Sel("pid"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetPid(value int32) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setPid:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) PreferNoProxy() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("preferNoProxy"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetPreferNoProxy(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setPreferNoProxy:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) PrivateDescription() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("privateDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProcessUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("processUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetProcessUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setProcessUUID:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitCellular() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("prohibitCellular"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitConstrainedPaths() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("prohibitConstrainedPaths"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetProhibitConstrainedPaths(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setProhibitConstrainedPaths:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitExpensivePaths() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("prohibitExpensivePaths"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetProhibitExpensivePaths(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setProhibitExpensivePaths:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitFallback() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("prohibitFallback"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetProhibitFallback(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setProhibitFallback:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitJoiningProtocols() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("prohibitJoiningProtocols"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetProhibitJoiningProtocols(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setProhibitJoiningProtocols:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProhibitRoaming() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("prohibitRoaming"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetProhibitRoaming(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setProhibitRoaming:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProtocolTransforms() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("protocolTransforms"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetProtocolTransforms(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setProtocolTransforms:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ProxyConfiguration() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("proxyConfiguration"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetProxyConfiguration(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setProxyConfiguration:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ReduceBuffering() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("reduceBuffering"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetReduceBuffering(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setReduceBuffering:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) RequiredAddressFamily() byte {
	rv := objc.SendIfResponds[byte](n.ID, objc.Sel("requiredAddressFamily"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetRequiredAddressFamily(value byte) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setRequiredAddressFamily:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) RequiredCompanionProxyInterfaceType() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("requiredCompanionProxyInterfaceType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetRequiredCompanionProxyInterfaceType(value int64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setRequiredCompanionProxyInterfaceType:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) RequiredInterface() INWInterface {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("requiredInterface"))
	return NWInterfaceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetRequiredInterface(value INWInterface) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setRequiredInterface:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) RequiredInterfaceSubtype() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("requiredInterfaceSubtype"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetRequiredInterfaceSubtype(value int64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setRequiredInterfaceSubtype:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) RequiredInterfaceType() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("requiredInterfaceType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetRequiredInterfaceType(value int64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setRequiredInterfaceType:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ResolvePTR() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("resolvePTR"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetResolvePTR(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setResolvePTR:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) ReuseLocalAddress() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("reuseLocalAddress"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetReuseLocalAddress(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setReuseLocalAddress:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SanitizedURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("sanitizedURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) TrafficClass() uint64 {
	rv := objc.SendIfResponds[uint64](n.ID, objc.Sel("trafficClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetTrafficClass(value uint64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setTrafficClass:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) TransportProtocol() byte {
	rv := objc.SendIfResponds[byte](n.ID, objc.Sel("transportProtocol"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) TrustInvalidCertificates() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("trustInvalidCertificates"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetTrustInvalidCertificates(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setTrustInvalidCertificates:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) Uid() uint32 {
	rv := objc.SendIfResponds[uint32](n.ID, objc.Sel("uid"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetUid(value uint32) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setUid:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) Url() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("url"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetUrl(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setUrl:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) UseAWDL() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("useAWDL"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetUseAWDL(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setUseAWDL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) UseLongOutstandingQueries() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("useLongOutstandingQueries"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetUseLongOutstandingQueries(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setUseLongOutstandingQueries:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) UseP2P() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("useP2P"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) SetUseP2P(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setUseP2P:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWParameters) IsValid() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isValid"))
	return rv
}
