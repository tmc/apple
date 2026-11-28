// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderAnalyzerResult] class.
var (
	_DYShaderAnalyzerResultClass     DYShaderAnalyzerResultClass
	_DYShaderAnalyzerResultClassOnce sync.Once
)

func getDYShaderAnalyzerResultClass() DYShaderAnalyzerResultClass {
	_DYShaderAnalyzerResultClassOnce.Do(func() {
		_DYShaderAnalyzerResultClass = DYShaderAnalyzerResultClass{class: objc.GetClass("DYShaderAnalyzerResult")}
	})
	return _DYShaderAnalyzerResultClass
}

// GetDYShaderAnalyzerResultClass returns the class object for DYShaderAnalyzerResult.
func GetDYShaderAnalyzerResultClass() DYShaderAnalyzerResultClass {
	return getDYShaderAnalyzerResultClass()
}

type DYShaderAnalyzerResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderAnalyzerResultClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderAnalyzerResultClass) Alloc() DYShaderAnalyzerResult {
	rv := objc.SendIfResponds[DYShaderAnalyzerResult](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderAnalyzerResult.BinaryDisassemblyInfo]
//   - [DYShaderAnalyzerResult.SetBinaryDisassemblyInfo]
//   - [DYShaderAnalyzerResult.DrawCallCost]
//   - [DYShaderAnalyzerResult.SetDrawCallCost]
//   - [DYShaderAnalyzerResult.DrawCallPerLineCost]
//   - [DYShaderAnalyzerResult.SetDrawCallPerLineCost]
//   - [DYShaderAnalyzerResult.EncodeWithCoder]
//   - [DYShaderAnalyzerResult.InstructionCount]
//   - [DYShaderAnalyzerResult.SetInstructionCount]
//   - [DYShaderAnalyzerResult.InstructionCountMax]
//   - [DYShaderAnalyzerResult.SetInstructionCountMax]
//   - [DYShaderAnalyzerResult.InstructionCountMin]
//   - [DYShaderAnalyzerResult.SetInstructionCountMin]
//   - [DYShaderAnalyzerResult.PerFileCost]
//   - [DYShaderAnalyzerResult.SetPerFileCost]
//   - [DYShaderAnalyzerResult.SourceInfo]
//   - [DYShaderAnalyzerResult.SetSourceInfo]
//   - [DYShaderAnalyzerResult.TotalCost]
//   - [DYShaderAnalyzerResult.SetTotalCost]
//   - [DYShaderAnalyzerResult.TotalPerLineCost]
//   - [DYShaderAnalyzerResult.SetTotalPerLineCost]
//   - [DYShaderAnalyzerResult.InitWithCoder]
type DYShaderAnalyzerResult struct {
	objectivec.Object
}

// DYShaderAnalyzerResultFromID constructs a [DYShaderAnalyzerResult] from an objc.ID.
func DYShaderAnalyzerResultFromID(id objc.ID) DYShaderAnalyzerResult {
	return DYShaderAnalyzerResult{objectivec.Object{ID: id}}
}

// Ensure DYShaderAnalyzerResult implements IDYShaderAnalyzerResult.
var _ IDYShaderAnalyzerResult = DYShaderAnalyzerResult{}

// An interface definition for the [DYShaderAnalyzerResult] class.
//
// # Methods
//
//   - [IDYShaderAnalyzerResult.BinaryDisassemblyInfo]
//   - [IDYShaderAnalyzerResult.SetBinaryDisassemblyInfo]
//   - [IDYShaderAnalyzerResult.DrawCallCost]
//   - [IDYShaderAnalyzerResult.SetDrawCallCost]
//   - [IDYShaderAnalyzerResult.DrawCallPerLineCost]
//   - [IDYShaderAnalyzerResult.SetDrawCallPerLineCost]
//   - [IDYShaderAnalyzerResult.EncodeWithCoder]
//   - [IDYShaderAnalyzerResult.InstructionCount]
//   - [IDYShaderAnalyzerResult.SetInstructionCount]
//   - [IDYShaderAnalyzerResult.InstructionCountMax]
//   - [IDYShaderAnalyzerResult.SetInstructionCountMax]
//   - [IDYShaderAnalyzerResult.InstructionCountMin]
//   - [IDYShaderAnalyzerResult.SetInstructionCountMin]
//   - [IDYShaderAnalyzerResult.PerFileCost]
//   - [IDYShaderAnalyzerResult.SetPerFileCost]
//   - [IDYShaderAnalyzerResult.SourceInfo]
//   - [IDYShaderAnalyzerResult.SetSourceInfo]
//   - [IDYShaderAnalyzerResult.TotalCost]
//   - [IDYShaderAnalyzerResult.SetTotalCost]
//   - [IDYShaderAnalyzerResult.TotalPerLineCost]
//   - [IDYShaderAnalyzerResult.SetTotalPerLineCost]
//   - [IDYShaderAnalyzerResult.InitWithCoder]
type IDYShaderAnalyzerResult interface {
	objectivec.IObject

	// Topic: Methods

	BinaryDisassemblyInfo() foundation.INSArray
	SetBinaryDisassemblyInfo(value foundation.INSArray)
	DrawCallCost() foundation.INSDictionary
	SetDrawCallCost(value foundation.INSDictionary)
	DrawCallPerLineCost() foundation.INSDictionary
	SetDrawCallPerLineCost(value foundation.INSDictionary)
	EncodeWithCoder(coder foundation.INSCoder)
	InstructionCount() float64
	SetInstructionCount(value float64)
	InstructionCountMax() float64
	SetInstructionCountMax(value float64)
	InstructionCountMin() float64
	SetInstructionCountMin(value float64)
	PerFileCost() foundation.INSDictionary
	SetPerFileCost(value foundation.INSDictionary)
	SourceInfo() foundation.INSDictionary
	SetSourceInfo(value foundation.INSDictionary)
	TotalCost() float64
	SetTotalCost(value float64)
	TotalPerLineCost() foundation.INSDictionary
	SetTotalPerLineCost(value foundation.INSDictionary)
	InitWithCoder(coder foundation.INSCoder) DYShaderAnalyzerResult
}

// Init initializes the instance.
func (d DYShaderAnalyzerResult) Init() DYShaderAnalyzerResult {
	rv := objc.SendIfResponds[DYShaderAnalyzerResult](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderAnalyzerResult) Autorelease() DYShaderAnalyzerResult {
	rv := objc.SendIfResponds[DYShaderAnalyzerResult](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderAnalyzerResult creates a new DYShaderAnalyzerResult instance.
func NewDYShaderAnalyzerResult() DYShaderAnalyzerResult {
	class := getDYShaderAnalyzerResultClass()
	rv := objc.SendIfResponds[DYShaderAnalyzerResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderAnalyzerResultWithCoder(coder objectivec.IObject) DYShaderAnalyzerResult {
	instance := getDYShaderAnalyzerResultClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYShaderAnalyzerResultFromID(rv)
}

func (d DYShaderAnalyzerResult) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYShaderAnalyzerResult) InitWithCoder(coder foundation.INSCoder) DYShaderAnalyzerResult {
	rv := objc.SendIfResponds[DYShaderAnalyzerResult](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYShaderAnalyzerResultClass DYShaderAnalyzerResultClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderAnalyzerResultClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderAnalyzerResult) BinaryDisassemblyInfo() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryDisassemblyInfo"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderAnalyzerResult) SetBinaryDisassemblyInfo(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBinaryDisassemblyInfo:"), value)
}
func (d DYShaderAnalyzerResult) DrawCallCost() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("drawCallCost"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYShaderAnalyzerResult) SetDrawCallCost(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDrawCallCost:"), value)
}
func (d DYShaderAnalyzerResult) DrawCallPerLineCost() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("drawCallPerLineCost"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYShaderAnalyzerResult) SetDrawCallPerLineCost(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDrawCallPerLineCost:"), value)
}
func (d DYShaderAnalyzerResult) InstructionCount() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("instructionCount"))
	return rv
}
func (d DYShaderAnalyzerResult) SetInstructionCount(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInstructionCount:"), value)
}
func (d DYShaderAnalyzerResult) InstructionCountMax() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("instructionCountMax"))
	return rv
}
func (d DYShaderAnalyzerResult) SetInstructionCountMax(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInstructionCountMax:"), value)
}
func (d DYShaderAnalyzerResult) InstructionCountMin() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("instructionCountMin"))
	return rv
}
func (d DYShaderAnalyzerResult) SetInstructionCountMin(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInstructionCountMin:"), value)
}
func (d DYShaderAnalyzerResult) PerFileCost() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("perFileCost"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYShaderAnalyzerResult) SetPerFileCost(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPerFileCost:"), value)
}
func (d DYShaderAnalyzerResult) SourceInfo() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sourceInfo"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYShaderAnalyzerResult) SetSourceInfo(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSourceInfo:"), value)
}
func (d DYShaderAnalyzerResult) TotalCost() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("totalCost"))
	return rv
}
func (d DYShaderAnalyzerResult) SetTotalCost(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTotalCost:"), value)
}
func (d DYShaderAnalyzerResult) TotalPerLineCost() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("totalPerLineCost"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYShaderAnalyzerResult) SetTotalPerLineCost(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTotalPerLineCost:"), value)
}
