// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// GTMioShaderExecutionHistoryDelegate protocol.
type GTMioShaderExecutionHistoryDelegate interface {
	objectivec.IObject

	// UniqueIdentifierForFileDebugFunctionNameLineColumn protocol.
	UniqueIdentifierForFileDebugFunctionNameLineColumn(file objectivec.IObject, name objectivec.IObject, line uint32, column uint32) uint64
}

// GTMioShaderExecutionHistoryDelegateObject wraps an existing Objective-C object that conforms to the GTMioShaderExecutionHistoryDelegate protocol.
type GTMioShaderExecutionHistoryDelegateObject struct {
	objectivec.Object
}

func (o GTMioShaderExecutionHistoryDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMioShaderExecutionHistoryDelegateObjectFromID constructs a [GTMioShaderExecutionHistoryDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMioShaderExecutionHistoryDelegateObjectFromID(id objc.ID) GTMioShaderExecutionHistoryDelegateObject {
	return GTMioShaderExecutionHistoryDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMioShaderExecutionHistoryDelegateObject) UniqueIdentifierForFileDebugFunctionNameLineColumn(file objectivec.IObject, name objectivec.IObject, line uint32, column uint32) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("uniqueIdentifierForFile:debugFunctionName:line:column:"), file, name, line, column)
	return rv
}

// GTMioShaderExecutionHistoryDelegateConfig holds optional typed callbacks for [GTMioShaderExecutionHistoryDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type GTMioShaderExecutionHistoryDelegateConfig struct {

	// Other Methods
	UniqueIdentifierForFileDebugFunctionNameLineColumn func(file objectivec.IObject, name objectivec.IObject, line uint32, column uint32) uint64
}

// NewGTMioShaderExecutionHistoryDelegate creates an Objective-C object implementing the [GTMioShaderExecutionHistoryDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [GTMioShaderExecutionHistoryDelegateObject] satisfies the [GTMioShaderExecutionHistoryDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewGTMioShaderExecutionHistoryDelegate(config GTMioShaderExecutionHistoryDelegateConfig) GTMioShaderExecutionHistoryDelegateObject {
	instance, err := delegateClassGTMioShaderExecutionHistoryDelegate.New(&config, []bool{
		config.UniqueIdentifierForFileDebugFunctionNameLineColumn != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewGTMioShaderExecutionHistoryDelegate: %v", err))
	}
	return GTMioShaderExecutionHistoryDelegateObjectFromID(instance)
}

// delegateClassGTMioShaderExecutionHistoryDelegate holds the Objective-C classes behind
// [NewGTMioShaderExecutionHistoryDelegate]. Its methods are shared by every object and find the
// object's [GTMioShaderExecutionHistoryDelegateConfig] with [objc.DelegateConfig].
var delegateClassGTMioShaderExecutionHistoryDelegate = objc.NewDelegateClass("GTMioShaderExecutionHistoryDelegate",
	objc.DelegateMethod{
		Selector: "uniqueIdentifierForFile:debugFunctionName:line:column:",
		Fn: func(self objc.ID, _cmd objc.SEL, fileID objc.ID, nameID objc.ID, line uint32, column uint32) (_delegateResult uint64) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTMioShaderExecutionHistoryDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UniqueIdentifierForFileDebugFunctionNameLineColumn == nil {
				return
			}
			fn := _delegateConfig.UniqueIdentifierForFileDebugFunctionNameLineColumn
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTMioShaderExecutionHistoryDelegate", "uniqueIdentifierForFile:debugFunctionName:line:column:")
				}
			}()
			file := objectivec.ObjectFromID(fileID)
			name := objectivec.ObjectFromID(nameID)
			_delegateResult = fn(file, name, line, column)
			_delegateDone = true
			return _delegateResult
		},
	},
)
