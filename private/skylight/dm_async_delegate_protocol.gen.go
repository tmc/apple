// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// DMAsyncDelegate protocol.
type DMAsyncDelegate interface {
	objectivec.IObject

	// DmAsyncFinishedForDiskMainErrorDetailErrorDictionary protocol.
	DmAsyncFinishedForDiskMainErrorDetailErrorDictionary(disk DADiskRef, mainError int32, detailError int32, dictionary objectivec.IObject)

	// DmAsyncMessageForDiskStringDictionary protocol.
	DmAsyncMessageForDiskStringDictionary(disk DADiskRef, string_ objectivec.IObject, dictionary objectivec.IObject)

	// DmAsyncProgressForDiskBarberPolePercent protocol.
	DmAsyncProgressForDiskBarberPolePercent(disk DADiskRef, pole bool, percent float32)

	// DmAsyncStartedForDisk protocol.
	DmAsyncStartedForDisk(disk DADiskRef)

	// DmInterruptibilityChanged protocol.
	DmInterruptibilityChanged(changed bool)
}

// DMAsyncDelegateObject wraps an existing Objective-C object that conforms to the DMAsyncDelegate protocol.
type DMAsyncDelegateObject struct {
	objectivec.Object
}

func (o DMAsyncDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// DMAsyncDelegateObjectFromID constructs a [DMAsyncDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DMAsyncDelegateObjectFromID(id objc.ID) DMAsyncDelegateObject {
	return DMAsyncDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DMAsyncDelegateObject) DmAsyncFinishedForDiskMainErrorDetailErrorDictionary(disk DADiskRef, mainError int32, detailError int32, dictionary objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dmAsyncFinishedForDisk:mainError:detailError:dictionary:"), disk, mainError, detailError, dictionary)
}
func (o DMAsyncDelegateObject) DmAsyncMessageForDiskStringDictionary(disk DADiskRef, string_ objectivec.IObject, dictionary objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dmAsyncMessageForDisk:string:dictionary:"), disk, string_, dictionary)
}
func (o DMAsyncDelegateObject) DmAsyncProgressForDiskBarberPolePercent(disk DADiskRef, pole bool, percent float32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dmAsyncProgressForDisk:barberPole:percent:"), disk, pole, percent)
}
func (o DMAsyncDelegateObject) DmAsyncStartedForDisk(disk DADiskRef) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dmAsyncStartedForDisk:"), disk)
}
func (o DMAsyncDelegateObject) DmInterruptibilityChanged(changed bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dmInterruptibilityChanged:"), changed)
}

// DMAsyncDelegateConfig holds optional typed callbacks for [DMAsyncDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type DMAsyncDelegateConfig struct {

	// Other Methods
	DmAsyncFinishedForDiskMainErrorDetailErrorDictionary func(disk DADiskRef, mainError int, detailError int, dictionary objectivec.IObject)
	DmAsyncMessageForDiskStringDictionary                func(disk DADiskRef, string_ objectivec.IObject, dictionary objectivec.IObject)
	DmAsyncProgressForDiskBarberPolePercent              func(disk DADiskRef, pole bool, percent float32)
	DmAsyncStartedForDisk                                func(disk DADiskRef)
	DmInterruptibilityChanged                            func(changed bool)
}

// NewDMAsyncDelegate creates an Objective-C object implementing the [DMAsyncDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [DMAsyncDelegateObject] satisfies the [DMAsyncDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewDMAsyncDelegate(config DMAsyncDelegateConfig) DMAsyncDelegateObject {
	instance, err := delegateClassDMAsyncDelegate.New(&config, []bool{
		config.DmAsyncFinishedForDiskMainErrorDetailErrorDictionary != nil,
		config.DmAsyncMessageForDiskStringDictionary != nil,
		config.DmAsyncProgressForDiskBarberPolePercent != nil,
		config.DmAsyncStartedForDisk != nil,
		config.DmInterruptibilityChanged != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewDMAsyncDelegate: %v", err))
	}
	return DMAsyncDelegateObjectFromID(instance)
}

// delegateClassDMAsyncDelegate holds the Objective-C classes behind
// [NewDMAsyncDelegate]. Its methods are shared by every object and find the
// object's [DMAsyncDelegateConfig] with [objc.DelegateConfig].
var delegateClassDMAsyncDelegate = objc.NewDelegateClass("DMAsyncDelegate",
	objc.DelegateMethod{
		Selector: "dmAsyncFinishedForDisk:mainError:detailError:dictionary:",
		Fn: func(self objc.ID, _cmd objc.SEL, disk DADiskRef, mainError int, detailError int, dictionaryID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DMAsyncDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DmAsyncFinishedForDiskMainErrorDetailErrorDictionary == nil {
				return
			}
			fn := _delegateConfig.DmAsyncFinishedForDiskMainErrorDetailErrorDictionary
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DMAsyncDelegate", "dmAsyncFinishedForDisk:mainError:detailError:dictionary:")
				}
			}()
			dictionary := objectivec.ObjectFromID(dictionaryID)
			fn(disk, mainError, detailError, dictionary)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "dmAsyncMessageForDisk:string:dictionary:",
		Fn: func(self objc.ID, _cmd objc.SEL, disk DADiskRef, string_ID objc.ID, dictionaryID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DMAsyncDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DmAsyncMessageForDiskStringDictionary == nil {
				return
			}
			fn := _delegateConfig.DmAsyncMessageForDiskStringDictionary
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DMAsyncDelegate", "dmAsyncMessageForDisk:string:dictionary:")
				}
			}()
			string_ := objectivec.ObjectFromID(string_ID)
			dictionary := objectivec.ObjectFromID(dictionaryID)
			fn(disk, string_, dictionary)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "dmAsyncProgressForDisk:barberPole:percent:",
		Fn: func(self objc.ID, _cmd objc.SEL, disk DADiskRef, pole bool, percent float32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DMAsyncDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DmAsyncProgressForDiskBarberPolePercent == nil {
				return
			}
			fn := _delegateConfig.DmAsyncProgressForDiskBarberPolePercent
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DMAsyncDelegate", "dmAsyncProgressForDisk:barberPole:percent:")
				}
			}()
			fn(disk, pole, percent)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "dmAsyncStartedForDisk:",
		Fn: func(self objc.ID, _cmd objc.SEL, disk DADiskRef) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DMAsyncDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DmAsyncStartedForDisk == nil {
				return
			}
			fn := _delegateConfig.DmAsyncStartedForDisk
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DMAsyncDelegate", "dmAsyncStartedForDisk:")
				}
			}()
			fn(disk)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "dmInterruptibilityChanged:",
		Fn: func(self objc.ID, _cmd objc.SEL, changed bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DMAsyncDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DmInterruptibilityChanged == nil {
				return
			}
			fn := _delegateConfig.DmInterruptibilityChanged
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DMAsyncDelegate", "dmInterruptibilityChanged:")
				}
			}()
			fn(changed)
			_delegateDone = true
		},
	},
)
