// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTActivityTraceTapLocalDelegate] class.
var (
	_DTActivityTraceTapLocalDelegateClass     DTActivityTraceTapLocalDelegateClass
	_DTActivityTraceTapLocalDelegateClassOnce sync.Once
)

func getDTActivityTraceTapLocalDelegateClass() DTActivityTraceTapLocalDelegateClass {
	_DTActivityTraceTapLocalDelegateClassOnce.Do(func() {
		_DTActivityTraceTapLocalDelegateClass = DTActivityTraceTapLocalDelegateClass{class: objc.GetClass("DTActivityTraceTapLocalDelegate")}
	})
	return _DTActivityTraceTapLocalDelegateClass
}

// GetDTActivityTraceTapLocalDelegateClass returns the class object for DTActivityTraceTapLocalDelegate.
func GetDTActivityTraceTapLocalDelegateClass() DTActivityTraceTapLocalDelegateClass {
	return getDTActivityTraceTapLocalDelegateClass()
}

type DTActivityTraceTapLocalDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTActivityTraceTapLocalDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTActivityTraceTapLocalDelegateClass) Alloc() DTActivityTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapLocalDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTActivityTraceTapLocalDelegate._handleHARExternalNotificationChange]
//   - [DTActivityTraceTapLocalDelegate._handleStopOfHARRecordingCausedByUser]
//   - [DTActivityTraceTapLocalDelegate._setupHARDisabledByExternalClientNotifications]
//   - [DTActivityTraceTapLocalDelegate._tearDownHARDisabledNotifications]
//   - [DTActivityTraceTapLocalDelegate.CanFetchWhileArchiving]
//   - [DTActivityTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTActivityTraceTapLocalDelegate.InitializeHARTimer]
//   - [DTActivityTraceTapLocalDelegate.LogLoaderNeedsFetchNow]
//   - [DTActivityTraceTapLocalDelegate.NoticeForRecordingModeIsAllProcessesLossCount]
//   - [DTActivityTraceTapLocalDelegate.Pause]
//   - [DTActivityTraceTapLocalDelegate.SetTap]
//   - [DTActivityTraceTapLocalDelegate.Start]
//   - [DTActivityTraceTapLocalDelegate.Stop]
//   - [DTActivityTraceTapLocalDelegate.TearDownHARTimer]
//   - [DTActivityTraceTapLocalDelegate.Unpause]
//   - [DTActivityTraceTapLocalDelegate.UpdateHARLogPrefsWithIsEnabled]
//   - [DTActivityTraceTapLocalDelegate.ValidateConfig]
//   - [DTActivityTraceTapLocalDelegate.InitWithConfig]
//   - [DTActivityTraceTapLocalDelegate.DebugDescription]
//   - [DTActivityTraceTapLocalDelegate.Description]
//   - [DTActivityTraceTapLocalDelegate.Hash]
//   - [DTActivityTraceTapLocalDelegate.Superclass]
type DTActivityTraceTapLocalDelegate struct {
	objectivec.Object
}

// DTActivityTraceTapLocalDelegateFromID constructs a [DTActivityTraceTapLocalDelegate] from an objc.ID.
func DTActivityTraceTapLocalDelegateFromID(id objc.ID) DTActivityTraceTapLocalDelegate {
	return DTActivityTraceTapLocalDelegate{objectivec.Object{ID: id}}
}

// Ensure DTActivityTraceTapLocalDelegate implements IDTActivityTraceTapLocalDelegate.
var _ IDTActivityTraceTapLocalDelegate = DTActivityTraceTapLocalDelegate{}

// An interface definition for the [DTActivityTraceTapLocalDelegate] class.
//
// # Methods
//
//   - [IDTActivityTraceTapLocalDelegate._handleHARExternalNotificationChange]
//   - [IDTActivityTraceTapLocalDelegate._handleStopOfHARRecordingCausedByUser]
//   - [IDTActivityTraceTapLocalDelegate._setupHARDisabledByExternalClientNotifications]
//   - [IDTActivityTraceTapLocalDelegate._tearDownHARDisabledNotifications]
//   - [IDTActivityTraceTapLocalDelegate.CanFetchWhileArchiving]
//   - [IDTActivityTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [IDTActivityTraceTapLocalDelegate.InitializeHARTimer]
//   - [IDTActivityTraceTapLocalDelegate.LogLoaderNeedsFetchNow]
//   - [IDTActivityTraceTapLocalDelegate.NoticeForRecordingModeIsAllProcessesLossCount]
//   - [IDTActivityTraceTapLocalDelegate.Pause]
//   - [IDTActivityTraceTapLocalDelegate.SetTap]
//   - [IDTActivityTraceTapLocalDelegate.Start]
//   - [IDTActivityTraceTapLocalDelegate.Stop]
//   - [IDTActivityTraceTapLocalDelegate.TearDownHARTimer]
//   - [IDTActivityTraceTapLocalDelegate.Unpause]
//   - [IDTActivityTraceTapLocalDelegate.UpdateHARLogPrefsWithIsEnabled]
//   - [IDTActivityTraceTapLocalDelegate.ValidateConfig]
//   - [IDTActivityTraceTapLocalDelegate.InitWithConfig]
//   - [IDTActivityTraceTapLocalDelegate.DebugDescription]
//   - [IDTActivityTraceTapLocalDelegate.Description]
//   - [IDTActivityTraceTapLocalDelegate.Hash]
//   - [IDTActivityTraceTapLocalDelegate.Superclass]
type IDTActivityTraceTapLocalDelegate interface {
	objectivec.IObject

	// Topic: Methods

	_handleHARExternalNotificationChange()
	_handleStopOfHARRecordingCausedByUser()
	_setupHARDisabledByExternalClientNotifications()
	_tearDownHARDisabledNotifications()
	CanFetchWhileArchiving() bool
	FetchDataForReasonBlock(reason uint64, block VoidHandler)
	InitializeHARTimer()
	LogLoaderNeedsFetchNow(now objectivec.IObject)
	NoticeForRecordingModeIsAllProcessesLossCount(mode uint64, processes bool, count uint64) objectivec.IObject
	Pause()
	SetTap(tap objectivec.IObject)
	Start()
	Stop()
	TearDownHARTimer()
	Unpause()
	UpdateHARLogPrefsWithIsEnabled(enabled bool)
	ValidateConfig() objectivec.IObject
	InitWithConfig(config objectivec.IObject) DTActivityTraceTapLocalDelegate
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTActivityTraceTapLocalDelegate) Init() DTActivityTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapLocalDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTActivityTraceTapLocalDelegate) Autorelease() DTActivityTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapLocalDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTActivityTraceTapLocalDelegate creates a new DTActivityTraceTapLocalDelegate instance.
func NewDTActivityTraceTapLocalDelegate() DTActivityTraceTapLocalDelegate {
	class := getDTActivityTraceTapLocalDelegateClass()
	rv := objc.SendIfResponds[DTActivityTraceTapLocalDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTActivityTraceTapLocalDelegateWithConfig(config objectivec.IObject) DTActivityTraceTapLocalDelegate {
	instance := getDTActivityTraceTapLocalDelegateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTActivityTraceTapLocalDelegate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTActivityTraceTapLocalDelegateFromID(rv)
}

func (d DTActivityTraceTapLocalDelegate) _handleHARExternalNotificationChange() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_handleHARExternalNotificationChange"))
}

// HandleHARExternalNotificationChange is an exported wrapper for the private method _handleHARExternalNotificationChange.
func (d DTActivityTraceTapLocalDelegate) HandleHARExternalNotificationChange() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleHARExternalNotificationChange")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleHARExternalNotificationChange"}
		return err
	}
	d._handleHARExternalNotificationChange()
	return nil
}

// CanHandleHARExternalNotificationChange reports whether the receiver responds to the private selector _handleHARExternalNotificationChange.
func (d DTActivityTraceTapLocalDelegate) CanHandleHARExternalNotificationChange() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleHARExternalNotificationChange"))
}
func (d DTActivityTraceTapLocalDelegate) _handleStopOfHARRecordingCausedByUser() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_handleStopOfHARRecordingCausedByUser"))
}

// HandleStopOfHARRecordingCausedByUser is an exported wrapper for the private method _handleStopOfHARRecordingCausedByUser.
func (d DTActivityTraceTapLocalDelegate) HandleStopOfHARRecordingCausedByUser() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleStopOfHARRecordingCausedByUser")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleStopOfHARRecordingCausedByUser"}
		return err
	}
	d._handleStopOfHARRecordingCausedByUser()
	return nil
}

// CanHandleStopOfHARRecordingCausedByUser reports whether the receiver responds to the private selector _handleStopOfHARRecordingCausedByUser.
func (d DTActivityTraceTapLocalDelegate) CanHandleStopOfHARRecordingCausedByUser() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleStopOfHARRecordingCausedByUser"))
}
func (d DTActivityTraceTapLocalDelegate) _setupHARDisabledByExternalClientNotifications() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setupHARDisabledByExternalClientNotifications"))
}

// SetupHARDisabledByExternalClientNotifications is an exported wrapper for the private method _setupHARDisabledByExternalClientNotifications.
func (d DTActivityTraceTapLocalDelegate) SetupHARDisabledByExternalClientNotifications() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setupHARDisabledByExternalClientNotifications")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupHARDisabledByExternalClientNotifications"}
		return err
	}
	d._setupHARDisabledByExternalClientNotifications()
	return nil
}

// CanSetupHARDisabledByExternalClientNotifications reports whether the receiver responds to the private selector _setupHARDisabledByExternalClientNotifications.
func (d DTActivityTraceTapLocalDelegate) CanSetupHARDisabledByExternalClientNotifications() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setupHARDisabledByExternalClientNotifications"))
}
func (d DTActivityTraceTapLocalDelegate) _tearDownHARDisabledNotifications() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_tearDownHARDisabledNotifications"))
}

// TearDownHARDisabledNotifications is an exported wrapper for the private method _tearDownHARDisabledNotifications.
func (d DTActivityTraceTapLocalDelegate) TearDownHARDisabledNotifications() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_tearDownHARDisabledNotifications")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_tearDownHARDisabledNotifications"}
		return err
	}
	d._tearDownHARDisabledNotifications()
	return nil
}

// CanTearDownHARDisabledNotifications reports whether the receiver responds to the private selector _tearDownHARDisabledNotifications.
func (d DTActivityTraceTapLocalDelegate) CanTearDownHARDisabledNotifications() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_tearDownHARDisabledNotifications"))
}
func (d DTActivityTraceTapLocalDelegate) CanFetchWhileArchiving() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("canFetchWhileArchiving"))
	return rv
}
func (d DTActivityTraceTapLocalDelegate) FetchDataForReasonBlock(reason uint64, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("fetchDataForReason:block:"), reason, _block1)
}
func (d DTActivityTraceTapLocalDelegate) InitializeHARTimer() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("initializeHARTimer"))
}
func (d DTActivityTraceTapLocalDelegate) LogLoaderNeedsFetchNow(now objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("logLoaderNeedsFetchNow:"), now)
}
func (d DTActivityTraceTapLocalDelegate) NoticeForRecordingModeIsAllProcessesLossCount(mode uint64, processes bool, count uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("noticeForRecordingMode:isAllProcesses:lossCount:"), mode, processes, count)
	return objectivec.Object{ID: rv}
}
func (d DTActivityTraceTapLocalDelegate) Pause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pause"))
}
func (d DTActivityTraceTapLocalDelegate) SetTap(tap objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTap:"), tap)
}
func (d DTActivityTraceTapLocalDelegate) Start() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("start"))
}
func (d DTActivityTraceTapLocalDelegate) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTActivityTraceTapLocalDelegate) TearDownHARTimer() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("tearDownHARTimer"))
}
func (d DTActivityTraceTapLocalDelegate) Unpause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unpause"))
}
func (d DTActivityTraceTapLocalDelegate) UpdateHARLogPrefsWithIsEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("updateHARLogPrefsWithIsEnabled:"), enabled)
}
func (d DTActivityTraceTapLocalDelegate) ValidateConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("validateConfig"))
	return objectivec.Object{ID: rv}
}
func (d DTActivityTraceTapLocalDelegate) InitWithConfig(config objectivec.IObject) DTActivityTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapLocalDelegate](d.ID, objc.Sel("initWithConfig:"), config)
	return rv
}

func (d DTActivityTraceTapLocalDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTraceTapLocalDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTraceTapLocalDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTActivityTraceTapLocalDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}

// FetchDataForReasonBlockSync is a synchronous wrapper around [DTActivityTraceTapLocalDelegate.FetchDataForReasonBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTActivityTraceTapLocalDelegate) FetchDataForReasonBlockSync(ctx context.Context, reason uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.FetchDataForReasonBlock(reason, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
