// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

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
