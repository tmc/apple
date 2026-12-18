// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUAnalyzerBase] class.
var (
	_DvtVMUAnalyzerBaseClass     DvtVMUAnalyzerBaseClass
	_DvtVMUAnalyzerBaseClassOnce sync.Once
)

func getDvtVMUAnalyzerBaseClass() DvtVMUAnalyzerBaseClass {
	_DvtVMUAnalyzerBaseClassOnce.Do(func() {
		_DvtVMUAnalyzerBaseClass = DvtVMUAnalyzerBaseClass{class: objc.GetClass("DVT_VMUAnalyzerBase")}
	})
	return _DvtVMUAnalyzerBaseClass
}

// GetDvtVMUAnalyzerBaseClass returns the class object for DVT_VMUAnalyzerBase.
func GetDvtVMUAnalyzerBaseClass() DvtVMUAnalyzerBaseClass {
	return getDvtVMUAnalyzerBaseClass()
}

type DvtVMUAnalyzerBaseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUAnalyzerBaseClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUAnalyzerBaseClass) Alloc() DvtVMUAnalyzerBase {
	rv := objc.SendIfResponds[DvtVMUAnalyzerBase](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUAnalyzerBase.AnalysisSummaryWithError]
//   - [DvtVMUAnalyzerBase.AnalyzerName]
//   - [DvtVMUAnalyzerBase.FullAnalysisWithBlock]
//   - [DvtVMUAnalyzerBase.InitWithGraphRegionIdentifierDebugTimer]
type DvtVMUAnalyzerBase struct {
	objectivec.Object
}

// DvtVMUAnalyzerBaseFromID constructs a [DvtVMUAnalyzerBase] from an objc.ID.
func DvtVMUAnalyzerBaseFromID(id objc.ID) DvtVMUAnalyzerBase {
	return DvtVMUAnalyzerBase{objectivec.Object{ID: id}}
}

// DVT_VMUAnalyzerBaseFromID is an alias for [DvtVMUAnalyzerBaseFromID] for cross-framework compatibility.
func DVT_VMUAnalyzerBaseFromID(id objc.ID) DvtVMUAnalyzerBase { return DvtVMUAnalyzerBaseFromID(id) }

// Ensure DvtVMUAnalyzerBase implements IDvtVMUAnalyzerBase.
var _ IDvtVMUAnalyzerBase = DvtVMUAnalyzerBase{}

// An interface definition for the [DvtVMUAnalyzerBase] class.
//
// # Methods
//
//   - [IDvtVMUAnalyzerBase.AnalysisSummaryWithError]
//   - [IDvtVMUAnalyzerBase.AnalyzerName]
//   - [IDvtVMUAnalyzerBase.FullAnalysisWithBlock]
//   - [IDvtVMUAnalyzerBase.InitWithGraphRegionIdentifierDebugTimer]
type IDvtVMUAnalyzerBase interface {
	objectivec.IObject

	// Topic: Methods

	AnalysisSummaryWithError() (objectivec.IObject, error)
	AnalyzerName() objectivec.IObject
	FullAnalysisWithBlock(block VoidHandler)
	InitWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUAnalyzerBase
}

// Init initializes the instance.
func (d DvtVMUAnalyzerBase) Init() DvtVMUAnalyzerBase {
	rv := objc.SendIfResponds[DvtVMUAnalyzerBase](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUAnalyzerBase) Autorelease() DvtVMUAnalyzerBase {
	rv := objc.SendIfResponds[DvtVMUAnalyzerBase](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUAnalyzerBase creates a new DvtVMUAnalyzerBase instance.
func NewDvtVMUAnalyzerBase() DvtVMUAnalyzerBase {
	class := getDvtVMUAnalyzerBaseClass()
	rv := objc.SendIfResponds[DvtVMUAnalyzerBase](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUAnalyzerBaseWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUAnalyzerBase {
	instance := getDvtVMUAnalyzerBaseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUAnalyzerBase{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return DvtVMUAnalyzerBaseFromID(rv)
}

func (d DvtVMUAnalyzerBase) AnalysisSummaryWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("analysisSummaryWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUAnalyzerBase) FullAnalysisWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("fullAnalysisWithBlock:"), _block0)
}
func (d DvtVMUAnalyzerBase) InitWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUAnalyzerBase {
	rv := objc.SendIfResponds[DvtVMUAnalyzerBase](d.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return rv
}

func (_DvtVMUAnalyzerBaseClass DvtVMUAnalyzerBaseClass) AnalyzerClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUAnalyzerBaseClass.class), objc.Sel("analyzerClasses"))
	return objectivec.Object{ID: rv}
}

func (d DvtVMUAnalyzerBase) AnalyzerName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("analyzerName"))
	return objectivec.Object{ID: rv}
}

// FullAnalysisWithBlockSync is a synchronous wrapper around [DvtVMUAnalyzerBase.FullAnalysisWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUAnalyzerBase) FullAnalysisWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.FullAnalysisWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
