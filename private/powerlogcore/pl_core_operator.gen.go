// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLCoreOperator] class.
var (
	_PLCoreOperatorClass     PLCoreOperatorClass
	_PLCoreOperatorClassOnce sync.Once
)

func getPLCoreOperatorClass() PLCoreOperatorClass {
	_PLCoreOperatorClassOnce.Do(func() {
		_PLCoreOperatorClass = PLCoreOperatorClass{class: objc.GetClass("PLCoreOperator")}
	})
	return _PLCoreOperatorClass
}

// GetPLCoreOperatorClass returns the class object for PLCoreOperator.
func GetPLCoreOperatorClass() PLCoreOperatorClass {
	return getPLCoreOperatorClass()
}

type PLCoreOperatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLCoreOperatorClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLCoreOperatorClass) Alloc() PLCoreOperator {
	rv := objc.SendIfResponds[PLCoreOperator](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLCoreOperator.Log]
//   - [PLCoreOperator.Dealloc]
//   - [PLCoreOperator.StartOperatorsOfSuperClassType]
//   - [PLCoreOperator.AllOperators]
//   - [PLCoreOperator.SetupEntryObjectsAndStorage]
//   - [PLCoreOperator.StartServicesForPreUnlockTelemetry]
//   - [PLCoreOperator.TablesToTrimConditionsForTrimDate]
//   - [PLCoreOperator.InitOperatorDependancies]
//   - [PLCoreOperator.InitTaskOperatorDependancies]
//   - [PLCoreOperator.InitOperatorDependanciesWithBlock]
//   - [PLCoreOperator.Operators]
//   - [PLCoreOperator.SetOperators]
type PLCoreOperator struct {
	objectivec.Object
}

// PLCoreOperatorFromID constructs a [PLCoreOperator] from an objc.ID.
func PLCoreOperatorFromID(id objc.ID) PLCoreOperator {
	return PLCoreOperator{objectivec.Object{ID: id}}
}

// Ensure PLCoreOperator implements IPLCoreOperator.
var _ IPLCoreOperator = PLCoreOperator{}

// An interface definition for the [PLCoreOperator] class.
//
// # Methods
//
//   - [IPLCoreOperator.Log]
//   - [IPLCoreOperator.Dealloc]
//   - [IPLCoreOperator.StartOperatorsOfSuperClassType]
//   - [IPLCoreOperator.AllOperators]
//   - [IPLCoreOperator.SetupEntryObjectsAndStorage]
//   - [IPLCoreOperator.StartServicesForPreUnlockTelemetry]
//   - [IPLCoreOperator.TablesToTrimConditionsForTrimDate]
//   - [IPLCoreOperator.InitOperatorDependancies]
//   - [IPLCoreOperator.InitTaskOperatorDependancies]
//   - [IPLCoreOperator.InitOperatorDependanciesWithBlock]
//   - [IPLCoreOperator.Operators]
//   - [IPLCoreOperator.SetOperators]
type IPLCoreOperator interface {
	objectivec.IObject

	// Topic: Methods

	Log()
	Dealloc()
	StartOperatorsOfSuperClassType(type_ objectivec.Class)
	AllOperators() objectivec.IObject
	SetupEntryObjectsAndStorage(storage objectivec.IObject)
	StartServicesForPreUnlockTelemetry()
	TablesToTrimConditionsForTrimDate(date objectivec.IObject) objectivec.IObject
	InitOperatorDependancies() PLCoreOperator
	InitTaskOperatorDependancies() PLCoreOperator
	InitOperatorDependanciesWithBlock(block unsafe.Pointer) PLCoreOperator
	Operators() foundation.INSDictionary
	SetOperators(value foundation.INSDictionary)
}

// Init initializes the instance.
func (p PLCoreOperator) Init() PLCoreOperator {
	rv := objc.SendIfResponds[PLCoreOperator](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLCoreOperator) Autorelease() PLCoreOperator {
	rv := objc.SendIfResponds[PLCoreOperator](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLCoreOperator creates a new PLCoreOperator instance.
func NewPLCoreOperator() PLCoreOperator {
	class := getPLCoreOperatorClass()
	rv := objc.SendIfResponds[PLCoreOperator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLCoreOperator) Log() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("log"))
}
func (p PLCoreOperator) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PLCoreOperator) StartOperatorsOfSuperClassType(type_ objectivec.Class) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startOperatorsOfSuperClassType:"), type_)
}
func (p PLCoreOperator) AllOperators() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("allOperators"))
	return objectivec.Object{ID: rv}
}
func (p PLCoreOperator) SetupEntryObjectsAndStorage(storage objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupEntryObjectsAndStorage:"), storage)
}
func (p PLCoreOperator) StartServicesForPreUnlockTelemetry() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startServicesForPreUnlockTelemetry"))
}
func (p PLCoreOperator) TablesToTrimConditionsForTrimDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tablesToTrimConditionsForTrimDate:"), date)
	return objectivec.Object{ID: rv}
}
func (p PLCoreOperator) InitOperatorDependancies() PLCoreOperator {
	rv := objc.SendIfResponds[PLCoreOperator](p.ID, objc.Sel("initOperatorDependancies"))
	return rv
}
func (p PLCoreOperator) InitTaskOperatorDependancies() PLCoreOperator {
	rv := objc.SendIfResponds[PLCoreOperator](p.ID, objc.Sel("initTaskOperatorDependancies"))
	return rv
}
func (p PLCoreOperator) InitOperatorDependanciesWithBlock(block unsafe.Pointer) PLCoreOperator {
	rv := objc.SendIfResponds[PLCoreOperator](p.ID, objc.Sel("initOperatorDependanciesWithBlock:"), block)
	return rv
}

func (_PLCoreOperatorClass PLCoreOperatorClass) RegisterOperator(_operator objectivec.Class) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLCoreOperatorClass.class), objc.Sel("registerOperator:"), _operator)
}
func (_PLCoreOperatorClass PLCoreOperatorClass) RegisteredOperators() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreOperatorClass.class), objc.Sel("registeredOperators"))
	return objectivec.Object{ID: rv}
}
func (_PLCoreOperatorClass PLCoreOperatorClass) RegisteredOperatorsOfSuperClassType(type_ objectivec.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreOperatorClass.class), objc.Sel("registeredOperatorsOfSuperClassType:"), type_)
	return objectivec.Object{ID: rv}
}

func (p PLCoreOperator) Operators() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operators"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLCoreOperator) SetOperators(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperators:"), value)
}
