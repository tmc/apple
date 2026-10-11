// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUAnalyzerBase] class.
var (
	_VMUAnalyzerBaseClass     VMUAnalyzerBaseClass
	_VMUAnalyzerBaseClassOnce sync.Once
)

func getVMUAnalyzerBaseClass() VMUAnalyzerBaseClass {
	_VMUAnalyzerBaseClassOnce.Do(func() {
		_VMUAnalyzerBaseClass = VMUAnalyzerBaseClass{class: objc.GetClass("VMUAnalyzerBase")}
	})
	return _VMUAnalyzerBaseClass
}

// GetVMUAnalyzerBaseClass returns the class object for VMUAnalyzerBase.
func GetVMUAnalyzerBaseClass() VMUAnalyzerBaseClass {
	return getVMUAnalyzerBaseClass()
}

type VMUAnalyzerBaseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUAnalyzerBaseClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUAnalyzerBaseClass) Alloc() VMUAnalyzerBase {
	rv := objc.SendIfResponds[VMUAnalyzerBase](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUAnalyzerBase.AnalysisSummaryWithError]
//   - [VMUAnalyzerBase.FullAnalysisWithBlock]
//   - [VMUAnalyzerBase.InitWithGraphRegionIdentifierDebugTimer]
//   - [VMUAnalyzerBase.AnalyzerName]
type VMUAnalyzerBase struct {
	objectivec.Object
}

// VMUAnalyzerBaseFromID constructs a [VMUAnalyzerBase] from an objc.ID.
func VMUAnalyzerBaseFromID(id objc.ID) VMUAnalyzerBase {
	return VMUAnalyzerBase{objectivec.Object{ID: id}}
}

// Ensure VMUAnalyzerBase implements IVMUAnalyzerBase.
var _ IVMUAnalyzerBase = VMUAnalyzerBase{}

// An interface definition for the [VMUAnalyzerBase] class.
//
// # Methods
//
//   - [IVMUAnalyzerBase.AnalysisSummaryWithError]
//   - [IVMUAnalyzerBase.FullAnalysisWithBlock]
//   - [IVMUAnalyzerBase.InitWithGraphRegionIdentifierDebugTimer]
//   - [IVMUAnalyzerBase.AnalyzerName]
type IVMUAnalyzerBase interface {
	objectivec.IObject

	// Topic: Methods

	AnalysisSummaryWithError() (objectivec.IObject, error)
	FullAnalysisWithBlock(block unsafe.Pointer)
	InitWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) VMUAnalyzerBase
	AnalyzerName() string
}

// Init initializes the instance.
func (v VMUAnalyzerBase) Init() VMUAnalyzerBase {
	rv := objc.SendIfResponds[VMUAnalyzerBase](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUAnalyzerBase) Autorelease() VMUAnalyzerBase {
	rv := objc.SendIfResponds[VMUAnalyzerBase](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUAnalyzerBase creates a new VMUAnalyzerBase instance.
func NewVMUAnalyzerBase() VMUAnalyzerBase {
	class := getVMUAnalyzerBaseClass()
	rv := objc.SendIfResponds[VMUAnalyzerBase](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUAnalyzerBaseWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) VMUAnalyzerBase {
	instance := getVMUAnalyzerBaseClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return VMUAnalyzerBaseFromID(rv)
}

func (v VMUAnalyzerBase) AnalysisSummaryWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](v.ID, objc.Sel("analysisSummaryWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (v VMUAnalyzerBase) FullAnalysisWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("fullAnalysisWithBlock:"), block)
}
func (v VMUAnalyzerBase) InitWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) VMUAnalyzerBase {
	rv := objc.SendIfResponds[VMUAnalyzerBase](v.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return rv
}

func (_VMUAnalyzerBaseClass VMUAnalyzerBaseClass) AnalyzerClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUAnalyzerBaseClass.class), objc.Sel("analyzerClasses"))
	return objectivec.Object{ID: rv}
}

func (v VMUAnalyzerBase) AnalyzerName() string {
	rv := objc.SendIfResponds[*byte](v.ID, objc.Sel("analyzerName"))
	return objc.GoString(rv)
}
