// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLKQueue] class.
var (
	_PLKQueueClass     PLKQueueClass
	_PLKQueueClassOnce sync.Once
)

func getPLKQueueClass() PLKQueueClass {
	_PLKQueueClassOnce.Do(func() {
		_PLKQueueClass = PLKQueueClass{class: objc.GetClass("PLKQueue")}
	})
	return _PLKQueueClass
}

// GetPLKQueueClass returns the class object for PLKQueue.
func GetPLKQueueClass() PLKQueueClass {
	return getPLKQueueClass()
}

type PLKQueueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLKQueueClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLKQueueClass) Alloc() PLKQueue {
	rv := objc.SendIfResponds[PLKQueue](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLKQueue.InitWithPathWithDispatchQueueWithBlock]
//   - [PLKQueue.KQueue]
//   - [PLKQueue.SetKQueue]
//   - [PLKQueue.FileDescriptor]
//   - [PLKQueue.SetFileDescriptor]
//   - [PLKQueue.KqueueDescriptorSource]
//   - [PLKQueue.SetKqueueDescriptorSource]
//   - [PLKQueue.KqueueDescriptorRef]
//   - [PLKQueue.SetKqueueDescriptorRef]
//   - [PLKQueue.Path]
//   - [PLKQueue.SetPath]
//   - [PLKQueue.DispatchQueue]
//   - [PLKQueue.SetDispatchQueue]
//   - [PLKQueue.KQueueBlock]
//   - [PLKQueue.SetKQueueBlock]
//   - [PLKQueue.Enabled]
//   - [PLKQueue.SetEnabled]
type PLKQueue struct {
	objectivec.Object
}

// PLKQueueFromID constructs a [PLKQueue] from an objc.ID.
func PLKQueueFromID(id objc.ID) PLKQueue {
	return PLKQueue{objectivec.Object{ID: id}}
}

// Ensure PLKQueue implements IPLKQueue.
var _ IPLKQueue = PLKQueue{}

// An interface definition for the [PLKQueue] class.
//
// # Methods
//
//   - [IPLKQueue.InitWithPathWithDispatchQueueWithBlock]
//   - [IPLKQueue.KQueue]
//   - [IPLKQueue.SetKQueue]
//   - [IPLKQueue.FileDescriptor]
//   - [IPLKQueue.SetFileDescriptor]
//   - [IPLKQueue.KqueueDescriptorSource]
//   - [IPLKQueue.SetKqueueDescriptorSource]
//   - [IPLKQueue.KqueueDescriptorRef]
//   - [IPLKQueue.SetKqueueDescriptorRef]
//   - [IPLKQueue.Path]
//   - [IPLKQueue.SetPath]
//   - [IPLKQueue.DispatchQueue]
//   - [IPLKQueue.SetDispatchQueue]
//   - [IPLKQueue.KQueueBlock]
//   - [IPLKQueue.SetKQueueBlock]
//   - [IPLKQueue.Enabled]
//   - [IPLKQueue.SetEnabled]
type IPLKQueue interface {
	objectivec.IObject

	// Topic: Methods

	InitWithPathWithDispatchQueueWithBlock(path objectivec.IObject, queue objectivec.IObject, block unsafe.Pointer) PLKQueue
	KQueue() int
	SetKQueue(value int)
	FileDescriptor() int
	SetFileDescriptor(value int)
	KqueueDescriptorSource() unsafe.Pointer
	SetKqueueDescriptorSource(value unsafe.Pointer)
	KqueueDescriptorRef() unsafe.Pointer
	SetKqueueDescriptorRef(value unsafe.Pointer)
	Path() string
	SetPath(value string)
	DispatchQueue() objectivec.Object
	SetDispatchQueue(value objectivec.Object)
	KQueueBlock() unsafe.Pointer
	SetKQueueBlock(value unsafe.Pointer)
	Enabled() bool
	SetEnabled(value bool)
}

// Init initializes the instance.
func (p PLKQueue) Init() PLKQueue {
	rv := objc.SendIfResponds[PLKQueue](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLKQueue) Autorelease() PLKQueue {
	rv := objc.SendIfResponds[PLKQueue](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLKQueue creates a new PLKQueue instance.
func NewPLKQueue() PLKQueue {
	class := getPLKQueueClass()
	rv := objc.SendIfResponds[PLKQueue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLKQueueWithPathWithDispatchQueueWithBlock(path objectivec.IObject, queue objectivec.IObject, block unsafe.Pointer) PLKQueue {
	instance := getPLKQueueClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPath:withDispatchQueue:withBlock:"), path, queue, block)
	return PLKQueueFromID(rv)
}

func (p PLKQueue) InitWithPathWithDispatchQueueWithBlock(path objectivec.IObject, queue objectivec.IObject, block unsafe.Pointer) PLKQueue {
	rv := objc.SendIfResponds[PLKQueue](p.ID, objc.Sel("initWithPath:withDispatchQueue:withBlock:"), path, queue, block)
	return rv
}

func (p PLKQueue) KQueue() int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("kQueue"))
	return rv
}
func (p PLKQueue) SetKQueue(value int) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKQueue:"), value)
}
func (p PLKQueue) FileDescriptor() int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("fileDescriptor"))
	return rv
}
func (p PLKQueue) SetFileDescriptor(value int) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFileDescriptor:"), value)
}
func (p PLKQueue) KqueueDescriptorSource() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("kqueueDescriptorSource"))
	return rv
}
func (p PLKQueue) SetKqueueDescriptorSource(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKqueueDescriptorSource:"), value)
}
func (p PLKQueue) KqueueDescriptorRef() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("kqueueDescriptorRef"))
	return rv
}
func (p PLKQueue) SetKqueueDescriptorRef(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKqueueDescriptorRef:"), value)
}
func (p PLKQueue) Path() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("path"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLKQueue) SetPath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPath:"), objc.String(value))
}
func (p PLKQueue) DispatchQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dispatchQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLKQueue) SetDispatchQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDispatchQueue:"), value)
}
func (p PLKQueue) KQueueBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("kQueueBlock"))
	return rv
}
func (p PLKQueue) SetKQueueBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKQueueBlock:"), value)
}
func (p PLKQueue) Enabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("enabled"))
	return rv
}
func (p PLKQueue) SetEnabled(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEnabled:"), value)
}
