// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMioShaderExecutionHistoryNode] class.
var (
	_GTMioShaderExecutionHistoryNodeClass     GTMioShaderExecutionHistoryNodeClass
	_GTMioShaderExecutionHistoryNodeClassOnce sync.Once
)

func getGTMioShaderExecutionHistoryNodeClass() GTMioShaderExecutionHistoryNodeClass {
	_GTMioShaderExecutionHistoryNodeClassOnce.Do(func() {
		_GTMioShaderExecutionHistoryNodeClass = GTMioShaderExecutionHistoryNodeClass{class: objc.GetClass("GTMioShaderExecutionHistoryNode")}
	})
	return _GTMioShaderExecutionHistoryNodeClass
}

// GetGTMioShaderExecutionHistoryNodeClass returns the class object for GTMioShaderExecutionHistoryNode.
func GetGTMioShaderExecutionHistoryNodeClass() GTMioShaderExecutionHistoryNodeClass {
	return getGTMioShaderExecutionHistoryNodeClass()
}

type GTMioShaderExecutionHistoryNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMioShaderExecutionHistoryNodeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMioShaderExecutionHistoryNodeClass) Alloc() GTMioShaderExecutionHistoryNode {
	rv := objc.SendIfResponds[GTMioShaderExecutionHistoryNode](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMioShaderExecutionHistoryNode._costForScopeScopeIdentifierCacheCost]
//   - [GTMioShaderExecutionHistoryNode._dfsEnumerator]
//   - [GTMioShaderExecutionHistoryNode.AddChild]
//   - [GTMioShaderExecutionHistoryNode.AddInstructionHitNumHits]
//   - [GTMioShaderExecutionHistoryNode.BeginTimestamp]
//   - [GTMioShaderExecutionHistoryNode.Binaries]
//   - [GTMioShaderExecutionHistoryNode.Children]
//   - [GTMioShaderExecutionHistoryNode.CliqueRoot]
//   - [GTMioShaderExecutionHistoryNode.ContainsInstructionBinaryIndex]
//   - [GTMioShaderExecutionHistoryNode.CostForScopeScopeIdentifierCost]
//   - [GTMioShaderExecutionHistoryNode.Dfs]
//   - [GTMioShaderExecutionHistoryNode.DurationPercentage]
//   - [GTMioShaderExecutionHistoryNode.EndTimestamp]
//   - [GTMioShaderExecutionHistoryNode.EndTimestamps]
//   - [GTMioShaderExecutionHistoryNode.EnumerateInstructions]
//   - [GTMioShaderExecutionHistoryNode.FunctionForIdentifier]
//   - [GTMioShaderExecutionHistoryNode.InstructionForInstructionIndex]
//   - [GTMioShaderExecutionHistoryNode.IsSameLocation]
//   - [GTMioShaderExecutionHistoryNode.LastInstructionIndex]
//   - [GTMioShaderExecutionHistoryNode.NormalizedInstructionCostScopeIdentifierBinaryCost]
//   - [GTMioShaderExecutionHistoryNode.OverlapsWithInstructionInstructionCountBinaryIndex]
//   - [GTMioShaderExecutionHistoryNode.Parent]
//   - [GTMioShaderExecutionHistoryNode.ParentFunction]
//   - [GTMioShaderExecutionHistoryNode.Root]
//   - [GTMioShaderExecutionHistoryNode.SelfCostForScopeScopeIdentifierCost]
//   - [GTMioShaderExecutionHistoryNode.StartTimestamps]
//   - [GTMioShaderExecutionHistoryNode.TimestampCount]
//   - [GTMioShaderExecutionHistoryNode.TopCostPercentage]
//   - [GTMioShaderExecutionHistoryNode.TotalDuration]
//   - [GTMioShaderExecutionHistoryNode.Type]
//   - [GTMioShaderExecutionHistoryNode.InitWithTypeParent]
type GTMioShaderExecutionHistoryNode struct {
	objectivec.Object
}

// GTMioShaderExecutionHistoryNodeFromID constructs a [GTMioShaderExecutionHistoryNode] from an objc.ID.
func GTMioShaderExecutionHistoryNodeFromID(id objc.ID) GTMioShaderExecutionHistoryNode {
	return GTMioShaderExecutionHistoryNode{objectivec.Object{ID: id}}
}

// Ensure GTMioShaderExecutionHistoryNode implements IGTMioShaderExecutionHistoryNode.
var _ IGTMioShaderExecutionHistoryNode = GTMioShaderExecutionHistoryNode{}

// An interface definition for the [GTMioShaderExecutionHistoryNode] class.
//
// # Methods
//
//   - [IGTMioShaderExecutionHistoryNode._costForScopeScopeIdentifierCacheCost]
//   - [IGTMioShaderExecutionHistoryNode._dfsEnumerator]
//   - [IGTMioShaderExecutionHistoryNode.AddChild]
//   - [IGTMioShaderExecutionHistoryNode.AddInstructionHitNumHits]
//   - [IGTMioShaderExecutionHistoryNode.BeginTimestamp]
//   - [IGTMioShaderExecutionHistoryNode.Binaries]
//   - [IGTMioShaderExecutionHistoryNode.Children]
//   - [IGTMioShaderExecutionHistoryNode.CliqueRoot]
//   - [IGTMioShaderExecutionHistoryNode.ContainsInstructionBinaryIndex]
//   - [IGTMioShaderExecutionHistoryNode.CostForScopeScopeIdentifierCost]
//   - [IGTMioShaderExecutionHistoryNode.Dfs]
//   - [IGTMioShaderExecutionHistoryNode.DurationPercentage]
//   - [IGTMioShaderExecutionHistoryNode.EndTimestamp]
//   - [IGTMioShaderExecutionHistoryNode.EndTimestamps]
//   - [IGTMioShaderExecutionHistoryNode.EnumerateInstructions]
//   - [IGTMioShaderExecutionHistoryNode.FunctionForIdentifier]
//   - [IGTMioShaderExecutionHistoryNode.InstructionForInstructionIndex]
//   - [IGTMioShaderExecutionHistoryNode.IsSameLocation]
//   - [IGTMioShaderExecutionHistoryNode.LastInstructionIndex]
//   - [IGTMioShaderExecutionHistoryNode.NormalizedInstructionCostScopeIdentifierBinaryCost]
//   - [IGTMioShaderExecutionHistoryNode.OverlapsWithInstructionInstructionCountBinaryIndex]
//   - [IGTMioShaderExecutionHistoryNode.Parent]
//   - [IGTMioShaderExecutionHistoryNode.ParentFunction]
//   - [IGTMioShaderExecutionHistoryNode.Root]
//   - [IGTMioShaderExecutionHistoryNode.SelfCostForScopeScopeIdentifierCost]
//   - [IGTMioShaderExecutionHistoryNode.StartTimestamps]
//   - [IGTMioShaderExecutionHistoryNode.TimestampCount]
//   - [IGTMioShaderExecutionHistoryNode.TopCostPercentage]
//   - [IGTMioShaderExecutionHistoryNode.TotalDuration]
//   - [IGTMioShaderExecutionHistoryNode.Type]
//   - [IGTMioShaderExecutionHistoryNode.InitWithTypeParent]
type IGTMioShaderExecutionHistoryNode interface {
	objectivec.IObject

	// Topic: Methods

	_costForScopeScopeIdentifierCacheCost(scope uint16, identifier uint64, cost *GTMioCostInfo) bool
	_dfsEnumerator(_dfs uint32, enumerator VoidHandler)
	AddChild(child objectivec.IObject)
	AddInstructionHitNumHits(hit uint32, hits uint32)
	BeginTimestamp(timestamp uint64)
	Binaries() foundation.INSArray
	Children() foundation.INSArray
	CliqueRoot() objectivec.IObject
	ContainsInstructionBinaryIndex(instruction uint32, index uint32) bool
	CostForScopeScopeIdentifierCost(scope uint16, identifier uint64, cost *GTMioCostInfo) bool
	Dfs(dfs VoidHandler)
	DurationPercentage() float64
	EndTimestamp(timestamp uint64)
	EndTimestamps() unsafe.Pointer
	EnumerateInstructions(instructions VoidHandler)
	FunctionForIdentifier(identifier uint64) objectivec.IObject
	InstructionForInstructionIndex(index uint32) objectivec.IObject
	IsSameLocation(location objectivec.IObject) bool
	LastInstructionIndex() uint32
	NormalizedInstructionCostScopeIdentifierBinaryCost(cost uint16, identifier uint64, binary objectivec.IObject, cost2 *GTMioCostInfo) bool
	OverlapsWithInstructionInstructionCountBinaryIndex(instruction uint32, count uint32, index uint32) bool
	Parent() IGTMioShaderExecutionHistoryNode
	ParentFunction() IGTMioShaderExecutionHistoryFunctionNode
	Root() IGTMioShaderExecutionHistoryRootNode
	SelfCostForScopeScopeIdentifierCost(scope uint16, identifier uint64, cost *GTMioCostInfo) bool
	StartTimestamps() unsafe.Pointer
	TimestampCount() uint32
	TopCostPercentage() float64
	TotalDuration() uint64
	Type() uint32
	InitWithTypeParent(type_ uint32, parent objectivec.IObject) GTMioShaderExecutionHistoryNode
}

// Init initializes the instance.
func (g GTMioShaderExecutionHistoryNode) Init() GTMioShaderExecutionHistoryNode {
	rv := objc.SendIfResponds[GTMioShaderExecutionHistoryNode](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMioShaderExecutionHistoryNode) Autorelease() GTMioShaderExecutionHistoryNode {
	rv := objc.SendIfResponds[GTMioShaderExecutionHistoryNode](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMioShaderExecutionHistoryNode creates a new GTMioShaderExecutionHistoryNode instance.
func NewGTMioShaderExecutionHistoryNode() GTMioShaderExecutionHistoryNode {
	class := getGTMioShaderExecutionHistoryNodeClass()
	rv := objc.SendIfResponds[GTMioShaderExecutionHistoryNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMioShaderExecutionHistoryNodeWithTypeParent(type_ uint32, parent objectivec.IObject) GTMioShaderExecutionHistoryNode {
	instance := getGTMioShaderExecutionHistoryNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:parent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioShaderExecutionHistoryNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:parent:"), type_, parent)
	return GTMioShaderExecutionHistoryNodeFromID(rv)
}

func (g GTMioShaderExecutionHistoryNode) _costForScopeScopeIdentifierCacheCost(scope uint16, identifier uint64, cost *GTMioCostInfo) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_costForScope:scopeIdentifier:cacheCost:"), scope, identifier, unsafe.Pointer(cost))
	return rv
}

// CostForScopeScopeIdentifierCacheCost is an exported wrapper for the private method _costForScopeScopeIdentifierCacheCost.
func (g GTMioShaderExecutionHistoryNode) CostForScopeScopeIdentifierCacheCost(scope uint16, identifier uint64, cost *GTMioCostInfo) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_costForScope:scopeIdentifier:cacheCost:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_costForScope:scopeIdentifier:cacheCost:"}
		return false, err
	}
	return g._costForScopeScopeIdentifierCacheCost(scope, identifier, cost), nil
}

// CanCostForScopeScopeIdentifierCacheCost reports whether the receiver responds to the private selector _costForScope:scopeIdentifier:cacheCost:.
func (g GTMioShaderExecutionHistoryNode) CanCostForScopeScopeIdentifierCacheCost() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_costForScope:scopeIdentifier:cacheCost:"))
}
func (g GTMioShaderExecutionHistoryNode) _dfsEnumerator(_dfs uint32, enumerator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(enumerator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_dfs:enumerator:"), _dfs, _block1)
}

// DfsEnumerator is an exported wrapper for the private method _dfsEnumerator.
func (g GTMioShaderExecutionHistoryNode) DfsEnumerator(_dfs uint32, enumerator VoidHandler) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dfs:enumerator:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dfs:enumerator:"}
		return err
	}
	g._dfsEnumerator(_dfs, enumerator)
	return nil
}

// CanDfsEnumerator reports whether the receiver responds to the private selector _dfs:enumerator:.
func (g GTMioShaderExecutionHistoryNode) CanDfsEnumerator() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dfs:enumerator:"))
}
func (g GTMioShaderExecutionHistoryNode) AddChild(child objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addChild:"), child)
}
func (g GTMioShaderExecutionHistoryNode) AddInstructionHitNumHits(hit uint32, hits uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addInstructionHit:numHits:"), hit, hits)
}
func (g GTMioShaderExecutionHistoryNode) BeginTimestamp(timestamp uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("beginTimestamp:"), timestamp)
}
func (g GTMioShaderExecutionHistoryNode) CliqueRoot() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("cliqueRoot"))
	return objectivec.Object{ID: rv}
}
func (g GTMioShaderExecutionHistoryNode) ContainsInstructionBinaryIndex(instruction uint32, index uint32) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("containsInstruction:binaryIndex:"), instruction, index)
	return rv
}
func (g GTMioShaderExecutionHistoryNode) CostForScopeScopeIdentifierCost(scope uint16, identifier uint64, cost *GTMioCostInfo) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("costForScope:scopeIdentifier:cost:"), scope, identifier, unsafe.Pointer(cost))
	return rv
}
func (g GTMioShaderExecutionHistoryNode) Dfs(dfs VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(dfs)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dfs:"), _block0)
}
func (g GTMioShaderExecutionHistoryNode) EndTimestamp(timestamp uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("endTimestamp:"), timestamp)
}
func (g GTMioShaderExecutionHistoryNode) EnumerateInstructions(instructions VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(instructions)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateInstructions:"), _block0)
}
func (g GTMioShaderExecutionHistoryNode) FunctionForIdentifier(identifier uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("functionForIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}
func (g GTMioShaderExecutionHistoryNode) InstructionForInstructionIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("instructionForInstructionIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (g GTMioShaderExecutionHistoryNode) IsSameLocation(location objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isSameLocation:"), location)
	return rv
}
func (g GTMioShaderExecutionHistoryNode) LastInstructionIndex() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("lastInstructionIndex"))
	return rv
}
func (g GTMioShaderExecutionHistoryNode) NormalizedInstructionCostScopeIdentifierBinaryCost(cost uint16, identifier uint64, binary objectivec.IObject, cost2 *GTMioCostInfo) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("normalizedInstructionCost:scopeIdentifier:binary:cost:"), cost, identifier, binary, unsafe.Pointer(cost2))
	return rv
}
func (g GTMioShaderExecutionHistoryNode) OverlapsWithInstructionInstructionCountBinaryIndex(instruction uint32, count uint32, index uint32) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("overlapsWithInstruction:instructionCount:binaryIndex:"), instruction, count, index)
	return rv
}
func (g GTMioShaderExecutionHistoryNode) SelfCostForScopeScopeIdentifierCost(scope uint16, identifier uint64, cost *GTMioCostInfo) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("selfCostForScope:scopeIdentifier:cost:"), scope, identifier, unsafe.Pointer(cost))
	return rv
}
func (g GTMioShaderExecutionHistoryNode) InitWithTypeParent(type_ uint32, parent objectivec.IObject) GTMioShaderExecutionHistoryNode {
	rv := objc.SendIfResponds[GTMioShaderExecutionHistoryNode](g.ID, objc.Sel("initWithType:parent:"), type_, parent)
	return rv
}

func (g GTMioShaderExecutionHistoryNode) Binaries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("binaries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMioShaderExecutionHistoryNode) Children() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("children"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMioShaderExecutionHistoryNode) DurationPercentage() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("durationPercentage"))
	return rv
}
func (g GTMioShaderExecutionHistoryNode) EndTimestamps() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("endTimestamps"))
	return rv
}
func (g GTMioShaderExecutionHistoryNode) Parent() IGTMioShaderExecutionHistoryNode {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("parent"))
	return GTMioShaderExecutionHistoryNodeFromID(objc.ID(rv))
}
func (g GTMioShaderExecutionHistoryNode) ParentFunction() IGTMioShaderExecutionHistoryFunctionNode {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("parentFunction"))
	return GTMioShaderExecutionHistoryFunctionNodeFromID(objc.ID(rv))
}
func (g GTMioShaderExecutionHistoryNode) Root() IGTMioShaderExecutionHistoryRootNode {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("root"))
	return GTMioShaderExecutionHistoryRootNodeFromID(objc.ID(rv))
}
func (g GTMioShaderExecutionHistoryNode) StartTimestamps() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("startTimestamps"))
	return rv
}
func (g GTMioShaderExecutionHistoryNode) TimestampCount() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("timestampCount"))
	return rv
}
func (g GTMioShaderExecutionHistoryNode) TopCostPercentage() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("topCostPercentage"))
	return rv
}
func (g GTMioShaderExecutionHistoryNode) TotalDuration() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("totalDuration"))
	return rv
}
func (g GTMioShaderExecutionHistoryNode) Type() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("type"))
	return rv
}

// _dfsEnumeratorSync is a synchronous wrapper around [GTMioShaderExecutionHistoryNode._dfsEnumerator].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioShaderExecutionHistoryNode) _dfsEnumeratorSync(ctx context.Context, _dfs uint32) error {
	done := objcresult.New(func(*struct{}) {})
	g._dfsEnumerator(_dfs, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// DfsSync is a synchronous wrapper around [GTMioShaderExecutionHistoryNode.Dfs].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioShaderExecutionHistoryNode) DfsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.Dfs(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateInstructionsSync is a synchronous wrapper around [GTMioShaderExecutionHistoryNode.EnumerateInstructions].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioShaderExecutionHistoryNode) EnumerateInstructionsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateInstructions(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
