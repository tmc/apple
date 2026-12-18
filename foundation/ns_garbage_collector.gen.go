// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSGarbageCollector] class.
var (
	_NSGarbageCollectorClass     NSGarbageCollectorClass
	_NSGarbageCollectorClassOnce sync.Once
)

func getNSGarbageCollectorClass() NSGarbageCollectorClass {
	_NSGarbageCollectorClassOnce.Do(func() {
		_NSGarbageCollectorClass = NSGarbageCollectorClass{class: objc.GetClass("NSGarbageCollector")}
	})
	return _NSGarbageCollectorClass
}

// GetNSGarbageCollectorClass returns the class object for NSGarbageCollector.
func GetNSGarbageCollectorClass() NSGarbageCollectorClass {
	return getNSGarbageCollectorClass()
}

type NSGarbageCollectorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSGarbageCollectorClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSGarbageCollectorClass) Alloc() NSGarbageCollector {
	rv := objc.Send[NSGarbageCollector](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A convenient interface to the garbage collection system.
//
// # Overview
//
// Cocoa’s garbage collector is a conservative generational garbage
// collector. It uses “write-barriers” to detect cross generational stores
// of pointers so that “young” objects can be collected quickly.
//
// You enable garbage collection (GC) by using the `-fobjc-gc compiler`
// option. This switch causes the generation of the write-barrier assignment
// primitives. You must use this option on your main application file and all
// others used by the application, including frameworks and bundles. Bundles
// are ignored if they are not GC-capable.
//
// The collector determines what is garbage by recursively examining all nodes
// starting with globals, possible nodes referenced from the thread stacks,
// and all nodes marked as having “external” references. Nodes not reached
// by this search are deemed garbage. Weak references to garbage nodes are
// then cleared.
//
// Garbage nodes that are objects are sent (in an arbitrary order) a
// [finalize()] message, and after all `finalize` messages have been sent
// their memory is recovered. It is a runtime error (referred to as
// “resurrection”) to store a object being finalized into one that is not.
// For more details, see Implementing a finalize Method in Garbage Collection
// Programming Guide.
//
// You can request collection from any thread (see [collectIfNeeded] and
// [collectExhaustively]).
//
// See: https://developer.apple.com/documentation/Foundation/NSGarbageCollector
//
// [collectExhaustively]: https://developer.apple.com/documentation/Foundation/NSGarbageCollector/collectExhaustively
// [collectIfNeeded]: https://developer.apple.com/documentation/Foundation/NSGarbageCollector/collectIfNeeded
// [finalize()]: https://developer.apple.com/documentation/ObjectiveC/NSObject-swift.class/finalize()
type NSGarbageCollector struct {
	objectivec.Object
}

// NSGarbageCollectorFromID constructs a [NSGarbageCollector] from an objc.ID.
//
// A convenient interface to the garbage collection system.
func NSGarbageCollectorFromID(id objc.ID) NSGarbageCollector {
	return NSGarbageCollector{objectivec.Object{ID: id}}
}

// Ensure NSGarbageCollector implements INSGarbageCollector.
var _ INSGarbageCollector = NSGarbageCollector{}

// An interface definition for the [NSGarbageCollector] class.
//
// See: https://developer.apple.com/documentation/Foundation/NSGarbageCollector
type INSGarbageCollector interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g NSGarbageCollector) Init() NSGarbageCollector {
	rv := objc.Send[NSGarbageCollector](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g NSGarbageCollector) Autorelease() NSGarbageCollector {
	rv := objc.Send[NSGarbageCollector](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSGarbageCollector creates a new NSGarbageCollector instance.
func NewNSGarbageCollector() NSGarbageCollector {
	class := getNSGarbageCollectorClass()
	rv := objc.Send[NSGarbageCollector](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSGarbageCollector] instead.
//
//go:fix inline
func NewGarbageCollector() NSGarbageCollector {
	return NewNSGarbageCollector()
}
