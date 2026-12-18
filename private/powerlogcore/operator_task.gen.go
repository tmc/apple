// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [OperatorTask] class.
var (
	_OperatorTaskClass     OperatorTaskClass
	_OperatorTaskClassOnce sync.Once
)

func getOperatorTaskClass() OperatorTaskClass {
	_OperatorTaskClassOnce.Do(func() {
		_OperatorTaskClass = OperatorTaskClass{class: objc.GetClass("OperatorTask")}
	})
	return _OperatorTaskClass
}

// GetOperatorTaskClass returns the class object for OperatorTask.
func GetOperatorTaskClass() OperatorTaskClass {
	return getOperatorTaskClass()
}

type OperatorTaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (oc OperatorTaskClass) Class() objc.Class {
	return oc.class
}

// Alloc allocates memory for a new instance of the class.
func (oc OperatorTaskClass) Alloc() OperatorTask {
	rv := objc.SendIfResponds[OperatorTask](objc.ID(oc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [OperatorTask.OperatorQueue]
//   - [OperatorTask.SetOperatorQueue]
//   - [OperatorTask.SetOperatorBlock]
//   - [OperatorTask.InitWithQueueWithBlock]
type OperatorTask struct {
	objectivec.Object
}

// OperatorTaskFromID constructs a [OperatorTask] from an objc.ID.
func OperatorTaskFromID(id objc.ID) OperatorTask {
	return OperatorTask{objectivec.Object{ID: id}}
}

// Ensure OperatorTask implements IOperatorTask.
var _ IOperatorTask = OperatorTask{}

// An interface definition for the [OperatorTask] class.
//
// # Methods
//
//   - [IOperatorTask.OperatorQueue]
//   - [IOperatorTask.SetOperatorQueue]
//   - [IOperatorTask.SetOperatorBlock]
//   - [IOperatorTask.InitWithQueueWithBlock]
type IOperatorTask interface {
	objectivec.IObject

	// Topic: Methods

	OperatorQueue() objectivec.Object
	SetOperatorQueue(value objectivec.Object)
	SetOperatorBlock(block VoidHandler)
	InitWithQueueWithBlock(queue objectivec.IObject, block VoidHandler) OperatorTask
}

// Init initializes the instance.
func (o OperatorTask) Init() OperatorTask {
	rv := objc.SendIfResponds[OperatorTask](o.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (o OperatorTask) Autorelease() OperatorTask {
	rv := objc.SendIfResponds[OperatorTask](o.ID, objc.Sel("autorelease"))
	return rv
}

// NewOperatorTask creates a new OperatorTask instance.
func NewOperatorTask() OperatorTask {
	class := getOperatorTaskClass()
	rv := objc.SendIfResponds[OperatorTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

var _operatortask_setoperatorblock_p0_key byte

func (o OperatorTask) SetOperatorBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOperatorBlock:"), _block0)
}
func (o OperatorTask) InitWithQueueWithBlock(queue objectivec.IObject, block VoidHandler) OperatorTask {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[OperatorTask](o.ID, objc.Sel("initWithQueue:withBlock:"), queue, _block1)
	return rv
}

func (o OperatorTask) OperatorQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("operatorQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (o OperatorTask) SetOperatorQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOperatorQueue:"), value)
}

// SetOperatorBlockSync is a synchronous wrapper around [OperatorTask.SetOperatorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (o OperatorTask) SetOperatorBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	o.SetOperatorBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
