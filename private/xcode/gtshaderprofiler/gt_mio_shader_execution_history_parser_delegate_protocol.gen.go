// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// GTMioShaderExecutionHistoryParserDelegate protocol.
type GTMioShaderExecutionHistoryParserDelegate interface {
	objectivec.IObject

	// CacheKey protocol.
	CacheKey() objectivec.IObject

	// CacheObject protocol.
	CacheObject() objectivec.IObject

	// CliqueExecutionHistoryBeginUsc protocol.
	CliqueExecutionHistoryBeginUsc(begin *GTMioUSCCliqueMetadata, usc objectivec.IObject)

	// CliqueExecutionHistoryEndUsc protocol.
	CliqueExecutionHistoryEndUsc(end *GTMioUSCCliqueMetadata, usc objectivec.IObject)

	// CliqueExecutionHistoryStyle protocol.
	CliqueExecutionHistoryStyle() uint32

	// HandleCachedObject protocol.
	HandleCachedObject(object objectivec.IObject) bool

	// LoopBackInstructionEndLoopCountCurrentLoopCountBinary protocol.
	LoopBackInstructionEndLoopCountCurrentLoopCountBinary(back uint32, end uint32, count uint32, count2 uint32, binary objectivec.IObject)

	// PopFunctionBinaryRangeBinary protocol.
	PopFunctionBinaryRangeBinary(function *GTMioShaderBinaryDebugLocation, range_ *GTMioShaderBinaryDebugBinaryRange, binary objectivec.IObject)

	// PopLoopInstructionEndLoopCountBinary protocol.
	PopLoopInstructionEndLoopCountBinary(loop uint32, end uint32, count uint32, binary objectivec.IObject)

	// ProcessInstructionBinaryRangeBinaryNumHits protocol.
	ProcessInstructionBinaryRangeBinaryNumHits(instruction uint32, range_ *GTMioShaderBinaryDebugBinaryRange, binary objectivec.IObject, hits uint32)

	// PushFunctionBinaryRangeIndexInlinedBinaryCallerLocationCallerBinaryRangeIndexCallerBinary protocol.
	PushFunctionBinaryRangeIndexInlinedBinaryCallerLocationCallerBinaryRangeIndexCallerBinary(function *GTMioShaderBinaryDebugLocation, index uint32, inlined bool, binary objectivec.IObject, location *GTMioShaderBinaryDebugLocation, index2 uint32, binary2 objectivec.IObject)

	// PushLoopInstructionEndLoopCountBinary protocol.
	PushLoopInstructionEndLoopCountBinary(loop uint32, end uint32, count uint32, binary objectivec.IObject)

	// TimestampNextInstructionCount protocol.
	TimestampNextInstructionCount(timestamp uint64, next uint64, count uint32)
}

// GTMioShaderExecutionHistoryParserDelegateObject wraps an existing Objective-C object that conforms to the GTMioShaderExecutionHistoryParserDelegate protocol.
type GTMioShaderExecutionHistoryParserDelegateObject struct {
	objectivec.Object
}

func (o GTMioShaderExecutionHistoryParserDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMioShaderExecutionHistoryParserDelegateObjectFromID constructs a [GTMioShaderExecutionHistoryParserDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMioShaderExecutionHistoryParserDelegateObjectFromID(id objc.ID) GTMioShaderExecutionHistoryParserDelegateObject {
	return GTMioShaderExecutionHistoryParserDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMioShaderExecutionHistoryParserDelegateObject) CacheKey() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("cacheKey"))
	return objectivec.Object{ID: rv}
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) CacheObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("cacheObject"))
	return objectivec.Object{ID: rv}
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) CliqueExecutionHistoryBeginUsc(begin *GTMioUSCCliqueMetadata, usc objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("cliqueExecutionHistoryBegin:usc:"), unsafe.Pointer(begin), usc)
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) CliqueExecutionHistoryEndUsc(end *GTMioUSCCliqueMetadata, usc objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("cliqueExecutionHistoryEnd:usc:"), unsafe.Pointer(end), usc)
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) CliqueExecutionHistoryStyle() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("cliqueExecutionHistoryStyle"))
	return rv
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) HandleCachedObject(object objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("handleCachedObject:"), object)
	return rv
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) LoopBackInstructionEndLoopCountCurrentLoopCountBinary(back uint32, end uint32, count uint32, count2 uint32, binary objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("loopBack:instructionEnd:loopCount:currentLoopCount:binary:"), back, end, count, count2, binary)
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) PopFunctionBinaryRangeBinary(function *GTMioShaderBinaryDebugLocation, range_ *GTMioShaderBinaryDebugBinaryRange, binary objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("popFunction:binaryRange:binary:"), unsafe.Pointer(function), unsafe.Pointer(range_), binary)
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) PopLoopInstructionEndLoopCountBinary(loop uint32, end uint32, count uint32, binary objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("popLoop:instructionEnd:loopCount:binary:"), loop, end, count, binary)
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) ProcessInstructionBinaryRangeBinaryNumHits(instruction uint32, range_ *GTMioShaderBinaryDebugBinaryRange, binary objectivec.IObject, hits uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("processInstruction:binaryRange:binary:numHits:"), instruction, unsafe.Pointer(range_), binary, hits)
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) PushFunctionBinaryRangeIndexInlinedBinaryCallerLocationCallerBinaryRangeIndexCallerBinary(function *GTMioShaderBinaryDebugLocation, index uint32, inlined bool, binary objectivec.IObject, location *GTMioShaderBinaryDebugLocation, index2 uint32, binary2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pushFunction:binaryRangeIndex:inlined:binary:callerLocation:callerBinaryRangeIndex:callerBinary:"), unsafe.Pointer(function), index, inlined, binary, unsafe.Pointer(location), index2, binary2)
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) PushLoopInstructionEndLoopCountBinary(loop uint32, end uint32, count uint32, binary objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pushLoop:instructionEnd:loopCount:binary:"), loop, end, count, binary)
}
func (o GTMioShaderExecutionHistoryParserDelegateObject) TimestampNextInstructionCount(timestamp uint64, next uint64, count uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timestamp:next:instructionCount:"), timestamp, next, count)
}

// GTMioShaderExecutionHistoryParserDelegateConfig holds optional typed callbacks for [GTMioShaderExecutionHistoryParserDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type GTMioShaderExecutionHistoryParserDelegateConfig struct {

	// Other Methods
	CliqueExecutionHistoryBeginUsc                                                            func(begin *GTMioUSCCliqueMetadata, usc objectivec.IObject)
	CliqueExecutionHistoryEndUsc                                                              func(end *GTMioUSCCliqueMetadata, usc objectivec.IObject)
	CliqueExecutionHistoryStyle                                                               func() uint32
	HandleCachedObject                                                                        func(object objectivec.IObject) bool
	LoopBackInstructionEndLoopCountCurrentLoopCountBinary                                     func(back uint32, end uint32, count uint32, count2 uint32, binary objectivec.IObject)
	PopFunctionBinaryRangeBinary                                                              func(function *GTMioShaderBinaryDebugLocation, range_ *GTMioShaderBinaryDebugBinaryRange, binary objectivec.IObject)
	PopLoopInstructionEndLoopCountBinary                                                      func(loop uint32, end uint32, count uint32, binary objectivec.IObject)
	ProcessInstructionBinaryRangeBinaryNumHits                                                func(instruction uint32, range_ *GTMioShaderBinaryDebugBinaryRange, binary objectivec.IObject, hits uint32)
	PushFunctionBinaryRangeIndexInlinedBinaryCallerLocationCallerBinaryRangeIndexCallerBinary func(function *GTMioShaderBinaryDebugLocation, index uint32, inlined bool, binary objectivec.IObject, location *GTMioShaderBinaryDebugLocation, index2 uint32, binary2 objectivec.IObject)
	PushLoopInstructionEndLoopCountBinary                                                     func(loop uint32, end uint32, count uint32, binary objectivec.IObject)
	TimestampNextInstructionCount                                                             func(timestamp uint64, next uint64, count uint32)
}

// NewGTMioShaderExecutionHistoryParserDelegate creates an Objective-C object implementing the [GTMioShaderExecutionHistoryParserDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [GTMioShaderExecutionHistoryParserDelegateObject] satisfies the [GTMioShaderExecutionHistoryParserDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewGTMioShaderExecutionHistoryParserDelegate(config GTMioShaderExecutionHistoryParserDelegateConfig) GTMioShaderExecutionHistoryParserDelegateObject {
	instance, err := delegateClassGTMioShaderExecutionHistoryParserDelegate.New(&config, []bool{
		config.CliqueExecutionHistoryBeginUsc != nil,
		config.CliqueExecutionHistoryEndUsc != nil,
		config.CliqueExecutionHistoryStyle != nil,
		config.HandleCachedObject != nil,
		config.LoopBackInstructionEndLoopCountCurrentLoopCountBinary != nil,
		config.PopFunctionBinaryRangeBinary != nil,
		config.PopLoopInstructionEndLoopCountBinary != nil,
		config.ProcessInstructionBinaryRangeBinaryNumHits != nil,
		config.PushFunctionBinaryRangeIndexInlinedBinaryCallerLocationCallerBinaryRangeIndexCallerBinary != nil,
		config.PushLoopInstructionEndLoopCountBinary != nil,
		config.TimestampNextInstructionCount != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewGTMioShaderExecutionHistoryParserDelegate: %v", err))
	}
	return GTMioShaderExecutionHistoryParserDelegateObjectFromID(instance)
}

// delegateClassGTMioShaderExecutionHistoryParserDelegate holds the Objective-C classes behind
// [NewGTMioShaderExecutionHistoryParserDelegate]. Its methods are shared by every object and find the
// object's [GTMioShaderExecutionHistoryParserDelegateConfig] with [objc.DelegateConfig].
var delegateClassGTMioShaderExecutionHistoryParserDelegate = objc.NewDelegateClass("GTMioShaderExecutionHistoryParserDelegate",
	objc.DelegateMethod{
		Selector: "cliqueExecutionHistoryBegin:usc:",
		Fn: func(self objc.ID, _cmd objc.SEL, begin *GTMioUSCCliqueMetadata, uscID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CliqueExecutionHistoryBeginUsc == nil {
				return
			}
			fn := _delegateConfig.CliqueExecutionHistoryBeginUsc
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "cliqueExecutionHistoryBegin:usc:")
				}
			}()
			usc := objectivec.ObjectFromID(uscID)
			fn(begin, usc)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cliqueExecutionHistoryEnd:usc:",
		Fn: func(self objc.ID, _cmd objc.SEL, end *GTMioUSCCliqueMetadata, uscID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CliqueExecutionHistoryEndUsc == nil {
				return
			}
			fn := _delegateConfig.CliqueExecutionHistoryEndUsc
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "cliqueExecutionHistoryEnd:usc:")
				}
			}()
			usc := objectivec.ObjectFromID(uscID)
			fn(end, usc)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "cliqueExecutionHistoryStyle",
		Fn: func(self objc.ID, _cmd objc.SEL) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CliqueExecutionHistoryStyle == nil {
				return
			}
			fn := _delegateConfig.CliqueExecutionHistoryStyle
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "cliqueExecutionHistoryStyle")
				}
			}()
			_delegateResult = fn()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "handleCachedObject:",
		Fn: func(self objc.ID, _cmd objc.SEL, objectID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.HandleCachedObject == nil {
				return
			}
			fn := _delegateConfig.HandleCachedObject
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "handleCachedObject:")
				}
			}()
			object := objectivec.ObjectFromID(objectID)
			_delegateResult = fn(object)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "loopBack:instructionEnd:loopCount:currentLoopCount:binary:",
		Fn: func(self objc.ID, _cmd objc.SEL, back uint32, end uint32, count uint32, count2 uint32, binaryID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.LoopBackInstructionEndLoopCountCurrentLoopCountBinary == nil {
				return
			}
			fn := _delegateConfig.LoopBackInstructionEndLoopCountCurrentLoopCountBinary
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "loopBack:instructionEnd:loopCount:currentLoopCount:binary:")
				}
			}()
			binary := objectivec.ObjectFromID(binaryID)
			fn(back, end, count, count2, binary)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "popFunction:binaryRange:binary:",
		Fn: func(self objc.ID, _cmd objc.SEL, function *GTMioShaderBinaryDebugLocation, range_ *GTMioShaderBinaryDebugBinaryRange, binaryID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PopFunctionBinaryRangeBinary == nil {
				return
			}
			fn := _delegateConfig.PopFunctionBinaryRangeBinary
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "popFunction:binaryRange:binary:")
				}
			}()
			binary := objectivec.ObjectFromID(binaryID)
			fn(function, range_, binary)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "popLoop:instructionEnd:loopCount:binary:",
		Fn: func(self objc.ID, _cmd objc.SEL, loop uint32, end uint32, count uint32, binaryID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PopLoopInstructionEndLoopCountBinary == nil {
				return
			}
			fn := _delegateConfig.PopLoopInstructionEndLoopCountBinary
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "popLoop:instructionEnd:loopCount:binary:")
				}
			}()
			binary := objectivec.ObjectFromID(binaryID)
			fn(loop, end, count, binary)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "processInstruction:binaryRange:binary:numHits:",
		Fn: func(self objc.ID, _cmd objc.SEL, instruction uint32, range_ *GTMioShaderBinaryDebugBinaryRange, binaryID objc.ID, hits uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ProcessInstructionBinaryRangeBinaryNumHits == nil {
				return
			}
			fn := _delegateConfig.ProcessInstructionBinaryRangeBinaryNumHits
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "processInstruction:binaryRange:binary:numHits:")
				}
			}()
			binary := objectivec.ObjectFromID(binaryID)
			fn(instruction, range_, binary, hits)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "pushFunction:binaryRangeIndex:inlined:binary:callerLocation:callerBinaryRangeIndex:callerBinary:",
		Fn: func(self objc.ID, _cmd objc.SEL, function *GTMioShaderBinaryDebugLocation, index uint32, inlined bool, binaryID objc.ID, location *GTMioShaderBinaryDebugLocation, index2 uint32, binary2ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PushFunctionBinaryRangeIndexInlinedBinaryCallerLocationCallerBinaryRangeIndexCallerBinary == nil {
				return
			}
			fn := _delegateConfig.PushFunctionBinaryRangeIndexInlinedBinaryCallerLocationCallerBinaryRangeIndexCallerBinary
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "pushFunction:binaryRangeIndex:inlined:binary:callerLocation:callerBinaryRangeIndex:callerBinary:")
				}
			}()
			binary := objectivec.ObjectFromID(binaryID)
			binary2 := objectivec.ObjectFromID(binary2ID)
			fn(function, index, inlined, binary, location, index2, binary2)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "pushLoop:instructionEnd:loopCount:binary:",
		Fn: func(self objc.ID, _cmd objc.SEL, loop uint32, end uint32, count uint32, binaryID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PushLoopInstructionEndLoopCountBinary == nil {
				return
			}
			fn := _delegateConfig.PushLoopInstructionEndLoopCountBinary
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "pushLoop:instructionEnd:loopCount:binary:")
				}
			}()
			binary := objectivec.ObjectFromID(binaryID)
			fn(loop, end, count, binary)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "timestamp:next:instructionCount:",
		Fn: func(self objc.ID, _cmd objc.SEL, timestamp uint64, next uint64, count uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.TimestampNextInstructionCount == nil {
				return
			}
			fn := _delegateConfig.TimestampNextInstructionCount
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryParserDelegate", "timestamp:next:instructionCount:")
				}
			}()
			fn(timestamp, next, count)
			_delegateDone = true
		},
	},
)
