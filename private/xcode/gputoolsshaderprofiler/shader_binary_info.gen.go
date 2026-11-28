// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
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
//   - [ShaderBinaryInfo.AluBlockCount]
//   - [ShaderBinaryInfo.AnalyzerResult]
//   - [ShaderBinaryInfo.SetAnalyzerResult]
//   - [ShaderBinaryInfo.Binary]
//   - [ShaderBinaryInfo.SetBinary]
//   - [ShaderBinaryInfo.Disassembly]
//   - [ShaderBinaryInfo.SetDisassembly]
//   - [ShaderBinaryInfo.Dylib]
//   - [ShaderBinaryInfo.SetDylib]
//   - [ShaderBinaryInfo.EncodeWithCoder]
//   - [ShaderBinaryInfo.Type]
//   - [ShaderBinaryInfo.SetType]
//   - [ShaderBinaryInfo.UscSamples]
//   - [ShaderBinaryInfo.SetUscSamples]
//   - [ShaderBinaryInfo.InitWithCoder]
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
//   - [IShaderBinaryInfo.AluBlockCount]
//   - [IShaderBinaryInfo.AnalyzerResult]
//   - [IShaderBinaryInfo.SetAnalyzerResult]
//   - [IShaderBinaryInfo.Binary]
//   - [IShaderBinaryInfo.SetBinary]
//   - [IShaderBinaryInfo.Disassembly]
//   - [IShaderBinaryInfo.SetDisassembly]
//   - [IShaderBinaryInfo.Dylib]
//   - [IShaderBinaryInfo.SetDylib]
//   - [IShaderBinaryInfo.EncodeWithCoder]
//   - [IShaderBinaryInfo.Type]
//   - [IShaderBinaryInfo.SetType]
//   - [IShaderBinaryInfo.UscSamples]
//   - [IShaderBinaryInfo.SetUscSamples]
//   - [IShaderBinaryInfo.InitWithCoder]
type IShaderBinaryInfo interface {
	objectivec.IObject

	// Topic: Methods

	AluBlockCount() uint32
	AnalyzerResult() IDYShaderAnalyzerResult
	SetAnalyzerResult(value IDYShaderAnalyzerResult)
	Binary() foundation.NSData
	SetBinary(value foundation.NSData)
	Disassembly() string
	SetDisassembly(value string)
	Dylib() foundation.NSNumber
	SetDylib(value foundation.NSNumber)
	EncodeWithCoder(coder foundation.INSCoder)
	Type() string
	SetType(value string)
	UscSamples() foundation.NSMutableData
	SetUscSamples(value foundation.NSMutableData)
	InitWithCoder(coder foundation.INSCoder) ShaderBinaryInfo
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

func NewShaderBinaryInfoWithCoder(coder objectivec.IObject) ShaderBinaryInfo {
	instance := getShaderBinaryInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return ShaderBinaryInfoFromID(rv)
}

func (s ShaderBinaryInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (s ShaderBinaryInfo) InitWithCoder(coder foundation.INSCoder) ShaderBinaryInfo {
	rv := objc.SendIfResponds[ShaderBinaryInfo](s.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_ShaderBinaryInfoClass ShaderBinaryInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_ShaderBinaryInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (s ShaderBinaryInfo) AluBlockCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("aluBlockCount"))
	return rv
}
func (s ShaderBinaryInfo) AnalyzerResult() IDYShaderAnalyzerResult {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("analyzerResult"))
	return DYShaderAnalyzerResultFromID(objc.ID(rv))
}
func (s ShaderBinaryInfo) SetAnalyzerResult(value IDYShaderAnalyzerResult) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAnalyzerResult:"), value)
}
func (s ShaderBinaryInfo) Binary() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("binary"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (s ShaderBinaryInfo) SetBinary(value foundation.NSData) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBinary:"), value)
}
func (s ShaderBinaryInfo) Disassembly() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("disassembly"))
	return foundation.NSStringFromID(rv).String()
}
func (s ShaderBinaryInfo) SetDisassembly(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDisassembly:"), objc.String(value))
}
func (s ShaderBinaryInfo) Dylib() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dylib"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s ShaderBinaryInfo) SetDylib(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDylib:"), value)
}
func (s ShaderBinaryInfo) Type() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (s ShaderBinaryInfo) SetType(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setType:"), objc.String(value))
}
func (s ShaderBinaryInfo) UscSamples() foundation.NSMutableData {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("uscSamples"))
	return foundation.NSMutableDataFromID(objc.ID(rv))
}
func (s ShaderBinaryInfo) SetUscSamples(value foundation.NSMutableData) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUscSamples:"), value)
}
