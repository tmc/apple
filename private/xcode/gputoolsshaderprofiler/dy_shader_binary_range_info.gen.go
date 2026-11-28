// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderBinaryRangeInfo] class.
var (
	_DYShaderBinaryRangeInfoClass     DYShaderBinaryRangeInfoClass
	_DYShaderBinaryRangeInfoClassOnce sync.Once
)

func getDYShaderBinaryRangeInfoClass() DYShaderBinaryRangeInfoClass {
	_DYShaderBinaryRangeInfoClassOnce.Do(func() {
		_DYShaderBinaryRangeInfoClass = DYShaderBinaryRangeInfoClass{class: objc.GetClass("DYShaderBinaryRangeInfo")}
	})
	return _DYShaderBinaryRangeInfoClass
}

// GetDYShaderBinaryRangeInfoClass returns the class object for DYShaderBinaryRangeInfo.
func GetDYShaderBinaryRangeInfoClass() DYShaderBinaryRangeInfoClass {
	return getDYShaderBinaryRangeInfoClass()
}

type DYShaderBinaryRangeInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderBinaryRangeInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderBinaryRangeInfoClass) Alloc() DYShaderBinaryRangeInfo {
	rv := objc.SendIfResponds[DYShaderBinaryRangeInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderBinaryRangeInfo.CallStackInfo]
//   - [DYShaderBinaryRangeInfo.SetCallStackInfo]
//   - [DYShaderBinaryRangeInfo.DisassembledLineInfo]
//   - [DYShaderBinaryRangeInfo.SetDisassembledLineInfo]
//   - [DYShaderBinaryRangeInfo.EncodeWithCoder]
//   - [DYShaderBinaryRangeInfo.InitWithCoder]
type DYShaderBinaryRangeInfo struct {
	objectivec.Object
}

// DYShaderBinaryRangeInfoFromID constructs a [DYShaderBinaryRangeInfo] from an objc.ID.
func DYShaderBinaryRangeInfoFromID(id objc.ID) DYShaderBinaryRangeInfo {
	return DYShaderBinaryRangeInfo{objectivec.Object{ID: id}}
}

// Ensure DYShaderBinaryRangeInfo implements IDYShaderBinaryRangeInfo.
var _ IDYShaderBinaryRangeInfo = DYShaderBinaryRangeInfo{}

// An interface definition for the [DYShaderBinaryRangeInfo] class.
//
// # Methods
//
//   - [IDYShaderBinaryRangeInfo.CallStackInfo]
//   - [IDYShaderBinaryRangeInfo.SetCallStackInfo]
//   - [IDYShaderBinaryRangeInfo.DisassembledLineInfo]
//   - [IDYShaderBinaryRangeInfo.SetDisassembledLineInfo]
//   - [IDYShaderBinaryRangeInfo.EncodeWithCoder]
//   - [IDYShaderBinaryRangeInfo.InitWithCoder]
type IDYShaderBinaryRangeInfo interface {
	objectivec.IObject

	// Topic: Methods

	CallStackInfo() foundation.INSArray
	SetCallStackInfo(value foundation.INSArray)
	DisassembledLineInfo() foundation.INSArray
	SetDisassembledLineInfo(value foundation.INSArray)
	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) DYShaderBinaryRangeInfo
}

// Init initializes the instance.
func (d DYShaderBinaryRangeInfo) Init() DYShaderBinaryRangeInfo {
	rv := objc.SendIfResponds[DYShaderBinaryRangeInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderBinaryRangeInfo) Autorelease() DYShaderBinaryRangeInfo {
	rv := objc.SendIfResponds[DYShaderBinaryRangeInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderBinaryRangeInfo creates a new DYShaderBinaryRangeInfo instance.
func NewDYShaderBinaryRangeInfo() DYShaderBinaryRangeInfo {
	class := getDYShaderBinaryRangeInfoClass()
	rv := objc.SendIfResponds[DYShaderBinaryRangeInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderBinaryRangeInfoWithCoder(coder objectivec.IObject) DYShaderBinaryRangeInfo {
	instance := getDYShaderBinaryRangeInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYShaderBinaryRangeInfoFromID(rv)
}

func (d DYShaderBinaryRangeInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYShaderBinaryRangeInfo) InitWithCoder(coder foundation.INSCoder) DYShaderBinaryRangeInfo {
	rv := objc.SendIfResponds[DYShaderBinaryRangeInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYShaderBinaryRangeInfoClass DYShaderBinaryRangeInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderBinaryRangeInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderBinaryRangeInfo) CallStackInfo() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("callStackInfo"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderBinaryRangeInfo) SetCallStackInfo(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCallStackInfo:"), value)
}
func (d DYShaderBinaryRangeInfo) DisassembledLineInfo() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("disassembledLineInfo"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderBinaryRangeInfo) SetDisassembledLineInfo(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDisassembledLineInfo:"), value)
}
