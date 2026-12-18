// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTProcessorTraceTapLocalDelegate] class.
var (
	_DTProcessorTraceTapLocalDelegateClass     DTProcessorTraceTapLocalDelegateClass
	_DTProcessorTraceTapLocalDelegateClassOnce sync.Once
)

func getDTProcessorTraceTapLocalDelegateClass() DTProcessorTraceTapLocalDelegateClass {
	_DTProcessorTraceTapLocalDelegateClassOnce.Do(func() {
		_DTProcessorTraceTapLocalDelegateClass = DTProcessorTraceTapLocalDelegateClass{class: objc.GetClass("DTProcessorTraceTapLocalDelegate")}
	})
	return _DTProcessorTraceTapLocalDelegateClass
}

// GetDTProcessorTraceTapLocalDelegateClass returns the class object for DTProcessorTraceTapLocalDelegate.
func GetDTProcessorTraceTapLocalDelegateClass() DTProcessorTraceTapLocalDelegateClass {
	return getDTProcessorTraceTapLocalDelegateClass()
}

type DTProcessorTraceTapLocalDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessorTraceTapLocalDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessorTraceTapLocalDelegateClass) Alloc() DTProcessorTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapLocalDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTProcessorTraceTapLocalDelegate.CanFetchWhileArchiving]
//   - [DTProcessorTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTProcessorTraceTapLocalDelegate.Pause]
//   - [DTProcessorTraceTapLocalDelegate.SetTap]
//   - [DTProcessorTraceTapLocalDelegate.Start]
//   - [DTProcessorTraceTapLocalDelegate.Stop]
//   - [DTProcessorTraceTapLocalDelegate.Unpause]
//   - [DTProcessorTraceTapLocalDelegate.ValidateConfig]
//   - [DTProcessorTraceTapLocalDelegate.InitWithConfig]
type DTProcessorTraceTapLocalDelegate struct {
	objectivec.Object
}

// DTProcessorTraceTapLocalDelegateFromID constructs a [DTProcessorTraceTapLocalDelegate] from an objc.ID.
func DTProcessorTraceTapLocalDelegateFromID(id objc.ID) DTProcessorTraceTapLocalDelegate {
	return DTProcessorTraceTapLocalDelegate{objectivec.Object{ID: id}}
}

// Ensure DTProcessorTraceTapLocalDelegate implements IDTProcessorTraceTapLocalDelegate.
var _ IDTProcessorTraceTapLocalDelegate = DTProcessorTraceTapLocalDelegate{}

// An interface definition for the [DTProcessorTraceTapLocalDelegate] class.
//
// # Methods
//
//   - [IDTProcessorTraceTapLocalDelegate.CanFetchWhileArchiving]
//   - [IDTProcessorTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [IDTProcessorTraceTapLocalDelegate.Pause]
//   - [IDTProcessorTraceTapLocalDelegate.SetTap]
//   - [IDTProcessorTraceTapLocalDelegate.Start]
//   - [IDTProcessorTraceTapLocalDelegate.Stop]
//   - [IDTProcessorTraceTapLocalDelegate.Unpause]
//   - [IDTProcessorTraceTapLocalDelegate.ValidateConfig]
//   - [IDTProcessorTraceTapLocalDelegate.InitWithConfig]
type IDTProcessorTraceTapLocalDelegate interface {
	objectivec.IObject

	// Topic: Methods

	CanFetchWhileArchiving() bool
	FetchDataForReasonBlock(reason uint64, block VoidHandler)
	Pause()
	SetTap(tap objectivec.IObject)
	Start()
	Stop()
	Unpause()
	ValidateConfig() objectivec.IObject
	InitWithConfig(config objectivec.IObject) DTProcessorTraceTapLocalDelegate
}

// Init initializes the instance.
func (d DTProcessorTraceTapLocalDelegate) Init() DTProcessorTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapLocalDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessorTraceTapLocalDelegate) Autorelease() DTProcessorTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapLocalDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessorTraceTapLocalDelegate creates a new DTProcessorTraceTapLocalDelegate instance.
func NewDTProcessorTraceTapLocalDelegate() DTProcessorTraceTapLocalDelegate {
	class := getDTProcessorTraceTapLocalDelegateClass()
	rv := objc.SendIfResponds[DTProcessorTraceTapLocalDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTProcessorTraceTapLocalDelegateWithConfig(config objectivec.IObject) DTProcessorTraceTapLocalDelegate {
	instance := getDTProcessorTraceTapLocalDelegateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessorTraceTapLocalDelegate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTProcessorTraceTapLocalDelegateFromID(rv)
}

func (d DTProcessorTraceTapLocalDelegate) CanFetchWhileArchiving() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("canFetchWhileArchiving"))
	return rv
}
func (d DTProcessorTraceTapLocalDelegate) FetchDataForReasonBlock(reason uint64, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("fetchDataForReason:block:"), reason, _block1)
}
func (d DTProcessorTraceTapLocalDelegate) Pause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pause"))
}
func (d DTProcessorTraceTapLocalDelegate) SetTap(tap objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTap:"), tap)
}
func (d DTProcessorTraceTapLocalDelegate) Start() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("start"))
}
func (d DTProcessorTraceTapLocalDelegate) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTProcessorTraceTapLocalDelegate) Unpause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unpause"))
}
func (d DTProcessorTraceTapLocalDelegate) ValidateConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("validateConfig"))
	return objectivec.Object{ID: rv}
}
func (d DTProcessorTraceTapLocalDelegate) InitWithConfig(config objectivec.IObject) DTProcessorTraceTapLocalDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapLocalDelegate](d.ID, objc.Sel("initWithConfig:"), config)
	return rv
}

// FetchDataForReasonBlockSync is a synchronous wrapper around [DTProcessorTraceTapLocalDelegate.FetchDataForReasonBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTProcessorTraceTapLocalDelegate) FetchDataForReasonBlockSync(ctx context.Context, reason uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.FetchDataForReasonBlock(reason, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
