// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The optional methods implemented by the delegate of a keyed unarchiver.
//
// See: https://developer.apple.com/documentation/Foundation/NSKeyedUnarchiverDelegate
type NSKeyedUnarchiverDelegate interface {
	objectivec.IObject
}

// NSKeyedUnarchiverDelegateObject wraps an existing Objective-C object that conforms to the NSKeyedUnarchiverDelegate protocol.
type NSKeyedUnarchiverDelegateObject struct {
	objectivec.Object
}

func (o NSKeyedUnarchiverDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSKeyedUnarchiverDelegateObjectFromID constructs a [NSKeyedUnarchiverDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSKeyedUnarchiverDelegateObjectFromID(id objc.ID) NSKeyedUnarchiverDelegateObject {
	return NSKeyedUnarchiverDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Informs the delegate that the class with a given name is not available
// during decoding.
//
// unarchiver: An unarchiver for which the receiver is the delegate.
//
// name: The name of the class of an object `unarchiver` is trying to decode.
//
// classNames: An array describing the class hierarchy of the encoded object, where the
// first element is the class name string of the encoded object, the second
// element is the class name of its immediate superclass, and so on.
//
// # Return Value
//
// The class unarchiver should use in place of the class named `name`.
//
// # Discussion
//
// The delegate may, for example, load some code to introduce the class to the
// runtime and return the class, or substitute a different class object. If
// the delegate returns `nil`, unarchiving aborts and the method raises an
// [NSInvalidUnarchiveOperationException].
//
// See: https://developer.apple.com/documentation/Foundation/NSKeyedUnarchiverDelegate/unarchiver(_:cannotDecodeObjectOfClassName:originalClasses:)
func (o NSKeyedUnarchiverDelegateObject) UnarchiverCannotDecodeObjectOfClassNameOriginalClasses(unarchiver INSKeyedUnarchiver, name string, classNames []string) objc.Class {
	rv := objc.Send[objc.Class](o.ID, objc.Sel("unarchiver:cannotDecodeObjectOfClassName:originalClasses:"), unarchiver, objc.String(name), objectivec.StringSliceToNSArray(classNames))
	return rv
}

// Informs the delegate that a given object has been decoded.
//
// unarchiver: An unarchiver for which the receiver is the delegate.
//
// object: The object that has been decoded. `object` may be `nil`.
//
// # Return Value
//
// The object to use in place of `object`. The delegate can either return
// `object` or return a different object to replace the decoded one. In apps
// using ARC, the delegate should only return `nil` if `object` itself is
// `nil`. In apps not using ARC, the delegate can return `nil` to indicate
// that the decoded value is unchanged—that is, `object` will be decoded.
//
// # Discussion
//
// This method is called after `object` has been sent [InitWithCoder] and
// [awakeAfter(using:)].
//
// The delegate may use this method to keep track of the decoded objects.
//
// See: https://developer.apple.com/documentation/Foundation/NSKeyedUnarchiverDelegate/unarchiver(_:didDecode:)
//
// [awakeAfter(using:)]: https://developer.apple.com/documentation/ObjectiveC/NSObject-swift.class/awakeAfter(using:)
func (o NSKeyedUnarchiverDelegateObject) UnarchiverDidDecodeObject(unarchiver INSKeyedUnarchiver, object objectivec.IObject) objectivec.IObject {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("unarchiver:didDecodeObject:"), unarchiver, object)
	return objectivec.Object{ID: rv}
}

// Informs the delegate that one object is being substituted for another.
//
// unarchiver: An unarchiver for which the receiver is the delegate.
//
// object: An object in the archive.
//
// newObject: The object with which `unarchiver` will replace `object`.
//
// # Discussion
//
// This method is called even when the delegate itself is doing, or has done,
// the substitution with [UnarchiverDidDecodeObject].
//
// The delegate may use this method if it is keeping track of the encoded or
// decoded objects.
//
// See: https://developer.apple.com/documentation/Foundation/NSKeyedUnarchiverDelegate/unarchiver(_:willReplace:with:)
func (o NSKeyedUnarchiverDelegateObject) UnarchiverWillReplaceObjectWithObject(unarchiver INSKeyedUnarchiver, object objectivec.IObject, newObject objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("unarchiver:willReplaceObject:withObject:"), unarchiver, object, newObject)
}

// Notifies the delegate that decoding has finished.
//
// unarchiver: An unarchiver for which the receiver is the delegate.
//
// See: https://developer.apple.com/documentation/Foundation/NSKeyedUnarchiverDelegate/unarchiverDidFinish(_:)
func (o NSKeyedUnarchiverDelegateObject) UnarchiverDidFinish(unarchiver INSKeyedUnarchiver) {
	objc.Send[struct{}](o.ID, objc.Sel("unarchiverDidFinish:"), unarchiver)
}

// Notifies the delegate that decoding is about to finish.
//
// unarchiver: An unarchiver for which the receiver is the delegate.
//
// See: https://developer.apple.com/documentation/Foundation/NSKeyedUnarchiverDelegate/unarchiverWillFinish(_:)
func (o NSKeyedUnarchiverDelegateObject) UnarchiverWillFinish(unarchiver INSKeyedUnarchiver) {
	objc.Send[struct{}](o.ID, objc.Sel("unarchiverWillFinish:"), unarchiver)
}

// NSKeyedUnarchiverDelegateConfig holds optional typed callbacks for [NSKeyedUnarchiverDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nskeyedunarchiverdelegate
type NSKeyedUnarchiverDelegateConfig struct {

	// Finishing Decoding
	// UnarchiverDidFinish — Notifies the delegate that decoding has finished.
	UnarchiverDidFinish func(unarchiver NSKeyedUnarchiver)
	// UnarchiverWillFinish — Notifies the delegate that decoding is about to finish.
	UnarchiverWillFinish func(unarchiver NSKeyedUnarchiver)
}

// NewNSKeyedUnarchiverDelegate creates an Objective-C object implementing the [NSKeyedUnarchiverDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSKeyedUnarchiverDelegateObject] satisfies the [NSKeyedUnarchiverDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nskeyedunarchiverdelegate
func NewNSKeyedUnarchiverDelegate(config NSKeyedUnarchiverDelegateConfig) NSKeyedUnarchiverDelegateObject {
	instance, err := delegateClassNSKeyedUnarchiverDelegate.New(&config, []bool{
		config.UnarchiverDidFinish != nil,
		config.UnarchiverWillFinish != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSKeyedUnarchiverDelegate: %v", err))
	}
	return NSKeyedUnarchiverDelegateObjectFromID(instance)
}

// delegateClassNSKeyedUnarchiverDelegate holds the Objective-C classes behind
// [NewNSKeyedUnarchiverDelegate]. Its methods are shared by every object and find the
// object's [NSKeyedUnarchiverDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSKeyedUnarchiverDelegate = objc.NewDelegateClass("NSKeyedUnarchiverDelegate",
	objc.DelegateMethod{
		Selector: "unarchiverDidFinish:",
		Fn: func(self objc.ID, _cmd objc.SEL, unarchiverID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSKeyedUnarchiverDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UnarchiverDidFinish == nil {
				return
			}
			fn := _delegateConfig.UnarchiverDidFinish
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSKeyedUnarchiverDelegate", "unarchiverDidFinish:")
				}
			}()
			unarchiver := NSKeyedUnarchiverFromID(unarchiverID)
			fn(unarchiver)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "unarchiverWillFinish:",
		Fn: func(self objc.ID, _cmd objc.SEL, unarchiverID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSKeyedUnarchiverDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UnarchiverWillFinish == nil {
				return
			}
			fn := _delegateConfig.UnarchiverWillFinish
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSKeyedUnarchiverDelegate", "unarchiverWillFinish:")
				}
			}()
			unarchiver := NSKeyedUnarchiverFromID(unarchiverID)
			fn(unarchiver)
			_delegateDone = true
		},
	},
)
