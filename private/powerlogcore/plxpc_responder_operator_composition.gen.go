// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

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
//   - [PLXPCResponderOperatorComposition.RespondToRequestForClientIDWithProcessNameWithKeyWithPayload]
//   - [PLXPCResponderOperatorComposition.InitWithOperatorWithRegistrationWithBlock]
//   - [PLXPCResponderOperatorComposition.InitWithWorkQueueWithRegistrationWithBlock]
//   - [PLXPCResponderOperatorComposition.Operator]
//   - [PLXPCResponderOperatorComposition.SetOperator]
//   - [PLXPCResponderOperatorComposition.WorkQueue]
//   - [PLXPCResponderOperatorComposition.SetWorkQueue]
//   - [PLXPCResponderOperatorComposition.Registration]
//   - [PLXPCResponderOperatorComposition.OperatorBlock]
//   - [PLXPCResponderOperatorComposition.SetOperatorBlock]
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
//   - [IPLXPCResponderOperatorComposition.RespondToRequestForClientIDWithProcessNameWithKeyWithPayload]
//   - [IPLXPCResponderOperatorComposition.InitWithOperatorWithRegistrationWithBlock]
//   - [IPLXPCResponderOperatorComposition.InitWithWorkQueueWithRegistrationWithBlock]
//   - [IPLXPCResponderOperatorComposition.Operator]
//   - [IPLXPCResponderOperatorComposition.SetOperator]
//   - [IPLXPCResponderOperatorComposition.WorkQueue]
//   - [IPLXPCResponderOperatorComposition.SetWorkQueue]
//   - [IPLXPCResponderOperatorComposition.Registration]
//   - [IPLXPCResponderOperatorComposition.OperatorBlock]
//   - [IPLXPCResponderOperatorComposition.SetOperatorBlock]
type IPLXPCResponderOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	RespondToRequestForClientIDWithProcessNameWithKeyWithPayload(id int16, name objectivec.IObject, key objectivec.IObject, payload objectivec.IObject) objectivec.IObject
	InitWithOperatorWithRegistrationWithBlock(_operator objectivec.IObject, registration objectivec.IObject, block unsafe.Pointer) PLXPCResponderOperatorComposition
	InitWithWorkQueueWithRegistrationWithBlock(queue objectivec.IObject, registration objectivec.IObject, block unsafe.Pointer) PLXPCResponderOperatorComposition
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	WorkQueue() objectivec.Object
	SetWorkQueue(value objectivec.Object)
	Registration() foundation.INSDictionary
	OperatorBlock() unsafe.Pointer
	SetOperatorBlock(value unsafe.Pointer)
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

func NewPLXPCResponderOperatorCompositionWithOperatorWithRegistrationWithBlock(_operator objectivec.IObject, registration objectivec.IObject, block unsafe.Pointer) PLXPCResponderOperatorComposition {
	instance := getPLXPCResponderOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:withRegistration:withBlock:"), _operator, registration, block)
	return PLXPCResponderOperatorCompositionFromID(rv)
}

func NewPLXPCResponderOperatorCompositionWithWorkQueueWithRegistrationWithBlock(queue objectivec.IObject, registration objectivec.IObject, block unsafe.Pointer) PLXPCResponderOperatorComposition {
	instance := getPLXPCResponderOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkQueue:withRegistration:withBlock:"), queue, registration, block)
	return PLXPCResponderOperatorCompositionFromID(rv)
}

func (p PLXPCResponderOperatorComposition) RespondToRequestForClientIDWithProcessNameWithKeyWithPayload(id int16, name objectivec.IObject, key objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("respondToRequestForClientID:withProcessName:withKey:withPayload:"), id, name, key, payload)
	return objectivec.Object{ID: rv}
}
func (p PLXPCResponderOperatorComposition) InitWithOperatorWithRegistrationWithBlock(_operator objectivec.IObject, registration objectivec.IObject, block unsafe.Pointer) PLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[PLXPCResponderOperatorComposition](p.ID, objc.Sel("initWithOperator:withRegistration:withBlock:"), _operator, registration, block)
	return rv
}
func (p PLXPCResponderOperatorComposition) InitWithWorkQueueWithRegistrationWithBlock(queue objectivec.IObject, registration objectivec.IObject, block unsafe.Pointer) PLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[PLXPCResponderOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:withRegistration:withBlock:"), queue, registration, block)
	return rv
}

func (p PLXPCResponderOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLXPCResponderOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLXPCResponderOperatorComposition) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLXPCResponderOperatorComposition) SetWorkQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWorkQueue:"), value)
}
func (p PLXPCResponderOperatorComposition) Registration() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registration"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLXPCResponderOperatorComposition) OperatorBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("operatorBlock"))
	return rv
}
func (p PLXPCResponderOperatorComposition) SetOperatorBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), value)
}
