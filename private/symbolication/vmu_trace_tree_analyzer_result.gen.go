// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUTraceTreeAnalyzerResult] class.
var (
	_VMUTraceTreeAnalyzerResultClass     VMUTraceTreeAnalyzerResultClass
	_VMUTraceTreeAnalyzerResultClassOnce sync.Once
)

func getVMUTraceTreeAnalyzerResultClass() VMUTraceTreeAnalyzerResultClass {
	_VMUTraceTreeAnalyzerResultClassOnce.Do(func() {
		_VMUTraceTreeAnalyzerResultClass = VMUTraceTreeAnalyzerResultClass{class: objc.GetClass("VMUTraceTreeAnalyzerResult")}
	})
	return _VMUTraceTreeAnalyzerResultClass
}

// GetVMUTraceTreeAnalyzerResultClass returns the class object for VMUTraceTreeAnalyzerResult.
func GetVMUTraceTreeAnalyzerResultClass() VMUTraceTreeAnalyzerResultClass {
	return getVMUTraceTreeAnalyzerResultClass()
}

type VMUTraceTreeAnalyzerResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUTraceTreeAnalyzerResultClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUTraceTreeAnalyzerResultClass) Alloc() VMUTraceTreeAnalyzerResult {
	rv := objc.SendIfResponds[VMUTraceTreeAnalyzerResult](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUTraceTreeAnalyzerResult.RootsCount]
//   - [VMUTraceTreeAnalyzerResult.SetRootsCount]
//   - [VMUTraceTreeAnalyzerResult.TraceListString]
//   - [VMUTraceTreeAnalyzerResult.SetTraceListString]
//   - [VMUTraceTreeAnalyzerResult.TraceNodeDescription]
//   - [VMUTraceTreeAnalyzerResult.SetTraceNodeDescription]
//   - [VMUTraceTreeAnalyzerResult.TraceTreeRoot]
//   - [VMUTraceTreeAnalyzerResult.SetTraceTreeRoot]
type VMUTraceTreeAnalyzerResult struct {
	objectivec.Object
}

// VMUTraceTreeAnalyzerResultFromID constructs a [VMUTraceTreeAnalyzerResult] from an objc.ID.
func VMUTraceTreeAnalyzerResultFromID(id objc.ID) VMUTraceTreeAnalyzerResult {
	return VMUTraceTreeAnalyzerResult{objectivec.Object{ID: id}}
}

// Ensure VMUTraceTreeAnalyzerResult implements IVMUTraceTreeAnalyzerResult.
var _ IVMUTraceTreeAnalyzerResult = VMUTraceTreeAnalyzerResult{}

// An interface definition for the [VMUTraceTreeAnalyzerResult] class.
//
// # Methods
//
//   - [IVMUTraceTreeAnalyzerResult.RootsCount]
//   - [IVMUTraceTreeAnalyzerResult.SetRootsCount]
//   - [IVMUTraceTreeAnalyzerResult.TraceListString]
//   - [IVMUTraceTreeAnalyzerResult.SetTraceListString]
//   - [IVMUTraceTreeAnalyzerResult.TraceNodeDescription]
//   - [IVMUTraceTreeAnalyzerResult.SetTraceNodeDescription]
//   - [IVMUTraceTreeAnalyzerResult.TraceTreeRoot]
//   - [IVMUTraceTreeAnalyzerResult.SetTraceTreeRoot]
type IVMUTraceTreeAnalyzerResult interface {
	objectivec.IObject

	// Topic: Methods

	RootsCount() uint32
	SetRootsCount(value uint32)
	TraceListString() string
	SetTraceListString(value string)
	TraceNodeDescription() string
	SetTraceNodeDescription(value string)
	TraceTreeRoot() IVMUCallTreeNode
	SetTraceTreeRoot(value IVMUCallTreeNode)
}

// Init initializes the instance.
func (v VMUTraceTreeAnalyzerResult) Init() VMUTraceTreeAnalyzerResult {
	rv := objc.SendIfResponds[VMUTraceTreeAnalyzerResult](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUTraceTreeAnalyzerResult) Autorelease() VMUTraceTreeAnalyzerResult {
	rv := objc.SendIfResponds[VMUTraceTreeAnalyzerResult](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUTraceTreeAnalyzerResult creates a new VMUTraceTreeAnalyzerResult instance.
func NewVMUTraceTreeAnalyzerResult() VMUTraceTreeAnalyzerResult {
	class := getVMUTraceTreeAnalyzerResultClass()
	rv := objc.SendIfResponds[VMUTraceTreeAnalyzerResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUTraceTreeAnalyzerResult) RootsCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("rootsCount"))
	return rv
}
func (v VMUTraceTreeAnalyzerResult) SetRootsCount(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRootsCount:"), value)
}
func (v VMUTraceTreeAnalyzerResult) TraceListString() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("traceListString"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTraceTreeAnalyzerResult) SetTraceListString(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setTraceListString:"), objc.String(value))
}
func (v VMUTraceTreeAnalyzerResult) TraceNodeDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("traceNodeDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTraceTreeAnalyzerResult) SetTraceNodeDescription(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setTraceNodeDescription:"), objc.String(value))
}
func (v VMUTraceTreeAnalyzerResult) TraceTreeRoot() IVMUCallTreeNode {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("traceTreeRoot"))
	return VMUCallTreeNodeFromID(objc.ID(rv))
}
func (v VMUTraceTreeAnalyzerResult) SetTraceTreeRoot(value IVMUCallTreeNode) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setTraceTreeRoot:"), value)
}
