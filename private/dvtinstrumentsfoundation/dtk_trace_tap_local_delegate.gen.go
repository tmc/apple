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

// The class instance for the [DTKTraceTapLocalDelegate] class.
var (
	_DTKTraceTapLocalDelegateClass     DTKTraceTapLocalDelegateClass
	_DTKTraceTapLocalDelegateClassOnce sync.Once
)

func getDTKTraceTapLocalDelegateClass() DTKTraceTapLocalDelegateClass {
	_DTKTraceTapLocalDelegateClassOnce.Do(func() {
		_DTKTraceTapLocalDelegateClass = DTKTraceTapLocalDelegateClass{class: objc.GetClass("DTKTraceTapLocalDelegate")}
	})
	return _DTKTraceTapLocalDelegateClass
}

// GetDTKTraceTapLocalDelegateClass returns the class object for DTKTraceTapLocalDelegate.
func GetDTKTraceTapLocalDelegateClass() DTKTraceTapLocalDelegateClass {
	return getDTKTraceTapLocalDelegateClass()
}

type DTKTraceTapLocalDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapLocalDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapLocalDelegateClass) Alloc() DTKTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTKTraceTapLocalDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceTapLocalDelegate._clampBufferSize]
//   - [DTKTraceTapLocalDelegate._getSessionMetadata]
//   - [DTKTraceTapLocalDelegate._sendStackshot]
//   - [DTKTraceTapLocalDelegate._triggerCount]
//   - [DTKTraceTapLocalDelegate.BufferSizeForConfiguration]
//   - [DTKTraceTapLocalDelegate.CanFetchWhileArchiving]
//   - [DTKTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTKTraceTapLocalDelegate.Pause]
//   - [DTKTraceTapLocalDelegate.SetTap]
//   - [DTKTraceTapLocalDelegate.Start]
//   - [DTKTraceTapLocalDelegate.Stop]
//   - [DTKTraceTapLocalDelegate.Unpause]
//   - [DTKTraceTapLocalDelegate.ValidateConfig]
//   - [DTKTraceTapLocalDelegate.InitWithConfig]
//   - [DTKTraceTapLocalDelegate.DebugDescription]
//   - [DTKTraceTapLocalDelegate.Description]
//   - [DTKTraceTapLocalDelegate.Hash]
//   - [DTKTraceTapLocalDelegate.Superclass]
type DTKTraceTapLocalDelegate struct {
	objectivec.Object
}

// DTKTraceTapLocalDelegateFromID constructs a [DTKTraceTapLocalDelegate] from an objc.ID.
func DTKTraceTapLocalDelegateFromID(id objc.ID) DTKTraceTapLocalDelegate {
	return DTKTraceTapLocalDelegate{objectivec.Object{ID: id}}
}

// Ensure DTKTraceTapLocalDelegate implements IDTKTraceTapLocalDelegate.
var _ IDTKTraceTapLocalDelegate = DTKTraceTapLocalDelegate{}

// An interface definition for the [DTKTraceTapLocalDelegate] class.
//
// # Methods
//
//   - [IDTKTraceTapLocalDelegate._clampBufferSize]
//   - [IDTKTraceTapLocalDelegate._getSessionMetadata]
//   - [IDTKTraceTapLocalDelegate._sendStackshot]
//   - [IDTKTraceTapLocalDelegate._triggerCount]
//   - [IDTKTraceTapLocalDelegate.BufferSizeForConfiguration]
//   - [IDTKTraceTapLocalDelegate.CanFetchWhileArchiving]
//   - [IDTKTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [IDTKTraceTapLocalDelegate.Pause]
//   - [IDTKTraceTapLocalDelegate.SetTap]
//   - [IDTKTraceTapLocalDelegate.Start]
//   - [IDTKTraceTapLocalDelegate.Stop]
//   - [IDTKTraceTapLocalDelegate.Unpause]
//   - [IDTKTraceTapLocalDelegate.ValidateConfig]
//   - [IDTKTraceTapLocalDelegate.InitWithConfig]
//   - [IDTKTraceTapLocalDelegate.DebugDescription]
//   - [IDTKTraceTapLocalDelegate.Description]
//   - [IDTKTraceTapLocalDelegate.Hash]
//   - [IDTKTraceTapLocalDelegate.Superclass]
type IDTKTraceTapLocalDelegate interface {
	objectivec.IObject

	// Topic: Methods

	_clampBufferSize(size uint64) uint64
	_getSessionMetadata() objectivec.IObject
	_sendStackshot()
	_triggerCount() uint64
	BufferSizeForConfiguration(configuration objectivec.IObject) uint64
	CanFetchWhileArchiving() bool
	FetchDataForReasonBlock(reason uint64, block VoidHandler)
	Pause()
	SetTap(tap objectivec.IObject)
	Start()
	Stop()
	Unpause()
	ValidateConfig() objectivec.IObject
	InitWithConfig(config objectivec.IObject) DTKTraceTapLocalDelegate
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTKTraceTapLocalDelegate) Init() DTKTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTKTraceTapLocalDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapLocalDelegate) Autorelease() DTKTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTKTraceTapLocalDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapLocalDelegate creates a new DTKTraceTapLocalDelegate instance.
func NewDTKTraceTapLocalDelegate() DTKTraceTapLocalDelegate {
	class := getDTKTraceTapLocalDelegateClass()
	rv := objc.SendIfResponds[DTKTraceTapLocalDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKTraceTapLocalDelegateWithConfig(config objectivec.IObject) DTKTraceTapLocalDelegate {
	instance := getDTKTraceTapLocalDelegateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKTraceTapLocalDelegate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTKTraceTapLocalDelegateFromID(rv)
}

func (d DTKTraceTapLocalDelegate) _clampBufferSize(size uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_clampBufferSize:"), size)
	return rv
}

// ClampBufferSize is an exported wrapper for the private method _clampBufferSize.
func (d DTKTraceTapLocalDelegate) ClampBufferSize(size uint64) (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_clampBufferSize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clampBufferSize:"}
		return 0, err
	}
	return d._clampBufferSize(size), nil
}

// CanClampBufferSize reports whether the receiver responds to the private selector _clampBufferSize:.
func (d DTKTraceTapLocalDelegate) CanClampBufferSize() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_clampBufferSize:"))
}
func (d DTKTraceTapLocalDelegate) _getSessionMetadata() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_getSessionMetadata"))
	return objectivec.Object{ID: rv}
}

// GetSessionMetadata is an exported wrapper for the private method _getSessionMetadata.
func (d DTKTraceTapLocalDelegate) GetSessionMetadata() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_getSessionMetadata")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getSessionMetadata"}
		return nil, err
	}
	return d._getSessionMetadata(), nil
}

// CanGetSessionMetadata reports whether the receiver responds to the private selector _getSessionMetadata.
func (d DTKTraceTapLocalDelegate) CanGetSessionMetadata() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_getSessionMetadata"))
}
func (d DTKTraceTapLocalDelegate) _sendStackshot() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sendStackshot"))
}

// SendStackshot is an exported wrapper for the private method _sendStackshot.
func (d DTKTraceTapLocalDelegate) SendStackshot() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sendStackshot")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sendStackshot"}
		return err
	}
	d._sendStackshot()
	return nil
}

// CanSendStackshot reports whether the receiver responds to the private selector _sendStackshot.
func (d DTKTraceTapLocalDelegate) CanSendStackshot() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sendStackshot"))
}
func (d DTKTraceTapLocalDelegate) _triggerCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_triggerCount"))
	return rv
}

// TriggerCount is an exported wrapper for the private method _triggerCount.
func (d DTKTraceTapLocalDelegate) TriggerCount() (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_triggerCount")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_triggerCount"}
		return 0, err
	}
	return d._triggerCount(), nil
}

// CanTriggerCount reports whether the receiver responds to the private selector _triggerCount.
func (d DTKTraceTapLocalDelegate) CanTriggerCount() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_triggerCount"))
}
func (d DTKTraceTapLocalDelegate) BufferSizeForConfiguration(configuration objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("bufferSizeForConfiguration:"), configuration)
	return rv
}
func (d DTKTraceTapLocalDelegate) CanFetchWhileArchiving() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("canFetchWhileArchiving"))
	return rv
}
func (d DTKTraceTapLocalDelegate) FetchDataForReasonBlock(reason uint64, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("fetchDataForReason:block:"), reason, _block1)
}
func (d DTKTraceTapLocalDelegate) Pause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pause"))
}
func (d DTKTraceTapLocalDelegate) SetTap(tap objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTap:"), tap)
}
func (d DTKTraceTapLocalDelegate) Start() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("start"))
}
func (d DTKTraceTapLocalDelegate) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTKTraceTapLocalDelegate) Unpause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unpause"))
}
func (d DTKTraceTapLocalDelegate) ValidateConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("validateConfig"))
	return objectivec.Object{ID: rv}
}
func (d DTKTraceTapLocalDelegate) InitWithConfig(config objectivec.IObject) DTKTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTKTraceTapLocalDelegate](d.ID, objc.Sel("initWithConfig:"), config)
	return rv
}

func (d DTKTraceTapLocalDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKTraceTapLocalDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKTraceTapLocalDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTKTraceTapLocalDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}

// FetchDataForReasonBlockSync is a synchronous wrapper around [DTKTraceTapLocalDelegate.FetchDataForReasonBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTKTraceTapLocalDelegate) FetchDataForReasonBlockSync(ctx context.Context, reason uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.FetchDataForReasonBlock(reason, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
