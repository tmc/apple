// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderPerLineSourceInfo] class.
var (
	_DYShaderPerLineSourceInfoClass     DYShaderPerLineSourceInfoClass
	_DYShaderPerLineSourceInfoClassOnce sync.Once
)

func getDYShaderPerLineSourceInfoClass() DYShaderPerLineSourceInfoClass {
	_DYShaderPerLineSourceInfoClassOnce.Do(func() {
		_DYShaderPerLineSourceInfoClass = DYShaderPerLineSourceInfoClass{class: objc.GetClass("DYShaderPerLineSourceInfo")}
	})
	return _DYShaderPerLineSourceInfoClass
}

// GetDYShaderPerLineSourceInfoClass returns the class object for DYShaderPerLineSourceInfo.
func GetDYShaderPerLineSourceInfoClass() DYShaderPerLineSourceInfoClass {
	return getDYShaderPerLineSourceInfoClass()
}

type DYShaderPerLineSourceInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderPerLineSourceInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderPerLineSourceInfoClass) Alloc() DYShaderPerLineSourceInfo {
	rv := objc.SendIfResponds[DYShaderPerLineSourceInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderPerLineSourceInfo.AllDiassemblyInfo]
//   - [DYShaderPerLineSourceInfo.BinaryRangeInfo]
//   - [DYShaderPerLineSourceInfo.SetBinaryRangeInfo]
//   - [DYShaderPerLineSourceInfo.EncodeWithCoder]
//   - [DYShaderPerLineSourceInfo.LineIndex]
//   - [DYShaderPerLineSourceInfo.SetLineIndex]
//   - [DYShaderPerLineSourceInfo.SourcePath]
//   - [DYShaderPerLineSourceInfo.SetSourcePath]
//   - [DYShaderPerLineSourceInfo.InitWithCoder]
type DYShaderPerLineSourceInfo struct {
	objectivec.Object
}

// DYShaderPerLineSourceInfoFromID constructs a [DYShaderPerLineSourceInfo] from an objc.ID.
func DYShaderPerLineSourceInfoFromID(id objc.ID) DYShaderPerLineSourceInfo {
	return DYShaderPerLineSourceInfo{objectivec.Object{ID: id}}
}

// Ensure DYShaderPerLineSourceInfo implements IDYShaderPerLineSourceInfo.
var _ IDYShaderPerLineSourceInfo = DYShaderPerLineSourceInfo{}

// An interface definition for the [DYShaderPerLineSourceInfo] class.
//
// # Methods
//
//   - [IDYShaderPerLineSourceInfo.AllDiassemblyInfo]
//   - [IDYShaderPerLineSourceInfo.BinaryRangeInfo]
//   - [IDYShaderPerLineSourceInfo.SetBinaryRangeInfo]
//   - [IDYShaderPerLineSourceInfo.EncodeWithCoder]
//   - [IDYShaderPerLineSourceInfo.LineIndex]
//   - [IDYShaderPerLineSourceInfo.SetLineIndex]
//   - [IDYShaderPerLineSourceInfo.SourcePath]
//   - [IDYShaderPerLineSourceInfo.SetSourcePath]
//   - [IDYShaderPerLineSourceInfo.InitWithCoder]
type IDYShaderPerLineSourceInfo interface {
	objectivec.IObject

	// Topic: Methods

	AllDiassemblyInfo() foundation.INSArray
	BinaryRangeInfo() foundation.INSArray
	SetBinaryRangeInfo(value foundation.INSArray)
	EncodeWithCoder(coder foundation.INSCoder)
	LineIndex() int32
	SetLineIndex(value int32)
	SourcePath() string
	SetSourcePath(value string)
	InitWithCoder(coder foundation.INSCoder) DYShaderPerLineSourceInfo
}

// Init initializes the instance.
func (d DYShaderPerLineSourceInfo) Init() DYShaderPerLineSourceInfo {
	rv := objc.SendIfResponds[DYShaderPerLineSourceInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderPerLineSourceInfo) Autorelease() DYShaderPerLineSourceInfo {
	rv := objc.SendIfResponds[DYShaderPerLineSourceInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderPerLineSourceInfo creates a new DYShaderPerLineSourceInfo instance.
func NewDYShaderPerLineSourceInfo() DYShaderPerLineSourceInfo {
	class := getDYShaderPerLineSourceInfoClass()
	rv := objc.SendIfResponds[DYShaderPerLineSourceInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderPerLineSourceInfoWithCoder(coder objectivec.IObject) DYShaderPerLineSourceInfo {
	instance := getDYShaderPerLineSourceInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYShaderPerLineSourceInfoFromID(rv)
}

func (d DYShaderPerLineSourceInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYShaderPerLineSourceInfo) InitWithCoder(coder foundation.INSCoder) DYShaderPerLineSourceInfo {
	rv := objc.SendIfResponds[DYShaderPerLineSourceInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYShaderPerLineSourceInfoClass DYShaderPerLineSourceInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderPerLineSourceInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderPerLineSourceInfo) AllDiassemblyInfo() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allDiassemblyInfo"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderPerLineSourceInfo) BinaryRangeInfo() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryRangeInfo"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderPerLineSourceInfo) SetBinaryRangeInfo(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBinaryRangeInfo:"), value)
}
func (d DYShaderPerLineSourceInfo) LineIndex() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("lineIndex"))
	return rv
}
func (d DYShaderPerLineSourceInfo) SetLineIndex(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLineIndex:"), value)
}
func (d DYShaderPerLineSourceInfo) SourcePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sourcePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYShaderPerLineSourceInfo) SetSourcePath(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSourcePath:"), objc.String(value))
}
