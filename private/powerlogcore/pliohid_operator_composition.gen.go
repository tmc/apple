// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLIOHIDOperatorComposition] class.
var (
	_PLIOHIDOperatorCompositionClass     PLIOHIDOperatorCompositionClass
	_PLIOHIDOperatorCompositionClassOnce sync.Once
)

func getPLIOHIDOperatorCompositionClass() PLIOHIDOperatorCompositionClass {
	_PLIOHIDOperatorCompositionClassOnce.Do(func() {
		_PLIOHIDOperatorCompositionClass = PLIOHIDOperatorCompositionClass{class: objc.GetClass("PLIOHIDOperatorComposition")}
	})
	return _PLIOHIDOperatorCompositionClass
}

// GetPLIOHIDOperatorCompositionClass returns the class object for PLIOHIDOperatorComposition.
func GetPLIOHIDOperatorCompositionClass() PLIOHIDOperatorCompositionClass {
	return getPLIOHIDOperatorCompositionClass()
}

type PLIOHIDOperatorCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLIOHIDOperatorCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLIOHIDOperatorCompositionClass) Alloc() PLIOHIDOperatorComposition {
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLIOHIDOperatorComposition.DoubleForKey]
//   - [PLIOHIDOperatorComposition.DictionaryForKey]
//   - [PLIOHIDOperatorComposition.Dealloc]
//   - [PLIOHIDOperatorComposition.InitWithOperatorForService]
//   - [PLIOHIDOperatorComposition.InitWithOperatorForServiceWithBlock]
//   - [PLIOHIDOperatorComposition.Operator]
//   - [PLIOHIDOperatorComposition.SetOperator]
//   - [PLIOHIDOperatorComposition.EventSystemClient]
//   - [PLIOHIDOperatorComposition.SetEventSystemClient]
//   - [PLIOHIDOperatorComposition.ServiceClients]
//   - [PLIOHIDOperatorComposition.SetServiceClients]
//   - [PLIOHIDOperatorComposition.ServiceName]
//   - [PLIOHIDOperatorComposition.SetServiceName]
//   - [PLIOHIDOperatorComposition.OperatorBlock]
//   - [PLIOHIDOperatorComposition.SetOperatorBlock]
type PLIOHIDOperatorComposition struct {
	objectivec.Object
}

// PLIOHIDOperatorCompositionFromID constructs a [PLIOHIDOperatorComposition] from an objc.ID.
func PLIOHIDOperatorCompositionFromID(id objc.ID) PLIOHIDOperatorComposition {
	return PLIOHIDOperatorComposition{objectivec.Object{ID: id}}
}

// Ensure PLIOHIDOperatorComposition implements IPLIOHIDOperatorComposition.
var _ IPLIOHIDOperatorComposition = PLIOHIDOperatorComposition{}

// An interface definition for the [PLIOHIDOperatorComposition] class.
//
// # Methods
//
//   - [IPLIOHIDOperatorComposition.DoubleForKey]
//   - [IPLIOHIDOperatorComposition.DictionaryForKey]
//   - [IPLIOHIDOperatorComposition.Dealloc]
//   - [IPLIOHIDOperatorComposition.InitWithOperatorForService]
//   - [IPLIOHIDOperatorComposition.InitWithOperatorForServiceWithBlock]
//   - [IPLIOHIDOperatorComposition.Operator]
//   - [IPLIOHIDOperatorComposition.SetOperator]
//   - [IPLIOHIDOperatorComposition.EventSystemClient]
//   - [IPLIOHIDOperatorComposition.SetEventSystemClient]
//   - [IPLIOHIDOperatorComposition.ServiceClients]
//   - [IPLIOHIDOperatorComposition.SetServiceClients]
//   - [IPLIOHIDOperatorComposition.ServiceName]
//   - [IPLIOHIDOperatorComposition.SetServiceName]
//   - [IPLIOHIDOperatorComposition.OperatorBlock]
//   - [IPLIOHIDOperatorComposition.SetOperatorBlock]
type IPLIOHIDOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	DoubleForKey(key objectivec.IObject) float64
	DictionaryForKey(key objectivec.IObject) objectivec.IObject
	Dealloc()
	InitWithOperatorForService(_operator objectivec.IObject, service objectivec.IObject) PLIOHIDOperatorComposition
	InitWithOperatorForServiceWithBlock(_operator objectivec.IObject, service objectivec.IObject, block unsafe.Pointer) PLIOHIDOperatorComposition
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	EventSystemClient() unsafe.Pointer
	SetEventSystemClient(value unsafe.Pointer)
	ServiceClients() foundation.INSArray
	SetServiceClients(value foundation.INSArray)
	ServiceName() string
	SetServiceName(value string)
	OperatorBlock() unsafe.Pointer
	SetOperatorBlock(value unsafe.Pointer)
}

// Init initializes the instance.
func (p PLIOHIDOperatorComposition) Init() PLIOHIDOperatorComposition {
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLIOHIDOperatorComposition) Autorelease() PLIOHIDOperatorComposition {
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLIOHIDOperatorComposition creates a new PLIOHIDOperatorComposition instance.
func NewPLIOHIDOperatorComposition() PLIOHIDOperatorComposition {
	class := getPLIOHIDOperatorCompositionClass()
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLIOHIDOperatorCompositionWithOperatorForService(_operator objectivec.IObject, service objectivec.IObject) PLIOHIDOperatorComposition {
	instance := getPLIOHIDOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forService:"), _operator, service)
	return PLIOHIDOperatorCompositionFromID(rv)
}

func NewPLIOHIDOperatorCompositionWithOperatorForServiceWithBlock(_operator objectivec.IObject, service objectivec.IObject, block unsafe.Pointer) PLIOHIDOperatorComposition {
	instance := getPLIOHIDOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forService:withBlock:"), _operator, service, block)
	return PLIOHIDOperatorCompositionFromID(rv)
}

func (p PLIOHIDOperatorComposition) DoubleForKey(key objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("doubleForKey:"), key)
	return rv
}
func (p PLIOHIDOperatorComposition) DictionaryForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dictionaryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLIOHIDOperatorComposition) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PLIOHIDOperatorComposition) InitWithOperatorForService(_operator objectivec.IObject, service objectivec.IObject) PLIOHIDOperatorComposition {
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](p.ID, objc.Sel("initWithOperator:forService:"), _operator, service)
	return rv
}
func (p PLIOHIDOperatorComposition) InitWithOperatorForServiceWithBlock(_operator objectivec.IObject, service objectivec.IObject, block unsafe.Pointer) PLIOHIDOperatorComposition {
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](p.ID, objc.Sel("initWithOperator:forService:withBlock:"), _operator, service, block)
	return rv
}

func (p PLIOHIDOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLIOHIDOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLIOHIDOperatorComposition) EventSystemClient() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("eventSystemClient"))
	return rv
}
func (p PLIOHIDOperatorComposition) SetEventSystemClient(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEventSystemClient:"), value)
}
func (p PLIOHIDOperatorComposition) ServiceClients() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serviceClients"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLIOHIDOperatorComposition) SetServiceClients(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setServiceClients:"), value)
}
func (p PLIOHIDOperatorComposition) ServiceName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serviceName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLIOHIDOperatorComposition) SetServiceName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setServiceName:"), objc.String(value))
}
func (p PLIOHIDOperatorComposition) OperatorBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("operatorBlock"))
	return rv
}
func (p PLIOHIDOperatorComposition) SetOperatorBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), value)
}
