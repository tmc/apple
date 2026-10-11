// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUTraceTreeAnalyzerResult] class.
var (
	_DvtVMUTraceTreeAnalyzerResultClass     DvtVMUTraceTreeAnalyzerResultClass
	_DvtVMUTraceTreeAnalyzerResultClassOnce sync.Once
)

func getDvtVMUTraceTreeAnalyzerResultClass() DvtVMUTraceTreeAnalyzerResultClass {
	_DvtVMUTraceTreeAnalyzerResultClassOnce.Do(func() {
		_DvtVMUTraceTreeAnalyzerResultClass = DvtVMUTraceTreeAnalyzerResultClass{class: objc.GetClass("DVT_VMUTraceTreeAnalyzerResult")}
	})
	return _DvtVMUTraceTreeAnalyzerResultClass
}

// GetDvtVMUTraceTreeAnalyzerResultClass returns the class object for DVT_VMUTraceTreeAnalyzerResult.
func GetDvtVMUTraceTreeAnalyzerResultClass() DvtVMUTraceTreeAnalyzerResultClass {
	return getDvtVMUTraceTreeAnalyzerResultClass()
}

type DvtVMUTraceTreeAnalyzerResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUTraceTreeAnalyzerResultClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUTraceTreeAnalyzerResultClass) Alloc() DvtVMUTraceTreeAnalyzerResult {
	rv := objc.SendIfResponds[DvtVMUTraceTreeAnalyzerResult](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUTraceTreeAnalyzerResult.TraceTreeRoot]
//   - [DvtVMUTraceTreeAnalyzerResult.SetTraceTreeRoot]
//   - [DvtVMUTraceTreeAnalyzerResult.TraceListString]
//   - [DvtVMUTraceTreeAnalyzerResult.SetTraceListString]
//   - [DvtVMUTraceTreeAnalyzerResult.RootsCount]
//   - [DvtVMUTraceTreeAnalyzerResult.SetRootsCount]
//   - [DvtVMUTraceTreeAnalyzerResult.TraceNodeDescription]
//   - [DvtVMUTraceTreeAnalyzerResult.SetTraceNodeDescription]
type DvtVMUTraceTreeAnalyzerResult struct {
	objectivec.Object
}

// DvtVMUTraceTreeAnalyzerResultFromID constructs a [DvtVMUTraceTreeAnalyzerResult] from an objc.ID.
func DvtVMUTraceTreeAnalyzerResultFromID(id objc.ID) DvtVMUTraceTreeAnalyzerResult {
	return DvtVMUTraceTreeAnalyzerResult{objectivec.Object{ID: id}}
}

// DVT_VMUTraceTreeAnalyzerResultFromID is an alias for [DvtVMUTraceTreeAnalyzerResultFromID] for cross-framework compatibility.
func DVT_VMUTraceTreeAnalyzerResultFromID(id objc.ID) DvtVMUTraceTreeAnalyzerResult {
	return DvtVMUTraceTreeAnalyzerResultFromID(id)
}

// Ensure DvtVMUTraceTreeAnalyzerResult implements IDvtVMUTraceTreeAnalyzerResult.
var _ IDvtVMUTraceTreeAnalyzerResult = DvtVMUTraceTreeAnalyzerResult{}

// An interface definition for the [DvtVMUTraceTreeAnalyzerResult] class.
//
// # Methods
//
//   - [IDvtVMUTraceTreeAnalyzerResult.TraceTreeRoot]
//   - [IDvtVMUTraceTreeAnalyzerResult.SetTraceTreeRoot]
//   - [IDvtVMUTraceTreeAnalyzerResult.TraceListString]
//   - [IDvtVMUTraceTreeAnalyzerResult.SetTraceListString]
//   - [IDvtVMUTraceTreeAnalyzerResult.RootsCount]
//   - [IDvtVMUTraceTreeAnalyzerResult.SetRootsCount]
//   - [IDvtVMUTraceTreeAnalyzerResult.TraceNodeDescription]
//   - [IDvtVMUTraceTreeAnalyzerResult.SetTraceNodeDescription]
type IDvtVMUTraceTreeAnalyzerResult interface {
	objectivec.IObject

	// Topic: Methods

	TraceTreeRoot() IDvtVMUCallTreeNode
	SetTraceTreeRoot(value IDvtVMUCallTreeNode)
	TraceListString() string
	SetTraceListString(value string)
	RootsCount() uint32
	SetRootsCount(value uint32)
	TraceNodeDescription() string
	SetTraceNodeDescription(value string)
}

// Init initializes the instance.
func (d DvtVMUTraceTreeAnalyzerResult) Init() DvtVMUTraceTreeAnalyzerResult {
	rv := objc.SendIfResponds[DvtVMUTraceTreeAnalyzerResult](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUTraceTreeAnalyzerResult) Autorelease() DvtVMUTraceTreeAnalyzerResult {
	rv := objc.SendIfResponds[DvtVMUTraceTreeAnalyzerResult](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUTraceTreeAnalyzerResult creates a new DvtVMUTraceTreeAnalyzerResult instance.
func NewDvtVMUTraceTreeAnalyzerResult() DvtVMUTraceTreeAnalyzerResult {
	class := getDvtVMUTraceTreeAnalyzerResultClass()
	rv := objc.SendIfResponds[DvtVMUTraceTreeAnalyzerResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUTraceTreeAnalyzerResult) TraceTreeRoot() IDvtVMUCallTreeNode {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("traceTreeRoot"))
	return DvtVMUCallTreeNodeFromID(objc.ID(rv))
}
func (d DvtVMUTraceTreeAnalyzerResult) SetTraceTreeRoot(value IDvtVMUCallTreeNode) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTraceTreeRoot:"), value)
}
func (d DvtVMUTraceTreeAnalyzerResult) TraceListString() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("traceListString"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTraceTreeAnalyzerResult) SetTraceListString(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTraceListString:"), objc.String(value))
}
func (d DvtVMUTraceTreeAnalyzerResult) RootsCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("rootsCount"))
	return rv
}
func (d DvtVMUTraceTreeAnalyzerResult) SetRootsCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRootsCount:"), value)
}
func (d DvtVMUTraceTreeAnalyzerResult) TraceNodeDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("traceNodeDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTraceTreeAnalyzerResult) SetTraceNodeDescription(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTraceNodeDescription:"), objc.String(value))
}
