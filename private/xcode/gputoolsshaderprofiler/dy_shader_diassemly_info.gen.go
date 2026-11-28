// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderDiassemlyInfo] class.
var (
	_DYShaderDiassemlyInfoClass     DYShaderDiassemlyInfoClass
	_DYShaderDiassemlyInfoClassOnce sync.Once
)

func getDYShaderDiassemlyInfoClass() DYShaderDiassemlyInfoClass {
	_DYShaderDiassemlyInfoClassOnce.Do(func() {
		_DYShaderDiassemlyInfoClass = DYShaderDiassemlyInfoClass{class: objc.GetClass("DYShaderDiassemlyInfo")}
	})
	return _DYShaderDiassemlyInfoClass
}

// GetDYShaderDiassemlyInfoClass returns the class object for DYShaderDiassemlyInfo.
func GetDYShaderDiassemlyInfoClass() DYShaderDiassemlyInfoClass {
	return getDYShaderDiassemlyInfoClass()
}

type DYShaderDiassemlyInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderDiassemlyInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderDiassemlyInfoClass) Alloc() DYShaderDiassemlyInfo {
	rv := objc.SendIfResponds[DYShaderDiassemlyInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderDiassemlyInfo.Cost]
//   - [DYShaderDiassemlyInfo.SetCost]
//   - [DYShaderDiassemlyInfo.CostPercentage]
//   - [DYShaderDiassemlyInfo.SetCostPercentage]
//   - [DYShaderDiassemlyInfo.DisasmSource]
//   - [DYShaderDiassemlyInfo.SetDisasmSource]
//   - [DYShaderDiassemlyInfo.EncodeWithCoder]
//   - [DYShaderDiassemlyInfo.IrSource]
//   - [DYShaderDiassemlyInfo.SetIrSource]
//   - [DYShaderDiassemlyInfo.Offset]
//   - [DYShaderDiassemlyInfo.SetOffset]
//   - [DYShaderDiassemlyInfo.Opcode]
//   - [DYShaderDiassemlyInfo.SetOpcode]
//   - [DYShaderDiassemlyInfo.OpcodeSubType]
//   - [DYShaderDiassemlyInfo.SetOpcodeSubType]
//   - [DYShaderDiassemlyInfo.OpcodeType]
//   - [DYShaderDiassemlyInfo.SetOpcodeType]
//   - [DYShaderDiassemlyInfo.InitWithCoder]
type DYShaderDiassemlyInfo struct {
	objectivec.Object
}

// DYShaderDiassemlyInfoFromID constructs a [DYShaderDiassemlyInfo] from an objc.ID.
func DYShaderDiassemlyInfoFromID(id objc.ID) DYShaderDiassemlyInfo {
	return DYShaderDiassemlyInfo{objectivec.Object{ID: id}}
}

// Ensure DYShaderDiassemlyInfo implements IDYShaderDiassemlyInfo.
var _ IDYShaderDiassemlyInfo = DYShaderDiassemlyInfo{}

// An interface definition for the [DYShaderDiassemlyInfo] class.
//
// # Methods
//
//   - [IDYShaderDiassemlyInfo.Cost]
//   - [IDYShaderDiassemlyInfo.SetCost]
//   - [IDYShaderDiassemlyInfo.CostPercentage]
//   - [IDYShaderDiassemlyInfo.SetCostPercentage]
//   - [IDYShaderDiassemlyInfo.DisasmSource]
//   - [IDYShaderDiassemlyInfo.SetDisasmSource]
//   - [IDYShaderDiassemlyInfo.EncodeWithCoder]
//   - [IDYShaderDiassemlyInfo.IrSource]
//   - [IDYShaderDiassemlyInfo.SetIrSource]
//   - [IDYShaderDiassemlyInfo.Offset]
//   - [IDYShaderDiassemlyInfo.SetOffset]
//   - [IDYShaderDiassemlyInfo.Opcode]
//   - [IDYShaderDiassemlyInfo.SetOpcode]
//   - [IDYShaderDiassemlyInfo.OpcodeSubType]
//   - [IDYShaderDiassemlyInfo.SetOpcodeSubType]
//   - [IDYShaderDiassemlyInfo.OpcodeType]
//   - [IDYShaderDiassemlyInfo.SetOpcodeType]
//   - [IDYShaderDiassemlyInfo.InitWithCoder]
type IDYShaderDiassemlyInfo interface {
	objectivec.IObject

	// Topic: Methods

	Cost() float64
	SetCost(value float64)
	CostPercentage() float64
	SetCostPercentage(value float64)
	DisasmSource() string
	SetDisasmSource(value string)
	EncodeWithCoder(coder foundation.INSCoder)
	IrSource() string
	SetIrSource(value string)
	Offset() int32
	SetOffset(value int32)
	Opcode() uint32
	SetOpcode(value uint32)
	OpcodeSubType() uint32
	SetOpcodeSubType(value uint32)
	OpcodeType() uint32
	SetOpcodeType(value uint32)
	InitWithCoder(coder foundation.INSCoder) DYShaderDiassemlyInfo
}

// Init initializes the instance.
func (d DYShaderDiassemlyInfo) Init() DYShaderDiassemlyInfo {
	rv := objc.SendIfResponds[DYShaderDiassemlyInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderDiassemlyInfo) Autorelease() DYShaderDiassemlyInfo {
	rv := objc.SendIfResponds[DYShaderDiassemlyInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderDiassemlyInfo creates a new DYShaderDiassemlyInfo instance.
func NewDYShaderDiassemlyInfo() DYShaderDiassemlyInfo {
	class := getDYShaderDiassemlyInfoClass()
	rv := objc.SendIfResponds[DYShaderDiassemlyInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderDiassemlyInfoWithCoder(coder objectivec.IObject) DYShaderDiassemlyInfo {
	instance := getDYShaderDiassemlyInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYShaderDiassemlyInfoFromID(rv)
}

func (d DYShaderDiassemlyInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYShaderDiassemlyInfo) InitWithCoder(coder foundation.INSCoder) DYShaderDiassemlyInfo {
	rv := objc.SendIfResponds[DYShaderDiassemlyInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYShaderDiassemlyInfoClass DYShaderDiassemlyInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderDiassemlyInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderDiassemlyInfo) Cost() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("cost"))
	return rv
}
func (d DYShaderDiassemlyInfo) SetCost(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCost:"), value)
}
func (d DYShaderDiassemlyInfo) CostPercentage() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("costPercentage"))
	return rv
}
func (d DYShaderDiassemlyInfo) SetCostPercentage(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCostPercentage:"), value)
}
func (d DYShaderDiassemlyInfo) DisasmSource() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("disasmSource"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYShaderDiassemlyInfo) SetDisasmSource(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDisasmSource:"), objc.String(value))
}
func (d DYShaderDiassemlyInfo) IrSource() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("irSource"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYShaderDiassemlyInfo) SetIrSource(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIrSource:"), objc.String(value))
}
func (d DYShaderDiassemlyInfo) Offset() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("offset"))
	return rv
}
func (d DYShaderDiassemlyInfo) SetOffset(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOffset:"), value)
}
func (d DYShaderDiassemlyInfo) Opcode() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("opcode"))
	return rv
}
func (d DYShaderDiassemlyInfo) SetOpcode(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOpcode:"), value)
}
func (d DYShaderDiassemlyInfo) OpcodeSubType() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("opcodeSubType"))
	return rv
}
func (d DYShaderDiassemlyInfo) SetOpcodeSubType(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOpcodeSubType:"), value)
}
func (d DYShaderDiassemlyInfo) OpcodeType() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("opcodeType"))
	return rv
}
func (d DYShaderDiassemlyInfo) SetOpcodeType(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOpcodeType:"), value)
}
