// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapConfig] class.
var (
	_DTTapConfigClass     DTTapConfigClass
	_DTTapConfigClassOnce sync.Once
)

func getDTTapConfigClass() DTTapConfigClass {
	_DTTapConfigClassOnce.Do(func() {
		_DTTapConfigClass = DTTapConfigClass{class: objc.GetClass("DTTapConfig")}
	})
	return _DTTapConfigClass
}

// GetDTTapConfigClass returns the class object for DTTapConfig.
func GetDTTapConfigClass() DTTapConfigClass {
	return getDTTapConfigClass()
}

type DTTapConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapConfigClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapConfigClass) Alloc() DTTapConfig {
	rv := objc.SendIfResponds[DTTapConfig](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapConfig._dispatchStatusTimestampNoticeInfo]
//   - [DTTapConfig._getSerializableObjectForKey]
//   - [DTTapConfig._removeSerializableObjectForKey]
//   - [DTTapConfig._runningMetadataChanged]
//   - [DTTapConfig._setSerializableObjectForKey]
//   - [DTTapConfig.BufferMode]
//   - [DTTapConfig.SetBufferMode]
//   - [DTTapConfig.BulkDataReceiver]
//   - [DTTapConfig.SetBulkDataReceiver]
//   - [DTTapConfig.DiscardHeartbeatsWhenPossible]
//   - [DTTapConfig.SetDiscardHeartbeatsWhenPossible]
//   - [DTTapConfig.FilePreservation]
//   - [DTTapConfig.SetFilePreservation]
//   - [DTTapConfig.IsDeferredDisplay]
//   - [DTTapConfig.Plist]
//   - [DTTapConfig.PollingInterval]
//   - [DTTapConfig.SetPollingInterval]
//   - [DTTapConfig.RefreshUUID]
//   - [DTTapConfig.ServiceName]
//   - [DTTapConfig.SetServiceName]
//   - [DTTapConfig.ServiceVersion]
//   - [DTTapConfig.SetServiceVersion]
//   - [DTTapConfig.SetIsDeferredDisplay]
//   - [DTTapConfig.SetRecordingInfoHandler]
//   - [DTTapConfig.SetRunningMetadataChangedHandler]
//   - [DTTapConfig.SetSpoolToDiskWhenPossible]
//   - [DTTapConfig.SetStatusHandler]
//   - [DTTapConfig.SpoolToDiskWhenPossible]
//   - [DTTapConfig.Uuid]
//   - [DTTapConfig.SetUuid]
//   - [DTTapConfig.WindowSize]
//   - [DTTapConfig.SetWindowSize]
//   - [DTTapConfig.InitWithPlist]
type DTTapConfig struct {
	objectivec.Object
}

// DTTapConfigFromID constructs a [DTTapConfig] from an objc.ID.
func DTTapConfigFromID(id objc.ID) DTTapConfig {
	return DTTapConfig{objectivec.Object{ID: id}}
}

// Ensure DTTapConfig implements IDTTapConfig.
var _ IDTTapConfig = DTTapConfig{}

// An interface definition for the [DTTapConfig] class.
//
// # Methods
//
//   - [IDTTapConfig._dispatchStatusTimestampNoticeInfo]
//   - [IDTTapConfig._getSerializableObjectForKey]
//   - [IDTTapConfig._removeSerializableObjectForKey]
//   - [IDTTapConfig._runningMetadataChanged]
//   - [IDTTapConfig._setSerializableObjectForKey]
//   - [IDTTapConfig.BufferMode]
//   - [IDTTapConfig.SetBufferMode]
//   - [IDTTapConfig.BulkDataReceiver]
//   - [IDTTapConfig.SetBulkDataReceiver]
//   - [IDTTapConfig.DiscardHeartbeatsWhenPossible]
//   - [IDTTapConfig.SetDiscardHeartbeatsWhenPossible]
//   - [IDTTapConfig.FilePreservation]
//   - [IDTTapConfig.SetFilePreservation]
//   - [IDTTapConfig.IsDeferredDisplay]
//   - [IDTTapConfig.Plist]
//   - [IDTTapConfig.PollingInterval]
//   - [IDTTapConfig.SetPollingInterval]
//   - [IDTTapConfig.RefreshUUID]
//   - [IDTTapConfig.ServiceName]
//   - [IDTTapConfig.SetServiceName]
//   - [IDTTapConfig.ServiceVersion]
//   - [IDTTapConfig.SetServiceVersion]
//   - [IDTTapConfig.SetIsDeferredDisplay]
//   - [IDTTapConfig.SetRecordingInfoHandler]
//   - [IDTTapConfig.SetRunningMetadataChangedHandler]
//   - [IDTTapConfig.SetSpoolToDiskWhenPossible]
//   - [IDTTapConfig.SetStatusHandler]
//   - [IDTTapConfig.SpoolToDiskWhenPossible]
//   - [IDTTapConfig.Uuid]
//   - [IDTTapConfig.SetUuid]
//   - [IDTTapConfig.WindowSize]
//   - [IDTTapConfig.SetWindowSize]
//   - [IDTTapConfig.InitWithPlist]
type IDTTapConfig interface {
	objectivec.IObject

	// Topic: Methods

	_dispatchStatusTimestampNoticeInfo(status uint32, timestamp uint64, notice objectivec.IObject, info objectivec.IObject)
	_getSerializableObjectForKey(key objectivec.IObject) objectivec.IObject
	_removeSerializableObjectForKey(key objectivec.IObject)
	_runningMetadataChanged(changed objectivec.IObject)
	_setSerializableObjectForKey(object objectivec.IObject, key objectivec.IObject)
	BufferMode() uint64
	SetBufferMode(value uint64)
	BulkDataReceiver() unsafe.Pointer
	SetBulkDataReceiver(value unsafe.Pointer)
	DiscardHeartbeatsWhenPossible() bool
	SetDiscardHeartbeatsWhenPossible(value bool)
	FilePreservation() bool
	SetFilePreservation(value bool)
	IsDeferredDisplay() bool
	Plist() objectivec.IObject
	PollingInterval() uint64
	SetPollingInterval(value uint64)
	RefreshUUID()
	ServiceName() string
	SetServiceName(value string)
	ServiceVersion() int64
	SetServiceVersion(value int64)
	SetIsDeferredDisplay(display bool)
	SetRecordingInfoHandler(handler VoidHandler)
	SetRunningMetadataChangedHandler(handler VoidHandler)
	SetSpoolToDiskWhenPossible(possible bool)
	SetStatusHandler(handler VoidHandler)
	SpoolToDiskWhenPossible() bool
	Uuid() string
	SetUuid(value string)
	WindowSize() uint64
	SetWindowSize(value uint64)
	InitWithPlist(plist objectivec.IObject) DTTapConfig
}

// Init initializes the instance.
func (d DTTapConfig) Init() DTTapConfig {
	rv := objc.SendIfResponds[DTTapConfig](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapConfig) Autorelease() DTTapConfig {
	rv := objc.SendIfResponds[DTTapConfig](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapConfig creates a new DTTapConfig instance.
func NewDTTapConfig() DTTapConfig {
	class := getDTTapConfigClass()
	rv := objc.SendIfResponds[DTTapConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapConfigWithPlist(plist objectivec.IObject) DTTapConfig {
	instance := getDTTapConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlist:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlist:"), plist)
	return DTTapConfigFromID(rv)
}

func (d DTTapConfig) _dispatchStatusTimestampNoticeInfo(status uint32, timestamp uint64, notice objectivec.IObject, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_dispatchStatus:timestamp:notice:info:"), status, timestamp, notice, info)
}

// DispatchStatusTimestampNoticeInfo is an exported wrapper for the private method _dispatchStatusTimestampNoticeInfo.
func (d DTTapConfig) DispatchStatusTimestampNoticeInfo(status uint32, timestamp uint64, notice objectivec.IObject, info objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_dispatchStatus:timestamp:notice:info:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dispatchStatus:timestamp:notice:info:"}
		return err
	}
	d._dispatchStatusTimestampNoticeInfo(status, timestamp, notice, info)
	return nil
}

// CanDispatchStatusTimestampNoticeInfo reports whether the receiver responds to the private selector _dispatchStatus:timestamp:notice:info:.
func (d DTTapConfig) CanDispatchStatusTimestampNoticeInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_dispatchStatus:timestamp:notice:info:"))
}
func (d DTTapConfig) _getSerializableObjectForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_getSerializableObjectForKey:"), key)
	return objectivec.Object{ID: rv}
}

// GetSerializableObjectForKey is an exported wrapper for the private method _getSerializableObjectForKey.
func (d DTTapConfig) GetSerializableObjectForKey(key objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_getSerializableObjectForKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getSerializableObjectForKey:"}
		return nil, err
	}
	return d._getSerializableObjectForKey(key), nil
}

// CanGetSerializableObjectForKey reports whether the receiver responds to the private selector _getSerializableObjectForKey:.
func (d DTTapConfig) CanGetSerializableObjectForKey() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_getSerializableObjectForKey:"))
}
func (d DTTapConfig) _removeSerializableObjectForKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_removeSerializableObjectForKey:"), key)
}

// RemoveSerializableObjectForKey is an exported wrapper for the private method _removeSerializableObjectForKey.
func (d DTTapConfig) RemoveSerializableObjectForKey(key objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_removeSerializableObjectForKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeSerializableObjectForKey:"}
		return err
	}
	d._removeSerializableObjectForKey(key)
	return nil
}

// CanRemoveSerializableObjectForKey reports whether the receiver responds to the private selector _removeSerializableObjectForKey:.
func (d DTTapConfig) CanRemoveSerializableObjectForKey() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_removeSerializableObjectForKey:"))
}
func (d DTTapConfig) _runningMetadataChanged(changed objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_runningMetadataChanged:"), changed)
}

// RunningMetadataChanged is an exported wrapper for the private method _runningMetadataChanged.
func (d DTTapConfig) RunningMetadataChanged(changed objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_runningMetadataChanged:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_runningMetadataChanged:"}
		return err
	}
	d._runningMetadataChanged(changed)
	return nil
}

// CanRunningMetadataChanged reports whether the receiver responds to the private selector _runningMetadataChanged:.
func (d DTTapConfig) CanRunningMetadataChanged() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_runningMetadataChanged:"))
}
func (d DTTapConfig) _setSerializableObjectForKey(object objectivec.IObject, key objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setSerializableObject:forKey:"), object, key)
}

// SetSerializableObjectForKey is an exported wrapper for the private method _setSerializableObjectForKey.
func (d DTTapConfig) SetSerializableObjectForKey(object objectivec.IObject, key objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setSerializableObject:forKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSerializableObject:forKey:"}
		return err
	}
	d._setSerializableObjectForKey(object, key)
	return nil
}

// CanSetSerializableObjectForKey reports whether the receiver responds to the private selector _setSerializableObject:forKey:.
func (d DTTapConfig) CanSetSerializableObjectForKey() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setSerializableObject:forKey:"))
}
func (d DTTapConfig) Plist() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("plist"))
	return objectivec.Object{ID: rv}
}
func (d DTTapConfig) RefreshUUID() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("refreshUUID"))
}
func (d DTTapConfig) SetIsDeferredDisplay(display bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsDeferredDisplay:"), display)
}
func (d DTTapConfig) SetRecordingInfoHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordingInfoHandler:"), _block0)
}
func (d DTTapConfig) SetRunningMetadataChangedHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRunningMetadataChangedHandler:"), _block0)
}
func (d DTTapConfig) SetSpoolToDiskWhenPossible(possible bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSpoolToDiskWhenPossible:"), possible)
}
func (d DTTapConfig) SetStatusHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStatusHandler:"), _block0)
}
func (d DTTapConfig) SpoolToDiskWhenPossible() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("spoolToDiskWhenPossible"))
	return rv
}
func (d DTTapConfig) InitWithPlist(plist objectivec.IObject) DTTapConfig {
	rv := objc.SendIfResponds[DTTapConfig](d.ID, objc.Sel("initWithPlist:"), plist)
	return rv
}

func (d DTTapConfig) BufferMode() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("bufferMode"))
	return rv
}
func (d DTTapConfig) SetBufferMode(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBufferMode:"), value)
}
func (d DTTapConfig) BulkDataReceiver() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("bulkDataReceiver"))
	return rv
}
func (d DTTapConfig) SetBulkDataReceiver(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBulkDataReceiver:"), value)
}
func (d DTTapConfig) DiscardHeartbeatsWhenPossible() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("discardHeartbeatsWhenPossible"))
	return rv
}
func (d DTTapConfig) SetDiscardHeartbeatsWhenPossible(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDiscardHeartbeatsWhenPossible:"), value)
}
func (d DTTapConfig) FilePreservation() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("filePreservation"))
	return rv
}
func (d DTTapConfig) SetFilePreservation(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFilePreservation:"), value)
}
func (d DTTapConfig) IsDeferredDisplay() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDeferredDisplay"))
	return rv
}
func (d DTTapConfig) PollingInterval() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pollingInterval"))
	return rv
}
func (d DTTapConfig) SetPollingInterval(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPollingInterval:"), value)
}
func (d DTTapConfig) ServiceName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("serviceName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTTapConfig) SetServiceName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setServiceName:"), objc.String(value))
}
func (d DTTapConfig) ServiceVersion() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("serviceVersion"))
	return rv
}
func (d DTTapConfig) SetServiceVersion(value int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setServiceVersion:"), value)
}
func (d DTTapConfig) Uuid() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("uuid"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTTapConfig) SetUuid(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setUuid:"), objc.String(value))
}
func (d DTTapConfig) WindowSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("windowSize"))
	return rv
}
func (d DTTapConfig) SetWindowSize(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setWindowSize:"), value)
}

// SetRecordingInfoHandlerSync is a synchronous wrapper around [DTTapConfig.SetRecordingInfoHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTTapConfig) SetRecordingInfoHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetRecordingInfoHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetRunningMetadataChangedHandlerSync is a synchronous wrapper around [DTTapConfig.SetRunningMetadataChangedHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTTapConfig) SetRunningMetadataChangedHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetRunningMetadataChangedHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetStatusHandlerSync is a synchronous wrapper around [DTTapConfig.SetStatusHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTTapConfig) SetStatusHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetStatusHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
