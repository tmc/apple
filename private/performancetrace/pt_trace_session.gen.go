// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PTTraceSession] class.
var (
	_PTTraceSessionClass     PTTraceSessionClass
	_PTTraceSessionClassOnce sync.Once
)

func getPTTraceSessionClass() PTTraceSessionClass {
	_PTTraceSessionClassOnce.Do(func() {
		_PTTraceSessionClass = PTTraceSessionClass{class: objc.GetClass("PTTraceSession")}
	})
	return _PTTraceSessionClass
}

// GetPTTraceSessionClass returns the class object for PTTraceSession.
func GetPTTraceSessionClass() PTTraceSessionClass {
	return getPTTraceSessionClass()
}

type PTTraceSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PTTraceSessionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PTTraceSessionClass) Alloc() PTTraceSession {
	rv := objc.SendIfResponds[PTTraceSession](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PTTraceSession._didPingService]
//   - [PTTraceSession._getRemoteObjectProxy]
//   - [PTTraceSession._initConnection]
//   - [PTTraceSession._invalidateSession]
//   - [PTTraceSession._ping]
//   - [PTTraceSession.Config]
//   - [PTTraceSession.SetConfig]
//   - [PTTraceSession.Connection]
//   - [PTTraceSession.SetConnection]
//   - [PTTraceSession.Delegate]
//   - [PTTraceSession.SetDelegate]
//   - [PTTraceSession.DisplayTraceCompletedAlertWithTraceFileURLAdditionalInfoNotificationTimeoutSecsCompletionHandler]
//   - [PTTraceSession.IsValid]
//   - [PTTraceSession.PerformanceTraceDidCompleteWithTokenWithError]
//   - [PTTraceSession.PerformanceTraceDidStart]
//   - [PTTraceSession.PerformanceTraceDidStop]
//   - [PTTraceSession.StartPerformanceTrace]
//   - [PTTraceSession.StopPerformanceTrace]
type PTTraceSession struct {
	objectivec.Object
}

// PTTraceSessionFromID constructs a [PTTraceSession] from an objc.ID.
func PTTraceSessionFromID(id objc.ID) PTTraceSession {
	return PTTraceSession{objectivec.Object{ID: id}}
}

// Ensure PTTraceSession implements IPTTraceSession.
var _ IPTTraceSession = PTTraceSession{}

// An interface definition for the [PTTraceSession] class.
//
// # Methods
//
//   - [IPTTraceSession._didPingService]
//   - [IPTTraceSession._getRemoteObjectProxy]
//   - [IPTTraceSession._initConnection]
//   - [IPTTraceSession._invalidateSession]
//   - [IPTTraceSession._ping]
//   - [IPTTraceSession.Config]
//   - [IPTTraceSession.SetConfig]
//   - [IPTTraceSession.Connection]
//   - [IPTTraceSession.SetConnection]
//   - [IPTTraceSession.Delegate]
//   - [IPTTraceSession.SetDelegate]
//   - [IPTTraceSession.DisplayTraceCompletedAlertWithTraceFileURLAdditionalInfoNotificationTimeoutSecsCompletionHandler]
//   - [IPTTraceSession.IsValid]
//   - [IPTTraceSession.PerformanceTraceDidCompleteWithTokenWithError]
//   - [IPTTraceSession.PerformanceTraceDidStart]
//   - [IPTTraceSession.PerformanceTraceDidStop]
//   - [IPTTraceSession.StartPerformanceTrace]
//   - [IPTTraceSession.StopPerformanceTrace]
type IPTTraceSession interface {
	objectivec.IObject

	// Topic: Methods

	_didPingService(service objectivec.IObject)
	_getRemoteObjectProxy() objectivec.IObject
	_initConnection()
	_invalidateSession()
	_ping(_ping objectivec.IObject)
	Config() IPTTraceConfig
	SetConfig(value IPTTraceConfig)
	Connection() foundation.NSXPCConnection
	SetConnection(value foundation.NSXPCConnection)
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	DisplayTraceCompletedAlertWithTraceFileURLAdditionalInfoNotificationTimeoutSecsCompletionHandler(url foundation.NSURL, info objectivec.IObject, secs objectivec.IObject, handler ErrorHandler)
	IsValid() bool
	PerformanceTraceDidCompleteWithTokenWithError(complete objectivec.IObject, token objectivec.IObject, error_ objectivec.IObject)
	PerformanceTraceDidStart(start objectivec.IObject)
	PerformanceTraceDidStop(stop objectivec.IObject)
	StartPerformanceTrace()
	StopPerformanceTrace()
}

// Init initializes the instance.
func (p PTTraceSession) Init() PTTraceSession {
	rv := objc.SendIfResponds[PTTraceSession](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PTTraceSession) Autorelease() PTTraceSession {
	rv := objc.SendIfResponds[PTTraceSession](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPTTraceSession creates a new PTTraceSession instance.
func NewPTTraceSession() PTTraceSession {
	class := getPTTraceSessionClass()
	rv := objc.SendIfResponds[PTTraceSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PTTraceSession) _didPingService(service objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_didPingService:"), service)
}

// DidPingService is an exported wrapper for the private method _didPingService.
func (p PTTraceSession) DidPingService(service objectivec.IObject) error {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_didPingService:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_didPingService:"}
		return err
	}
	p._didPingService(service)
	return nil
}

// CanDidPingService reports whether the receiver responds to the private selector _didPingService:.
func (p PTTraceSession) CanDidPingService() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_didPingService:"))
}
func (p PTTraceSession) _getRemoteObjectProxy() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_getRemoteObjectProxy"))
	return objectivec.Object{ID: rv}
}

// GetRemoteObjectProxy is an exported wrapper for the private method _getRemoteObjectProxy.
func (p PTTraceSession) GetRemoteObjectProxy() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_getRemoteObjectProxy")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getRemoteObjectProxy"}
		return nil, err
	}
	return p._getRemoteObjectProxy(), nil
}

// CanGetRemoteObjectProxy reports whether the receiver responds to the private selector _getRemoteObjectProxy.
func (p PTTraceSession) CanGetRemoteObjectProxy() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_getRemoteObjectProxy"))
}
func (p PTTraceSession) _initConnection() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_initConnection"))
}

// InitConnection is an exported wrapper for the private method _initConnection.
func (p PTTraceSession) InitConnection() error {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_initConnection")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initConnection"}
		return err
	}
	p._initConnection()
	return nil
}

// CanInitConnection reports whether the receiver responds to the private selector _initConnection.
func (p PTTraceSession) CanInitConnection() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_initConnection"))
}
func (p PTTraceSession) _invalidateSession() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_invalidateSession"))
}

// InvalidateSession is an exported wrapper for the private method _invalidateSession.
func (p PTTraceSession) InvalidateSession() error {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_invalidateSession")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_invalidateSession"}
		return err
	}
	p._invalidateSession()
	return nil
}

// CanInvalidateSession reports whether the receiver responds to the private selector _invalidateSession.
func (p PTTraceSession) CanInvalidateSession() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_invalidateSession"))
}
func (p PTTraceSession) _ping(_ping objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_ping:"), _ping)
}

// Ping is an exported wrapper for the private method _ping.
func (p PTTraceSession) Ping(_ping objectivec.IObject) error {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_ping:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ping:"}
		return err
	}
	p._ping(_ping)
	return nil
}

// CanPing reports whether the receiver responds to the private selector _ping:.
func (p PTTraceSession) CanPing() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_ping:"))
}
func (p PTTraceSession) DisplayTraceCompletedAlertWithTraceFileURLAdditionalInfoNotificationTimeoutSecsCompletionHandler(url foundation.NSURL, info objectivec.IObject, secs objectivec.IObject, handler ErrorHandler) {
	_block3, _cleanup3 := NewErrorBlock(handler)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("displayTraceCompletedAlertWithTraceFileURL:additionalInfo:notificationTimeoutSecs:completionHandler:"), url, info, secs, _block3)
}
func (p PTTraceSession) PerformanceTraceDidCompleteWithTokenWithError(complete objectivec.IObject, token objectivec.IObject, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("performanceTraceDidComplete:withToken:withError:"), complete, token, error_)
}
func (p PTTraceSession) PerformanceTraceDidStart(start objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("performanceTraceDidStart:"), start)
}
func (p PTTraceSession) PerformanceTraceDidStop(stop objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("performanceTraceDidStop:"), stop)
}
func (p PTTraceSession) StartPerformanceTrace() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startPerformanceTrace"))
}
func (p PTTraceSession) StopPerformanceTrace() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("stopPerformanceTrace"))
}

func (_PTTraceSessionClass PTTraceSessionClass) InitWithConfig(config objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTTraceSessionClass.class), objc.Sel("initWithConfig:"), config)
	return objectivec.Object{ID: rv}
}

func (p PTTraceSession) Config() IPTTraceConfig {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("config"))
	return PTTraceConfigFromID(objc.ID(rv))
}
func (p PTTraceSession) SetConfig(value IPTTraceConfig) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConfig:"), value)
}
func (p PTTraceSession) Connection() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connection"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (p PTTraceSession) SetConnection(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnection:"), value)
}
func (p PTTraceSession) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("delegate"))
	return rv
}
func (p PTTraceSession) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDelegate:"), value)
}
func (p PTTraceSession) IsValid() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isValid"))
	return rv
}

// DisplayTraceCompletedAlertWithTraceFileURLAdditionalInfoNotificationTimeoutSecs is a synchronous wrapper around [PTTraceSession.DisplayTraceCompletedAlertWithTraceFileURLAdditionalInfoNotificationTimeoutSecsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (p PTTraceSession) DisplayTraceCompletedAlertWithTraceFileURLAdditionalInfoNotificationTimeoutSecs(ctx context.Context, url foundation.NSURL, info objectivec.IObject, secs objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	p.DisplayTraceCompletedAlertWithTraceFileURLAdditionalInfoNotificationTimeoutSecsCompletionHandler(url, info, secs, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
