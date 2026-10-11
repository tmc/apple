// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLXPCListenerOperatorComposition] class.
var (
	_PLXPCListenerOperatorCompositionClass     PLXPCListenerOperatorCompositionClass
	_PLXPCListenerOperatorCompositionClassOnce sync.Once
)

func getPLXPCListenerOperatorCompositionClass() PLXPCListenerOperatorCompositionClass {
	_PLXPCListenerOperatorCompositionClassOnce.Do(func() {
		_PLXPCListenerOperatorCompositionClass = PLXPCListenerOperatorCompositionClass{class: objc.GetClass("PLXPCListenerOperatorComposition")}
	})
	return _PLXPCListenerOperatorCompositionClass
}

// GetPLXPCListenerOperatorCompositionClass returns the class object for PLXPCListenerOperatorComposition.
func GetPLXPCListenerOperatorCompositionClass() PLXPCListenerOperatorCompositionClass {
	return getPLXPCListenerOperatorCompositionClass()
}

type PLXPCListenerOperatorCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLXPCListenerOperatorCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLXPCListenerOperatorCompositionClass) Alloc() PLXPCListenerOperatorComposition {
	rv := objc.SendIfResponds[PLXPCListenerOperatorComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLXPCListenerOperatorComposition.MessageRecievedForClientIDWithProcessNameWithKeyWithPayload]
//   - [PLXPCListenerOperatorComposition.InitWithOperatorWithRegistrationWithBlock]
//   - [PLXPCListenerOperatorComposition.Operator]
//   - [PLXPCListenerOperatorComposition.SetOperator]
//   - [PLXPCListenerOperatorComposition.Registration]
//   - [PLXPCListenerOperatorComposition.OperatorBlock]
//   - [PLXPCListenerOperatorComposition.SetOperatorBlock]
type PLXPCListenerOperatorComposition struct {
	objectivec.Object
}

// PLXPCListenerOperatorCompositionFromID constructs a [PLXPCListenerOperatorComposition] from an objc.ID.
func PLXPCListenerOperatorCompositionFromID(id objc.ID) PLXPCListenerOperatorComposition {
	return PLXPCListenerOperatorComposition{objectivec.Object{ID: id}}
}

// Ensure PLXPCListenerOperatorComposition implements IPLXPCListenerOperatorComposition.
var _ IPLXPCListenerOperatorComposition = PLXPCListenerOperatorComposition{}

// An interface definition for the [PLXPCListenerOperatorComposition] class.
//
// # Methods
//
//   - [IPLXPCListenerOperatorComposition.MessageRecievedForClientIDWithProcessNameWithKeyWithPayload]
//   - [IPLXPCListenerOperatorComposition.InitWithOperatorWithRegistrationWithBlock]
//   - [IPLXPCListenerOperatorComposition.Operator]
//   - [IPLXPCListenerOperatorComposition.SetOperator]
//   - [IPLXPCListenerOperatorComposition.Registration]
//   - [IPLXPCListenerOperatorComposition.OperatorBlock]
//   - [IPLXPCListenerOperatorComposition.SetOperatorBlock]
type IPLXPCListenerOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	MessageRecievedForClientIDWithProcessNameWithKeyWithPayload(id int16, name objectivec.IObject, key objectivec.IObject, payload objectivec.IObject)
	InitWithOperatorWithRegistrationWithBlock(_operator objectivec.IObject, registration objectivec.IObject, block unsafe.Pointer) PLXPCListenerOperatorComposition
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	Registration() foundation.INSDictionary
	OperatorBlock() unsafe.Pointer
	SetOperatorBlock(value unsafe.Pointer)
}

// Init initializes the instance.
func (p PLXPCListenerOperatorComposition) Init() PLXPCListenerOperatorComposition {
	rv := objc.SendIfResponds[PLXPCListenerOperatorComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLXPCListenerOperatorComposition) Autorelease() PLXPCListenerOperatorComposition {
	rv := objc.SendIfResponds[PLXPCListenerOperatorComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLXPCListenerOperatorComposition creates a new PLXPCListenerOperatorComposition instance.
func NewPLXPCListenerOperatorComposition() PLXPCListenerOperatorComposition {
	class := getPLXPCListenerOperatorCompositionClass()
	rv := objc.SendIfResponds[PLXPCListenerOperatorComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLXPCListenerOperatorCompositionWithOperatorWithRegistrationWithBlock(_operator objectivec.IObject, registration objectivec.IObject, block unsafe.Pointer) PLXPCListenerOperatorComposition {
	instance := getPLXPCListenerOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:withRegistration:withBlock:"), _operator, registration, block)
	return PLXPCListenerOperatorCompositionFromID(rv)
}

func (p PLXPCListenerOperatorComposition) MessageRecievedForClientIDWithProcessNameWithKeyWithPayload(id int16, name objectivec.IObject, key objectivec.IObject, payload objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("messageRecievedForClientID:withProcessName:withKey:withPayload:"), id, name, key, payload)
}
func (p PLXPCListenerOperatorComposition) InitWithOperatorWithRegistrationWithBlock(_operator objectivec.IObject, registration objectivec.IObject, block unsafe.Pointer) PLXPCListenerOperatorComposition {
	rv := objc.SendIfResponds[PLXPCListenerOperatorComposition](p.ID, objc.Sel("initWithOperator:withRegistration:withBlock:"), _operator, registration, block)
	return rv
}

func (p PLXPCListenerOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLXPCListenerOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLXPCListenerOperatorComposition) Registration() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registration"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLXPCListenerOperatorComposition) OperatorBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("operatorBlock"))
	return rv
}
func (p PLXPCListenerOperatorComposition) SetOperatorBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), value)
}
