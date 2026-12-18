// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [PLCoreOperator.AllOperators]
//   - [PLCoreOperator.Log]
//   - [PLCoreOperator.Operators]
//   - [PLCoreOperator.SetOperators]
//   - [PLCoreOperator.SetupEntryObjectsAndStorage]
//   - [PLCoreOperator.StartOperatorsOfSuperClassType]
//   - [PLCoreOperator.StartServicesForPreUnlockTelemetry]
//   - [PLCoreOperator.TablesToTrimConditionsForTrimDate]
//   - [PLCoreOperator.InitOperatorDependancies]
//   - [PLCoreOperator.InitOperatorDependanciesSynchronously]
//   - [PLCoreOperator.InitOperatorDependanciesWithBlock]
//   - [PLCoreOperator.InitTaskOperatorDependancies]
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
//   - [IPLCoreOperator.AllOperators]
//   - [IPLCoreOperator.Log]
//   - [IPLCoreOperator.Operators]
//   - [IPLCoreOperator.SetOperators]
//   - [IPLCoreOperator.SetupEntryObjectsAndStorage]
//   - [IPLCoreOperator.StartOperatorsOfSuperClassType]
//   - [IPLCoreOperator.StartServicesForPreUnlockTelemetry]
//   - [IPLCoreOperator.TablesToTrimConditionsForTrimDate]
//   - [IPLCoreOperator.InitOperatorDependancies]
//   - [IPLCoreOperator.InitOperatorDependanciesSynchronously]
//   - [IPLCoreOperator.InitOperatorDependanciesWithBlock]
//   - [IPLCoreOperator.InitTaskOperatorDependancies]
type IPLCoreOperator interface {
	objectivec.IObject

	// Topic: Methods

	AllOperators() objectivec.IObject
	Log()
	Operators() foundation.INSDictionary
	SetOperators(value foundation.INSDictionary)
	SetupEntryObjectsAndStorage(storage objectivec.IObject)
	StartOperatorsOfSuperClassType(type_ objc.Class)
	StartServicesForPreUnlockTelemetry()
	TablesToTrimConditionsForTrimDate(date objectivec.IObject) objectivec.IObject
	InitOperatorDependancies()
	InitOperatorDependanciesSynchronously()
	InitOperatorDependanciesWithBlock(block VoidHandler)
	InitTaskOperatorDependancies()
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

func (p PLCoreOperator) AllOperators() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("allOperators"))
	return objectivec.Object{ID: rv}
}
func (p PLCoreOperator) Log() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("log"))
}
func (p PLCoreOperator) SetupEntryObjectsAndStorage(storage objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupEntryObjectsAndStorage:"), storage)
}
func (p PLCoreOperator) StartOperatorsOfSuperClassType(type_ objc.Class) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startOperatorsOfSuperClassType:"), type_)
}
func (p PLCoreOperator) StartServicesForPreUnlockTelemetry() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startServicesForPreUnlockTelemetry"))
}
func (p PLCoreOperator) TablesToTrimConditionsForTrimDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tablesToTrimConditionsForTrimDate:"), date)
	return objectivec.Object{ID: rv}
}
func (p PLCoreOperator) InitOperatorDependancies() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initOperatorDependancies"))
}
func (p PLCoreOperator) InitOperatorDependanciesSynchronously() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initOperatorDependanciesSynchronously"))
}
func (p PLCoreOperator) InitOperatorDependanciesWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initOperatorDependanciesWithBlock:"), _block0)
}
func (p PLCoreOperator) InitTaskOperatorDependancies() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initTaskOperatorDependancies"))
}

func (_PLCoreOperatorClass PLCoreOperatorClass) RegisterOperator(operator objc.Class) {
	objc.SendIfResponds[struct{}](objc.ID(_PLCoreOperatorClass.class), objc.Sel("registerOperator:"), operator)
}
func (_PLCoreOperatorClass PLCoreOperatorClass) RegisteredOperators() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreOperatorClass.class), objc.Sel("registeredOperators"))
	return objectivec.Object{ID: rv}
}
func (_PLCoreOperatorClass PLCoreOperatorClass) RegisteredOperatorsOfSuperClassType(type_ objc.Class) objectivec.IObject {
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

// InitOperatorDependanciesWithBlockSync is a synchronous wrapper around [PLCoreOperator.InitOperatorDependanciesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCoreOperator) InitOperatorDependanciesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.InitOperatorDependanciesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
