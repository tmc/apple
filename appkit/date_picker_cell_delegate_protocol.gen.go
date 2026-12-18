// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of optional methods implemented by delegates of [NSDatePickerCell](<https://developer.apple.com/documentation/AppKit/NSDatePickerCell>) objects.
//
// See: https://developer.apple.com/documentation/AppKit/NSDatePickerCellDelegate
type NSDatePickerCellDelegate interface {
	objectivec.IObject
}

// NSDatePickerCellDelegateObject wraps an existing Objective-C object that conforms to the NSDatePickerCellDelegate protocol.
type NSDatePickerCellDelegateObject struct {
	objectivec.Object
}

func (o NSDatePickerCellDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSDatePickerCellDelegateObjectFromID constructs a [NSDatePickerCellDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSDatePickerCellDelegateObjectFromID(id objc.ID) NSDatePickerCellDelegateObject {
	return NSDatePickerCellDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// The delegate receives this message each time the user attempts to change
// the receiver’s value, allowing the delegate the opportunity to override
// the change.
//
// datePickerCell: The cell that sent the message.
//
// proposedDateValue: On input, contains the proposed new date. The delegate may change this
// value before returning.
//
// proposedTimeInterval: On input, contains the proposed new time interval. The delegate may change
// this value before returning.
//
// # Discussion
//
// When returning a new `proposedDateValue`, the [NSDate] instance should be
// autoreleased, and the `proposedDateValue` should not be released by the
// delegate.
//
// The `proposedDateValue` and `proposedTimeInterval` are guaranteed to lie
// between the dates returned by [NSDatePickerCell.MinDate] and
// [NSDatePickerCell.MaxDate]. If you modify these values, you should ensure
// that the new values are within the appropriate range.
//
// See: https://developer.apple.com/documentation/AppKit/NSDatePickerCellDelegate/datePickerCell(_:validateProposedDateValue:timeInterval:)
func (o NSDatePickerCellDelegateObject) DatePickerCellValidateProposedDateValueTimeInterval(datePickerCell INSDatePickerCell, proposedDateValue *foundation.NSDate, proposedTimeInterval *foundation.NSTimeInterval) {
	objc.Send[struct{}](o.ID, objc.Sel("datePickerCell:validateProposedDateValue:timeInterval:"), datePickerCell, unsafe.Pointer(proposedDateValue), unsafe.Pointer(proposedTimeInterval))
}

// NSDatePickerCellDelegateConfig holds optional typed callbacks for [NSDatePickerCellDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsdatepickercelldelegate
type NSDatePickerCellDelegateConfig struct {

	// Content Validation
	// DatePickerCellValidateProposedDateValueTimeInterval — The delegate receives this message each time the user attempts to change the receiver’s value, allowing the delegate the opportunity to override the change.
	DatePickerCellValidateProposedDateValueTimeInterval func(datePickerCell NSDatePickerCell, proposedDateValue *foundation.NSDate, proposedTimeInterval *foundation.NSTimeInterval)
}

// NewNSDatePickerCellDelegate creates an Objective-C object implementing the [NSDatePickerCellDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSDatePickerCellDelegateObject] satisfies the [NSDatePickerCellDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsdatepickercelldelegate
func NewNSDatePickerCellDelegate(config NSDatePickerCellDelegateConfig) NSDatePickerCellDelegateObject {
	instance, err := delegateClassNSDatePickerCellDelegate.New(&config, []bool{
		config.DatePickerCellValidateProposedDateValueTimeInterval != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSDatePickerCellDelegate: %v", err))
	}
	return NSDatePickerCellDelegateObjectFromID(instance)
}

// delegateClassNSDatePickerCellDelegate holds the Objective-C classes behind
// [NewNSDatePickerCellDelegate]. Its methods are shared by every object and find the
// object's [NSDatePickerCellDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSDatePickerCellDelegate = objc.NewDelegateClass("NSDatePickerCellDelegate",
	objc.DelegateMethod{
		Selector: "datePickerCell:validateProposedDateValue:timeInterval:",
		Fn: func(self objc.ID, _cmd objc.SEL, datePickerCellID objc.ID, proposedDateValueID objc.ID, proposedTimeInterval *foundation.NSTimeInterval) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSDatePickerCellDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DatePickerCellValidateProposedDateValueTimeInterval == nil {
				return
			}
			fn := _delegateConfig.DatePickerCellValidateProposedDateValueTimeInterval
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSDatePickerCellDelegate", "datePickerCell:validateProposedDateValue:timeInterval:")
				}
			}()
			datePickerCell := NSDatePickerCellFromID(datePickerCellID)
			proposedDateValueValue := foundation.NSDateFromID(proposedDateValueID)
			proposedDateValue := &proposedDateValueValue
			fn(datePickerCell, proposedDateValue, proposedTimeInterval)
			_delegateDone = true
		},
	},
)
