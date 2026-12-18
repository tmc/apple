// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLAccountingOperator] class.
var (
	_PLAccountingOperatorClass     PLAccountingOperatorClass
	_PLAccountingOperatorClassOnce sync.Once
)

func getPLAccountingOperatorClass() PLAccountingOperatorClass {
	_PLAccountingOperatorClassOnce.Do(func() {
		_PLAccountingOperatorClass = PLAccountingOperatorClass{class: objc.GetClass("PLAccountingOperator")}
	})
	return _PLAccountingOperatorClass
}

// GetPLAccountingOperatorClass returns the class object for PLAccountingOperator.
func GetPLAccountingOperatorClass() PLAccountingOperatorClass {
	return getPLAccountingOperatorClass()
}

type PLAccountingOperatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLAccountingOperatorClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLAccountingOperatorClass) Alloc() PLAccountingOperator {
	rv := objc.SendIfResponds[PLAccountingOperator](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLAccountingOperator.RuleIDToPendingJobs]
//   - [PLAccountingOperator.SetRuleIDToPendingJobs]
//   - [PLAccountingOperator.Rules]
//   - [PLAccountingOperator.SetRules]
//   - [PLAccountingOperator.StartAccounting]
//   - [PLAccountingOperator.StopAccounting]
type PLAccountingOperator struct {
	PLOperator
}

// PLAccountingOperatorFromID constructs a [PLAccountingOperator] from an objc.ID.
func PLAccountingOperatorFromID(id objc.ID) PLAccountingOperator {
	return PLAccountingOperator{PLOperator: PLOperatorFromID(id)}
}

// Ensure PLAccountingOperator implements IPLAccountingOperator.
var _ IPLAccountingOperator = PLAccountingOperator{}

// An interface definition for the [PLAccountingOperator] class.
//
// # Methods
//
//   - [IPLAccountingOperator.RuleIDToPendingJobs]
//   - [IPLAccountingOperator.SetRuleIDToPendingJobs]
//   - [IPLAccountingOperator.Rules]
//   - [IPLAccountingOperator.SetRules]
//   - [IPLAccountingOperator.StartAccounting]
//   - [IPLAccountingOperator.StopAccounting]
type IPLAccountingOperator interface {
	IPLOperator

	// Topic: Methods

	RuleIDToPendingJobs() foundation.INSDictionary
	SetRuleIDToPendingJobs(value foundation.INSDictionary)
	Rules() foundation.INSSet
	SetRules(value foundation.INSSet)
	StartAccounting()
	StopAccounting()
}

// Init initializes the instance.
func (p PLAccountingOperator) Init() PLAccountingOperator {
	rv := objc.SendIfResponds[PLAccountingOperator](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLAccountingOperator) Autorelease() PLAccountingOperator {
	rv := objc.SendIfResponds[PLAccountingOperator](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLAccountingOperator creates a new PLAccountingOperator instance.
func NewPLAccountingOperator() PLAccountingOperator {
	class := getPLAccountingOperatorClass()
	rv := objc.SendIfResponds[PLAccountingOperator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLAccountingOperatorForTest() PLAccountingOperator {
	instance := getPLAccountingOperatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForTest")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLAccountingOperator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForTest"))
	return PLAccountingOperatorFromID(rv)
}

func (p PLAccountingOperator) StartAccounting() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startAccounting"))
}
func (p PLAccountingOperator) StopAccounting() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("stopAccounting"))
}

func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryAggregateDefinitionEnergy() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryAggregateDefinitionEnergy"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryAggregateDefinitionQualificationEnergy() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryAggregateDefinitionQualificationEnergy"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventBackwardDefinitionDistributionEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventBackwardDefinitionDistributionEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventBackwardDefinitionPowerEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventBackwardDefinitionPowerEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventBackwardDefinitionQualificationEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventBackwardDefinitionQualificationEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventForwardDefinitionDistributionEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventForwardDefinitionDistributionEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventForwardDefinitionPowerEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventForwardDefinitionPowerEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventForwardDefinitionQualificationEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventForwardDefinitionQualificationEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventIntervalDefinitionDebugEnergyEstimateEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventIntervalDefinitionDebugEnergyEstimateEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventIntervalDefinitionDistributionEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventIntervalDefinitionDistributionEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventIntervalDefinitionEnergyEstimateEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventIntervalDefinitionEnergyEstimateEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventIntervalDefinitionPowerEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventIntervalDefinitionPowerEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventIntervalDefinitionQualificationEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventIntervalDefinitionQualificationEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventNoneDefinitionDistributionRules() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventNoneDefinitionDistributionRules"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventNoneDefinitionNodes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventNoneDefinitionNodes"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventNoneDefinitionQualificationRules() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventNoneDefinitionQualificationRules"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventPointDefinitionDistributionEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventPointDefinitionDistributionEvents"))
	return objectivec.Object{ID: rv}
}
func (_PLAccountingOperatorClass PLAccountingOperatorClass) EntryEventPointDefinitionQualificationEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLAccountingOperatorClass.class), objc.Sel("entryEventPointDefinitionQualificationEvents"))
	return objectivec.Object{ID: rv}
}

func (p PLAccountingOperator) RuleIDToPendingJobs() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("ruleIDToPendingJobs"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLAccountingOperator) SetRuleIDToPendingJobs(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRuleIDToPendingJobs:"), value)
}
func (p PLAccountingOperator) Rules() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("rules"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (p PLAccountingOperator) SetRules(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRules:"), value)
}
