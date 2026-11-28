// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderInlineBlockInfo] class.
var (
	_DYShaderInlineBlockInfoClass     DYShaderInlineBlockInfoClass
	_DYShaderInlineBlockInfoClassOnce sync.Once
)

func getDYShaderInlineBlockInfoClass() DYShaderInlineBlockInfoClass {
	_DYShaderInlineBlockInfoClassOnce.Do(func() {
		_DYShaderInlineBlockInfoClass = DYShaderInlineBlockInfoClass{class: objc.GetClass("DYShaderInlineBlockInfo")}
	})
	return _DYShaderInlineBlockInfoClass
}

// GetDYShaderInlineBlockInfoClass returns the class object for DYShaderInlineBlockInfo.
func GetDYShaderInlineBlockInfoClass() DYShaderInlineBlockInfoClass {
	return getDYShaderInlineBlockInfoClass()
}

type DYShaderInlineBlockInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderInlineBlockInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderInlineBlockInfoClass) Alloc() DYShaderInlineBlockInfo {
	rv := objc.SendIfResponds[DYShaderInlineBlockInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderInlineBlockInfo.Directory]
//   - [DYShaderInlineBlockInfo.SetDirectory]
//   - [DYShaderInlineBlockInfo.EncodeWithCoder]
//   - [DYShaderInlineBlockInfo.File]
//   - [DYShaderInlineBlockInfo.SetFile]
//   - [DYShaderInlineBlockInfo.Function]
//   - [DYShaderInlineBlockInfo.SetFunction]
//   - [DYShaderInlineBlockInfo.LineIndex]
//   - [DYShaderInlineBlockInfo.SetLineIndex]
//   - [DYShaderInlineBlockInfo.SourcePath]
//   - [DYShaderInlineBlockInfo.SetSourcePath]
//   - [DYShaderInlineBlockInfo.InitWithCoder]
type DYShaderInlineBlockInfo struct {
	objectivec.Object
}

// DYShaderInlineBlockInfoFromID constructs a [DYShaderInlineBlockInfo] from an objc.ID.
func DYShaderInlineBlockInfoFromID(id objc.ID) DYShaderInlineBlockInfo {
	return DYShaderInlineBlockInfo{objectivec.Object{ID: id}}
}

// Ensure DYShaderInlineBlockInfo implements IDYShaderInlineBlockInfo.
var _ IDYShaderInlineBlockInfo = DYShaderInlineBlockInfo{}

// An interface definition for the [DYShaderInlineBlockInfo] class.
//
// # Methods
//
//   - [IDYShaderInlineBlockInfo.Directory]
//   - [IDYShaderInlineBlockInfo.SetDirectory]
//   - [IDYShaderInlineBlockInfo.EncodeWithCoder]
//   - [IDYShaderInlineBlockInfo.File]
//   - [IDYShaderInlineBlockInfo.SetFile]
//   - [IDYShaderInlineBlockInfo.Function]
//   - [IDYShaderInlineBlockInfo.SetFunction]
//   - [IDYShaderInlineBlockInfo.LineIndex]
//   - [IDYShaderInlineBlockInfo.SetLineIndex]
//   - [IDYShaderInlineBlockInfo.SourcePath]
//   - [IDYShaderInlineBlockInfo.SetSourcePath]
//   - [IDYShaderInlineBlockInfo.InitWithCoder]
type IDYShaderInlineBlockInfo interface {
	objectivec.IObject

	// Topic: Methods

	Directory() string
	SetDirectory(value string)
	EncodeWithCoder(coder foundation.INSCoder)
	File() string
	SetFile(value string)
	Function() string
	SetFunction(value string)
	LineIndex() int32
	SetLineIndex(value int32)
	SourcePath() string
	SetSourcePath(value string)
	InitWithCoder(coder foundation.INSCoder) DYShaderInlineBlockInfo
}

// Init initializes the instance.
func (d DYShaderInlineBlockInfo) Init() DYShaderInlineBlockInfo {
	rv := objc.SendIfResponds[DYShaderInlineBlockInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderInlineBlockInfo) Autorelease() DYShaderInlineBlockInfo {
	rv := objc.SendIfResponds[DYShaderInlineBlockInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderInlineBlockInfo creates a new DYShaderInlineBlockInfo instance.
func NewDYShaderInlineBlockInfo() DYShaderInlineBlockInfo {
	class := getDYShaderInlineBlockInfoClass()
	rv := objc.SendIfResponds[DYShaderInlineBlockInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderInlineBlockInfoWithCoder(coder objectivec.IObject) DYShaderInlineBlockInfo {
	instance := getDYShaderInlineBlockInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYShaderInlineBlockInfoFromID(rv)
}

func (d DYShaderInlineBlockInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYShaderInlineBlockInfo) InitWithCoder(coder foundation.INSCoder) DYShaderInlineBlockInfo {
	rv := objc.SendIfResponds[DYShaderInlineBlockInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYShaderInlineBlockInfoClass DYShaderInlineBlockInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderInlineBlockInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderInlineBlockInfo) Directory() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("directory"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYShaderInlineBlockInfo) SetDirectory(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDirectory:"), objc.String(value))
}
func (d DYShaderInlineBlockInfo) File() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("file"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYShaderInlineBlockInfo) SetFile(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFile:"), objc.String(value))
}
func (d DYShaderInlineBlockInfo) Function() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("function"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYShaderInlineBlockInfo) SetFunction(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFunction:"), objc.String(value))
}
func (d DYShaderInlineBlockInfo) LineIndex() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("lineIndex"))
	return rv
}
func (d DYShaderInlineBlockInfo) SetLineIndex(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLineIndex:"), value)
}
func (d DYShaderInlineBlockInfo) SourcePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sourcePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYShaderInlineBlockInfo) SetSourcePath(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSourcePath:"), objc.String(value))
}
