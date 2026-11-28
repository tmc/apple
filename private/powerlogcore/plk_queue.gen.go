// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/corefoundation"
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
//   - [PLKQueue.DispatchQueue]
//   - [PLKQueue.SetDispatchQueue]
//   - [PLKQueue.Enabled]
//   - [PLKQueue.SetEnabled]
//   - [PLKQueue.FileDescriptor]
//   - [PLKQueue.SetFileDescriptor]
//   - [PLKQueue.KQueue]
//   - [PLKQueue.SetKQueue]
//   - [PLKQueue.KqueueDescriptorRef]
//   - [PLKQueue.SetKqueueDescriptorRef]
//   - [PLKQueue.KqueueDescriptorSource]
//   - [PLKQueue.SetKqueueDescriptorSource]
//   - [PLKQueue.Path]
//   - [PLKQueue.SetPath]
//   - [PLKQueue.SetKQueueBlock]
//   - [PLKQueue.InitWithPathWithDispatchQueueWithBlock]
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
//   - [IPLKQueue.DispatchQueue]
//   - [IPLKQueue.SetDispatchQueue]
//   - [IPLKQueue.Enabled]
//   - [IPLKQueue.SetEnabled]
//   - [IPLKQueue.FileDescriptor]
//   - [IPLKQueue.SetFileDescriptor]
//   - [IPLKQueue.KQueue]
//   - [IPLKQueue.SetKQueue]
//   - [IPLKQueue.KqueueDescriptorRef]
//   - [IPLKQueue.SetKqueueDescriptorRef]
//   - [IPLKQueue.KqueueDescriptorSource]
//   - [IPLKQueue.SetKqueueDescriptorSource]
//   - [IPLKQueue.Path]
//   - [IPLKQueue.SetPath]
//   - [IPLKQueue.SetKQueueBlock]
//   - [IPLKQueue.InitWithPathWithDispatchQueueWithBlock]
type IPLKQueue interface {
	objectivec.IObject

	// Topic: Methods

	DispatchQueue() objectivec.Object
	SetDispatchQueue(value objectivec.Object)
	Enabled() bool
	SetEnabled(value bool)
	FileDescriptor() int32
	SetFileDescriptor(value int32)
	KQueue() int32
	SetKQueue(value int32)
	KqueueDescriptorRef() corefoundation.CFFileDescriptorRef
	SetKqueueDescriptorRef(value corefoundation.CFFileDescriptorRef)
	KqueueDescriptorSource() corefoundation.CFRunLoopSourceRef
	SetKqueueDescriptorSource(value corefoundation.CFRunLoopSourceRef)
	Path() string
	SetPath(value string)
	SetKQueueBlock(block VoidHandler)
	InitWithPathWithDispatchQueueWithBlock(path objectivec.IObject, queue objectivec.IObject, block VoidHandler) PLKQueue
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

var _plkqueue_setkqueueblock_p0_key byte

func (p PLKQueue) SetKQueueBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKQueueBlock:"), _block0)
}
func (p PLKQueue) InitWithPathWithDispatchQueueWithBlock(path objectivec.IObject, queue objectivec.IObject, block VoidHandler) PLKQueue {
	_block2, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLKQueue](p.ID, objc.Sel("initWithPath:withDispatchQueue:withBlock:"), path, queue, _block2)
	return rv
}

func (p PLKQueue) DispatchQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dispatchQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLKQueue) SetDispatchQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDispatchQueue:"), value)
}
func (p PLKQueue) Enabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("enabled"))
	return rv
}
func (p PLKQueue) SetEnabled(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEnabled:"), value)
}
func (p PLKQueue) FileDescriptor() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("fileDescriptor"))
	return rv
}
func (p PLKQueue) SetFileDescriptor(value int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFileDescriptor:"), value)
}
func (p PLKQueue) KQueue() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("kQueue"))
	return rv
}
func (p PLKQueue) SetKQueue(value int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKQueue:"), value)
}
func (p PLKQueue) KqueueDescriptorRef() corefoundation.CFFileDescriptorRef {
	rv := objc.SendIfResponds[corefoundation.CFFileDescriptorRef](p.ID, objc.Sel("kqueueDescriptorRef"))
	return corefoundation.CFFileDescriptorRef(rv)
}
func (p PLKQueue) SetKqueueDescriptorRef(value corefoundation.CFFileDescriptorRef) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKqueueDescriptorRef:"), value)
}
func (p PLKQueue) KqueueDescriptorSource() corefoundation.CFRunLoopSourceRef {
	rv := objc.SendIfResponds[corefoundation.CFRunLoopSourceRef](p.ID, objc.Sel("kqueueDescriptorSource"))
	return corefoundation.CFRunLoopSourceRef(rv)
}
func (p PLKQueue) SetKqueueDescriptorSource(value corefoundation.CFRunLoopSourceRef) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKqueueDescriptorSource:"), value)
}
func (p PLKQueue) Path() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("path"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLKQueue) SetPath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPath:"), objc.String(value))
}

// SetKQueueBlockSync is a synchronous wrapper around [PLKQueue.SetKQueueBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLKQueue) SetKQueueBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	p.SetKQueueBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithPathWithDispatchQueueWithBlockSync is a synchronous wrapper around [PLKQueue.InitWithPathWithDispatchQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLKQueue) InitWithPathWithDispatchQueueWithBlockSync(ctx context.Context, path objectivec.IObject, queue objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithPathWithDispatchQueueWithBlock(path, queue, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
