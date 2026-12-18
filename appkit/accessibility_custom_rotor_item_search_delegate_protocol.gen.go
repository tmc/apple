// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A delegate for a custom rotor that finds the next item result after performing a search with the specified search parameters.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityCustomRotorItemSearchDelegate
type NSAccessibilityCustomRotorItemSearchDelegate interface {
	objectivec.IObject

	// Performs a search with the specified search parameters and returns the item result.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityCustomRotorItemSearchDelegate/rotor(_:resultFor:)
	RotorResultForSearchParameters(rotor INSAccessibilityCustomRotor, searchParameters INSAccessibilityCustomRotorSearchParameters) INSAccessibilityCustomRotorItemResult
}

// NSAccessibilityCustomRotorItemSearchDelegateObject wraps an existing Objective-C object that conforms to the NSAccessibilityCustomRotorItemSearchDelegate protocol.
type NSAccessibilityCustomRotorItemSearchDelegateObject struct {
	objectivec.Object
}

func (o NSAccessibilityCustomRotorItemSearchDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSAccessibilityCustomRotorItemSearchDelegateObjectFromID constructs a [NSAccessibilityCustomRotorItemSearchDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSAccessibilityCustomRotorItemSearchDelegateObjectFromID(id objc.ID) NSAccessibilityCustomRotorItemSearchDelegateObject {
	return NSAccessibilityCustomRotorItemSearchDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Performs a search with the specified search parameters and returns the item
// result.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityCustomRotorItemSearchDelegate/rotor(_:resultFor:)
func (o NSAccessibilityCustomRotorItemSearchDelegateObject) RotorResultForSearchParameters(rotor INSAccessibilityCustomRotor, searchParameters INSAccessibilityCustomRotorSearchParameters) INSAccessibilityCustomRotorItemResult {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("rotor:resultForSearchParameters:"), rotor, searchParameters)
	return NSAccessibilityCustomRotorItemResultFromID(rv)
}

// NSAccessibilityCustomRotorItemSearchDelegateConfig holds optional typed callbacks for [NSAccessibilityCustomRotorItemSearchDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsaccessibilitycustomrotoritemsearchdelegate
type NSAccessibilityCustomRotorItemSearchDelegateConfig struct {

	// Other Methods
	// RotorResultForSearchParameters — Performs a search with the specified search parameters and returns the item result.
	RotorResultForSearchParameters func(rotor NSAccessibilityCustomRotor, searchParameters NSAccessibilityCustomRotorSearchParameters) NSAccessibilityCustomRotorItemResult
}

// NewNSAccessibilityCustomRotorItemSearchDelegate creates an Objective-C object implementing the [NSAccessibilityCustomRotorItemSearchDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSAccessibilityCustomRotorItemSearchDelegateObject] satisfies the [NSAccessibilityCustomRotorItemSearchDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsaccessibilitycustomrotoritemsearchdelegate
func NewNSAccessibilityCustomRotorItemSearchDelegate(config NSAccessibilityCustomRotorItemSearchDelegateConfig) NSAccessibilityCustomRotorItemSearchDelegateObject {
	instance, err := delegateClassNSAccessibilityCustomRotorItemSearchDelegate.New(&config, []bool{
		config.RotorResultForSearchParameters != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSAccessibilityCustomRotorItemSearchDelegate: %v", err))
	}
	return NSAccessibilityCustomRotorItemSearchDelegateObjectFromID(instance)
}

// delegateClassNSAccessibilityCustomRotorItemSearchDelegate holds the Objective-C classes behind
// [NewNSAccessibilityCustomRotorItemSearchDelegate]. Its methods are shared by every object and find the
// object's [NSAccessibilityCustomRotorItemSearchDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSAccessibilityCustomRotorItemSearchDelegate = objc.NewDelegateClass("NSAccessibilityCustomRotorItemSearchDelegate",
	objc.DelegateMethod{
		Selector: "rotor:resultForSearchParameters:",
		Fn: func(self objc.ID, _cmd objc.SEL, rotorID objc.ID, searchParametersID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSAccessibilityCustomRotorItemSearchDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RotorResultForSearchParameters == nil {
				return
			}
			fn := _delegateConfig.RotorResultForSearchParameters
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSAccessibilityCustomRotorItemSearchDelegate", "rotor:resultForSearchParameters:")
				}
			}()
			rotor := NSAccessibilityCustomRotorFromID(rotorID)
			searchParameters := NSAccessibilityCustomRotorSearchParametersFromID(searchParametersID)
			_delegateResult = fn(rotor, searchParameters).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
)
