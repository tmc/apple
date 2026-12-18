// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTap] class.
var (
	_DTTapClass     DTTapClass
	_DTTapClassOnce sync.Once
)

func getDTTapClass() DTTapClass {
	_DTTapClassOnce.Do(func() {
		_DTTapClass = DTTapClass{class: objc.GetClass("DTTap")}
	})
	return _DTTapClass
}

// GetDTTapClass returns the class object for DTTap.
func GetDTTapClass() DTTapClass {
	return getDTTapClass()
}

type DTTapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapClass) Alloc() DTTap {
	rv := objc.SendIfResponds[DTTap](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTap._canFetchWhileArchiving]
//   - [DTTap._fetchDataForReason]
//   - [DTTap._pause]
//   - [DTTap._start]
//   - [DTTap._stop]
//   - [DTTap._unpause]
//   - [DTTap.Config]
//   - [DTTap.FetchDataNow]
//   - [DTTap.IsRunning]
//   - [DTTap.SetIsRunning]
//   - [DTTap.MemoHandler]
//   - [DTTap.Pause]
//   - [DTTap.ResumeDataProcessing]
//   - [DTTap.SerialQueue]
//   - [DTTap.Start]
//   - [DTTap.Stop]
//   - [DTTap.SuspendDataProcessing]
//   - [DTTap.TapID]
//   - [DTTap.Unpause]
//   - [DTTap.Uuid]
//   - [DTTap.InitWithConfig]
//   - [DTTap.InitWithConfigMemoHandler]
type DTTap struct {
	objectivec.Object
}

// DTTapFromID constructs a [DTTap] from an objc.ID.
func DTTapFromID(id objc.ID) DTTap {
	return DTTap{objectivec.Object{ID: id}}
}

// Ensure DTTap implements IDTTap.
var _ IDTTap = DTTap{}

// An interface definition for the [DTTap] class.
//
// # Methods
//
//   - [IDTTap._canFetchWhileArchiving]
//   - [IDTTap._fetchDataForReason]
//   - [IDTTap._pause]
//   - [IDTTap._start]
//   - [IDTTap._stop]
//   - [IDTTap._unpause]
//   - [IDTTap.Config]
//   - [IDTTap.FetchDataNow]
//   - [IDTTap.IsRunning]
//   - [IDTTap.SetIsRunning]
//   - [IDTTap.MemoHandler]
//   - [IDTTap.Pause]
//   - [IDTTap.ResumeDataProcessing]
//   - [IDTTap.SerialQueue]
//   - [IDTTap.Start]
//   - [IDTTap.Stop]
//   - [IDTTap.SuspendDataProcessing]
//   - [IDTTap.TapID]
//   - [IDTTap.Unpause]
//   - [IDTTap.Uuid]
//   - [IDTTap.InitWithConfig]
//   - [IDTTap.InitWithConfigMemoHandler]
type IDTTap interface {
	objectivec.IObject

	// Topic: Methods

	_canFetchWhileArchiving() bool
	_fetchDataForReason(reason uint64) objectivec.IObject
	_pause()
	_start()
	_stop()
	_unpause()
	Config() IDTTapConfig
	FetchDataNow() objectivec.IObject
	IsRunning() bool
	SetIsRunning(value bool)
	MemoHandler() IDTTapMemoHandler
	Pause() objectivec.IObject
	ResumeDataProcessing()
	SerialQueue() objectivec.Object
	Start() objectivec.IObject
	Stop() objectivec.IObject
	SuspendDataProcessing()
	TapID() uint32
	Unpause() objectivec.IObject
	Uuid() string
	InitWithConfig(config objectivec.IObject) DTTap
	InitWithConfigMemoHandler(config objectivec.IObject, handler objectivec.IObject) DTTap
}

// Init initializes the instance.
func (d DTTap) Init() DTTap {
	rv := objc.SendIfResponds[DTTap](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTap) Autorelease() DTTap {
	rv := objc.SendIfResponds[DTTap](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTap creates a new DTTap instance.
func NewDTTap() DTTap {
	class := getDTTapClass()
	rv := objc.SendIfResponds[DTTap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapWithConfig(config objectivec.IObject) DTTap {
	instance := getDTTapClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTTapFromID(rv)
}

func NewDTTapWithConfigMemoHandler(config objectivec.IObject, handler objectivec.IObject) DTTap {
	instance := getDTTapClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:memoHandler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:memoHandler:"), config, handler)
	return DTTapFromID(rv)
}

func (d DTTap) _canFetchWhileArchiving() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_canFetchWhileArchiving"))
	return rv
}

// CanFetchWhileArchiving is an exported wrapper for the private method _canFetchWhileArchiving.
func (d DTTap) CanFetchWhileArchiving() (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_canFetchWhileArchiving")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_canFetchWhileArchiving"}
		return false, err
	}
	return d._canFetchWhileArchiving(), nil
}

// CanCanFetchWhileArchiving reports whether the receiver responds to the private selector _canFetchWhileArchiving.
func (d DTTap) CanCanFetchWhileArchiving() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_canFetchWhileArchiving"))
}
func (d DTTap) _fetchDataForReason(reason uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_fetchDataForReason:"), reason)
	return objectivec.Object{ID: rv}
}

// FetchDataForReason is an exported wrapper for the private method _fetchDataForReason.
func (d DTTap) FetchDataForReason(reason uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_fetchDataForReason:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fetchDataForReason:"}
		return nil, err
	}
	return d._fetchDataForReason(reason), nil
}

// CanFetchDataForReason reports whether the receiver responds to the private selector _fetchDataForReason:.
func (d DTTap) CanFetchDataForReason() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_fetchDataForReason:"))
}
func (d DTTap) _pause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_pause"))
}
func (d DTTap) _start() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_start"))
}
func (d DTTap) _stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_stop"))
}
func (d DTTap) _unpause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_unpause"))
}
func (d DTTap) FetchDataNow() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fetchDataNow"))
	return objectivec.Object{ID: rv}
}
func (d DTTap) Pause() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pause"))
	return objectivec.Object{ID: rv}
}
func (d DTTap) ResumeDataProcessing() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resumeDataProcessing"))
}
func (d DTTap) Start() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("start"))
	return objectivec.Object{ID: rv}
}
func (d DTTap) Stop() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stop"))
	return objectivec.Object{ID: rv}
}
func (d DTTap) SuspendDataProcessing() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("suspendDataProcessing"))
}
func (d DTTap) Unpause() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("unpause"))
	return objectivec.Object{ID: rv}
}
func (d DTTap) InitWithConfig(config objectivec.IObject) DTTap {
	rv := objc.SendIfResponds[DTTap](d.ID, objc.Sel("initWithConfig:"), config)
	return rv
}
func (d DTTap) InitWithConfigMemoHandler(config objectivec.IObject, handler objectivec.IObject) DTTap {
	rv := objc.SendIfResponds[DTTap](d.ID, objc.Sel("initWithConfig:memoHandler:"), config, handler)
	return rv
}

func (d DTTap) Config() IDTTapConfig {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("config"))
	return DTTapConfigFromID(objc.ID(rv))
}
func (d DTTap) IsRunning() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRunning"))
	return rv
}
func (d DTTap) SetIsRunning(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsRunning:"), value)
}
func (d DTTap) MemoHandler() IDTTapMemoHandler {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("memoHandler"))
	return DTTapMemoHandlerFromID(objc.ID(rv))
}
func (d DTTap) SerialQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("serialQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DTTap) TapID() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("tapID"))
	return rv
}
func (d DTTap) Uuid() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("uuid"))
	return foundation.NSStringFromID(rv).String()
}
