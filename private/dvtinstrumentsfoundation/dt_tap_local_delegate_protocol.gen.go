// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// DTTapLocalDelegate protocol.
type DTTapLocalDelegate interface {
	objectivec.IObject

	// CanFetchWhileArchiving protocol.
	CanFetchWhileArchiving() bool

	// FetchDataForReasonBlock protocol.
	FetchDataForReasonBlock(reason uint64, block DTTapMemoBoolHandler)

	// Pause protocol.
	Pause()

	// SetTap protocol.
	SetTap(tap objectivec.IObject)

	// Start protocol.
	Start()

	// Stop protocol.
	Stop()

	// Unpause protocol.
	Unpause()

	// ValidateConfig protocol.
	ValidateConfig() objectivec.IObject
}

// DTTapLocalDelegateObject wraps an existing Objective-C object that conforms to the DTTapLocalDelegate protocol.
type DTTapLocalDelegateObject struct {
	objectivec.Object
}

func (o DTTapLocalDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTTapLocalDelegateObjectFromID constructs a [DTTapLocalDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTTapLocalDelegateObjectFromID(id objc.ID) DTTapLocalDelegateObject {
	return DTTapLocalDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTTapLocalDelegateObject) CanFetchWhileArchiving() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("canFetchWhileArchiving"))
	return rv
}
func (o DTTapLocalDelegateObject) FetchDataForReasonBlock(reason uint64, block DTTapMemoBoolHandler) {
	_block1, _cleanup1 := NewDTTapMemoBoolBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetchDataForReason:block:"), reason, objc.ID(_block1))
}
func (o DTTapLocalDelegateObject) Pause() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pause"))
}
func (o DTTapLocalDelegateObject) SetTap(tap objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTap:"), tap)
}
func (o DTTapLocalDelegateObject) Start() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("start"))
}
func (o DTTapLocalDelegateObject) Stop() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stop"))
}
func (o DTTapLocalDelegateObject) Unpause() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("unpause"))
}
func (o DTTapLocalDelegateObject) ValidateConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("validateConfig"))
	return objectivec.Object{ID: rv}
}

// DTTapLocalDelegateConfig holds optional typed callbacks for [DTTapLocalDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type DTTapLocalDelegateConfig struct {

	// Other Methods
	CanFetchWhileArchiving func() bool
	Pause                  func()
	SetTap                 func(tap objectivec.IObject)
	Start                  func()
	Stop                   func()
	Unpause                func()
}

// NewDTTapLocalDelegate creates an Objective-C object implementing the [DTTapLocalDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [DTTapLocalDelegateObject] satisfies the [DTTapLocalDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewDTTapLocalDelegate(config DTTapLocalDelegateConfig) DTTapLocalDelegateObject {
	instance, err := delegateClassDTTapLocalDelegate.New(&config, []bool{
		config.CanFetchWhileArchiving != nil,
		config.Pause != nil,
		config.SetTap != nil,
		config.Start != nil,
		config.Stop != nil,
		config.Unpause != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewDTTapLocalDelegate: %v", err))
	}
	return DTTapLocalDelegateObjectFromID(instance)
}

// delegateClassDTTapLocalDelegate holds the Objective-C classes behind
// [NewDTTapLocalDelegate]. Its methods are shared by every object and find the
// object's [DTTapLocalDelegateConfig] with [objc.DelegateConfig].
var delegateClassDTTapLocalDelegate = objc.NewDelegateClass("DTTapLocalDelegate",
	objc.DelegateMethod{
		Selector: "canFetchWhileArchiving",
		Fn: func(self objc.ID, _cmd objc.SEL) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapLocalDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CanFetchWhileArchiving == nil {
				return
			}
			fn := _delegateConfig.CanFetchWhileArchiving
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapLocalDelegate", "canFetchWhileArchiving")
				}
			}()
			_delegateResult = fn()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "pause",
		Fn: func(self objc.ID, _cmd objc.SEL) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapLocalDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.Pause == nil {
				return
			}
			fn := _delegateConfig.Pause
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapLocalDelegate", "pause")
				}
			}()
			fn()
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "setTap:",
		Fn: func(self objc.ID, _cmd objc.SEL, tapID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapLocalDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SetTap == nil {
				return
			}
			fn := _delegateConfig.SetTap
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapLocalDelegate", "setTap:")
				}
			}()
			tap := objectivec.ObjectFromID(tapID)
			fn(tap)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "start",
		Fn: func(self objc.ID, _cmd objc.SEL) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapLocalDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.Start == nil {
				return
			}
			fn := _delegateConfig.Start
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapLocalDelegate", "start")
				}
			}()
			fn()
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "stop",
		Fn: func(self objc.ID, _cmd objc.SEL) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapLocalDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.Stop == nil {
				return
			}
			fn := _delegateConfig.Stop
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapLocalDelegate", "stop")
				}
			}()
			fn()
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "unpause",
		Fn: func(self objc.ID, _cmd objc.SEL) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapLocalDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.Unpause == nil {
				return
			}
			fn := _delegateConfig.Unpause
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapLocalDelegate", "unpause")
				}
			}()
			fn()
			_delegateDone = true
		},
	},
)
