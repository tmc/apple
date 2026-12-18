// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTShaderProfilerMCABinaryList] class.
var (
	_GTShaderProfilerMCABinaryListClass     GTShaderProfilerMCABinaryListClass
	_GTShaderProfilerMCABinaryListClassOnce sync.Once
)

func getGTShaderProfilerMCABinaryListClass() GTShaderProfilerMCABinaryListClass {
	_GTShaderProfilerMCABinaryListClassOnce.Do(func() {
		_GTShaderProfilerMCABinaryListClass = GTShaderProfilerMCABinaryListClass{class: objc.GetClass("GTShaderProfilerMCABinaryList")}
	})
	return _GTShaderProfilerMCABinaryListClass
}

// GetGTShaderProfilerMCABinaryListClass returns the class object for GTShaderProfilerMCABinaryList.
func GetGTShaderProfilerMCABinaryListClass() GTShaderProfilerMCABinaryListClass {
	return getGTShaderProfilerMCABinaryListClass()
}

type GTShaderProfilerMCABinaryListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTShaderProfilerMCABinaryListClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTShaderProfilerMCABinaryListClass) Alloc() GTShaderProfilerMCABinaryList {
	rv := objc.SendIfResponds[GTShaderProfilerMCABinaryList](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTShaderProfilerMCABinaryList.AllocatedGPRCount]
//   - [GTShaderProfilerMCABinaryList.HighRegisterCount]
//   - [GTShaderProfilerMCABinaryList.McaBinaries]
//   - [GTShaderProfilerMCABinaryList.InitWithMioTraceDataPipelineStateIdProgramType]
//   - [GTShaderProfilerMCABinaryList.InitWithShaderProfilerResultPipelineStateIdProgramType]
type GTShaderProfilerMCABinaryList struct {
	objectivec.Object
}

// GTShaderProfilerMCABinaryListFromID constructs a [GTShaderProfilerMCABinaryList] from an objc.ID.
func GTShaderProfilerMCABinaryListFromID(id objc.ID) GTShaderProfilerMCABinaryList {
	return GTShaderProfilerMCABinaryList{objectivec.Object{ID: id}}
}

// Ensure GTShaderProfilerMCABinaryList implements IGTShaderProfilerMCABinaryList.
var _ IGTShaderProfilerMCABinaryList = GTShaderProfilerMCABinaryList{}

// An interface definition for the [GTShaderProfilerMCABinaryList] class.
//
// # Methods
//
//   - [IGTShaderProfilerMCABinaryList.AllocatedGPRCount]
//   - [IGTShaderProfilerMCABinaryList.HighRegisterCount]
//   - [IGTShaderProfilerMCABinaryList.McaBinaries]
//   - [IGTShaderProfilerMCABinaryList.InitWithMioTraceDataPipelineStateIdProgramType]
//   - [IGTShaderProfilerMCABinaryList.InitWithShaderProfilerResultPipelineStateIdProgramType]
type IGTShaderProfilerMCABinaryList interface {
	objectivec.IObject

	// Topic: Methods

	AllocatedGPRCount() int32
	HighRegisterCount() int32
	McaBinaries() foundation.INSArray
	InitWithMioTraceDataPipelineStateIdProgramType(data objectivec.IObject, id uint64, type_ uint32) GTShaderProfilerMCABinaryList
	InitWithShaderProfilerResultPipelineStateIdProgramType(result objectivec.IObject, id uint64, type_ uint32) GTShaderProfilerMCABinaryList
}

// Init initializes the instance.
func (g GTShaderProfilerMCABinaryList) Init() GTShaderProfilerMCABinaryList {
	rv := objc.SendIfResponds[GTShaderProfilerMCABinaryList](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTShaderProfilerMCABinaryList) Autorelease() GTShaderProfilerMCABinaryList {
	rv := objc.SendIfResponds[GTShaderProfilerMCABinaryList](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTShaderProfilerMCABinaryList creates a new GTShaderProfilerMCABinaryList instance.
func NewGTShaderProfilerMCABinaryList() GTShaderProfilerMCABinaryList {
	class := getGTShaderProfilerMCABinaryListClass()
	rv := objc.SendIfResponds[GTShaderProfilerMCABinaryList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTShaderProfilerMCABinaryListWithMioTraceDataPipelineStateIdProgramType(data objectivec.IObject, id uint64, type_ uint32) GTShaderProfilerMCABinaryList {
	instance := getGTShaderProfilerMCABinaryListClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMioTraceData:pipelineStateId:programType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTShaderProfilerMCABinaryList{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMioTraceData:pipelineStateId:programType:"), data, id, type_)
	return GTShaderProfilerMCABinaryListFromID(rv)
}

func NewGTShaderProfilerMCABinaryListWithShaderProfilerResultPipelineStateIdProgramType(result objectivec.IObject, id uint64, type_ uint32) GTShaderProfilerMCABinaryList {
	instance := getGTShaderProfilerMCABinaryListClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithShaderProfilerResult:pipelineStateId:programType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTShaderProfilerMCABinaryList{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithShaderProfilerResult:pipelineStateId:programType:"), result, id, type_)
	return GTShaderProfilerMCABinaryListFromID(rv)
}

func (g GTShaderProfilerMCABinaryList) InitWithMioTraceDataPipelineStateIdProgramType(data objectivec.IObject, id uint64, type_ uint32) GTShaderProfilerMCABinaryList {
	rv := objc.SendIfResponds[GTShaderProfilerMCABinaryList](g.ID, objc.Sel("initWithMioTraceData:pipelineStateId:programType:"), data, id, type_)
	return rv
}
func (g GTShaderProfilerMCABinaryList) InitWithShaderProfilerResultPipelineStateIdProgramType(result objectivec.IObject, id uint64, type_ uint32) GTShaderProfilerMCABinaryList {
	rv := objc.SendIfResponds[GTShaderProfilerMCABinaryList](g.ID, objc.Sel("initWithShaderProfilerResult:pipelineStateId:programType:"), result, id, type_)
	return rv
}

func (g GTShaderProfilerMCABinaryList) AllocatedGPRCount() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("allocatedGPRCount"))
	return rv
}
func (g GTShaderProfilerMCABinaryList) HighRegisterCount() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("highRegisterCount"))
	return rv
}
func (g GTShaderProfilerMCABinaryList) McaBinaries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mcaBinaries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
