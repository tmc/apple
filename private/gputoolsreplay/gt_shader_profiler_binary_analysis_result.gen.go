// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTShaderProfilerBinaryAnalysisResult] class.
var (
	_GTShaderProfilerBinaryAnalysisResultClass     GTShaderProfilerBinaryAnalysisResultClass
	_GTShaderProfilerBinaryAnalysisResultClassOnce sync.Once
)

func getGTShaderProfilerBinaryAnalysisResultClass() GTShaderProfilerBinaryAnalysisResultClass {
	_GTShaderProfilerBinaryAnalysisResultClassOnce.Do(func() {
		_GTShaderProfilerBinaryAnalysisResultClass = GTShaderProfilerBinaryAnalysisResultClass{class: objc.GetClass("GTShaderProfilerBinaryAnalysisResult")}
	})
	return _GTShaderProfilerBinaryAnalysisResultClass
}

// GetGTShaderProfilerBinaryAnalysisResultClass returns the class object for GTShaderProfilerBinaryAnalysisResult.
func GetGTShaderProfilerBinaryAnalysisResultClass() GTShaderProfilerBinaryAnalysisResultClass {
	return getGTShaderProfilerBinaryAnalysisResultClass()
}

type GTShaderProfilerBinaryAnalysisResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTShaderProfilerBinaryAnalysisResultClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTShaderProfilerBinaryAnalysisResultClass) Alloc() GTShaderProfilerBinaryAnalysisResult {
	rv := objc.SendIfResponds[GTShaderProfilerBinaryAnalysisResult](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTShaderProfilerBinaryAnalysisResult.StringAtIndex]
//   - [GTShaderProfilerBinaryAnalysisResult.EncodeWithCoder]
//   - [GTShaderProfilerBinaryAnalysisResult.SetStrings]
//   - [GTShaderProfilerBinaryAnalysisResult.RegisterInfoOffsetForInstructionIndex]
//   - [GTShaderProfilerBinaryAnalysisResult.InitWithCoder]
//   - [GTShaderProfilerBinaryAnalysisResult.Version]
//   - [GTShaderProfilerBinaryAnalysisResult.BinaryInfo]
//   - [GTShaderProfilerBinaryAnalysisResult.InstructionData]
//   - [GTShaderProfilerBinaryAnalysisResult.ClauseData]
//   - [GTShaderProfilerBinaryAnalysisResult.BranchTargetData]
//   - [GTShaderProfilerBinaryAnalysisResult.BinaryRangeData]
//   - [GTShaderProfilerBinaryAnalysisResult.BinaryLocationData]
//   - [GTShaderProfilerBinaryAnalysisResult.RegisterInfoData]
//   - [GTShaderProfilerBinaryAnalysisResult.MaxOffset]
//   - [GTShaderProfilerBinaryAnalysisResult.Instructions]
//   - [GTShaderProfilerBinaryAnalysisResult.LastInstruction]
//   - [GTShaderProfilerBinaryAnalysisResult.InstructionCount]
//   - [GTShaderProfilerBinaryAnalysisResult.BranchTargets]
//   - [GTShaderProfilerBinaryAnalysisResult.LastBranchTarget]
//   - [GTShaderProfilerBinaryAnalysisResult.BranchTargetCount]
//   - [GTShaderProfilerBinaryAnalysisResult.Clauses]
//   - [GTShaderProfilerBinaryAnalysisResult.LastClause]
//   - [GTShaderProfilerBinaryAnalysisResult.ClauseCount]
//   - [GTShaderProfilerBinaryAnalysisResult.BinaryLocations]
//   - [GTShaderProfilerBinaryAnalysisResult.LastBinaryLocation]
//   - [GTShaderProfilerBinaryAnalysisResult.BinaryLocationCount]
//   - [GTShaderProfilerBinaryAnalysisResult.BinaryRanges]
//   - [GTShaderProfilerBinaryAnalysisResult.LastBinaryRange]
//   - [GTShaderProfilerBinaryAnalysisResult.BinaryRangeCount]
//   - [GTShaderProfilerBinaryAnalysisResult.RegisterInfo]
//   - [GTShaderProfilerBinaryAnalysisResult.LastRegisterInfo]
//   - [GTShaderProfilerBinaryAnalysisResult.RegisterInfoCount]
type GTShaderProfilerBinaryAnalysisResult struct {
	objectivec.Object
}

// GTShaderProfilerBinaryAnalysisResultFromID constructs a [GTShaderProfilerBinaryAnalysisResult] from an objc.ID.
func GTShaderProfilerBinaryAnalysisResultFromID(id objc.ID) GTShaderProfilerBinaryAnalysisResult {
	return GTShaderProfilerBinaryAnalysisResult{objectivec.Object{ID: id}}
}

// Ensure GTShaderProfilerBinaryAnalysisResult implements IGTShaderProfilerBinaryAnalysisResult.
var _ IGTShaderProfilerBinaryAnalysisResult = GTShaderProfilerBinaryAnalysisResult{}

// An interface definition for the [GTShaderProfilerBinaryAnalysisResult] class.
//
// # Methods
//
//   - [IGTShaderProfilerBinaryAnalysisResult.StringAtIndex]
//   - [IGTShaderProfilerBinaryAnalysisResult.EncodeWithCoder]
//   - [IGTShaderProfilerBinaryAnalysisResult.SetStrings]
//   - [IGTShaderProfilerBinaryAnalysisResult.RegisterInfoOffsetForInstructionIndex]
//   - [IGTShaderProfilerBinaryAnalysisResult.InitWithCoder]
//   - [IGTShaderProfilerBinaryAnalysisResult.Version]
//   - [IGTShaderProfilerBinaryAnalysisResult.BinaryInfo]
//   - [IGTShaderProfilerBinaryAnalysisResult.InstructionData]
//   - [IGTShaderProfilerBinaryAnalysisResult.ClauseData]
//   - [IGTShaderProfilerBinaryAnalysisResult.BranchTargetData]
//   - [IGTShaderProfilerBinaryAnalysisResult.BinaryRangeData]
//   - [IGTShaderProfilerBinaryAnalysisResult.BinaryLocationData]
//   - [IGTShaderProfilerBinaryAnalysisResult.RegisterInfoData]
//   - [IGTShaderProfilerBinaryAnalysisResult.MaxOffset]
//   - [IGTShaderProfilerBinaryAnalysisResult.Instructions]
//   - [IGTShaderProfilerBinaryAnalysisResult.LastInstruction]
//   - [IGTShaderProfilerBinaryAnalysisResult.InstructionCount]
//   - [IGTShaderProfilerBinaryAnalysisResult.BranchTargets]
//   - [IGTShaderProfilerBinaryAnalysisResult.LastBranchTarget]
//   - [IGTShaderProfilerBinaryAnalysisResult.BranchTargetCount]
//   - [IGTShaderProfilerBinaryAnalysisResult.Clauses]
//   - [IGTShaderProfilerBinaryAnalysisResult.LastClause]
//   - [IGTShaderProfilerBinaryAnalysisResult.ClauseCount]
//   - [IGTShaderProfilerBinaryAnalysisResult.BinaryLocations]
//   - [IGTShaderProfilerBinaryAnalysisResult.LastBinaryLocation]
//   - [IGTShaderProfilerBinaryAnalysisResult.BinaryLocationCount]
//   - [IGTShaderProfilerBinaryAnalysisResult.BinaryRanges]
//   - [IGTShaderProfilerBinaryAnalysisResult.LastBinaryRange]
//   - [IGTShaderProfilerBinaryAnalysisResult.BinaryRangeCount]
//   - [IGTShaderProfilerBinaryAnalysisResult.RegisterInfo]
//   - [IGTShaderProfilerBinaryAnalysisResult.LastRegisterInfo]
//   - [IGTShaderProfilerBinaryAnalysisResult.RegisterInfoCount]
type IGTShaderProfilerBinaryAnalysisResult interface {
	objectivec.IObject

	// Topic: Methods

	StringAtIndex(index uint64) objectivec.IObject
	EncodeWithCoder(coder foundation.INSCoder)
	SetStrings(strings objectivec.IObject)
	RegisterInfoOffsetForInstructionIndex(index uint64) uint64
	InitWithCoder(coder foundation.INSCoder) GTShaderProfilerBinaryAnalysisResult
	Version() uint32
	BinaryInfo() unsafe.Pointer
	InstructionData() foundation.NSData
	ClauseData() foundation.NSData
	BranchTargetData() foundation.NSData
	BinaryRangeData() foundation.NSData
	BinaryLocationData() foundation.NSData
	RegisterInfoData() foundation.NSData
	MaxOffset() uint64
	Instructions() unsafe.Pointer
	LastInstruction() unsafe.Pointer
	InstructionCount() uint64
	BranchTargets() unsafe.Pointer
	LastBranchTarget() unsafe.Pointer
	BranchTargetCount() uint64
	Clauses() unsafe.Pointer
	LastClause() unsafe.Pointer
	ClauseCount() uint64
	BinaryLocations() unsafe.Pointer
	LastBinaryLocation() unsafe.Pointer
	BinaryLocationCount() uint64
	BinaryRanges() unsafe.Pointer
	LastBinaryRange() unsafe.Pointer
	BinaryRangeCount() uint64
	RegisterInfo() unsafe.Pointer
	LastRegisterInfo() unsafe.Pointer
	RegisterInfoCount() uint64
}

// Init initializes the instance.
func (g GTShaderProfilerBinaryAnalysisResult) Init() GTShaderProfilerBinaryAnalysisResult {
	rv := objc.SendIfResponds[GTShaderProfilerBinaryAnalysisResult](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTShaderProfilerBinaryAnalysisResult) Autorelease() GTShaderProfilerBinaryAnalysisResult {
	rv := objc.SendIfResponds[GTShaderProfilerBinaryAnalysisResult](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTShaderProfilerBinaryAnalysisResult creates a new GTShaderProfilerBinaryAnalysisResult instance.
func NewGTShaderProfilerBinaryAnalysisResult() GTShaderProfilerBinaryAnalysisResult {
	class := getGTShaderProfilerBinaryAnalysisResultClass()
	rv := objc.SendIfResponds[GTShaderProfilerBinaryAnalysisResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTShaderProfilerBinaryAnalysisResultWithCoder(coder objectivec.IObject) GTShaderProfilerBinaryAnalysisResult {
	instance := getGTShaderProfilerBinaryAnalysisResultClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTShaderProfilerBinaryAnalysisResultFromID(rv)
}

func (g GTShaderProfilerBinaryAnalysisResult) StringAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stringAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (g GTShaderProfilerBinaryAnalysisResult) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTShaderProfilerBinaryAnalysisResult) SetStrings(strings objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setStrings:"), strings)
}
func (g GTShaderProfilerBinaryAnalysisResult) RegisterInfoOffsetForInstructionIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerInfoOffsetForInstructionIndex:"), index)
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) InitWithCoder(coder foundation.INSCoder) GTShaderProfilerBinaryAnalysisResult {
	rv := objc.SendIfResponds[GTShaderProfilerBinaryAnalysisResult](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTShaderProfilerBinaryAnalysisResultClass GTShaderProfilerBinaryAnalysisResultClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTShaderProfilerBinaryAnalysisResultClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTShaderProfilerBinaryAnalysisResultClass GTShaderProfilerBinaryAnalysisResultClass) AnalyzeBinaryTargetIndexIsaPrinter(binary objectivec.IObject, index int, printer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTShaderProfilerBinaryAnalysisResultClass.class), objc.Sel("analyzeBinary:targetIndex:isaPrinter:"), binary, index, printer)
	return objectivec.Object{ID: rv}
}
func (_GTShaderProfilerBinaryAnalysisResultClass GTShaderProfilerBinaryAnalysisResultClass) CreateWithAnalysisResult(result unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTShaderProfilerBinaryAnalysisResultClass.class), objc.Sel("createWithAnalysisResult:"), result)
	return objectivec.Object{ID: rv}
}
func (_GTShaderProfilerBinaryAnalysisResultClass GTShaderProfilerBinaryAnalysisResultClass) DataFromArchivedDataURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTShaderProfilerBinaryAnalysisResultClass.class), objc.Sel("dataFromArchivedDataURL:"), url)
	return objectivec.Object{ID: rv}
}

func (g GTShaderProfilerBinaryAnalysisResult) Version() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("version"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) BinaryInfo() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("binaryInfo"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) InstructionData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("instructionData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerBinaryAnalysisResult) ClauseData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("clauseData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerBinaryAnalysisResult) BranchTargetData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("branchTargetData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerBinaryAnalysisResult) BinaryRangeData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("binaryRangeData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerBinaryAnalysisResult) BinaryLocationData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("binaryLocationData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerBinaryAnalysisResult) RegisterInfoData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("registerInfoData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTShaderProfilerBinaryAnalysisResult) MaxOffset() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("maxOffset"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) Instructions() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("instructions"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) LastInstruction() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("lastInstruction"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) InstructionCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("instructionCount"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) BranchTargets() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("branchTargets"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) LastBranchTarget() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("lastBranchTarget"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) BranchTargetCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("branchTargetCount"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) Clauses() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("clauses"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) LastClause() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("lastClause"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) ClauseCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("clauseCount"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) BinaryLocations() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("binaryLocations"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) LastBinaryLocation() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("lastBinaryLocation"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) BinaryLocationCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("binaryLocationCount"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) BinaryRanges() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("binaryRanges"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) LastBinaryRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("lastBinaryRange"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) BinaryRangeCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("binaryRangeCount"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) RegisterInfo() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("registerInfo"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) LastRegisterInfo() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("lastRegisterInfo"))
	return rv
}
func (g GTShaderProfilerBinaryAnalysisResult) RegisterInfoCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerInfoCount"))
	return rv
}
