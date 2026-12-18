// Code generated from Apple documentation for appleneuralengine. DO NOT EDIT.

package appleneuralengine

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ANEDaemonConnection] class.
var (
	_ANEDaemonConnectionClass     ANEDaemonConnectionClass
	_ANEDaemonConnectionClassOnce sync.Once
)

func getANEDaemonConnectionClass() ANEDaemonConnectionClass {
	_ANEDaemonConnectionClassOnce.Do(func() {
		_ANEDaemonConnectionClass = ANEDaemonConnectionClass{class: objc.GetClass("_ANEDaemonConnection")}
	})
	return _ANEDaemonConnectionClass
}

// GetANEDaemonConnectionClass returns the class object for _ANEDaemonConnection.
func GetANEDaemonConnectionClass() ANEDaemonConnectionClass {
	return getANEDaemonConnectionClass()
}

type ANEDaemonConnectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac ANEDaemonConnectionClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac ANEDaemonConnectionClass) Alloc() ANEDaemonConnection {
	rv := objc.SendIfResponds[ANEDaemonConnection](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ANEDaemonConnection.BeginRealTimeTaskWithReply]
//   - [ANEDaemonConnection.CompileModelSandboxExtensionOptionsQosWithReply]
//   - [ANEDaemonConnection.CompiledModelExistsForWithReply]
//   - [ANEDaemonConnection.CompiledModelExistsMatchingHashWithReply]
//   - [ANEDaemonConnection.DaemonConnection]
//   - [ANEDaemonConnection.EchoWithReply]
//   - [ANEDaemonConnection.EndRealTimeTaskWithReply]
//   - [ANEDaemonConnection.LoadModelSandboxExtensionOptionsQosWithReply]
//   - [ANEDaemonConnection.LoadModelNewInstanceOptionsModelInstParamsQosWithReply]
//   - [ANEDaemonConnection.PrepareChainingWithModelOptionsChainingReqQosWithReply]
//   - [ANEDaemonConnection.PurgeCompiledModelWithReply]
//   - [ANEDaemonConnection.PurgeCompiledModelMatchingHashWithReply]
//   - [ANEDaemonConnection.ReportTelemetryToPPSPlayload]
//   - [ANEDaemonConnection.Restricted]
//   - [ANEDaemonConnection.UnloadModelOptionsQosWithReply]
//   - [ANEDaemonConnection.CompiledModelExistsInCacheForLimitToCurrentProcessWithReply]
//   - [ANEDaemonConnection.UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReply]
//   - [ANEDaemonConnection.UpdatePurgeabilityLevelForModelTrackedByHashToWithReply]
//   - [ANEDaemonConnection.UpdateSourcePathForModelTrackedByHashToWithReply]
//   - [ANEDaemonConnection.InitWithMachServiceNameRestricted]
type ANEDaemonConnection struct {
	objectivec.Object
}

// ANEDaemonConnectionFromID constructs a [ANEDaemonConnection] from an objc.ID.
func ANEDaemonConnectionFromID(id objc.ID) ANEDaemonConnection {
	return ANEDaemonConnection{objectivec.Object{ID: id}}
}

// Ensure ANEDaemonConnection implements IANEDaemonConnection.
var _ IANEDaemonConnection = ANEDaemonConnection{}

// An interface definition for the [ANEDaemonConnection] class.
//
// # Methods
//
//   - [IANEDaemonConnection.BeginRealTimeTaskWithReply]
//   - [IANEDaemonConnection.CompileModelSandboxExtensionOptionsQosWithReply]
//   - [IANEDaemonConnection.CompiledModelExistsForWithReply]
//   - [IANEDaemonConnection.CompiledModelExistsMatchingHashWithReply]
//   - [IANEDaemonConnection.DaemonConnection]
//   - [IANEDaemonConnection.EchoWithReply]
//   - [IANEDaemonConnection.EndRealTimeTaskWithReply]
//   - [IANEDaemonConnection.LoadModelSandboxExtensionOptionsQosWithReply]
//   - [IANEDaemonConnection.LoadModelNewInstanceOptionsModelInstParamsQosWithReply]
//   - [IANEDaemonConnection.PrepareChainingWithModelOptionsChainingReqQosWithReply]
//   - [IANEDaemonConnection.PurgeCompiledModelWithReply]
//   - [IANEDaemonConnection.PurgeCompiledModelMatchingHashWithReply]
//   - [IANEDaemonConnection.ReportTelemetryToPPSPlayload]
//   - [IANEDaemonConnection.Restricted]
//   - [IANEDaemonConnection.UnloadModelOptionsQosWithReply]
//   - [IANEDaemonConnection.CompiledModelExistsInCacheForLimitToCurrentProcessWithReply]
//   - [IANEDaemonConnection.UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReply]
//   - [IANEDaemonConnection.UpdatePurgeabilityLevelForModelTrackedByHashToWithReply]
//   - [IANEDaemonConnection.UpdateSourcePathForModelTrackedByHashToWithReply]
//   - [IANEDaemonConnection.InitWithMachServiceNameRestricted]
type IANEDaemonConnection interface {
	objectivec.IObject

	// Topic: Methods

	BeginRealTimeTaskWithReply(reply VoidHandler)
	CompileModelSandboxExtensionOptionsQosWithReply(model objectivec.IObject, extension objectivec.IObject, options objectivec.IObject, qos uint32, reply VoidHandler)
	CompiledModelExistsForWithReply(for_ objectivec.IObject, reply VoidHandler)
	CompiledModelExistsMatchingHashWithReply(hash objectivec.IObject, reply VoidHandler)
	DaemonConnection() foundation.NSXPCConnection
	EchoWithReply(echo objectivec.IObject, reply VoidHandler)
	EndRealTimeTaskWithReply(reply VoidHandler)
	LoadModelSandboxExtensionOptionsQosWithReply(model objectivec.IObject, extension objectivec.IObject, options objectivec.IObject, qos uint32, reply VoidHandler)
	LoadModelNewInstanceOptionsModelInstParamsQosWithReply(instance objectivec.IObject, options objectivec.IObject, params objectivec.IObject, qos uint32, reply VoidHandler)
	PrepareChainingWithModelOptionsChainingReqQosWithReply(model objectivec.IObject, options objectivec.IObject, req objectivec.IObject, qos uint32, reply VoidHandler)
	PurgeCompiledModelWithReply(model objectivec.IObject, reply VoidHandler)
	PurgeCompiledModelMatchingHashWithReply(hash objectivec.IObject, reply VoidHandler)
	ReportTelemetryToPPSPlayload(pps objectivec.IObject, playload objectivec.IObject)
	Restricted() bool
	UnloadModelOptionsQosWithReply(model objectivec.IObject, options objectivec.IObject, qos uint32, reply VoidHandler)
	CompiledModelExistsInCacheForLimitToCurrentProcessWithReply(for_ objectivec.IObject, process bool, reply VoidHandler)
	UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReply(hash objectivec.IObject, group objectivec.IObject, reply VoidHandler)
	UpdatePurgeabilityLevelForModelTrackedByHashToWithReply(hash objectivec.IObject, to objectivec.IObject, reply VoidHandler)
	UpdateSourcePathForModelTrackedByHashToWithReply(hash objectivec.IObject, to objectivec.IObject, reply VoidHandler)
	InitWithMachServiceNameRestricted(name objectivec.IObject, restricted bool) ANEDaemonConnection
}

// Init initializes the instance.
func (a ANEDaemonConnection) Init() ANEDaemonConnection {
	rv := objc.SendIfResponds[ANEDaemonConnection](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a ANEDaemonConnection) Autorelease() ANEDaemonConnection {
	rv := objc.SendIfResponds[ANEDaemonConnection](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewANEDaemonConnection creates a new ANEDaemonConnection instance.
func NewANEDaemonConnection() ANEDaemonConnection {
	class := getANEDaemonConnectionClass()
	rv := objc.SendIfResponds[ANEDaemonConnection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewANEDaemonConnectionWithMachServiceNameRestricted(name objectivec.IObject, restricted bool) ANEDaemonConnection {
	instance := getANEDaemonConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMachServiceName:restricted:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ANEDaemonConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMachServiceName:restricted:"), name, restricted)
	return ANEDaemonConnectionFromID(rv)
}

func (a ANEDaemonConnection) BeginRealTimeTaskWithReply(reply VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(reply)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("beginRealTimeTaskWithReply:"), _block0)
}
func (a ANEDaemonConnection) CompileModelSandboxExtensionOptionsQosWithReply(model objectivec.IObject, extension objectivec.IObject, options objectivec.IObject, qos uint32, reply VoidHandler) {
	_block4, _cleanup4 := NewVoidBlock(reply)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("compileModel:sandboxExtension:options:qos:withReply:"), model, extension, options, qos, _block4)
}
func (a ANEDaemonConnection) CompiledModelExistsForWithReply(for_ objectivec.IObject, reply VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(reply)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("compiledModelExistsFor:withReply:"), for_, _block1)
}
func (a ANEDaemonConnection) CompiledModelExistsMatchingHashWithReply(hash objectivec.IObject, reply VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(reply)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("compiledModelExistsMatchingHash:withReply:"), hash, _block1)
}
func (a ANEDaemonConnection) EchoWithReply(echo objectivec.IObject, reply VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(reply)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("echo:withReply:"), echo, _block1)
}
func (a ANEDaemonConnection) EndRealTimeTaskWithReply(reply VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(reply)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("endRealTimeTaskWithReply:"), _block0)
}
func (a ANEDaemonConnection) LoadModelSandboxExtensionOptionsQosWithReply(model objectivec.IObject, extension objectivec.IObject, options objectivec.IObject, qos uint32, reply VoidHandler) {
	_block4, _cleanup4 := NewVoidBlock(reply)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("loadModel:sandboxExtension:options:qos:withReply:"), model, extension, options, qos, _block4)
}
func (a ANEDaemonConnection) LoadModelNewInstanceOptionsModelInstParamsQosWithReply(instance objectivec.IObject, options objectivec.IObject, params objectivec.IObject, qos uint32, reply VoidHandler) {
	_block4, _cleanup4 := NewVoidBlock(reply)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("loadModelNewInstance:options:modelInstParams:qos:withReply:"), instance, options, params, qos, _block4)
}
func (a ANEDaemonConnection) PrepareChainingWithModelOptionsChainingReqQosWithReply(model objectivec.IObject, options objectivec.IObject, req objectivec.IObject, qos uint32, reply VoidHandler) {
	_block4, _cleanup4 := NewVoidBlock(reply)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("prepareChainingWithModel:options:chainingReq:qos:withReply:"), model, options, req, qos, _block4)
}
func (a ANEDaemonConnection) PurgeCompiledModelWithReply(model objectivec.IObject, reply VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(reply)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("purgeCompiledModel:withReply:"), model, _block1)
}
func (a ANEDaemonConnection) PurgeCompiledModelMatchingHashWithReply(hash objectivec.IObject, reply VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(reply)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("purgeCompiledModelMatchingHash:withReply:"), hash, _block1)
}
func (a ANEDaemonConnection) ReportTelemetryToPPSPlayload(pps objectivec.IObject, playload objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("reportTelemetryToPPS:playload:"), pps, playload)
}
func (a ANEDaemonConnection) UnloadModelOptionsQosWithReply(model objectivec.IObject, options objectivec.IObject, qos uint32, reply VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(reply)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("unloadModel:options:qos:withReply:"), model, options, qos, _block3)
}
func (a ANEDaemonConnection) CompiledModelExistsInCacheForLimitToCurrentProcessWithReply(for_ objectivec.IObject, process bool, reply VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(reply)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("compiledModelExistsInCacheFor:limitToCurrentProcess:withReply:"), for_, process, _block2)
}
func (a ANEDaemonConnection) UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReply(hash objectivec.IObject, group objectivec.IObject, reply VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(reply)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("updateCachedModelLocationForModelTrackedByHash:toAppGroup:withReply:"), hash, group, _block2)
}
func (a ANEDaemonConnection) UpdatePurgeabilityLevelForModelTrackedByHashToWithReply(hash objectivec.IObject, to objectivec.IObject, reply VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(reply)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("updatePurgeabilityLevelForModelTrackedByHash:to:withReply:"), hash, to, _block2)
}
func (a ANEDaemonConnection) UpdateSourcePathForModelTrackedByHashToWithReply(hash objectivec.IObject, to objectivec.IObject, reply VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(reply)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("updateSourcePathForModelTrackedByHash:to:withReply:"), hash, to, _block2)
}
func (a ANEDaemonConnection) InitWithMachServiceNameRestricted(name objectivec.IObject, restricted bool) ANEDaemonConnection {
	rv := objc.SendIfResponds[ANEDaemonConnection](a.ID, objc.Sel("initWithMachServiceName:restricted:"), name, restricted)
	return rv
}

func (_ANEDaemonConnectionClass ANEDaemonConnectionClass) DaemonConnectionRestricted() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEDaemonConnectionClass.class), objc.Sel("daemonConnectionRestricted"))
	return objectivec.Object{ID: rv}
}
func (_ANEDaemonConnectionClass ANEDaemonConnectionClass) UserDaemonConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEDaemonConnectionClass.class), objc.Sel("userDaemonConnection"))
	return objectivec.Object{ID: rv}
}

func (a ANEDaemonConnection) DaemonConnection() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("daemonConnection"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (a ANEDaemonConnection) Restricted() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("restricted"))
	return rv
}

// BeginRealTimeTaskWithReplySync is a synchronous wrapper around [ANEDaemonConnection.BeginRealTimeTaskWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) BeginRealTimeTaskWithReplySync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	a.BeginRealTimeTaskWithReply(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// CompileModelSandboxExtensionOptionsQosWithReplySync is a synchronous wrapper around [ANEDaemonConnection.CompileModelSandboxExtensionOptionsQosWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) CompileModelSandboxExtensionOptionsQosWithReplySync(ctx context.Context, model objectivec.IObject, extension objectivec.IObject, options objectivec.IObject, qos uint32) error {
	done := objcresult.New(func(*struct{}) {})
	a.CompileModelSandboxExtensionOptionsQosWithReply(model, extension, options, qos, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// CompiledModelExistsForWithReplySync is a synchronous wrapper around [ANEDaemonConnection.CompiledModelExistsForWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) CompiledModelExistsForWithReplySync(ctx context.Context, for_ objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	a.CompiledModelExistsForWithReply(for_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// CompiledModelExistsMatchingHashWithReplySync is a synchronous wrapper around [ANEDaemonConnection.CompiledModelExistsMatchingHashWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) CompiledModelExistsMatchingHashWithReplySync(ctx context.Context, hash objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	a.CompiledModelExistsMatchingHashWithReply(hash, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EchoWithReplySync is a synchronous wrapper around [ANEDaemonConnection.EchoWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) EchoWithReplySync(ctx context.Context, echo objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	a.EchoWithReply(echo, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EndRealTimeTaskWithReplySync is a synchronous wrapper around [ANEDaemonConnection.EndRealTimeTaskWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) EndRealTimeTaskWithReplySync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	a.EndRealTimeTaskWithReply(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// LoadModelSandboxExtensionOptionsQosWithReplySync is a synchronous wrapper around [ANEDaemonConnection.LoadModelSandboxExtensionOptionsQosWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) LoadModelSandboxExtensionOptionsQosWithReplySync(ctx context.Context, model objectivec.IObject, extension objectivec.IObject, options objectivec.IObject, qos uint32) error {
	done := objcresult.New(func(*struct{}) {})
	a.LoadModelSandboxExtensionOptionsQosWithReply(model, extension, options, qos, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// LoadModelNewInstanceOptionsModelInstParamsQosWithReplySync is a synchronous wrapper around [ANEDaemonConnection.LoadModelNewInstanceOptionsModelInstParamsQosWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) LoadModelNewInstanceOptionsModelInstParamsQosWithReplySync(ctx context.Context, instance objectivec.IObject, options objectivec.IObject, params objectivec.IObject, qos uint32) error {
	done := objcresult.New(func(*struct{}) {})
	a.LoadModelNewInstanceOptionsModelInstParamsQosWithReply(instance, options, params, qos, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// PrepareChainingWithModelOptionsChainingReqQosWithReplySync is a synchronous wrapper around [ANEDaemonConnection.PrepareChainingWithModelOptionsChainingReqQosWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) PrepareChainingWithModelOptionsChainingReqQosWithReplySync(ctx context.Context, model objectivec.IObject, options objectivec.IObject, req objectivec.IObject, qos uint32) error {
	done := objcresult.New(func(*struct{}) {})
	a.PrepareChainingWithModelOptionsChainingReqQosWithReply(model, options, req, qos, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// PurgeCompiledModelWithReplySync is a synchronous wrapper around [ANEDaemonConnection.PurgeCompiledModelWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) PurgeCompiledModelWithReplySync(ctx context.Context, model objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	a.PurgeCompiledModelWithReply(model, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// PurgeCompiledModelMatchingHashWithReplySync is a synchronous wrapper around [ANEDaemonConnection.PurgeCompiledModelMatchingHashWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) PurgeCompiledModelMatchingHashWithReplySync(ctx context.Context, hash objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	a.PurgeCompiledModelMatchingHashWithReply(hash, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// UnloadModelOptionsQosWithReplySync is a synchronous wrapper around [ANEDaemonConnection.UnloadModelOptionsQosWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) UnloadModelOptionsQosWithReplySync(ctx context.Context, model objectivec.IObject, options objectivec.IObject, qos uint32) error {
	done := objcresult.New(func(*struct{}) {})
	a.UnloadModelOptionsQosWithReply(model, options, qos, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// CompiledModelExistsInCacheForLimitToCurrentProcessWithReplySync is a synchronous wrapper around [ANEDaemonConnection.CompiledModelExistsInCacheForLimitToCurrentProcessWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) CompiledModelExistsInCacheForLimitToCurrentProcessWithReplySync(ctx context.Context, for_ objectivec.IObject, process bool) error {
	done := objcresult.New(func(*struct{}) {})
	a.CompiledModelExistsInCacheForLimitToCurrentProcessWithReply(for_, process, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReplySync is a synchronous wrapper around [ANEDaemonConnection.UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReplySync(ctx context.Context, hash objectivec.IObject, group objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	a.UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReply(hash, group, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// UpdatePurgeabilityLevelForModelTrackedByHashToWithReplySync is a synchronous wrapper around [ANEDaemonConnection.UpdatePurgeabilityLevelForModelTrackedByHashToWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) UpdatePurgeabilityLevelForModelTrackedByHashToWithReplySync(ctx context.Context, hash objectivec.IObject, to objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	a.UpdatePurgeabilityLevelForModelTrackedByHashToWithReply(hash, to, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// UpdateSourcePathForModelTrackedByHashToWithReplySync is a synchronous wrapper around [ANEDaemonConnection.UpdateSourcePathForModelTrackedByHashToWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (a ANEDaemonConnection) UpdateSourcePathForModelTrackedByHashToWithReplySync(ctx context.Context, hash objectivec.IObject, to objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	a.UpdateSourcePathForModelTrackedByHashToWithReply(hash, to, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
