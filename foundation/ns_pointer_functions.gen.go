// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSPointerFunctions] class.
var (
	_NSPointerFunctionsClass     NSPointerFunctionsClass
	_NSPointerFunctionsClassOnce sync.Once
)

func getNSPointerFunctionsClass() NSPointerFunctionsClass {
	_NSPointerFunctionsClassOnce.Do(func() {
		_NSPointerFunctionsClass = NSPointerFunctionsClass{class: objc.GetClass("NSPointerFunctions")}
	})
	return _NSPointerFunctionsClass
}

// GetNSPointerFunctionsClass returns the class object for NSPointerFunctions.
func GetNSPointerFunctionsClass() NSPointerFunctionsClass {
	return getNSPointerFunctionsClass()
}

type NSPointerFunctionsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSPointerFunctionsClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSPointerFunctionsClass) Alloc() NSPointerFunctions {
	rv := objc.Send[NSPointerFunctions](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An instance of [NSPointerFunctions] defines callout functions appropriate
// for managing a pointer reference held somewhere else.
//
// # Overview
//
// The functions specified by an instance of [NSPointerFunctions] are
// separated into two clusters—those that define “personality” such as
// “object” or “C-string”, and those that describe memory management
// issues such as a memory deallocation function. There are constants for
// common personalities and memory manager selections (see `Memory and
// Personality Options`).
//
// [NSHashTable], [NSMapTable], and [NSPointerArray] use an
// [NSPointerFunctions] object to define the acquisition and retention
// behavior for the pointers they manage. Note, however, that not all
// combinations of personality and memory management behavior are valid for
// these collections. The pointer collection objects copy the
// [NSPointerFunctions] object on input and output, so you cannot usefully
// subclass [NSPointerFunctions].
//
// # Subclassing Notes
//
// [NSPointerFunctions] is not suitable for subclassing.
//
// # Creating and Initializing an NSPointerFunctions Object
//
//   - [NSPointerFunctions.InitWithOptions]: Returns an [NSPointerFunctions] object initialized with the given options.
//
// # Memory Configuration
//
//   - [NSPointerFunctions.UsesStrongWriteBarrier]: Specifies whether, in a garbage collected environment, pointers should be assigned using a strong write barrier.
//   - [NSPointerFunctions.SetUsesStrongWriteBarrier]
//   - [NSPointerFunctions.UsesWeakReadAndWriteBarriers]: Specifies whether, in a garbage collected environment, pointers should use weak read and write barriers.
//   - [NSPointerFunctions.SetUsesWeakReadAndWriteBarriers]
//
// See: https://developer.apple.com/documentation/Foundation/NSPointerFunctions
type NSPointerFunctions struct {
	objectivec.Object
}

// NSPointerFunctionsFromID constructs a [NSPointerFunctions] from an objc.ID.
//
// An instance of [NSPointerFunctions] defines callout functions appropriate
// for managing a pointer reference held somewhere else.
func NSPointerFunctionsFromID(id objc.ID) NSPointerFunctions {
	return NSPointerFunctions{objectivec.Object{ID: id}}
}

// NOTE: NSPointerFunctions adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSPointerFunctions] class.
//
// # Creating and Initializing an NSPointerFunctions Object
//
//   - [INSPointerFunctions.InitWithOptions]: Returns an [NSPointerFunctions] object initialized with the given options.
//
// # Memory Configuration
//
//   - [INSPointerFunctions.UsesStrongWriteBarrier]: Specifies whether, in a garbage collected environment, pointers should be assigned using a strong write barrier.
//   - [INSPointerFunctions.SetUsesStrongWriteBarrier]
//   - [INSPointerFunctions.UsesWeakReadAndWriteBarriers]: Specifies whether, in a garbage collected environment, pointers should use weak read and write barriers.
//   - [INSPointerFunctions.SetUsesWeakReadAndWriteBarriers]
//
// See: https://developer.apple.com/documentation/Foundation/NSPointerFunctions
type INSPointerFunctions interface {
	objectivec.IObject

	// Topic: Creating and Initializing an NSPointerFunctions Object

	// Returns an [NSPointerFunctions] object initialized with the given options.
	InitWithOptions(options NSPointerFunctionsOptions) NSPointerFunctions

	// Topic: Memory Configuration

	// Specifies whether, in a garbage collected environment, pointers should be assigned using a strong write barrier.
	UsesStrongWriteBarrier() bool
	SetUsesStrongWriteBarrier(value bool)
	// Specifies whether, in a garbage collected environment, pointers should use weak read and write barriers.
	UsesWeakReadAndWriteBarriers() bool
	SetUsesWeakReadAndWriteBarriers(value bool)
}

// Init initializes the instance.
func (p NSPointerFunctions) Init() NSPointerFunctions {
	rv := objc.Send[NSPointerFunctions](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p NSPointerFunctions) Autorelease() NSPointerFunctions {
	rv := objc.Send[NSPointerFunctions](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSPointerFunctions creates a new NSPointerFunctions instance.
func NewNSPointerFunctions() NSPointerFunctions {
	class := getNSPointerFunctionsClass()
	rv := objc.Send[NSPointerFunctions](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSPointerFunctions] instead.
//
//go:fix inline
func NewPointerFunctions() NSPointerFunctions {
	return NewNSPointerFunctions()
}

// Returns an [NSPointerFunctions] object initialized with the given options.
//
// options: The options for the new [NSPointerFunctions] object.
//
// # Return Value
//
// The [NSPointerFunctions] object, initialized with the given options.
//
// See: https://developer.apple.com/documentation/Foundation/NSPointerFunctions/init(options:)
func NewNSPointerFunctionsWithOptions(options NSPointerFunctionsOptions) NSPointerFunctions {
	instance := getNSPointerFunctionsClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithOptions:"), options)
	return NSPointerFunctionsFromID(rv)
}

// Deprecated: Use [NewNSPointerFunctionsWithOptions] instead.
//
//go:fix inline
func NewPointerFunctionsWithOptions(options NSPointerFunctionsOptions) NSPointerFunctions {
	return NewNSPointerFunctionsWithOptions(options)
}

// Returns an [NSPointerFunctions] object initialized with the given options.
//
// options: The options for the new [NSPointerFunctions] object.
//
// # Return Value
//
// The [NSPointerFunctions] object, initialized with the given options.
//
// See: https://developer.apple.com/documentation/Foundation/NSPointerFunctions/init(options:)
func (p NSPointerFunctions) InitWithOptions(options NSPointerFunctionsOptions) NSPointerFunctions {
	rv := objc.Send[NSPointerFunctions](p.ID, objc.Sel("initWithOptions:"), options)
	return rv
}

// Returns a new [NSPointerFunctions] object initialized with the given
// options.
//
// options: The options for the new [NSPointerFunctions] object.
//
// # Return Value
//
// A new [NSPointerFunctions] object initialized with the given options.
//
// See: https://developer.apple.com/documentation/Foundation/NSPointerFunctions/pointerFunctionsWithOptions:
func (_NSPointerFunctionsClass NSPointerFunctionsClass) PointerFunctionsWithOptions(options NSPointerFunctionsOptions) NSPointerFunctions {
	rv := objc.Send[objc.ID](objc.ID(_NSPointerFunctionsClass.class), objc.Sel("pointerFunctionsWithOptions:"), options)
	return NSPointerFunctionsFromID(rv)
}

// Specifies whether, in a garbage collected environment, pointers should be
// assigned using a strong write barrier.
//
// # Discussion
//
// If you use garbage collection, read and write barrier functions must be
// used when pointers are from memory scanned by the collector.
//
// See: https://developer.apple.com/documentation/Foundation/NSPointerFunctions/usesStrongWriteBarrier
func (p NSPointerFunctions) UsesStrongWriteBarrier() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("usesStrongWriteBarrier"))
	return rv
}
func (p NSPointerFunctions) SetUsesStrongWriteBarrier(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setUsesStrongWriteBarrier:"), value)
}

// Specifies whether, in a garbage collected environment, pointers should use
// weak read and write barriers.
//
// # Discussion
//
// If you use garbage collection, read and write barrier functions must be
// used when pointers are from memory scanned by the collector.
//
// See: https://developer.apple.com/documentation/Foundation/NSPointerFunctions/usesWeakReadAndWriteBarriers
func (p NSPointerFunctions) UsesWeakReadAndWriteBarriers() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("usesWeakReadAndWriteBarriers"))
	return rv
}
func (p NSPointerFunctions) SetUsesWeakReadAndWriteBarriers(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setUsesWeakReadAndWriteBarriers:"), value)
}

// Protocol methods for NSCopying
