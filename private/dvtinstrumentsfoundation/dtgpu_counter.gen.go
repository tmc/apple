// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUCounter] class.
var (
	_DTGPUCounterClass     DTGPUCounterClass
	_DTGPUCounterClassOnce sync.Once
)

func getDTGPUCounterClass() DTGPUCounterClass {
	_DTGPUCounterClassOnce.Do(func() {
		_DTGPUCounterClass = DTGPUCounterClass{class: objc.GetClass("DTGPUCounter")}
	})
	return _DTGPUCounterClass
}

// GetDTGPUCounterClass returns the class object for DTGPUCounter.
func GetDTGPUCounterClass() DTGPUCounterClass {
	return getDTGPUCounterClass()
}

type DTGPUCounterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUCounterClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUCounterClass) Alloc() DTGPUCounter {
	rv := objc.SendIfResponds[DTGPUCounter](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUCounter.CounterDescription]
//   - [DTGPUCounter.SetCounterDescription]
//   - [DTGPUCounter.FunctionName]
//   - [DTGPUCounter.SetFunctionName]
//   - [DTGPUCounter.GroupIndex]
//   - [DTGPUCounter.SetGroupIndex]
//   - [DTGPUCounter.InfoArray]
//   - [DTGPUCounter.MaxValue]
//   - [DTGPUCounter.SetMaxValue]
//   - [DTGPUCounter.Multiplier]
//   - [DTGPUCounter.SetMultiplier]
//   - [DTGPUCounter.Name]
//   - [DTGPUCounter.RawCounters]
//   - [DTGPUCounter.SetRawCounters]
//   - [DTGPUCounter.RequiresWeightAccumulation]
//   - [DTGPUCounter.Type]
//   - [DTGPUCounter.SetType]
//   - [DTGPUCounter.InitWithNameMaxValue]
type DTGPUCounter struct {
	objectivec.Object
}

// DTGPUCounterFromID constructs a [DTGPUCounter] from an objc.ID.
func DTGPUCounterFromID(id objc.ID) DTGPUCounter {
	return DTGPUCounter{objectivec.Object{ID: id}}
}

// Ensure DTGPUCounter implements IDTGPUCounter.
var _ IDTGPUCounter = DTGPUCounter{}

// An interface definition for the [DTGPUCounter] class.
//
// # Methods
//
//   - [IDTGPUCounter.CounterDescription]
//   - [IDTGPUCounter.SetCounterDescription]
//   - [IDTGPUCounter.FunctionName]
//   - [IDTGPUCounter.SetFunctionName]
//   - [IDTGPUCounter.GroupIndex]
//   - [IDTGPUCounter.SetGroupIndex]
//   - [IDTGPUCounter.InfoArray]
//   - [IDTGPUCounter.MaxValue]
//   - [IDTGPUCounter.SetMaxValue]
//   - [IDTGPUCounter.Multiplier]
//   - [IDTGPUCounter.SetMultiplier]
//   - [IDTGPUCounter.Name]
//   - [IDTGPUCounter.RawCounters]
//   - [IDTGPUCounter.SetRawCounters]
//   - [IDTGPUCounter.RequiresWeightAccumulation]
//   - [IDTGPUCounter.Type]
//   - [IDTGPUCounter.SetType]
//   - [IDTGPUCounter.InitWithNameMaxValue]
type IDTGPUCounter interface {
	objectivec.IObject

	// Topic: Methods

	CounterDescription() string
	SetCounterDescription(value string)
	FunctionName() string
	SetFunctionName(value string)
	GroupIndex() uint32
	SetGroupIndex(value uint32)
	InfoArray() objectivec.IObject
	MaxValue() uint64
	SetMaxValue(value uint64)
	Multiplier() uint32
	SetMultiplier(value uint32)
	Name() string
	RawCounters() foundation.INSArray
	SetRawCounters(value foundation.INSArray)
	RequiresWeightAccumulation() bool
	Type() string
	SetType(value string)
	InitWithNameMaxValue(name objectivec.IObject, value uint64) DTGPUCounter
}

// Init initializes the instance.
func (d DTGPUCounter) Init() DTGPUCounter {
	rv := objc.SendIfResponds[DTGPUCounter](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUCounter) Autorelease() DTGPUCounter {
	rv := objc.SendIfResponds[DTGPUCounter](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUCounter creates a new DTGPUCounter instance.
func NewDTGPUCounter() DTGPUCounter {
	class := getDTGPUCounterClass()
	rv := objc.SendIfResponds[DTGPUCounter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUCounterWithNameMaxValue(name objectivec.IObject, value uint64) DTGPUCounter {
	instance := getDTGPUCounterClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:maxValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUCounter{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:maxValue:"), name, value)
	return DTGPUCounterFromID(rv)
}

func (d DTGPUCounter) InfoArray() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("infoArray"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUCounter) InitWithNameMaxValue(name objectivec.IObject, value uint64) DTGPUCounter {
	rv := objc.SendIfResponds[DTGPUCounter](d.ID, objc.Sel("initWithName:maxValue:"), name, value)
	return rv
}

func (d DTGPUCounter) CounterDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("counterDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUCounter) SetCounterDescription(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCounterDescription:"), objc.String(value))
}
func (d DTGPUCounter) FunctionName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("functionName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUCounter) SetFunctionName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFunctionName:"), objc.String(value))
}
func (d DTGPUCounter) GroupIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("groupIndex"))
	return rv
}
func (d DTGPUCounter) SetGroupIndex(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGroupIndex:"), value)
}
func (d DTGPUCounter) MaxValue() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("maxValue"))
	return rv
}
func (d DTGPUCounter) SetMaxValue(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMaxValue:"), value)
}
func (d DTGPUCounter) Multiplier() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("multiplier"))
	return rv
}
func (d DTGPUCounter) SetMultiplier(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMultiplier:"), value)
}
func (d DTGPUCounter) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUCounter) RawCounters() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("rawCounters"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTGPUCounter) SetRawCounters(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRawCounters:"), value)
}
func (d DTGPUCounter) RequiresWeightAccumulation() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("requiresWeightAccumulation"))
	return rv
}
func (d DTGPUCounter) Type() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUCounter) SetType(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}
