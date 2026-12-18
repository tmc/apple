// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMioEncoderQuadData] class.
var (
	_GTMioEncoderQuadDataClass     GTMioEncoderQuadDataClass
	_GTMioEncoderQuadDataClassOnce sync.Once
)

func getGTMioEncoderQuadDataClass() GTMioEncoderQuadDataClass {
	_GTMioEncoderQuadDataClassOnce.Do(func() {
		_GTMioEncoderQuadDataClass = GTMioEncoderQuadDataClass{class: objc.GetClass("GTMioEncoderQuadData")}
	})
	return _GTMioEncoderQuadDataClass
}

// GetGTMioEncoderQuadDataClass returns the class object for GTMioEncoderQuadData.
func GetGTMioEncoderQuadDataClass() GTMioEncoderQuadDataClass {
	return getGTMioEncoderQuadDataClass()
}

type GTMioEncoderQuadDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMioEncoderQuadDataClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMioEncoderQuadDataClass) Alloc() GTMioEncoderQuadData {
	rv := objc.SendIfResponds[GTMioEncoderQuadData](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMioEncoderQuadData._buildCliquesEncoderFunctionIndexProgramTypeCliqueFilter]
//   - [GTMioEncoderQuadData._buildComputeEncoderFunctionIndexProgramTypeCliqueFilter]
//   - [GTMioEncoderQuadData._buildFragmentEncoderFunctionIndexProgramTypeCliqueFilter]
//   - [GTMioEncoderQuadData._handleClique]
//   - [GTMioEncoderQuadData.BuildEncoderFunctionIndexCliqueFilter]
//   - [GTMioEncoderQuadData.CliqueIndexesForQuadCount]
//   - [GTMioEncoderQuadData.CliqueIndexesForQuadLocationCount]
//   - [GTMioEncoderQuadData.ContainsDraw]
//   - [GTMioEncoderQuadData.Depth]
//   - [GTMioEncoderQuadData.DrawCount]
//   - [GTMioEncoderQuadData.DrawIndexes]
//   - [GTMioEncoderQuadData.DrawIndexesForQuad]
//   - [GTMioEncoderQuadData.DrawIndexesForQuadLocation]
//   - [GTMioEncoderQuadData.EncoderInfo]
//   - [GTMioEncoderQuadData.EnumerateCliquesForQuadEnumerator]
//   - [GTMioEncoderQuadData.EnumerateCliquesForQuadLocationEnumerator]
//   - [GTMioEncoderQuadData.EnumerateOrderedQuads]
//   - [GTMioEncoderQuadData.HeatmapType]
//   - [GTMioEncoderQuadData.Height]
//   - [GTMioEncoderQuadData.InstructionsExecutedForQuadLocationThreadInstructionsExectuedActiveThreadInstructionsExecutedTotalInstructionsExectuedNumActiveThreads]
//   - [GTMioEncoderQuadData.MaxCost]
//   - [GTMioEncoderQuadData.MaxTimestamp]
//   - [GTMioEncoderQuadData.MinCost]
//   - [GTMioEncoderQuadData.MinTimestamp]
//   - [GTMioEncoderQuadData.Options]
//   - [GTMioEncoderQuadData.ProgramType]
//   - [GTMioEncoderQuadData.QuadCount]
//   - [GTMioEncoderQuadData.QuadIndexForQuad]
//   - [GTMioEncoderQuadData.Quads]
//   - [GTMioEncoderQuadData.ReferenceComputePosition]
//   - [GTMioEncoderQuadData.TraceData]
//   - [GTMioEncoderQuadData.Width]
//   - [GTMioEncoderQuadData.InitWithTraceDataEncoderFunctionIndexDrawIndexProgramTypeOptions]
//   - [GTMioEncoderQuadData.InitWithTraceDataEncoderFunctionIndexPipelineStateIdProgramTypeOptions]
//   - [GTMioEncoderQuadData.InitWithTraceDataEncoderFunctionIndexProgramTypeOptions]
type GTMioEncoderQuadData struct {
	objectivec.Object
}

// GTMioEncoderQuadDataFromID constructs a [GTMioEncoderQuadData] from an objc.ID.
func GTMioEncoderQuadDataFromID(id objc.ID) GTMioEncoderQuadData {
	return GTMioEncoderQuadData{objectivec.Object{ID: id}}
}

// Ensure GTMioEncoderQuadData implements IGTMioEncoderQuadData.
var _ IGTMioEncoderQuadData = GTMioEncoderQuadData{}

// An interface definition for the [GTMioEncoderQuadData] class.
//
// # Methods
//
//   - [IGTMioEncoderQuadData._buildCliquesEncoderFunctionIndexProgramTypeCliqueFilter]
//   - [IGTMioEncoderQuadData._buildComputeEncoderFunctionIndexProgramTypeCliqueFilter]
//   - [IGTMioEncoderQuadData._buildFragmentEncoderFunctionIndexProgramTypeCliqueFilter]
//   - [IGTMioEncoderQuadData._handleClique]
//   - [IGTMioEncoderQuadData.BuildEncoderFunctionIndexCliqueFilter]
//   - [IGTMioEncoderQuadData.CliqueIndexesForQuadCount]
//   - [IGTMioEncoderQuadData.CliqueIndexesForQuadLocationCount]
//   - [IGTMioEncoderQuadData.ContainsDraw]
//   - [IGTMioEncoderQuadData.Depth]
//   - [IGTMioEncoderQuadData.DrawCount]
//   - [IGTMioEncoderQuadData.DrawIndexes]
//   - [IGTMioEncoderQuadData.DrawIndexesForQuad]
//   - [IGTMioEncoderQuadData.DrawIndexesForQuadLocation]
//   - [IGTMioEncoderQuadData.EncoderInfo]
//   - [IGTMioEncoderQuadData.EnumerateCliquesForQuadEnumerator]
//   - [IGTMioEncoderQuadData.EnumerateCliquesForQuadLocationEnumerator]
//   - [IGTMioEncoderQuadData.EnumerateOrderedQuads]
//   - [IGTMioEncoderQuadData.HeatmapType]
//   - [IGTMioEncoderQuadData.Height]
//   - [IGTMioEncoderQuadData.InstructionsExecutedForQuadLocationThreadInstructionsExectuedActiveThreadInstructionsExecutedTotalInstructionsExectuedNumActiveThreads]
//   - [IGTMioEncoderQuadData.MaxCost]
//   - [IGTMioEncoderQuadData.MaxTimestamp]
//   - [IGTMioEncoderQuadData.MinCost]
//   - [IGTMioEncoderQuadData.MinTimestamp]
//   - [IGTMioEncoderQuadData.Options]
//   - [IGTMioEncoderQuadData.ProgramType]
//   - [IGTMioEncoderQuadData.QuadCount]
//   - [IGTMioEncoderQuadData.QuadIndexForQuad]
//   - [IGTMioEncoderQuadData.Quads]
//   - [IGTMioEncoderQuadData.ReferenceComputePosition]
//   - [IGTMioEncoderQuadData.TraceData]
//   - [IGTMioEncoderQuadData.Width]
//   - [IGTMioEncoderQuadData.InitWithTraceDataEncoderFunctionIndexDrawIndexProgramTypeOptions]
//   - [IGTMioEncoderQuadData.InitWithTraceDataEncoderFunctionIndexPipelineStateIdProgramTypeOptions]
//   - [IGTMioEncoderQuadData.InitWithTraceDataEncoderFunctionIndexProgramTypeOptions]
type IGTMioEncoderQuadData interface {
	objectivec.IObject

	// Topic: Methods

	_buildCliquesEncoderFunctionIndexProgramTypeCliqueFilter(cliques objectivec.IObject, index uint32, type_ uint16, filter VoidHandler) bool
	_buildComputeEncoderFunctionIndexProgramTypeCliqueFilter(compute objectivec.IObject, index uint32, type_ uint16, filter VoidHandler) bool
	_buildFragmentEncoderFunctionIndexProgramTypeCliqueFilter(fragment objectivec.IObject, index uint32, type_ uint16, filter VoidHandler) bool
	_handleClique(clique *GTMioUSCCliqueMetadata)
	BuildEncoderFunctionIndexCliqueFilter(build objectivec.IObject, index uint32, filter VoidHandler) bool
	CliqueIndexesForQuadCount(quad []GTMioQuadLocation, count *uint32) *GTMioUSCCliqueIndex
	CliqueIndexesForQuadLocationCount(location uint64, count *uint32) *GTMioUSCCliqueIndex
	ContainsDraw(draw uint32) bool
	Depth() uint32
	DrawCount() uint64
	DrawIndexes() unsafe.Pointer
	DrawIndexesForQuad(quad *GTMioQuadLocation) objectivec.IObject
	DrawIndexesForQuadLocation(location uint64) objectivec.IObject
	EncoderInfo() *GTMioEncoderMetadata
	EnumerateCliquesForQuadEnumerator(quad *GTMioQuadLocation, enumerator VoidHandler)
	EnumerateCliquesForQuadLocationEnumerator(location uint64, enumerator VoidHandler)
	EnumerateOrderedQuads(quads VoidHandler)
	HeatmapType() uint64
	Height() uint32
	InstructionsExecutedForQuadLocationThreadInstructionsExectuedActiveThreadInstructionsExecutedTotalInstructionsExectuedNumActiveThreads(location uint64, exectued *uint64, executed *uint64, exectued2 *uint64, threads *uint32)
	MaxCost() float64
	MaxTimestamp() uint64
	MinCost() float64
	MinTimestamp() uint64
	Options() uint64
	ProgramType() uint16
	QuadCount() uint64
	QuadIndexForQuad(quad *GTMioQuadLocation) uint32
	Quads() *GTMioQuadLocation
	ReferenceComputePosition() *GTMioCliqueComputePosition
	TraceData() unsafe.Pointer
	Width() uint32
	InitWithTraceDataEncoderFunctionIndexDrawIndexProgramTypeOptions(data objectivec.IObject, index uint32, index2 uint32, type_ uint16, options uint64) GTMioEncoderQuadData
	InitWithTraceDataEncoderFunctionIndexPipelineStateIdProgramTypeOptions(data objectivec.IObject, index uint32, id uint64, type_ uint16, options uint64) GTMioEncoderQuadData
	InitWithTraceDataEncoderFunctionIndexProgramTypeOptions(data objectivec.IObject, index uint32, type_ uint16, options uint64) GTMioEncoderQuadData
}

// Init initializes the instance.
func (g GTMioEncoderQuadData) Init() GTMioEncoderQuadData {
	rv := objc.SendIfResponds[GTMioEncoderQuadData](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMioEncoderQuadData) Autorelease() GTMioEncoderQuadData {
	rv := objc.SendIfResponds[GTMioEncoderQuadData](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMioEncoderQuadData creates a new GTMioEncoderQuadData instance.
func NewGTMioEncoderQuadData() GTMioEncoderQuadData {
	class := getGTMioEncoderQuadDataClass()
	rv := objc.SendIfResponds[GTMioEncoderQuadData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMioEncoderQuadDataWithTraceDataEncoderFunctionIndexDrawIndexProgramTypeOptions(data objectivec.IObject, index uint32, index2 uint32, type_ uint16, options uint64) GTMioEncoderQuadData {
	instance := getGTMioEncoderQuadDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTraceData:encoderFunctionIndex:drawIndex:programType:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioEncoderQuadData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTraceData:encoderFunctionIndex:drawIndex:programType:options:"), data, index, index2, type_, options)
	return GTMioEncoderQuadDataFromID(rv)
}

func NewGTMioEncoderQuadDataWithTraceDataEncoderFunctionIndexPipelineStateIdProgramTypeOptions(data objectivec.IObject, index uint32, id uint64, type_ uint16, options uint64) GTMioEncoderQuadData {
	instance := getGTMioEncoderQuadDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTraceData:encoderFunctionIndex:pipelineStateId:programType:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioEncoderQuadData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTraceData:encoderFunctionIndex:pipelineStateId:programType:options:"), data, index, id, type_, options)
	return GTMioEncoderQuadDataFromID(rv)
}

func NewGTMioEncoderQuadDataWithTraceDataEncoderFunctionIndexProgramTypeOptions(data objectivec.IObject, index uint32, type_ uint16, options uint64) GTMioEncoderQuadData {
	instance := getGTMioEncoderQuadDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTraceData:encoderFunctionIndex:programType:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioEncoderQuadData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTraceData:encoderFunctionIndex:programType:options:"), data, index, type_, options)
	return GTMioEncoderQuadDataFromID(rv)
}

func (g GTMioEncoderQuadData) _buildCliquesEncoderFunctionIndexProgramTypeCliqueFilter(cliques objectivec.IObject, index uint32, type_ uint16, filter VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(filter)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_buildCliques:encoderFunctionIndex:programType:cliqueFilter:"), cliques, index, type_, _block3)
	return rv
}

// BuildCliquesEncoderFunctionIndexProgramTypeCliqueFilter is an exported wrapper for the private method _buildCliquesEncoderFunctionIndexProgramTypeCliqueFilter.
func (g GTMioEncoderQuadData) BuildCliquesEncoderFunctionIndexProgramTypeCliqueFilter(cliques objectivec.IObject, index uint32, type_ uint16, filter VoidHandler) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_buildCliques:encoderFunctionIndex:programType:cliqueFilter:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildCliques:encoderFunctionIndex:programType:cliqueFilter:"}
		return false, err
	}
	return g._buildCliquesEncoderFunctionIndexProgramTypeCliqueFilter(cliques, index, type_, filter), nil
}

// CanBuildCliquesEncoderFunctionIndexProgramTypeCliqueFilter reports whether the receiver responds to the private selector _buildCliques:encoderFunctionIndex:programType:cliqueFilter:.
func (g GTMioEncoderQuadData) CanBuildCliquesEncoderFunctionIndexProgramTypeCliqueFilter() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_buildCliques:encoderFunctionIndex:programType:cliqueFilter:"))
}
func (g GTMioEncoderQuadData) _buildComputeEncoderFunctionIndexProgramTypeCliqueFilter(compute objectivec.IObject, index uint32, type_ uint16, filter VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(filter)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_buildCompute:encoderFunctionIndex:programType:cliqueFilter:"), compute, index, type_, _block3)
	return rv
}

// BuildComputeEncoderFunctionIndexProgramTypeCliqueFilter is an exported wrapper for the private method _buildComputeEncoderFunctionIndexProgramTypeCliqueFilter.
func (g GTMioEncoderQuadData) BuildComputeEncoderFunctionIndexProgramTypeCliqueFilter(compute objectivec.IObject, index uint32, type_ uint16, filter VoidHandler) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_buildCompute:encoderFunctionIndex:programType:cliqueFilter:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildCompute:encoderFunctionIndex:programType:cliqueFilter:"}
		return false, err
	}
	return g._buildComputeEncoderFunctionIndexProgramTypeCliqueFilter(compute, index, type_, filter), nil
}

// CanBuildComputeEncoderFunctionIndexProgramTypeCliqueFilter reports whether the receiver responds to the private selector _buildCompute:encoderFunctionIndex:programType:cliqueFilter:.
func (g GTMioEncoderQuadData) CanBuildComputeEncoderFunctionIndexProgramTypeCliqueFilter() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_buildCompute:encoderFunctionIndex:programType:cliqueFilter:"))
}
func (g GTMioEncoderQuadData) _buildFragmentEncoderFunctionIndexProgramTypeCliqueFilter(fragment objectivec.IObject, index uint32, type_ uint16, filter VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(filter)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_buildFragment:encoderFunctionIndex:programType:cliqueFilter:"), fragment, index, type_, _block3)
	return rv
}

// BuildFragmentEncoderFunctionIndexProgramTypeCliqueFilter is an exported wrapper for the private method _buildFragmentEncoderFunctionIndexProgramTypeCliqueFilter.
func (g GTMioEncoderQuadData) BuildFragmentEncoderFunctionIndexProgramTypeCliqueFilter(fragment objectivec.IObject, index uint32, type_ uint16, filter VoidHandler) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_buildFragment:encoderFunctionIndex:programType:cliqueFilter:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildFragment:encoderFunctionIndex:programType:cliqueFilter:"}
		return false, err
	}
	return g._buildFragmentEncoderFunctionIndexProgramTypeCliqueFilter(fragment, index, type_, filter), nil
}

// CanBuildFragmentEncoderFunctionIndexProgramTypeCliqueFilter reports whether the receiver responds to the private selector _buildFragment:encoderFunctionIndex:programType:cliqueFilter:.
func (g GTMioEncoderQuadData) CanBuildFragmentEncoderFunctionIndexProgramTypeCliqueFilter() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_buildFragment:encoderFunctionIndex:programType:cliqueFilter:"))
}
func (g GTMioEncoderQuadData) _handleClique(clique *GTMioUSCCliqueMetadata) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_handleClique:"), unsafe.Pointer(clique))
}

// HandleClique is an exported wrapper for the private method _handleClique.
func (g GTMioEncoderQuadData) HandleClique(clique *GTMioUSCCliqueMetadata) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_handleClique:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleClique:"}
		return err
	}
	g._handleClique(clique)
	return nil
}

// CanHandleClique reports whether the receiver responds to the private selector _handleClique:.
func (g GTMioEncoderQuadData) CanHandleClique() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_handleClique:"))
}
func (g GTMioEncoderQuadData) BuildEncoderFunctionIndexCliqueFilter(build objectivec.IObject, index uint32, filter VoidHandler) bool {
	_block2, _cleanup2 := NewVoidBlock(filter)
	defer _cleanup2()
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("build:encoderFunctionIndex:cliqueFilter:"), build, index, _block2)
	return rv
}
func (g GTMioEncoderQuadData) CliqueIndexesForQuadCount(quad []GTMioQuadLocation, count *uint32) *GTMioUSCCliqueIndex {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("cliqueIndexesForQuad:count:"), objc.CArray(quad), unsafe.Pointer(count))
	return (*GTMioUSCCliqueIndex)(rv)
}
func (g GTMioEncoderQuadData) CliqueIndexesForQuadLocationCount(location uint64, count *uint32) *GTMioUSCCliqueIndex {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("cliqueIndexesForQuadLocation:count:"), location, unsafe.Pointer(count))
	return (*GTMioUSCCliqueIndex)(rv)
}
func (g GTMioEncoderQuadData) ContainsDraw(draw uint32) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("containsDraw:"), draw)
	return rv
}
func (g GTMioEncoderQuadData) DrawIndexesForQuad(quad *GTMioQuadLocation) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("drawIndexesForQuad:"), unsafe.Pointer(quad))
	return objectivec.Object{ID: rv}
}
func (g GTMioEncoderQuadData) DrawIndexesForQuadLocation(location uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("drawIndexesForQuadLocation:"), location)
	return objectivec.Object{ID: rv}
}
func (g GTMioEncoderQuadData) EnumerateCliquesForQuadEnumerator(quad *GTMioQuadLocation, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateCliquesForQuad:enumerator:"), quad, _block1)
}
func (g GTMioEncoderQuadData) EnumerateCliquesForQuadLocationEnumerator(location uint64, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateCliquesForQuadLocation:enumerator:"), location, _block1)
}
func (g GTMioEncoderQuadData) EnumerateOrderedQuads(quads VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(quads)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateOrderedQuads:"), _block0)
}
func (g GTMioEncoderQuadData) InstructionsExecutedForQuadLocationThreadInstructionsExectuedActiveThreadInstructionsExecutedTotalInstructionsExectuedNumActiveThreads(location uint64, exectued *uint64, executed *uint64, exectued2 *uint64, threads *uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("instructionsExecutedForQuadLocation:threadInstructionsExectued:activeThreadInstructionsExecuted:totalInstructionsExectued:numActiveThreads:"), location, unsafe.Pointer(exectued), unsafe.Pointer(executed), unsafe.Pointer(exectued2), unsafe.Pointer(threads))
}
func (g GTMioEncoderQuadData) QuadIndexForQuad(quad *GTMioQuadLocation) uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("quadIndexForQuad:"), unsafe.Pointer(quad))
	return rv
}
func (g GTMioEncoderQuadData) InitWithTraceDataEncoderFunctionIndexDrawIndexProgramTypeOptions(data objectivec.IObject, index uint32, index2 uint32, type_ uint16, options uint64) GTMioEncoderQuadData {
	rv := objc.SendIfResponds[GTMioEncoderQuadData](g.ID, objc.Sel("initWithTraceData:encoderFunctionIndex:drawIndex:programType:options:"), data, index, index2, type_, options)
	return rv
}
func (g GTMioEncoderQuadData) InitWithTraceDataEncoderFunctionIndexPipelineStateIdProgramTypeOptions(data objectivec.IObject, index uint32, id uint64, type_ uint16, options uint64) GTMioEncoderQuadData {
	rv := objc.SendIfResponds[GTMioEncoderQuadData](g.ID, objc.Sel("initWithTraceData:encoderFunctionIndex:pipelineStateId:programType:options:"), data, index, id, type_, options)
	return rv
}
func (g GTMioEncoderQuadData) InitWithTraceDataEncoderFunctionIndexProgramTypeOptions(data objectivec.IObject, index uint32, type_ uint16, options uint64) GTMioEncoderQuadData {
	rv := objc.SendIfResponds[GTMioEncoderQuadData](g.ID, objc.Sel("initWithTraceData:encoderFunctionIndex:programType:options:"), data, index, type_, options)
	return rv
}

func (g GTMioEncoderQuadData) Depth() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("depth"))
	return rv
}
func (g GTMioEncoderQuadData) DrawCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("drawCount"))
	return rv
}
func (g GTMioEncoderQuadData) DrawIndexes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("drawIndexes"))
	return rv
}
func (g GTMioEncoderQuadData) EncoderInfo() *GTMioEncoderMetadata {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("encoderInfo"))
	return (*GTMioEncoderMetadata)(rv)
}
func (g GTMioEncoderQuadData) HeatmapType() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("heatmapType"))
	return rv
}
func (g GTMioEncoderQuadData) Height() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("height"))
	return rv
}
func (g GTMioEncoderQuadData) MaxCost() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("maxCost"))
	return rv
}
func (g GTMioEncoderQuadData) MaxTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("maxTimestamp"))
	return rv
}
func (g GTMioEncoderQuadData) MinCost() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("minCost"))
	return rv
}
func (g GTMioEncoderQuadData) MinTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("minTimestamp"))
	return rv
}
func (g GTMioEncoderQuadData) Options() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("options"))
	return rv
}
func (g GTMioEncoderQuadData) ProgramType() uint16 {
	rv := objc.SendIfResponds[uint16](g.ID, objc.Sel("programType"))
	return rv
}
func (g GTMioEncoderQuadData) QuadCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("quadCount"))
	return rv
}
func (g GTMioEncoderQuadData) Quads() *GTMioQuadLocation {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("quads"))
	return (*GTMioQuadLocation)(rv)
}
func (g GTMioEncoderQuadData) ReferenceComputePosition() *GTMioCliqueComputePosition {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("referenceComputePosition"))
	return (*GTMioCliqueComputePosition)(rv)
}
func (g GTMioEncoderQuadData) TraceData() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("traceData"))
	return rv
}
func (g GTMioEncoderQuadData) Width() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("width"))
	return rv
}

// _buildCliquesEncoderFunctionIndexProgramTypeCliqueFilterSync is a synchronous wrapper around [GTMioEncoderQuadData._buildCliquesEncoderFunctionIndexProgramTypeCliqueFilter].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioEncoderQuadData) _buildCliquesEncoderFunctionIndexProgramTypeCliqueFilterSync(ctx context.Context, cliques objectivec.IObject, index uint32, type_ uint16) error {
	done := objcresult.New(func(*struct{}) {})
	g._buildCliquesEncoderFunctionIndexProgramTypeCliqueFilter(cliques, index, type_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _buildComputeEncoderFunctionIndexProgramTypeCliqueFilterSync is a synchronous wrapper around [GTMioEncoderQuadData._buildComputeEncoderFunctionIndexProgramTypeCliqueFilter].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioEncoderQuadData) _buildComputeEncoderFunctionIndexProgramTypeCliqueFilterSync(ctx context.Context, compute objectivec.IObject, index uint32, type_ uint16) error {
	done := objcresult.New(func(*struct{}) {})
	g._buildComputeEncoderFunctionIndexProgramTypeCliqueFilter(compute, index, type_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _buildFragmentEncoderFunctionIndexProgramTypeCliqueFilterSync is a synchronous wrapper around [GTMioEncoderQuadData._buildFragmentEncoderFunctionIndexProgramTypeCliqueFilter].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioEncoderQuadData) _buildFragmentEncoderFunctionIndexProgramTypeCliqueFilterSync(ctx context.Context, fragment objectivec.IObject, index uint32, type_ uint16) error {
	done := objcresult.New(func(*struct{}) {})
	g._buildFragmentEncoderFunctionIndexProgramTypeCliqueFilter(fragment, index, type_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// BuildEncoderFunctionIndexCliqueFilterSync is a synchronous wrapper around [GTMioEncoderQuadData.BuildEncoderFunctionIndexCliqueFilter].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioEncoderQuadData) BuildEncoderFunctionIndexCliqueFilterSync(ctx context.Context, build objectivec.IObject, index uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g.BuildEncoderFunctionIndexCliqueFilter(build, index, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateCliquesForQuadEnumeratorSync is a synchronous wrapper around [GTMioEncoderQuadData.EnumerateCliquesForQuadEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioEncoderQuadData) EnumerateCliquesForQuadEnumeratorSync(ctx context.Context, quad *GTMioQuadLocation) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateCliquesForQuadEnumerator(quad, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateCliquesForQuadLocationEnumeratorSync is a synchronous wrapper around [GTMioEncoderQuadData.EnumerateCliquesForQuadLocationEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioEncoderQuadData) EnumerateCliquesForQuadLocationEnumeratorSync(ctx context.Context, location uint64) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateCliquesForQuadLocationEnumerator(location, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateOrderedQuadsSync is a synchronous wrapper around [GTMioEncoderQuadData.EnumerateOrderedQuads].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioEncoderQuadData) EnumerateOrderedQuadsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateOrderedQuads(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
