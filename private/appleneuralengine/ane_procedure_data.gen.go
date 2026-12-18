// Code generated from Apple documentation for appleneuralengine. DO NOT EDIT.

package appleneuralengine

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ANEProcedureData] class.
var (
	_ANEProcedureDataClass     ANEProcedureDataClass
	_ANEProcedureDataClassOnce sync.Once
)

func getANEProcedureDataClass() ANEProcedureDataClass {
	_ANEProcedureDataClassOnce.Do(func() {
		_ANEProcedureDataClass = ANEProcedureDataClass{class: objc.GetClass("_ANEProcedureData")}
	})
	return _ANEProcedureDataClass
}

// GetANEProcedureDataClass returns the class object for _ANEProcedureData.
func GetANEProcedureDataClass() ANEProcedureDataClass {
	return getANEProcedureDataClass()
}

type ANEProcedureDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac ANEProcedureDataClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac ANEProcedureDataClass) Alloc() ANEProcedureData {
	rv := objc.SendIfResponds[ANEProcedureData](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ANEProcedureData.EncodeWithCoder]
//   - [ANEProcedureData.ProcedureSymbol]
//   - [ANEProcedureData.WeightArray]
//   - [ANEProcedureData.MutableWeightsBufferID]
//   - [ANEProcedureData.SetMutableWeightsBufferID]
//   - [ANEProcedureData.MutableWeightsBufferSize]
//   - [ANEProcedureData.SetMutableWeightsBufferSize]
//   - [ANEProcedureData.InitWithCoder]
//   - [ANEProcedureData.InitWithProcedureWeightArray]
type ANEProcedureData struct {
	objectivec.Object
}

// ANEProcedureDataFromID constructs a [ANEProcedureData] from an objc.ID.
func ANEProcedureDataFromID(id objc.ID) ANEProcedureData {
	return ANEProcedureData{objectivec.Object{ID: id}}
}

// Ensure ANEProcedureData implements IANEProcedureData.
var _ IANEProcedureData = ANEProcedureData{}

// An interface definition for the [ANEProcedureData] class.
//
// # Methods
//
//   - [IANEProcedureData.EncodeWithCoder]
//   - [IANEProcedureData.ProcedureSymbol]
//   - [IANEProcedureData.WeightArray]
//   - [IANEProcedureData.MutableWeightsBufferID]
//   - [IANEProcedureData.SetMutableWeightsBufferID]
//   - [IANEProcedureData.MutableWeightsBufferSize]
//   - [IANEProcedureData.SetMutableWeightsBufferSize]
//   - [IANEProcedureData.InitWithCoder]
//   - [IANEProcedureData.InitWithProcedureWeightArray]
type IANEProcedureData interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	ProcedureSymbol() string
	WeightArray() foundation.INSArray
	MutableWeightsBufferID() uint64
	SetMutableWeightsBufferID(value uint64)
	MutableWeightsBufferSize() uint64
	SetMutableWeightsBufferSize(value uint64)
	InitWithCoder(coder foundation.INSCoder) ANEProcedureData
	InitWithProcedureWeightArray(procedure objectivec.IObject, array objectivec.IObject) ANEProcedureData
}

// Init initializes the instance.
func (a ANEProcedureData) Init() ANEProcedureData {
	rv := objc.SendIfResponds[ANEProcedureData](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a ANEProcedureData) Autorelease() ANEProcedureData {
	rv := objc.SendIfResponds[ANEProcedureData](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewANEProcedureData creates a new ANEProcedureData instance.
func NewANEProcedureData() ANEProcedureData {
	class := getANEProcedureDataClass()
	rv := objc.SendIfResponds[ANEProcedureData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewANEProcedureDataWithCoder(coder objectivec.IObject) ANEProcedureData {
	instance := getANEProcedureDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ANEProcedureData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return ANEProcedureDataFromID(rv)
}

func NewANEProcedureDataWithProcedureWeightArray(procedure objectivec.IObject, array objectivec.IObject) ANEProcedureData {
	instance := getANEProcedureDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProcedure:weightArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ANEProcedureData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProcedure:weightArray:"), procedure, array)
	return ANEProcedureDataFromID(rv)
}

func (a ANEProcedureData) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (a ANEProcedureData) InitWithCoder(coder foundation.INSCoder) ANEProcedureData {
	rv := objc.SendIfResponds[ANEProcedureData](a.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (a ANEProcedureData) InitWithProcedureWeightArray(procedure objectivec.IObject, array objectivec.IObject) ANEProcedureData {
	rv := objc.SendIfResponds[ANEProcedureData](a.ID, objc.Sel("initWithProcedure:weightArray:"), procedure, array)
	return rv
}

func (_ANEProcedureDataClass ANEProcedureDataClass) ProcedureDataWithSymbolWeightArray(symbol objectivec.IObject, array objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEProcedureDataClass.class), objc.Sel("procedureDataWithSymbol:weightArray:"), symbol, array)
	return objectivec.Object{ID: rv}
}
func (_ANEProcedureDataClass ANEProcedureDataClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_ANEProcedureDataClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (a ANEProcedureData) ProcedureSymbol() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("procedureSymbol"))
	return foundation.NSStringFromID(rv).String()
}
func (a ANEProcedureData) WeightArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("weightArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (a ANEProcedureData) MutableWeightsBufferID() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("mutableWeightsBufferID"))
	return rv
}
func (a ANEProcedureData) SetMutableWeightsBufferID(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setMutableWeightsBufferID:"), value)
}
func (a ANEProcedureData) MutableWeightsBufferSize() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("mutableWeightsBufferSize"))
	return rv
}
func (a ANEProcedureData) SetMutableWeightsBufferSize(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setMutableWeightsBufferSize:"), value)
}
