// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of methods that a candidate list item delegate uses to enable selection state and list visibility.
//
// See: https://developer.apple.com/documentation/AppKit/NSCandidateListTouchBarItemDelegate
type NSCandidateListTouchBarItemDelegate interface {
	objectivec.IObject
}

// NSCandidateListTouchBarItemDelegateObject wraps an existing Objective-C object that conforms to the NSCandidateListTouchBarItemDelegate protocol.
type NSCandidateListTouchBarItemDelegateObject struct {
	objectivec.Object
}

func (o NSCandidateListTouchBarItemDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSCandidateListTouchBarItemDelegateObjectFromID constructs a [NSCandidateListTouchBarItemDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSCandidateListTouchBarItemDelegateObjectFromID(id objc.ID) NSCandidateListTouchBarItemDelegateObject {
	return NSCandidateListTouchBarItemDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that the user has started touching one of the candidates
// in the candidate list item.
//
// anItem: The candidate list bar item that the user is interacting with.
//
// index: The index of the candidate that the user is currently touching.
//
// See: https://developer.apple.com/documentation/AppKit/NSCandidateListTouchBarItemDelegate/candidateListTouchBarItem(_:beginSelectingCandidateAt:)
func (o NSCandidateListTouchBarItemDelegateObject) CandidateListTouchBarItemBeginSelectingCandidateAtIndex(anItem INSCandidateListTouchBarItem, index int) {
	objc.Send[struct{}](o.ID, objc.Sel("candidateListTouchBarItem:beginSelectingCandidateAtIndex:"), anItem, index)
}

// Tells the delegate that user has moved from touching one candidate in the
// candidate list item to another.
//
// anItem: The candidate list item that the user is interacting with.
//
// previousIndex: The index of the candidate that the user was previously touching.
//
// index: The index of the candidate that the user is currently touching.
//
// See: https://developer.apple.com/documentation/AppKit/NSCandidateListTouchBarItemDelegate/candidateListTouchBarItem(_:changeSelectionFromCandidateAt:to:)
func (o NSCandidateListTouchBarItemDelegateObject) CandidateListTouchBarItemChangeSelectionFromCandidateAtIndexToIndex(anItem INSCandidateListTouchBarItem, previousIndex int, index int) {
	objc.Send[struct{}](o.ID, objc.Sel("candidateListTouchBarItem:changeSelectionFromCandidateAtIndex:toIndex:"), anItem, previousIndex, index)
}

// Tells the delegate that a user has stopped touching candidates in the
// candidate list item.
//
// anItem: The candidate list item that the user is interacting with.
//
// index: The index of the candidate that the user was touching when they lifted
// their finger.
//
// # Discussion
//
// If `index` is equal to [NSNotFound] then the user didn’t select a
// candidate.
//
// See: https://developer.apple.com/documentation/AppKit/NSCandidateListTouchBarItemDelegate/candidateListTouchBarItem(_:endSelectingCandidateAt:)
func (o NSCandidateListTouchBarItemDelegateObject) CandidateListTouchBarItemEndSelectingCandidateAtIndex(anItem INSCandidateListTouchBarItem, index int) {
	objc.Send[struct{}](o.ID, objc.Sel("candidateListTouchBarItem:endSelectingCandidateAtIndex:"), anItem, index)
}

// Tells the delegate that the visibility of the candidate list has changed.
//
// anItem: The candidate list item whose candidate list’s visibility has changed.
//
// isVisible: A Boolean value that specifies whether or not the candidate list is
// visible. If true then the candidate list is visible, false otherwise.
//
// See: https://developer.apple.com/documentation/AppKit/NSCandidateListTouchBarItemDelegate/candidateListTouchBarItem(_:changedCandidateListVisibility:)
func (o NSCandidateListTouchBarItemDelegateObject) CandidateListTouchBarItemChangedCandidateListVisibility(anItem INSCandidateListTouchBarItem, isVisible bool) {
	objc.Send[struct{}](o.ID, objc.Sel("candidateListTouchBarItem:changedCandidateListVisibility:"), anItem, isVisible)
}

// NSCandidateListTouchBarItemDelegateConfig holds optional typed callbacks for [NSCandidateListTouchBarItemDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nscandidatelisttouchbaritemdelegate
type NSCandidateListTouchBarItemDelegateConfig struct {

	// Handling visibility changes
	// CandidateListTouchBarItemChangedCandidateListVisibility — Tells the delegate that the visibility of the candidate list has changed.
	CandidateListTouchBarItemChangedCandidateListVisibility func(anItem NSCandidateListTouchBarItem, isVisible bool)

	// Other Methods
	// CandidateListTouchBarItemBeginSelectingCandidateAtIndex — Tells the delegate that the user has started touching one of the candidates in the candidate list item.
	CandidateListTouchBarItemBeginSelectingCandidateAtIndex func(anItem NSCandidateListTouchBarItem, index int)
	// CandidateListTouchBarItemChangeSelectionFromCandidateAtIndexToIndex — Tells the delegate that user has moved from touching one candidate in the candidate list item to another.
	CandidateListTouchBarItemChangeSelectionFromCandidateAtIndexToIndex func(anItem NSCandidateListTouchBarItem, previousIndex int, index int)
	// CandidateListTouchBarItemEndSelectingCandidateAtIndex — Tells the delegate that a user has stopped touching candidates in the candidate list item.
	CandidateListTouchBarItemEndSelectingCandidateAtIndex func(anItem NSCandidateListTouchBarItem, index int)
}

// NewNSCandidateListTouchBarItemDelegate creates an Objective-C object implementing the [NSCandidateListTouchBarItemDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSCandidateListTouchBarItemDelegateObject] satisfies the [NSCandidateListTouchBarItemDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nscandidatelisttouchbaritemdelegate
func NewNSCandidateListTouchBarItemDelegate(config NSCandidateListTouchBarItemDelegateConfig) NSCandidateListTouchBarItemDelegateObject {
	instance, err := delegateClassNSCandidateListTouchBarItemDelegate.New(&config, []bool{
		config.CandidateListTouchBarItemBeginSelectingCandidateAtIndex != nil,
		config.CandidateListTouchBarItemChangeSelectionFromCandidateAtIndexToIndex != nil,
		config.CandidateListTouchBarItemEndSelectingCandidateAtIndex != nil,
		config.CandidateListTouchBarItemChangedCandidateListVisibility != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSCandidateListTouchBarItemDelegate: %v", err))
	}
	return NSCandidateListTouchBarItemDelegateObjectFromID(instance)
}

// delegateClassNSCandidateListTouchBarItemDelegate holds the Objective-C classes behind
// [NewNSCandidateListTouchBarItemDelegate]. Its methods are shared by every object and find the
// object's [NSCandidateListTouchBarItemDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSCandidateListTouchBarItemDelegate = objc.NewDelegateClass("NSCandidateListTouchBarItemDelegate",
	objc.DelegateMethod{
		Selector: "candidateListTouchBarItem:beginSelectingCandidateAtIndex:",
		Fn: func(self objc.ID, _cmd objc.SEL, anItemID objc.ID, index int) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCandidateListTouchBarItemDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CandidateListTouchBarItemBeginSelectingCandidateAtIndex == nil {
				return
			}
			fn := _delegateConfig.CandidateListTouchBarItemBeginSelectingCandidateAtIndex
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCandidateListTouchBarItemDelegate", "candidateListTouchBarItem:beginSelectingCandidateAtIndex:")
				}
			}()
			anItem := NSCandidateListTouchBarItemFromID(anItemID)
			fn(anItem, index)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "candidateListTouchBarItem:changeSelectionFromCandidateAtIndex:toIndex:",
		Fn: func(self objc.ID, _cmd objc.SEL, anItemID objc.ID, previousIndex int, index int) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCandidateListTouchBarItemDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CandidateListTouchBarItemChangeSelectionFromCandidateAtIndexToIndex == nil {
				return
			}
			fn := _delegateConfig.CandidateListTouchBarItemChangeSelectionFromCandidateAtIndexToIndex
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCandidateListTouchBarItemDelegate", "candidateListTouchBarItem:changeSelectionFromCandidateAtIndex:toIndex:")
				}
			}()
			anItem := NSCandidateListTouchBarItemFromID(anItemID)
			fn(anItem, previousIndex, index)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "candidateListTouchBarItem:endSelectingCandidateAtIndex:",
		Fn: func(self objc.ID, _cmd objc.SEL, anItemID objc.ID, index int) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCandidateListTouchBarItemDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CandidateListTouchBarItemEndSelectingCandidateAtIndex == nil {
				return
			}
			fn := _delegateConfig.CandidateListTouchBarItemEndSelectingCandidateAtIndex
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCandidateListTouchBarItemDelegate", "candidateListTouchBarItem:endSelectingCandidateAtIndex:")
				}
			}()
			anItem := NSCandidateListTouchBarItemFromID(anItemID)
			fn(anItem, index)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "candidateListTouchBarItem:changedCandidateListVisibility:",
		Fn: func(self objc.ID, _cmd objc.SEL, anItemID objc.ID, isVisible bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCandidateListTouchBarItemDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CandidateListTouchBarItemChangedCandidateListVisibility == nil {
				return
			}
			fn := _delegateConfig.CandidateListTouchBarItemChangedCandidateListVisibility
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCandidateListTouchBarItemDelegate", "candidateListTouchBarItem:changedCandidateListVisibility:")
				}
			}()
			anItem := NSCandidateListTouchBarItemFromID(anItemID)
			fn(anItem, isVisible)
			_delegateDone = true
		},
	},
)
