// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DefaultObjectRefAllocator] class.
var (
	_DefaultObjectRefAllocatorClass     DefaultObjectRefAllocatorClass
	_DefaultObjectRefAllocatorClassOnce sync.Once
)

func getDefaultObjectRefAllocatorClass() DefaultObjectRefAllocatorClass {
	_DefaultObjectRefAllocatorClassOnce.Do(func() {
		_DefaultObjectRefAllocatorClass = DefaultObjectRefAllocatorClass{class: objc.GetClass("DefaultObjectRefAllocator")}
	})
	return _DefaultObjectRefAllocatorClass
}

// GetDefaultObjectRefAllocatorClass returns the class object for DefaultObjectRefAllocator.
func GetDefaultObjectRefAllocatorClass() DefaultObjectRefAllocatorClass {
	return getDefaultObjectRefAllocatorClass()
}

type DefaultObjectRefAllocatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DefaultObjectRefAllocatorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DefaultObjectRefAllocatorClass) Alloc() DefaultObjectRefAllocator {
	rv := objc.SendIfResponds[DefaultObjectRefAllocator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DefaultObjectRefAllocator.Dealloc]
//   - [DefaultObjectRefAllocator.AllocateObjectRef]
//   - [DefaultObjectRefAllocator.ReleaseObjectRef]
//   - [DefaultObjectRefAllocator.Hash]
//   - [DefaultObjectRefAllocator.Superclass]
//   - [DefaultObjectRefAllocator.Description]
//   - [DefaultObjectRefAllocator.DebugDescription]
type DefaultObjectRefAllocator struct {
	objectivec.Object
}

// DefaultObjectRefAllocatorFromID constructs a [DefaultObjectRefAllocator] from an objc.ID.
func DefaultObjectRefAllocatorFromID(id objc.ID) DefaultObjectRefAllocator {
	return DefaultObjectRefAllocator{objectivec.Object{ID: id}}
}

// Ensure DefaultObjectRefAllocator implements IDefaultObjectRefAllocator.
var _ IDefaultObjectRefAllocator = DefaultObjectRefAllocator{}

// An interface definition for the [DefaultObjectRefAllocator] class.
//
// # Methods
//
//   - [IDefaultObjectRefAllocator.Dealloc]
//   - [IDefaultObjectRefAllocator.AllocateObjectRef]
//   - [IDefaultObjectRefAllocator.ReleaseObjectRef]
//   - [IDefaultObjectRefAllocator.Hash]
//   - [IDefaultObjectRefAllocator.Superclass]
//   - [IDefaultObjectRefAllocator.Description]
//   - [IDefaultObjectRefAllocator.DebugDescription]
type IDefaultObjectRefAllocator interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	AllocateObjectRef() uint32
	ReleaseObjectRef(ref uint32)
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (d DefaultObjectRefAllocator) Init() DefaultObjectRefAllocator {
	rv := objc.SendIfResponds[DefaultObjectRefAllocator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DefaultObjectRefAllocator) Autorelease() DefaultObjectRefAllocator {
	rv := objc.SendIfResponds[DefaultObjectRefAllocator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDefaultObjectRefAllocator creates a new DefaultObjectRefAllocator instance.
func NewDefaultObjectRefAllocator() DefaultObjectRefAllocator {
	class := getDefaultObjectRefAllocatorClass()
	rv := objc.SendIfResponds[DefaultObjectRefAllocator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DefaultObjectRefAllocator) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DefaultObjectRefAllocator) AllocateObjectRef() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("allocateObjectRef"))
	return rv
}
func (d DefaultObjectRefAllocator) ReleaseObjectRef(ref uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("releaseObjectRef:"), ref)
}

func (d DefaultObjectRefAllocator) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DefaultObjectRefAllocator) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](d.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (d DefaultObjectRefAllocator) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DefaultObjectRefAllocator) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
