// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLByteIterator] class.
var (
	_MTLByteIteratorClass     MTLByteIteratorClass
	_MTLByteIteratorClassOnce sync.Once
)

func getMTLByteIteratorClass() MTLByteIteratorClass {
	_MTLByteIteratorClassOnce.Do(func() {
		_MTLByteIteratorClass = MTLByteIteratorClass{class: objc.GetClass("MTLByteIterator")}
	})
	return _MTLByteIteratorClass
}

// GetMTLByteIteratorClass returns the class object for MTLByteIterator.
func GetMTLByteIteratorClass() MTLByteIteratorClass {
	return getMTLByteIteratorClass()
}

type MTLByteIteratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLByteIteratorClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLByteIteratorClass) Alloc() MTLByteIterator {
	rv := objc.SendIfResponds[MTLByteIterator](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLByteIterator.Advance]
//   - [MTLByteIterator.BytesLeft]
//   - [MTLByteIterator.ReadBytesInto]
//   - [MTLByteIterator.TruncateTo]
//   - [MTLByteIterator.InitWithBufferWithLength]
type MTLByteIterator struct {
	objectivec.Object
}

// MTLByteIteratorFromID constructs a [MTLByteIterator] from an objc.ID.
func MTLByteIteratorFromID(id objc.ID) MTLByteIterator {
	return MTLByteIterator{objectivec.Object{ID: id}}
}

// Ensure MTLByteIterator implements IMTLByteIterator.
var _ IMTLByteIterator = MTLByteIterator{}

// An interface definition for the [MTLByteIterator] class.
//
// # Methods
//
//   - [IMTLByteIterator.Advance]
//   - [IMTLByteIterator.BytesLeft]
//   - [IMTLByteIterator.ReadBytesInto]
//   - [IMTLByteIterator.TruncateTo]
//   - [IMTLByteIterator.InitWithBufferWithLength]
type IMTLByteIterator interface {
	objectivec.IObject

	// Topic: Methods

	Advance(advance uint64)
	BytesLeft() uint64
	ReadBytesInto(bytes uint64, into unsafe.Pointer)
	TruncateTo(to uint64)
	InitWithBufferWithLength(buffer unsafe.Pointer, length uint64) MTLByteIterator
}

// Init initializes the instance.
func (m MTLByteIterator) Init() MTLByteIterator {
	rv := objc.SendIfResponds[MTLByteIterator](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLByteIterator) Autorelease() MTLByteIterator {
	rv := objc.SendIfResponds[MTLByteIterator](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLByteIterator creates a new MTLByteIterator instance.
func NewMTLByteIterator() MTLByteIterator {
	class := getMTLByteIteratorClass()
	rv := objc.SendIfResponds[MTLByteIterator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMTLByteIteratorWithBufferWithLength(buffer unsafe.Pointer, length uint64) MTLByteIterator {
	instance := getMTLByteIteratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBuffer:withLength:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLByteIterator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBuffer:withLength:"), buffer, length)
	return MTLByteIteratorFromID(rv)
}

func (m MTLByteIterator) Advance(advance uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("advance:"), advance)
}
func (m MTLByteIterator) ReadBytesInto(bytes uint64, into unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("readBytes:into:"), bytes, into)
}
func (m MTLByteIterator) TruncateTo(to uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("truncateTo:"), to)
}
func (m MTLByteIterator) InitWithBufferWithLength(buffer unsafe.Pointer, length uint64) MTLByteIterator {
	rv := objc.SendIfResponds[MTLByteIterator](m.ID, objc.Sel("initWithBuffer:withLength:"), buffer, length)
	return rv
}

func (_MTLByteIteratorClass MTLByteIteratorClass) IteratorForBufferWithLength(buffer unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MTLByteIteratorClass.class), objc.Sel("iteratorForBuffer:withLength:"), buffer, length)
	return objectivec.Object{ID: rv}
}

func (m MTLByteIterator) BytesLeft() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("bytesLeft"))
	return rv
}
