// Code generated from Apple documentation for hiservices. DO NOT EDIT.

package hiservices

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [HIRunLoopUtilities] class.
var (
	_HIRunLoopUtilitiesClass     HIRunLoopUtilitiesClass
	_HIRunLoopUtilitiesClassOnce sync.Once
)

func getHIRunLoopUtilitiesClass() HIRunLoopUtilitiesClass {
	_HIRunLoopUtilitiesClassOnce.Do(func() {
		_HIRunLoopUtilitiesClass = HIRunLoopUtilitiesClass{class: objc.GetClass("HIRunLoopUtilities")}
	})
	return _HIRunLoopUtilitiesClass
}

// GetHIRunLoopUtilitiesClass returns the class object for HIRunLoopUtilities.
func GetHIRunLoopUtilitiesClass() HIRunLoopUtilitiesClass {
	return getHIRunLoopUtilitiesClass()
}

type HIRunLoopUtilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (hc HIRunLoopUtilitiesClass) Class() objc.Class {
	return hc.class
}

// Alloc allocates memory for a new instance of the class.
func (hc HIRunLoopUtilitiesClass) Alloc() HIRunLoopUtilities {
	rv := objc.SendIfResponds[HIRunLoopUtilities](objc.ID(hc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [HIRunLoopUtilities._blockQueueDepth]
type HIRunLoopUtilities struct {
	objectivec.Object
}

// HIRunLoopUtilitiesFromID constructs a [HIRunLoopUtilities] from an objc.ID.
func HIRunLoopUtilitiesFromID(id objc.ID) HIRunLoopUtilities {
	return HIRunLoopUtilities{objectivec.Object{ID: id}}
}

// Ensure HIRunLoopUtilities implements IHIRunLoopUtilities.
var _ IHIRunLoopUtilities = HIRunLoopUtilities{}

// An interface definition for the [HIRunLoopUtilities] class.
//
// # Methods
//
//   - [IHIRunLoopUtilities._blockQueueDepth]
type IHIRunLoopUtilities interface {
	objectivec.IObject

	// Topic: Methods

	_blockQueueDepth() uint32
}

// Init initializes the instance.
func (h HIRunLoopUtilities) Init() HIRunLoopUtilities {
	rv := objc.SendIfResponds[HIRunLoopUtilities](h.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (h HIRunLoopUtilities) Autorelease() HIRunLoopUtilities {
	rv := objc.SendIfResponds[HIRunLoopUtilities](h.ID, objc.Sel("autorelease"))
	return rv
}

// NewHIRunLoopUtilities creates a new HIRunLoopUtilities instance.
func NewHIRunLoopUtilities() HIRunLoopUtilities {
	class := getHIRunLoopUtilitiesClass()
	rv := objc.SendIfResponds[HIRunLoopUtilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (h HIRunLoopUtilities) _blockQueueDepth() uint32 {
	rv := objc.SendIfResponds[uint32](h.ID, objc.Sel("_blockQueueDepth"))
	return rv
}

// BlockQueueDepth is an exported wrapper for the private method _blockQueueDepth.
func (h HIRunLoopUtilities) BlockQueueDepth() (uint32, error) {
	if !objc.RespondsToSelector(h.ID, objc.Sel("_blockQueueDepth")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_blockQueueDepth"}
		return 0, err
	}
	return h._blockQueueDepth(), nil
}

// CanBlockQueueDepth reports whether the receiver responds to the private selector _blockQueueDepth.
func (h HIRunLoopUtilities) CanBlockQueueDepth() bool {
	return objc.RespondsToSelector(h.ID, objc.Sel("_blockQueueDepth"))
}

func (_HIRunLoopUtilitiesClass HIRunLoopUtilitiesClass) _currentRunLoopMode() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_HIRunLoopUtilitiesClass.class), objc.Sel("_currentRunLoopMode"))
	return objectivec.Object{ID: rv}
}

// CurrentRunLoopMode is an exported wrapper for the private method _currentRunLoopMode.
func (_HIRunLoopUtilitiesClass HIRunLoopUtilitiesClass) CurrentRunLoopMode() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_HIRunLoopUtilitiesClass.class), objc.Sel("_currentRunLoopMode")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_currentRunLoopMode"}
		return nil, err
	}
	return _HIRunLoopUtilitiesClass._currentRunLoopMode(), nil
}

// CanCurrentRunLoopMode reports whether the receiver responds to the private selector _currentRunLoopMode.
func (_HIRunLoopUtilitiesClass HIRunLoopUtilitiesClass) CanCurrentRunLoopMode() bool {
	return objc.RespondsToSelector(objc.ID(_HIRunLoopUtilitiesClass.class), objc.Sel("_currentRunLoopMode"))
}
func (_HIRunLoopUtilitiesClass HIRunLoopUtilitiesClass) AddRunLoopModesForDeferredActions(actions objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_HIRunLoopUtilitiesClass.class), objc.Sel("addRunLoopModesForDeferredActions:"), actions)
}
func (_HIRunLoopUtilitiesClass HIRunLoopUtilitiesClass) DeferActions(actions VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(actions)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_HIRunLoopUtilitiesClass.class), objc.Sel("deferActions:"), _block0)
}

// DeferActionsSync is a synchronous wrapper around [HIRunLoopUtilities.DeferActions].
// It blocks until the completion handler fires or the context is cancelled.
func (hc HIRunLoopUtilitiesClass) DeferActionsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	hc.DeferActions(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
