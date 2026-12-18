// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PKGCoreUITransaction] class.
var (
	_PKGCoreUITransactionClass     PKGCoreUITransactionClass
	_PKGCoreUITransactionClassOnce sync.Once
)

func getPKGCoreUITransactionClass() PKGCoreUITransactionClass {
	_PKGCoreUITransactionClassOnce.Do(func() {
		_PKGCoreUITransactionClass = PKGCoreUITransactionClass{class: objc.GetClass("PKGCoreUITransaction")}
	})
	return _PKGCoreUITransactionClass
}

// GetPKGCoreUITransactionClass returns the class object for PKGCoreUITransaction.
func GetPKGCoreUITransactionClass() PKGCoreUITransactionClass {
	return getPKGCoreUITransactionClass()
}

type PKGCoreUITransactionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PKGCoreUITransactionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PKGCoreUITransactionClass) Alloc() PKGCoreUITransaction {
	rv := objc.SendIfResponds[PKGCoreUITransaction](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PKGCoreUITransaction._layerUpdateKeyForOptions]
//   - [PKGCoreUITransaction._scheduleRendererWorkMainThreadWork]
//   - [PKGCoreUITransaction.Commit]
//   - [PKGCoreUITransaction.UpdateLayerKeyRendererWork]
//   - [PKGCoreUITransaction.InitWithThemeUseAX]
type PKGCoreUITransaction struct {
	objectivec.Object
}

// PKGCoreUITransactionFromID constructs a [PKGCoreUITransaction] from an objc.ID.
func PKGCoreUITransactionFromID(id objc.ID) PKGCoreUITransaction {
	return PKGCoreUITransaction{objectivec.Object{ID: id}}
}

// Ensure PKGCoreUITransaction implements IPKGCoreUITransaction.
var _ IPKGCoreUITransaction = PKGCoreUITransaction{}

// An interface definition for the [PKGCoreUITransaction] class.
//
// # Methods
//
//   - [IPKGCoreUITransaction._layerUpdateKeyForOptions]
//   - [IPKGCoreUITransaction._scheduleRendererWorkMainThreadWork]
//   - [IPKGCoreUITransaction.Commit]
//   - [IPKGCoreUITransaction.UpdateLayerKeyRendererWork]
//   - [IPKGCoreUITransaction.InitWithThemeUseAX]
type IPKGCoreUITransaction interface {
	objectivec.IObject

	// Topic: Methods

	_layerUpdateKeyForOptions(options objectivec.IObject) objectivec.IObject
	_scheduleRendererWorkMainThreadWork(work VoidHandler, work2 VoidHandler)
	Commit()
	UpdateLayerKeyRendererWork(layer objectivec.IObject, key objectivec.IObject, work VoidHandler)
	InitWithThemeUseAX(theme uint32, ax bool) PKGCoreUITransaction
}

// Init initializes the instance.
func (p PKGCoreUITransaction) Init() PKGCoreUITransaction {
	rv := objc.SendIfResponds[PKGCoreUITransaction](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PKGCoreUITransaction) Autorelease() PKGCoreUITransaction {
	rv := objc.SendIfResponds[PKGCoreUITransaction](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPKGCoreUITransaction creates a new PKGCoreUITransaction instance.
func NewPKGCoreUITransaction() PKGCoreUITransaction {
	class := getPKGCoreUITransactionClass()
	rv := objc.SendIfResponds[PKGCoreUITransaction](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPKGCoreUITransactionWithThemeUseAX(theme uint32, ax bool) PKGCoreUITransaction {
	instance := getPKGCoreUITransactionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTheme:useAX:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PKGCoreUITransaction{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTheme:useAX:"), theme, ax)
	return PKGCoreUITransactionFromID(rv)
}

func (p PKGCoreUITransaction) _layerUpdateKeyForOptions(options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_layerUpdateKeyForOptions:"), options)
	return objectivec.Object{ID: rv}
}

// LayerUpdateKeyForOptions is an exported wrapper for the private method _layerUpdateKeyForOptions.
func (p PKGCoreUITransaction) LayerUpdateKeyForOptions(options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_layerUpdateKeyForOptions:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_layerUpdateKeyForOptions:"}
		return nil, err
	}
	return p._layerUpdateKeyForOptions(options), nil
}

// CanLayerUpdateKeyForOptions reports whether the receiver responds to the private selector _layerUpdateKeyForOptions:.
func (p PKGCoreUITransaction) CanLayerUpdateKeyForOptions() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_layerUpdateKeyForOptions:"))
}
func (p PKGCoreUITransaction) _scheduleRendererWorkMainThreadWork(work VoidHandler, work2 VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(work)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(work2)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_scheduleRendererWork:mainThreadWork:"), _block0, _block1)
}

// ScheduleRendererWorkMainThreadWork is an exported wrapper for the private method _scheduleRendererWorkMainThreadWork.
func (p PKGCoreUITransaction) ScheduleRendererWorkMainThreadWork(work VoidHandler, work2 VoidHandler) error {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_scheduleRendererWork:mainThreadWork:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_scheduleRendererWork:mainThreadWork:"}
		return err
	}
	p._scheduleRendererWorkMainThreadWork(work, work2)
	return nil
}

// CanScheduleRendererWorkMainThreadWork reports whether the receiver responds to the private selector _scheduleRendererWork:mainThreadWork:.
func (p PKGCoreUITransaction) CanScheduleRendererWorkMainThreadWork() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_scheduleRendererWork:mainThreadWork:"))
}
func (p PKGCoreUITransaction) Commit() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("commit"))
}
func (p PKGCoreUITransaction) UpdateLayerKeyRendererWork(layer objectivec.IObject, key objectivec.IObject, work VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(work)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("updateLayer:key:rendererWork:"), layer, key, _block2)
}
func (p PKGCoreUITransaction) InitWithThemeUseAX(theme uint32, ax bool) PKGCoreUITransaction {
	rv := objc.SendIfResponds[PKGCoreUITransaction](p.ID, objc.Sel("initWithTheme:useAX:"), theme, ax)
	return rv
}

// _scheduleRendererWorkMainThreadWorkSync is a synchronous wrapper around [PKGCoreUITransaction._scheduleRendererWorkMainThreadWork].
// It blocks until the completion handler fires or the context is cancelled.
func (p PKGCoreUITransaction) _scheduleRendererWorkMainThreadWorkSync(ctx context.Context, work VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	p._scheduleRendererWorkMainThreadWork(work, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// UpdateLayerKeyRendererWorkSync is a synchronous wrapper around [PKGCoreUITransaction.UpdateLayerKeyRendererWork].
// It blocks until the completion handler fires or the context is cancelled.
func (p PKGCoreUITransaction) UpdateLayerKeyRendererWorkSync(ctx context.Context, layer objectivec.IObject, key objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.UpdateLayerKeyRendererWork(layer, key, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
