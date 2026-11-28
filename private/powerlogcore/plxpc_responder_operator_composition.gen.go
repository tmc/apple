// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLXPCResponderOperatorComposition] class.
var (
	_PLXPCResponderOperatorCompositionClass     PLXPCResponderOperatorCompositionClass
	_PLXPCResponderOperatorCompositionClassOnce sync.Once
)

func getPLXPCResponderOperatorCompositionClass() PLXPCResponderOperatorCompositionClass {
	_PLXPCResponderOperatorCompositionClassOnce.Do(func() {
		_PLXPCResponderOperatorCompositionClass = PLXPCResponderOperatorCompositionClass{class: objc.GetClass("PLXPCResponderOperatorComposition")}
	})
	return _PLXPCResponderOperatorCompositionClass
}

// GetPLXPCResponderOperatorCompositionClass returns the class object for PLXPCResponderOperatorComposition.
func GetPLXPCResponderOperatorCompositionClass() PLXPCResponderOperatorCompositionClass {
	return getPLXPCResponderOperatorCompositionClass()
}

type PLXPCResponderOperatorCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLXPCResponderOperatorCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLXPCResponderOperatorCompositionClass) Alloc() PLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[PLXPCResponderOperatorComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLXPCResponderOperatorComposition.Operator]
//   - [PLXPCResponderOperatorComposition.SetOperator]
//   - [PLXPCResponderOperatorComposition.Registration]
//   - [PLXPCResponderOperatorComposition.RespondToRequestForClientIDWithProcessNameWithKeyWithPayload]
//   - [PLXPCResponderOperatorComposition.SetOperatorBlock]
//   - [PLXPCResponderOperatorComposition.WorkQueue]
//   - [PLXPCResponderOperatorComposition.SetWorkQueue]
//   - [PLXPCResponderOperatorComposition.InitWithOperatorWithRegistrationWithBlock]
//   - [PLXPCResponderOperatorComposition.InitWithWorkQueueWithRegistrationWithBlock]
type PLXPCResponderOperatorComposition struct {
	objectivec.Object
}

// PLXPCResponderOperatorCompositionFromID constructs a [PLXPCResponderOperatorComposition] from an objc.ID.
func PLXPCResponderOperatorCompositionFromID(id objc.ID) PLXPCResponderOperatorComposition {
	return PLXPCResponderOperatorComposition{objectivec.Object{ID: id}}
}

// Ensure PLXPCResponderOperatorComposition implements IPLXPCResponderOperatorComposition.
var _ IPLXPCResponderOperatorComposition = PLXPCResponderOperatorComposition{}

// An interface definition for the [PLXPCResponderOperatorComposition] class.
//
// # Methods
//
//   - [IPLXPCResponderOperatorComposition.Operator]
//   - [IPLXPCResponderOperatorComposition.SetOperator]
//   - [IPLXPCResponderOperatorComposition.Registration]
//   - [IPLXPCResponderOperatorComposition.RespondToRequestForClientIDWithProcessNameWithKeyWithPayload]
//   - [IPLXPCResponderOperatorComposition.SetOperatorBlock]
//   - [IPLXPCResponderOperatorComposition.WorkQueue]
//   - [IPLXPCResponderOperatorComposition.SetWorkQueue]
//   - [IPLXPCResponderOperatorComposition.InitWithOperatorWithRegistrationWithBlock]
//   - [IPLXPCResponderOperatorComposition.InitWithWorkQueueWithRegistrationWithBlock]
type IPLXPCResponderOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	Operator() IPLOperator
	SetOperator(value IPLOperator)
	Registration() foundation.INSDictionary
	RespondToRequestForClientIDWithProcessNameWithKeyWithPayload(id int16, name objectivec.IObject, key objectivec.IObject, payload objectivec.IObject) objectivec.IObject
	SetOperatorBlock(block VoidHandler)
	WorkQueue() objectivec.Object
	SetWorkQueue(value objectivec.Object)
	InitWithOperatorWithRegistrationWithBlock(operator objectivec.IObject, registration objectivec.IObject, block VoidHandler) PLXPCResponderOperatorComposition
	InitWithWorkQueueWithRegistrationWithBlock(queue objectivec.IObject, registration objectivec.IObject, block VoidHandler) PLXPCResponderOperatorComposition
}

// Init initializes the instance.
func (p PLXPCResponderOperatorComposition) Init() PLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[PLXPCResponderOperatorComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLXPCResponderOperatorComposition) Autorelease() PLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[PLXPCResponderOperatorComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLXPCResponderOperatorComposition creates a new PLXPCResponderOperatorComposition instance.
func NewPLXPCResponderOperatorComposition() PLXPCResponderOperatorComposition {
	class := getPLXPCResponderOperatorCompositionClass()
	rv := objc.SendIfResponds[PLXPCResponderOperatorComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLXPCResponderOperatorComposition) RespondToRequestForClientIDWithProcessNameWithKeyWithPayload(id int16, name objectivec.IObject, key objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("respondToRequestForClientID:withProcessName:withKey:withPayload:"), id, name, key, payload)
	return objectivec.Object{ID: rv}
}

var _plxpcresponderoperatorcomposition_setoperatorblock_p0_key byte

func (p PLXPCResponderOperatorComposition) SetOperatorBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), _block0)
}
func (p PLXPCResponderOperatorComposition) InitWithOperatorWithRegistrationWithBlock(operator objectivec.IObject, registration objectivec.IObject, block VoidHandler) PLXPCResponderOperatorComposition {
	_block2, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLXPCResponderOperatorComposition](p.ID, objc.Sel("initWithOperator:withRegistration:withBlock:"), operator, registration, _block2)
	return rv
}
func (p PLXPCResponderOperatorComposition) InitWithWorkQueueWithRegistrationWithBlock(queue objectivec.IObject, registration objectivec.IObject, block VoidHandler) PLXPCResponderOperatorComposition {
	_block2, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLXPCResponderOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:withRegistration:withBlock:"), queue, registration, _block2)
	return rv
}

func (p PLXPCResponderOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLXPCResponderOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLXPCResponderOperatorComposition) Registration() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registration"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLXPCResponderOperatorComposition) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLXPCResponderOperatorComposition) SetWorkQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWorkQueue:"), value)
}

// SetOperatorBlockSync is a synchronous wrapper around [PLXPCResponderOperatorComposition.SetOperatorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLXPCResponderOperatorComposition) SetOperatorBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	p.SetOperatorBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithOperatorWithRegistrationWithBlockSync is a synchronous wrapper around [PLXPCResponderOperatorComposition.InitWithOperatorWithRegistrationWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLXPCResponderOperatorComposition) InitWithOperatorWithRegistrationWithBlockSync(ctx context.Context, operator objectivec.IObject, registration objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithOperatorWithRegistrationWithBlock(operator, registration, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithWorkQueueWithRegistrationWithBlockSync is a synchronous wrapper around [PLXPCResponderOperatorComposition.InitWithWorkQueueWithRegistrationWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLXPCResponderOperatorComposition) InitWithWorkQueueWithRegistrationWithBlockSync(ctx context.Context, queue objectivec.IObject, registration objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithWorkQueueWithRegistrationWithBlock(queue, registration, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
