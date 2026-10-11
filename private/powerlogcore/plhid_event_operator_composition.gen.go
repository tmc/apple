// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLHIDEventOperatorComposition] class.
var (
	_PLHIDEventOperatorCompositionClass     PLHIDEventOperatorCompositionClass
	_PLHIDEventOperatorCompositionClassOnce sync.Once
)

func getPLHIDEventOperatorCompositionClass() PLHIDEventOperatorCompositionClass {
	_PLHIDEventOperatorCompositionClassOnce.Do(func() {
		_PLHIDEventOperatorCompositionClass = PLHIDEventOperatorCompositionClass{class: objc.GetClass("PLHIDEventOperatorComposition")}
	})
	return _PLHIDEventOperatorCompositionClass
}

// GetPLHIDEventOperatorCompositionClass returns the class object for PLHIDEventOperatorComposition.
func GetPLHIDEventOperatorCompositionClass() PLHIDEventOperatorCompositionClass {
	return getPLHIDEventOperatorCompositionClass()
}

type PLHIDEventOperatorCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLHIDEventOperatorCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLHIDEventOperatorCompositionClass) Alloc() PLHIDEventOperatorComposition {
	rv := objc.SendIfResponds[PLHIDEventOperatorComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLHIDEventOperatorComposition.HandleEvent]
//   - [PLHIDEventOperatorComposition.InitWithOperatorForUsagePageAndUsageWithBlock]
//   - [PLHIDEventOperatorComposition.Operator]
//   - [PLHIDEventOperatorComposition.SetOperator]
//   - [PLHIDEventOperatorComposition.EventSystemClient]
//   - [PLHIDEventOperatorComposition.SetEventSystemClient]
//   - [PLHIDEventOperatorComposition.OperatorBlock]
//   - [PLHIDEventOperatorComposition.SetOperatorBlock]
type PLHIDEventOperatorComposition struct {
	objectivec.Object
}

// PLHIDEventOperatorCompositionFromID constructs a [PLHIDEventOperatorComposition] from an objc.ID.
func PLHIDEventOperatorCompositionFromID(id objc.ID) PLHIDEventOperatorComposition {
	return PLHIDEventOperatorComposition{objectivec.Object{ID: id}}
}

// Ensure PLHIDEventOperatorComposition implements IPLHIDEventOperatorComposition.
var _ IPLHIDEventOperatorComposition = PLHIDEventOperatorComposition{}

// An interface definition for the [PLHIDEventOperatorComposition] class.
//
// # Methods
//
//   - [IPLHIDEventOperatorComposition.HandleEvent]
//   - [IPLHIDEventOperatorComposition.InitWithOperatorForUsagePageAndUsageWithBlock]
//   - [IPLHIDEventOperatorComposition.Operator]
//   - [IPLHIDEventOperatorComposition.SetOperator]
//   - [IPLHIDEventOperatorComposition.EventSystemClient]
//   - [IPLHIDEventOperatorComposition.SetEventSystemClient]
//   - [IPLHIDEventOperatorComposition.OperatorBlock]
//   - [IPLHIDEventOperatorComposition.SetOperatorBlock]
type IPLHIDEventOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	HandleEvent(event unsafe.Pointer)
	InitWithOperatorForUsagePageAndUsageWithBlock(_operator objectivec.IObject, page uint64, usage uint64, block unsafe.Pointer) PLHIDEventOperatorComposition
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	EventSystemClient() unsafe.Pointer
	SetEventSystemClient(value unsafe.Pointer)
	OperatorBlock() unsafe.Pointer
	SetOperatorBlock(value unsafe.Pointer)
}

// Init initializes the instance.
func (p PLHIDEventOperatorComposition) Init() PLHIDEventOperatorComposition {
	rv := objc.SendIfResponds[PLHIDEventOperatorComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLHIDEventOperatorComposition) Autorelease() PLHIDEventOperatorComposition {
	rv := objc.SendIfResponds[PLHIDEventOperatorComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLHIDEventOperatorComposition creates a new PLHIDEventOperatorComposition instance.
func NewPLHIDEventOperatorComposition() PLHIDEventOperatorComposition {
	class := getPLHIDEventOperatorCompositionClass()
	rv := objc.SendIfResponds[PLHIDEventOperatorComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLHIDEventOperatorCompositionWithOperatorForUsagePageAndUsageWithBlock(_operator objectivec.IObject, page uint64, usage uint64, block unsafe.Pointer) PLHIDEventOperatorComposition {
	instance := getPLHIDEventOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forUsagePage:andUsage:withBlock:"), _operator, page, usage, block)
	return PLHIDEventOperatorCompositionFromID(rv)
}

func (p PLHIDEventOperatorComposition) HandleEvent(event unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("handleEvent:"), event)
}
func (p PLHIDEventOperatorComposition) InitWithOperatorForUsagePageAndUsageWithBlock(_operator objectivec.IObject, page uint64, usage uint64, block unsafe.Pointer) PLHIDEventOperatorComposition {
	rv := objc.SendIfResponds[PLHIDEventOperatorComposition](p.ID, objc.Sel("initWithOperator:forUsagePage:andUsage:withBlock:"), _operator, page, usage, block)
	return rv
}

func (p PLHIDEventOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLHIDEventOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLHIDEventOperatorComposition) EventSystemClient() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("eventSystemClient"))
	return rv
}
func (p PLHIDEventOperatorComposition) SetEventSystemClient(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEventSystemClient:"), value)
}
func (p PLHIDEventOperatorComposition) OperatorBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("operatorBlock"))
	return rv
}
func (p PLHIDEventOperatorComposition) SetOperatorBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), value)
}
