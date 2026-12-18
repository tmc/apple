// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/gpurawcounter"
)

// The class instance for the [DTGPURawCounterGPURawCounter] class.
var (
	_DTGPURawCounterGPURawCounterClass     DTGPURawCounterGPURawCounterClass
	_DTGPURawCounterGPURawCounterClassOnce sync.Once
)

func getDTGPURawCounterGPURawCounterClass() DTGPURawCounterGPURawCounterClass {
	_DTGPURawCounterGPURawCounterClassOnce.Do(func() {
		_DTGPURawCounterGPURawCounterClass = DTGPURawCounterGPURawCounterClass{class: objc.GetClass("DTGPURawCounter_GPURawCounter")}
	})
	return _DTGPURawCounterGPURawCounterClass
}

// GetDTGPURawCounterGPURawCounterClass returns the class object for DTGPURawCounter_GPURawCounter.
func GetDTGPURawCounterGPURawCounterClass() DTGPURawCounterGPURawCounterClass {
	return getDTGPURawCounterGPURawCounterClass()
}

type DTGPURawCounterGPURawCounterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPURawCounterGPURawCounterClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPURawCounterGPURawCounterClass) Alloc() DTGPURawCounterGPURawCounter {
	rv := objc.SendIfResponds[DTGPURawCounterGPURawCounter](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPURawCounterGPURawCounter.CounterIdx]
//   - [DTGPURawCounterGPURawCounter.SetCounterIdx]
//   - [DTGPURawCounterGPURawCounter.RawCounterSelect]
//   - [DTGPURawCounterGPURawCounter.SetRawCounterSelect]
//   - [DTGPURawCounterGPURawCounter.SourceIdx]
//   - [DTGPURawCounterGPURawCounter.SetSourceIdx]
//   - [DTGPURawCounterGPURawCounter.ValueType]
//   - [DTGPURawCounterGPURawCounter.SetValueType]
//   - [DTGPURawCounterGPURawCounter.Width]
//   - [DTGPURawCounterGPURawCounter.SetWidth]
//   - [DTGPURawCounterGPURawCounter.InitWithNameWidth]
type DTGPURawCounterGPURawCounter struct {
	DTGPURawCounter
}

// DTGPURawCounterGPURawCounterFromID constructs a [DTGPURawCounterGPURawCounter] from an objc.ID.
func DTGPURawCounterGPURawCounterFromID(id objc.ID) DTGPURawCounterGPURawCounter {
	return DTGPURawCounterGPURawCounter{DTGPURawCounter: DTGPURawCounterFromID(id)}
}

// DTGPURawCounter_GPURawCounterFromID is an alias for [DTGPURawCounterGPURawCounterFromID] for cross-framework compatibility.
func DTGPURawCounter_GPURawCounterFromID(id objc.ID) DTGPURawCounterGPURawCounter {
	return DTGPURawCounterGPURawCounterFromID(id)
}

// Ensure DTGPURawCounterGPURawCounter implements IDTGPURawCounterGPURawCounter.
var _ IDTGPURawCounterGPURawCounter = DTGPURawCounterGPURawCounter{}

// An interface definition for the [DTGPURawCounterGPURawCounter] class.
//
// # Methods
//
//   - [IDTGPURawCounterGPURawCounter.CounterIdx]
//   - [IDTGPURawCounterGPURawCounter.SetCounterIdx]
//   - [IDTGPURawCounterGPURawCounter.RawCounterSelect]
//   - [IDTGPURawCounterGPURawCounter.SetRawCounterSelect]
//   - [IDTGPURawCounterGPURawCounter.SourceIdx]
//   - [IDTGPURawCounterGPURawCounter.SetSourceIdx]
//   - [IDTGPURawCounterGPURawCounter.ValueType]
//   - [IDTGPURawCounterGPURawCounter.SetValueType]
//   - [IDTGPURawCounterGPURawCounter.Width]
//   - [IDTGPURawCounterGPURawCounter.SetWidth]
//   - [IDTGPURawCounterGPURawCounter.InitWithNameWidth]
type IDTGPURawCounterGPURawCounter interface {
	IDTGPURawCounter

	// Topic: Methods

	CounterIdx() uint64
	SetCounterIdx(value uint64)
	RawCounterSelect() gpurawcounter.GPURawCounterSelect
	SetRawCounterSelect(value gpurawcounter.GPURawCounterSelect)
	SourceIdx() uint64
	SetSourceIdx(value uint64)
	ValueType() uint64
	SetValueType(value uint64)
	Width() uint32
	SetWidth(value uint32)
	InitWithNameWidth(name objectivec.IObject, width uint32) DTGPURawCounterGPURawCounter
}

// Init initializes the instance.
func (d DTGPURawCounterGPURawCounter) Init() DTGPURawCounterGPURawCounter {
	rv := objc.SendIfResponds[DTGPURawCounterGPURawCounter](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPURawCounterGPURawCounter) Autorelease() DTGPURawCounterGPURawCounter {
	rv := objc.SendIfResponds[DTGPURawCounterGPURawCounter](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPURawCounterGPURawCounter creates a new DTGPURawCounterGPURawCounter instance.
func NewDTGPURawCounterGPURawCounter() DTGPURawCounterGPURawCounter {
	class := getDTGPURawCounterGPURawCounterClass()
	rv := objc.SendIfResponds[DTGPURawCounterGPURawCounter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPURawCounterGPURawCounterWithName(name objectivec.IObject) DTGPURawCounterGPURawCounter {
	instance := getDTGPURawCounterGPURawCounterClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPURawCounterGPURawCounter{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:"), name)
	return DTGPURawCounterGPURawCounterFromID(rv)
}

func NewDTGPURawCounterGPURawCounterWithNameWidth(name objectivec.IObject, width uint32) DTGPURawCounterGPURawCounter {
	instance := getDTGPURawCounterGPURawCounterClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:width:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPURawCounterGPURawCounter{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:width:"), name, width)
	return DTGPURawCounterGPURawCounterFromID(rv)
}

func (d DTGPURawCounterGPURawCounter) InitWithNameWidth(name objectivec.IObject, width uint32) DTGPURawCounterGPURawCounter {
	rv := objc.SendIfResponds[DTGPURawCounterGPURawCounter](d.ID, objc.Sel("initWithName:width:"), name, width)
	return rv
}

func (d DTGPURawCounterGPURawCounter) CounterIdx() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("counterIdx"))
	return rv
}
func (d DTGPURawCounterGPURawCounter) SetCounterIdx(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCounterIdx:"), value)
}
func (d DTGPURawCounterGPURawCounter) RawCounterSelect() gpurawcounter.GPURawCounterSelect {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("rawCounterSelect"))
	return gpurawcounter.GPURawCounterSelectFromID(objc.ID(rv))
}
func (d DTGPURawCounterGPURawCounter) SetRawCounterSelect(value gpurawcounter.GPURawCounterSelect) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRawCounterSelect:"), value)
}
func (d DTGPURawCounterGPURawCounter) SourceIdx() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("sourceIdx"))
	return rv
}
func (d DTGPURawCounterGPURawCounter) SetSourceIdx(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSourceIdx:"), value)
}
func (d DTGPURawCounterGPURawCounter) ValueType() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("valueType"))
	return rv
}
func (d DTGPURawCounterGPURawCounter) SetValueType(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setValueType:"), value)
}
func (d DTGPURawCounterGPURawCounter) Width() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("width"))
	return rv
}
func (d DTGPURawCounterGPURawCounter) SetWidth(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setWidth:"), value)
}
