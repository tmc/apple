// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PTTraceConfig] class.
var (
	_PTTraceConfigClass     PTTraceConfigClass
	_PTTraceConfigClassOnce sync.Once
)

func getPTTraceConfigClass() PTTraceConfigClass {
	_PTTraceConfigClassOnce.Do(func() {
		_PTTraceConfigClass = PTTraceConfigClass{class: objc.GetClass("PTTraceConfig")}
	})
	return _PTTraceConfigClass
}

// GetPTTraceConfigClass returns the class object for PTTraceConfig.
func GetPTTraceConfigClass() PTTraceConfigClass {
	return getPTTraceConfigClass()
}

type PTTraceConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PTTraceConfigClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PTTraceConfigClass) Alloc() PTTraceConfig {
	rv := objc.SendIfResponds[PTTraceConfig](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PTTraceConfig._getRemoteObjectProxy]
//   - [PTTraceConfig._initConnection]
//   - [PTTraceConfig._invalidateSession]
//   - [PTTraceConfig.CallstackSamplingRateMS]
//   - [PTTraceConfig.SetCallstackSamplingRateMS]
//   - [PTTraceConfig.CompressWhenFinished]
//   - [PTTraceConfig.SetCompressWhenFinished]
//   - [PTTraceConfig.Connection]
//   - [PTTraceConfig.SetConnection]
//   - [PTTraceConfig.EnableSwiftUITracing]
//   - [PTTraceConfig.SetEnableSwiftUITracing]
//   - [PTTraceConfig.EncodeWithCoder]
//   - [PTTraceConfig.IncludeKernelStacks]
//   - [PTTraceConfig.SetIncludeKernelStacks]
//   - [PTTraceConfig.IncludeOSLogs]
//   - [PTTraceConfig.SetIncludeOSLogs]
//   - [PTTraceConfig.IncludeOSSignposts]
//   - [PTTraceConfig.SetIncludeOSSignposts]
//   - [PTTraceConfig.KernelBufferDrainQoS]
//   - [PTTraceConfig.SetKernelBufferDrainQoS]
//   - [PTTraceConfig.KernelBufferDrainRateMS]
//   - [PTTraceConfig.SetKernelBufferDrainRateMS]
//   - [PTTraceConfig.KernelBufferSizeMB]
//   - [PTTraceConfig.SetKernelBufferSizeMB]
//   - [PTTraceConfig.OverrideIncludeOSLogs]
//   - [PTTraceConfig.SetOverrideIncludeOSLogs]
//   - [PTTraceConfig.OverrideIncludeOSSignposts]
//   - [PTTraceConfig.SetOverrideIncludeOSSignposts]
//   - [PTTraceConfig.OverrideSymbolicate]
//   - [PTTraceConfig.SetOverrideSymbolicate]
//   - [PTTraceConfig.OwnerName]
//   - [PTTraceConfig.SetOwnerName]
//   - [PTTraceConfig.OwnerPID]
//   - [PTTraceConfig.SetOwnerPID]
//   - [PTTraceConfig.PlanNameOrPath]
//   - [PTTraceConfig.SetPlanNameOrPath]
//   - [PTTraceConfig.SkipNotification]
//   - [PTTraceConfig.SetSkipNotification]
//   - [PTTraceConfig.Source]
//   - [PTTraceConfig.SetSource]
//   - [PTTraceConfig.StoreConfig]
//   - [PTTraceConfig.Symbolicate]
//   - [PTTraceConfig.SetSymbolicate]
//   - [PTTraceConfig.TraceDirectoryURL]
//   - [PTTraceConfig.SetTraceDirectoryURL]
//   - [PTTraceConfig.TraceDurationSecs]
//   - [PTTraceConfig.SetTraceDurationSecs]
//   - [PTTraceConfig.TraceGroups]
//   - [PTTraceConfig.SetTraceGroups]
//   - [PTTraceConfig.TraceName]
//   - [PTTraceConfig.SetTraceName]
//   - [PTTraceConfig.TraceRecordArgs]
//   - [PTTraceConfig.SetTraceRecordArgs]
//   - [PTTraceConfig.TraceRecordEndNotificationName]
//   - [PTTraceConfig.SetTraceRecordEndNotificationName]
//   - [PTTraceConfig.TraceTimeoutS]
//   - [PTTraceConfig.SetTraceTimeoutS]
//   - [PTTraceConfig.TraceType]
//   - [PTTraceConfig.SetTraceType]
//   - [PTTraceConfig.TracingActiveTransaction]
//   - [PTTraceConfig.SetTracingActiveTransaction]
//   - [PTTraceConfig.UseTraceRecord]
//   - [PTTraceConfig.SetUseTraceRecord]
//   - [PTTraceConfig.ValidateConfig]
//   - [PTTraceConfig.InitWithCoder]
type PTTraceConfig struct {
	objectivec.Object
}

// PTTraceConfigFromID constructs a [PTTraceConfig] from an objc.ID.
func PTTraceConfigFromID(id objc.ID) PTTraceConfig {
	return PTTraceConfig{objectivec.Object{ID: id}}
}

// Ensure PTTraceConfig implements IPTTraceConfig.
var _ IPTTraceConfig = PTTraceConfig{}

// An interface definition for the [PTTraceConfig] class.
//
// # Methods
//
//   - [IPTTraceConfig._getRemoteObjectProxy]
//   - [IPTTraceConfig._initConnection]
//   - [IPTTraceConfig._invalidateSession]
//   - [IPTTraceConfig.CallstackSamplingRateMS]
//   - [IPTTraceConfig.SetCallstackSamplingRateMS]
//   - [IPTTraceConfig.CompressWhenFinished]
//   - [IPTTraceConfig.SetCompressWhenFinished]
//   - [IPTTraceConfig.Connection]
//   - [IPTTraceConfig.SetConnection]
//   - [IPTTraceConfig.EnableSwiftUITracing]
//   - [IPTTraceConfig.SetEnableSwiftUITracing]
//   - [IPTTraceConfig.EncodeWithCoder]
//   - [IPTTraceConfig.IncludeKernelStacks]
//   - [IPTTraceConfig.SetIncludeKernelStacks]
//   - [IPTTraceConfig.IncludeOSLogs]
//   - [IPTTraceConfig.SetIncludeOSLogs]
//   - [IPTTraceConfig.IncludeOSSignposts]
//   - [IPTTraceConfig.SetIncludeOSSignposts]
//   - [IPTTraceConfig.KernelBufferDrainQoS]
//   - [IPTTraceConfig.SetKernelBufferDrainQoS]
//   - [IPTTraceConfig.KernelBufferDrainRateMS]
//   - [IPTTraceConfig.SetKernelBufferDrainRateMS]
//   - [IPTTraceConfig.KernelBufferSizeMB]
//   - [IPTTraceConfig.SetKernelBufferSizeMB]
//   - [IPTTraceConfig.OverrideIncludeOSLogs]
//   - [IPTTraceConfig.SetOverrideIncludeOSLogs]
//   - [IPTTraceConfig.OverrideIncludeOSSignposts]
//   - [IPTTraceConfig.SetOverrideIncludeOSSignposts]
//   - [IPTTraceConfig.OverrideSymbolicate]
//   - [IPTTraceConfig.SetOverrideSymbolicate]
//   - [IPTTraceConfig.OwnerName]
//   - [IPTTraceConfig.SetOwnerName]
//   - [IPTTraceConfig.OwnerPID]
//   - [IPTTraceConfig.SetOwnerPID]
//   - [IPTTraceConfig.PlanNameOrPath]
//   - [IPTTraceConfig.SetPlanNameOrPath]
//   - [IPTTraceConfig.SkipNotification]
//   - [IPTTraceConfig.SetSkipNotification]
//   - [IPTTraceConfig.Source]
//   - [IPTTraceConfig.SetSource]
//   - [IPTTraceConfig.StoreConfig]
//   - [IPTTraceConfig.Symbolicate]
//   - [IPTTraceConfig.SetSymbolicate]
//   - [IPTTraceConfig.TraceDirectoryURL]
//   - [IPTTraceConfig.SetTraceDirectoryURL]
//   - [IPTTraceConfig.TraceDurationSecs]
//   - [IPTTraceConfig.SetTraceDurationSecs]
//   - [IPTTraceConfig.TraceGroups]
//   - [IPTTraceConfig.SetTraceGroups]
//   - [IPTTraceConfig.TraceName]
//   - [IPTTraceConfig.SetTraceName]
//   - [IPTTraceConfig.TraceRecordArgs]
//   - [IPTTraceConfig.SetTraceRecordArgs]
//   - [IPTTraceConfig.TraceRecordEndNotificationName]
//   - [IPTTraceConfig.SetTraceRecordEndNotificationName]
//   - [IPTTraceConfig.TraceTimeoutS]
//   - [IPTTraceConfig.SetTraceTimeoutS]
//   - [IPTTraceConfig.TraceType]
//   - [IPTTraceConfig.SetTraceType]
//   - [IPTTraceConfig.TracingActiveTransaction]
//   - [IPTTraceConfig.SetTracingActiveTransaction]
//   - [IPTTraceConfig.UseTraceRecord]
//   - [IPTTraceConfig.SetUseTraceRecord]
//   - [IPTTraceConfig.ValidateConfig]
//   - [IPTTraceConfig.InitWithCoder]
type IPTTraceConfig interface {
	objectivec.IObject

	// Topic: Methods

	_getRemoteObjectProxy() objectivec.IObject
	_initConnection()
	_invalidateSession()
	CallstackSamplingRateMS() uint64
	SetCallstackSamplingRateMS(value uint64)
	CompressWhenFinished() bool
	SetCompressWhenFinished(value bool)
	Connection() foundation.NSXPCConnection
	SetConnection(value foundation.NSXPCConnection)
	EnableSwiftUITracing() bool
	SetEnableSwiftUITracing(value bool)
	EncodeWithCoder(coder foundation.INSCoder)
	IncludeKernelStacks() bool
	SetIncludeKernelStacks(value bool)
	IncludeOSLogs() bool
	SetIncludeOSLogs(value bool)
	IncludeOSSignposts() bool
	SetIncludeOSSignposts(value bool)
	KernelBufferDrainQoS() uint32
	SetKernelBufferDrainQoS(value uint32)
	KernelBufferDrainRateMS() uint64
	SetKernelBufferDrainRateMS(value uint64)
	KernelBufferSizeMB() uint64
	SetKernelBufferSizeMB(value uint64)
	OverrideIncludeOSLogs() bool
	SetOverrideIncludeOSLogs(value bool)
	OverrideIncludeOSSignposts() bool
	SetOverrideIncludeOSSignposts(value bool)
	OverrideSymbolicate() bool
	SetOverrideSymbolicate(value bool)
	OwnerName() string
	SetOwnerName(value string)
	OwnerPID() int32
	SetOwnerPID(value int32)
	PlanNameOrPath() string
	SetPlanNameOrPath(value string)
	SkipNotification() bool
	SetSkipNotification(value bool)
	Source() uint64
	SetSource(value uint64)
	StoreConfig() bool
	Symbolicate() bool
	SetSymbolicate(value bool)
	TraceDirectoryURL() foundation.NSURL
	SetTraceDirectoryURL(value foundation.NSURL)
	TraceDurationSecs() uint64
	SetTraceDurationSecs(value uint64)
	TraceGroups() foundation.INSArray
	SetTraceGroups(value foundation.INSArray)
	TraceName() string
	SetTraceName(value string)
	TraceRecordArgs() foundation.INSArray
	SetTraceRecordArgs(value foundation.INSArray)
	TraceRecordEndNotificationName() string
	SetTraceRecordEndNotificationName(value string)
	TraceTimeoutS() uint64
	SetTraceTimeoutS(value uint64)
	TraceType() uint64
	SetTraceType(value uint64)
	TracingActiveTransaction() objectivec.Object
	SetTracingActiveTransaction(value objectivec.Object)
	UseTraceRecord() bool
	SetUseTraceRecord(value bool)
	ValidateConfig() bool
	InitWithCoder(coder foundation.INSCoder) PTTraceConfig
}

// Init initializes the instance.
func (p PTTraceConfig) Init() PTTraceConfig {
	rv := objc.SendIfResponds[PTTraceConfig](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PTTraceConfig) Autorelease() PTTraceConfig {
	rv := objc.SendIfResponds[PTTraceConfig](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPTTraceConfig creates a new PTTraceConfig instance.
func NewPTTraceConfig() PTTraceConfig {
	class := getPTTraceConfigClass()
	rv := objc.SendIfResponds[PTTraceConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPTTraceConfigWithCoder(coder objectivec.IObject) PTTraceConfig {
	instance := getPTTraceConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PTTraceConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PTTraceConfigFromID(rv)
}

func (p PTTraceConfig) _getRemoteObjectProxy() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_getRemoteObjectProxy"))
	return objectivec.Object{ID: rv}
}

// GetRemoteObjectProxy is an exported wrapper for the private method _getRemoteObjectProxy.
func (p PTTraceConfig) GetRemoteObjectProxy() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_getRemoteObjectProxy")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getRemoteObjectProxy"}
		return nil, err
	}
	return p._getRemoteObjectProxy(), nil
}

// CanGetRemoteObjectProxy reports whether the receiver responds to the private selector _getRemoteObjectProxy.
func (p PTTraceConfig) CanGetRemoteObjectProxy() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_getRemoteObjectProxy"))
}
func (p PTTraceConfig) _initConnection() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_initConnection"))
}

// InitConnection is an exported wrapper for the private method _initConnection.
func (p PTTraceConfig) InitConnection() error {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_initConnection")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initConnection"}
		return err
	}
	p._initConnection()
	return nil
}

// CanInitConnection reports whether the receiver responds to the private selector _initConnection.
func (p PTTraceConfig) CanInitConnection() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_initConnection"))
}
func (p PTTraceConfig) _invalidateSession() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_invalidateSession"))
}

// InvalidateSession is an exported wrapper for the private method _invalidateSession.
func (p PTTraceConfig) InvalidateSession() error {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_invalidateSession")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_invalidateSession"}
		return err
	}
	p._invalidateSession()
	return nil
}

// CanInvalidateSession reports whether the receiver responds to the private selector _invalidateSession.
func (p PTTraceConfig) CanInvalidateSession() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_invalidateSession"))
}
func (p PTTraceConfig) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (p PTTraceConfig) StoreConfig() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("storeConfig"))
	return rv
}
func (p PTTraceConfig) ValidateConfig() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("validateConfig"))
	return rv
}
func (p PTTraceConfig) InitWithCoder(coder foundation.INSCoder) PTTraceConfig {
	rv := objc.SendIfResponds[PTTraceConfig](p.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_PTTraceConfigClass PTTraceConfigClass) _defaultTraceRecordConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceConfigClass.class), objc.Sel("_defaultTraceRecordConfig"))
	return objectivec.Object{ID: rv}
}

// DefaultTraceRecordConfig is an exported wrapper for the private method _defaultTraceRecordConfig.
func (_PTTraceConfigClass PTTraceConfigClass) DefaultTraceRecordConfig() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_PTTraceConfigClass.class), objc.Sel("_defaultTraceRecordConfig")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_defaultTraceRecordConfig"}
		return nil, err
	}
	return _PTTraceConfigClass._defaultTraceRecordConfig(), nil
}

// CanDefaultTraceRecordConfig reports whether the receiver responds to the private selector _defaultTraceRecordConfig.
func (_PTTraceConfigClass PTTraceConfigClass) CanDefaultTraceRecordConfig() bool {
	return objc.RespondsToSelector(objc.ID(_PTTraceConfigClass.class), objc.Sel("_defaultTraceRecordConfig"))
}
func (_PTTraceConfigClass PTTraceConfigClass) AvailableTracePlanNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceConfigClass.class), objc.Sel("availableTracePlanNames"))
	return objectivec.Object{ID: rv}
}
func (_PTTraceConfigClass PTTraceConfigClass) ConfigWithDictionary(dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceConfigClass.class), objc.Sel("configWithDictionary:"), dictionary)
	return objectivec.Object{ID: rv}
}
func (_PTTraceConfigClass PTTraceConfigClass) ConfigWithTemplate(template uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceConfigClass.class), objc.Sel("configWithTemplate:"), template)
	return objectivec.Object{ID: rv}
}
func (_PTTraceConfigClass PTTraceConfigClass) ConfigWithTracePlanName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceConfigClass.class), objc.Sel("configWithTracePlanName:"), name)
	return objectivec.Object{ID: rv}
}
func (_PTTraceConfigClass PTTraceConfigClass) ConfigWithTracePlanURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceConfigClass.class), objc.Sel("configWithTracePlanURL:"), url)
	return objectivec.Object{ID: rv}
}
func (_PTTraceConfigClass PTTraceConfigClass) DisplayNameForTracePlanName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceConfigClass.class), objc.Sel("displayNameForTracePlanName:"), name)
	return objectivec.Object{ID: rv}
}
func (_PTTraceConfigClass PTTraceConfigClass) GetCurrentConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceConfigClass.class), objc.Sel("getCurrentConfig"))
	return objectivec.Object{ID: rv}
}
func (_PTTraceConfigClass PTTraceConfigClass) GlobalSettingsAreLocked() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PTTraceConfigClass.class), objc.Sel("globalSettingsAreLocked"))
	return rv
}
func (_PTTraceConfigClass PTTraceConfigClass) IsControlCenterModuleAvailable() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PTTraceConfigClass.class), objc.Sel("isControlCenterModuleAvailable"))
	return rv
}
func (_PTTraceConfigClass PTTraceConfigClass) IsInRecordingWorkflow() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PTTraceConfigClass.class), objc.Sel("isInRecordingWorkflow"))
	return rv
}
func (_PTTraceConfigClass PTTraceConfigClass) ResetConfig() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PTTraceConfigClass.class), objc.Sel("resetConfig"))
	return rv
}
func (_PTTraceConfigClass PTTraceConfigClass) SetControlCenterModuleAvailable(available bool) {
	objc.SendIfResponds[struct{}](objc.ID(_PTTraceConfigClass.class), objc.Sel("setControlCenterModuleAvailable:"), available)
}
func (_PTTraceConfigClass PTTraceConfigClass) SetUserSelectedTracePlanName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PTTraceConfigClass.class), objc.Sel("setUserSelectedTracePlanName:"), name)
}
func (_PTTraceConfigClass PTTraceConfigClass) SetUserSpecifiedCustomTracePlanArguments(arguments objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PTTraceConfigClass.class), objc.Sel("setUserSpecifiedCustomTracePlanArguments:"), arguments)
}
func (_PTTraceConfigClass PTTraceConfigClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PTTraceConfigClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_PTTraceConfigClass PTTraceConfigClass) UserSelectedTracePlanName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceConfigClass.class), objc.Sel("userSelectedTracePlanName"))
	return objectivec.Object{ID: rv}
}
func (_PTTraceConfigClass PTTraceConfigClass) UserSpecifiedCustomTracePlanArguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceConfigClass.class), objc.Sel("userSpecifiedCustomTracePlanArguments"))
	return objectivec.Object{ID: rv}
}

func (p PTTraceConfig) CallstackSamplingRateMS() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("callstackSamplingRateMS"))
	return rv
}
func (p PTTraceConfig) SetCallstackSamplingRateMS(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCallstackSamplingRateMS:"), value)
}
func (p PTTraceConfig) CompressWhenFinished() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("compressWhenFinished"))
	return rv
}
func (p PTTraceConfig) SetCompressWhenFinished(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCompressWhenFinished:"), value)
}
func (p PTTraceConfig) Connection() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connection"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (p PTTraceConfig) SetConnection(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnection:"), value)
}
func (p PTTraceConfig) EnableSwiftUITracing() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("enableSwiftUITracing"))
	return rv
}
func (p PTTraceConfig) SetEnableSwiftUITracing(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEnableSwiftUITracing:"), value)
}
func (p PTTraceConfig) IncludeKernelStacks() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("includeKernelStacks"))
	return rv
}
func (p PTTraceConfig) SetIncludeKernelStacks(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIncludeKernelStacks:"), value)
}
func (p PTTraceConfig) IncludeOSLogs() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("includeOSLogs"))
	return rv
}
func (p PTTraceConfig) SetIncludeOSLogs(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIncludeOSLogs:"), value)
}
func (p PTTraceConfig) IncludeOSSignposts() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("includeOSSignposts"))
	return rv
}
func (p PTTraceConfig) SetIncludeOSSignposts(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIncludeOSSignposts:"), value)
}
func (p PTTraceConfig) KernelBufferDrainQoS() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("kernelBufferDrainQoS"))
	return rv
}
func (p PTTraceConfig) SetKernelBufferDrainQoS(value uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKernelBufferDrainQoS:"), value)
}
func (p PTTraceConfig) KernelBufferDrainRateMS() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("kernelBufferDrainRateMS"))
	return rv
}
func (p PTTraceConfig) SetKernelBufferDrainRateMS(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKernelBufferDrainRateMS:"), value)
}
func (p PTTraceConfig) KernelBufferSizeMB() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("kernelBufferSizeMB"))
	return rv
}
func (p PTTraceConfig) SetKernelBufferSizeMB(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKernelBufferSizeMB:"), value)
}
func (p PTTraceConfig) OverrideIncludeOSLogs() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("overrideIncludeOSLogs"))
	return rv
}
func (p PTTraceConfig) SetOverrideIncludeOSLogs(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOverrideIncludeOSLogs:"), value)
}
func (p PTTraceConfig) OverrideIncludeOSSignposts() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("overrideIncludeOSSignposts"))
	return rv
}
func (p PTTraceConfig) SetOverrideIncludeOSSignposts(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOverrideIncludeOSSignposts:"), value)
}
func (p PTTraceConfig) OverrideSymbolicate() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("overrideSymbolicate"))
	return rv
}
func (p PTTraceConfig) SetOverrideSymbolicate(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOverrideSymbolicate:"), value)
}
func (p PTTraceConfig) OwnerName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("ownerName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PTTraceConfig) SetOwnerName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOwnerName:"), objc.String(value))
}
func (p PTTraceConfig) OwnerPID() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("ownerPID"))
	return rv
}
func (p PTTraceConfig) SetOwnerPID(value int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOwnerPID:"), value)
}
func (p PTTraceConfig) PlanNameOrPath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("planNameOrPath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PTTraceConfig) SetPlanNameOrPath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPlanNameOrPath:"), objc.String(value))
}
func (p PTTraceConfig) SkipNotification() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("skipNotification"))
	return rv
}
func (p PTTraceConfig) SetSkipNotification(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSkipNotification:"), value)
}
func (p PTTraceConfig) Source() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("source"))
	return rv
}
func (p PTTraceConfig) SetSource(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSource:"), value)
}
func (p PTTraceConfig) Symbolicate() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("symbolicate"))
	return rv
}
func (p PTTraceConfig) SetSymbolicate(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSymbolicate:"), value)
}
func (p PTTraceConfig) TraceDirectoryURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("traceDirectoryURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (p PTTraceConfig) SetTraceDirectoryURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTraceDirectoryURL:"), value)
}
func (p PTTraceConfig) TraceDurationSecs() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("traceDurationSecs"))
	return rv
}
func (p PTTraceConfig) SetTraceDurationSecs(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTraceDurationSecs:"), value)
}
func (p PTTraceConfig) TraceGroups() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("traceGroups"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PTTraceConfig) SetTraceGroups(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTraceGroups:"), value)
}
func (p PTTraceConfig) TraceName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("traceName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PTTraceConfig) SetTraceName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTraceName:"), objc.String(value))
}
func (p PTTraceConfig) TraceRecordArgs() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("traceRecordArgs"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PTTraceConfig) SetTraceRecordArgs(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTraceRecordArgs:"), value)
}
func (p PTTraceConfig) TraceRecordEndNotificationName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("traceRecordEndNotificationName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PTTraceConfig) SetTraceRecordEndNotificationName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTraceRecordEndNotificationName:"), objc.String(value))
}
func (p PTTraceConfig) TraceTimeoutS() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("traceTimeoutS"))
	return rv
}
func (p PTTraceConfig) SetTraceTimeoutS(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTraceTimeoutS:"), value)
}
func (p PTTraceConfig) TraceType() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("traceType"))
	return rv
}
func (p PTTraceConfig) SetTraceType(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTraceType:"), value)
}
func (p PTTraceConfig) TracingActiveTransaction() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tracingActiveTransaction"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PTTraceConfig) SetTracingActiveTransaction(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTracingActiveTransaction:"), value)
}
func (p PTTraceConfig) UseTraceRecord() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("useTraceRecord"))
	return rv
}
func (p PTTraceConfig) SetUseTraceRecord(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setUseTraceRecord:"), value)
}
