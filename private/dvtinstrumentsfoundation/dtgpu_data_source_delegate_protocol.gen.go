// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// DTGPUDataSourceDelegate protocol.
type DTGPUDataSourceDelegate interface {
	objectivec.IObject

	// ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex protocol.
	ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex(data *uint64, count uint64, length uint64, source objectivec.IObject, type_ uint64, index uint32, index2 uint32)
}

// DTGPUDataSourceDelegateObject wraps an existing Objective-C object that conforms to the DTGPUDataSourceDelegate protocol.
type DTGPUDataSourceDelegateObject struct {
	objectivec.Object
}

func (o DTGPUDataSourceDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTGPUDataSourceDelegateObjectFromID constructs a [DTGPUDataSourceDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTGPUDataSourceDelegateObjectFromID(id objc.ID) DTGPUDataSourceDelegateObject {
	return DTGPUDataSourceDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTGPUDataSourceDelegateObject) ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex(data *uint64, count uint64, length uint64, source objectivec.IObject, type_ uint64, index uint32, index2 uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("readyToSendData:sampleCount:length:dataSource:sampleType:ringBufferIndex:sourceIndex:"), unsafe.Pointer(data), count, length, source, type_, index, index2)
}

// DTGPUDataSourceDelegateConfig holds optional typed callbacks for [DTGPUDataSourceDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type DTGPUDataSourceDelegateConfig struct {

	// Other Methods
	ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex func(data *uint64, count uint64, length uint64, source objectivec.IObject, type_ uint64, index uint32, index2 uint32)
}

// NewDTGPUDataSourceDelegate creates an Objective-C object implementing the [DTGPUDataSourceDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [DTGPUDataSourceDelegateObject] satisfies the [DTGPUDataSourceDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewDTGPUDataSourceDelegate(config DTGPUDataSourceDelegateConfig) DTGPUDataSourceDelegateObject {
	instance, err := delegateClassDTGPUDataSourceDelegate.New(&config, []bool{
		config.ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewDTGPUDataSourceDelegate: %v", err))
	}
	return DTGPUDataSourceDelegateObjectFromID(instance)
}

// delegateClassDTGPUDataSourceDelegate holds the Objective-C classes behind
// [NewDTGPUDataSourceDelegate]. Its methods are shared by every object and find the
// object's [DTGPUDataSourceDelegateConfig] with [objc.DelegateConfig].
var delegateClassDTGPUDataSourceDelegate = objc.NewDelegateClass("DTGPUDataSourceDelegate",
	objc.DelegateMethod{
		Selector: "readyToSendData:sampleCount:length:dataSource:sampleType:ringBufferIndex:sourceIndex:",
		Fn: func(self objc.ID, _cmd objc.SEL, data *uint64, count uint64, length uint64, sourceID objc.ID, type_ uint64, index uint32, index2 uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTGPUDataSourceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex == nil {
				return
			}
			fn := _delegateConfig.ReadyToSendDataSampleCountLengthDataSourceSampleTypeRingBufferIndexSourceIndex
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTGPUDataSourceDelegate", "readyToSendData:sampleCount:length:dataSource:sampleType:ringBufferIndex:sourceIndex:")
				}
			}()
			source := objectivec.ObjectFromID(sourceID)
			fn(data, count, length, source, type_, index, index2)
			_delegateDone = true
		},
	},
)
