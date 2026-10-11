// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ShaderBinaryInfo] class.
var (
	_ShaderBinaryInfoClass     ShaderBinaryInfoClass
	_ShaderBinaryInfoClassOnce sync.Once
)

func getShaderBinaryInfoClass() ShaderBinaryInfoClass {
	_ShaderBinaryInfoClassOnce.Do(func() {
		_ShaderBinaryInfoClass = ShaderBinaryInfoClass{class: objc.GetClass("ShaderBinaryInfo")}
	})
	return _ShaderBinaryInfoClass
}

// GetShaderBinaryInfoClass returns the class object for ShaderBinaryInfo.
func GetShaderBinaryInfoClass() ShaderBinaryInfoClass {
	return getShaderBinaryInfoClass()
}

type ShaderBinaryInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc ShaderBinaryInfoClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc ShaderBinaryInfoClass) Alloc() ShaderBinaryInfo {
	rv := objc.SendIfResponds[ShaderBinaryInfo](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ShaderBinaryInfo.Binary]
//   - [ShaderBinaryInfo.SetBinary]
//   - [ShaderBinaryInfo.Type]
//   - [ShaderBinaryInfo.SetType]
//   - [ShaderBinaryInfo.Dylib]
//   - [ShaderBinaryInfo.SetDylib]
//   - [ShaderBinaryInfo.UscSamples]
//   - [ShaderBinaryInfo.SetUscSamples]
//   - [ShaderBinaryInfo.Disassembly]
//   - [ShaderBinaryInfo.SetDisassembly]
//   - [ShaderBinaryInfo.AnalyzerResult]
//   - [ShaderBinaryInfo.SetAnalyzerResult]
//   - [ShaderBinaryInfo.AluBlockCount]
type ShaderBinaryInfo struct {
	objectivec.Object
}

// ShaderBinaryInfoFromID constructs a [ShaderBinaryInfo] from an objc.ID.
func ShaderBinaryInfoFromID(id objc.ID) ShaderBinaryInfo {
	return ShaderBinaryInfo{objectivec.Object{ID: id}}
}

// Ensure ShaderBinaryInfo implements IShaderBinaryInfo.
var _ IShaderBinaryInfo = ShaderBinaryInfo{}

// An interface definition for the [ShaderBinaryInfo] class.
//
// # Methods
//
//   - [IShaderBinaryInfo.Binary]
//   - [IShaderBinaryInfo.SetBinary]
//   - [IShaderBinaryInfo.Type]
//   - [IShaderBinaryInfo.SetType]
//   - [IShaderBinaryInfo.Dylib]
//   - [IShaderBinaryInfo.SetDylib]
//   - [IShaderBinaryInfo.UscSamples]
//   - [IShaderBinaryInfo.SetUscSamples]
//   - [IShaderBinaryInfo.Disassembly]
//   - [IShaderBinaryInfo.SetDisassembly]
//   - [IShaderBinaryInfo.AnalyzerResult]
//   - [IShaderBinaryInfo.SetAnalyzerResult]
//   - [IShaderBinaryInfo.AluBlockCount]
type IShaderBinaryInfo interface {
	objectivec.IObject

	// Topic: Methods

	Binary() objectivec.IObject
	SetBinary(value objectivec.IObject)
	Type() objectivec.IObject
	SetType(value objectivec.IObject)
	Dylib() objectivec.IObject
	SetDylib(value objectivec.IObject)
	UscSamples() objectivec.IObject
	SetUscSamples(value objectivec.IObject)
	Disassembly() objectivec.IObject
	SetDisassembly(value objectivec.IObject)
	AnalyzerResult() IDYShaderAnalyzerResult
	SetAnalyzerResult(value IDYShaderAnalyzerResult)
	AluBlockCount() uint32
}

// Init initializes the instance.
func (s ShaderBinaryInfo) Init() ShaderBinaryInfo {
	rv := objc.SendIfResponds[ShaderBinaryInfo](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s ShaderBinaryInfo) Autorelease() ShaderBinaryInfo {
	rv := objc.SendIfResponds[ShaderBinaryInfo](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewShaderBinaryInfo creates a new ShaderBinaryInfo instance.
func NewShaderBinaryInfo() ShaderBinaryInfo {
	class := getShaderBinaryInfoClass()
	rv := objc.SendIfResponds[ShaderBinaryInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_ShaderBinaryInfoClass ShaderBinaryInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_ShaderBinaryInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (s ShaderBinaryInfo) Binary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("binary"))
	return objectivec.Object{ID: rv}
}
func (s ShaderBinaryInfo) SetBinary(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBinary:"), value)
}
func (s ShaderBinaryInfo) Type() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("type"))
	return objectivec.Object{ID: rv}
}
func (s ShaderBinaryInfo) SetType(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setType:"), value)
}
func (s ShaderBinaryInfo) Dylib() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dylib"))
	return objectivec.Object{ID: rv}
}
func (s ShaderBinaryInfo) SetDylib(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDylib:"), value)
}
func (s ShaderBinaryInfo) UscSamples() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("uscSamples"))
	return objectivec.Object{ID: rv}
}
func (s ShaderBinaryInfo) SetUscSamples(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUscSamples:"), value)
}
func (s ShaderBinaryInfo) Disassembly() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("disassembly"))
	return objectivec.Object{ID: rv}
}
func (s ShaderBinaryInfo) SetDisassembly(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDisassembly:"), value)
}
func (s ShaderBinaryInfo) AnalyzerResult() IDYShaderAnalyzerResult {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("analyzerResult"))
	return DYShaderAnalyzerResultFromID(objc.ID(rv))
}
func (s ShaderBinaryInfo) SetAnalyzerResult(value IDYShaderAnalyzerResult) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAnalyzerResult:"), value)
}
func (s ShaderBinaryInfo) AluBlockCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("aluBlockCount"))
	return rv
}
