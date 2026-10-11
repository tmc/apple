// Code generated from Apple documentation for gpurawcounter. DO NOT EDIT.

package gpurawcounter

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GPURawCounterSource protocol.
type GPURawCounterSourceProtocol interface {
	objectivec.IObject

	// SetEnabled protocol.
	SetEnabled(enabled bool) bool

	// AvailableCounters protocol.
	AvailableCounters() objectivec.IObject

	// IsEnabled protocol.
	IsEnabled() bool

	// SetEnabledError protocol.
	SetEnabledError(enabled bool) (bool, error)

	// PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast protocol.
	PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(index uint32, source string, size uint64, read *uint64, write uint64, output string, size2 uint64, read2 uint64, write2 *uint64, last bool) bool

	// PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError protocol.
	PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(source string, size uint64, read *uint64, write uint64, output string, size2 uint64, read2 uint64, write2 *uint64, last bool) (bool, error)

	// AvailableTriggers protocol.
	AvailableTriggers() objectivec.IObject

	// DrainRingBufferAtIndexDataSize protocol.
	DrainRingBufferAtIndexDataSize(index uint32, size uint32) uint32

	// DrainRingBufferAtIndexDataSizeError protocol.
	DrainRingBufferAtIndexDataSizeError(index uint32, size uint32) (uint32, error)

	// FlushRingBuffers protocol.
	FlushRingBuffers()

	// PollCountersAtBufferIndexWithBlock protocol.
	PollCountersAtBufferIndexWithBlock(index uint32, block unsafe.Pointer) bool

	// PollCountersAtBufferIndexWithBlockError protocol.
	PollCountersAtBufferIndexWithBlockError(index uint32, block unsafe.Pointer) (bool, error)

	// PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError protocol.
	PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(index uint32, source string, size uint64, read *uint64, write uint64, output string, size2 uint64, read2 uint64, write2 *uint64, last bool) (bool, error)

	// PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast protocol.
	PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(source string, size uint64, read *uint64, write uint64, output string, size2 uint64, read2 uint64, write2 *uint64, last bool) bool

	// PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLast protocol.
	PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLast(source string, size uint64, read *uint64, output string, size2 uint64, written *uint64, last bool) bool

	// PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLastError protocol.
	PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLastError(source string, size uint64, read *uint64, output string, size2 uint64, written *uint64, last bool) (bool, error)

	// RequestCountersFirstErrorIndex protocol.
	RequestCountersFirstErrorIndex(counters objectivec.IObject, index *uint64) bool

	// RequestCountersFirstErrorIndexError protocol.
	RequestCountersFirstErrorIndexError(counters objectivec.IObject, index *uint64) (bool, error)

	// RequestTriggersFirstErrorIndex protocol.
	RequestTriggersFirstErrorIndex(triggers objectivec.IObject, index *uint64) bool

	// RequestTriggersFirstErrorIndexError protocol.
	RequestTriggersFirstErrorIndexError(triggers objectivec.IObject, index *uint64) (bool, error)

	// ResetRawDataPostProcessor protocol.
	ResetRawDataPostProcessor()

	// RingBufferInfoAtIndexBaseSizeDataOffsetDataSize protocol.
	RingBufferInfoAtIndexBaseSizeDataOffsetDataSize(index uint32, base *int8, size *uint32, offset *uint32, size2 *uint32) bool

	// RingBufferInfoAtIndexBaseSizeDataOffsetDataSizeError protocol.
	RingBufferInfoAtIndexBaseSizeDataOffsetDataSizeError(index uint32, base *int8, size *uint32, offset *uint32, size2 *uint32) (bool, error)

	// RingBufferNum protocol.
	RingBufferNum() uint32

	// SelectedCounters protocol.
	SelectedCounters() objectivec.IObject

	// SelectedTriggers protocol.
	SelectedTriggers() objectivec.IObject
}

// GPURawCounterSourceProtocolObject wraps an existing Objective-C object that conforms to the GPURawCounterSourceProtocol protocol.
type GPURawCounterSourceProtocolObject struct {
	objectivec.Object
}

func (o GPURawCounterSourceProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// GPURawCounterSourceProtocolObjectFromID constructs a [GPURawCounterSourceProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GPURawCounterSourceProtocolObjectFromID(id objc.ID) GPURawCounterSourceProtocolObject {
	return GPURawCounterSourceProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GPURawCounterSourceProtocolObject) SetEnabled(enabled bool) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("setEnabled:"), enabled)
	return rv
}
func (o GPURawCounterSourceProtocolObject) AvailableCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("availableCounters"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceProtocolObject) IsEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isEnabled"))
	return rv
}
func (o GPURawCounterSourceProtocolObject) SetEnabledError(enabled bool) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setEnabled:error:"), enabled)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(index uint32, source string, size uint64, read *uint64, write uint64, output string, size2 uint64, read2 uint64, write2 *uint64, last bool) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("postProcessRawDataWithRingBufferIndex:source:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:"), index, unsafe.Pointer(unsafe.StringData(source+"\x00")), size, unsafe.Pointer(read), write, unsafe.Pointer(unsafe.StringData(output+"\x00")), size2, read2, unsafe.Pointer(write2), last)
	return rv
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(source string, size uint64, read *uint64, write uint64, output string, size2 uint64, read2 uint64, write2 *uint64, last bool) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("postProcessRawDataWithRingBufferSource:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:error:"), unsafe.Pointer(unsafe.StringData(source+"\x00")), size, unsafe.Pointer(read), write, unsafe.Pointer(unsafe.StringData(output+"\x00")), size2, read2, unsafe.Pointer(write2), last)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) AvailableTriggers() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("availableTriggers"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceProtocolObject) DrainRingBufferAtIndexDataSize(index uint32, size uint32) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("drainRingBufferAtIndex:dataSize:"), index, size)
	return rv
}
func (o GPURawCounterSourceProtocolObject) DrainRingBufferAtIndexDataSizeError(index uint32, size uint32) (uint32, error) {
	rv, err := objc.SendWithError[uint32](o.ID, objc.Sel("drainRingBufferAtIndex:dataSize:error:"), index, size)
	if err != nil {
		return 0, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) FlushRingBuffers() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("flushRingBuffers"))
}
func (o GPURawCounterSourceProtocolObject) PollCountersAtBufferIndexWithBlock(index uint32, block unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("pollCountersAtBufferIndex:withBlock:"), index, block)
	return rv
}
func (o GPURawCounterSourceProtocolObject) PollCountersAtBufferIndexWithBlockError(index uint32, block unsafe.Pointer) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("pollCountersAtBufferIndex:withBlock:error:"), index, block)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(index uint32, source string, size uint64, read *uint64, write uint64, output string, size2 uint64, read2 uint64, write2 *uint64, last bool) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("postProcessRawDataWithRingBufferIndex:source:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:error:"), index, unsafe.Pointer(unsafe.StringData(source+"\x00")), size, unsafe.Pointer(read), write, unsafe.Pointer(unsafe.StringData(output+"\x00")), size2, read2, unsafe.Pointer(write2), last)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(source string, size uint64, read *uint64, write uint64, output string, size2 uint64, read2 uint64, write2 *uint64, last bool) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("postProcessRawDataWithRingBufferSource:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:"), unsafe.Pointer(unsafe.StringData(source+"\x00")), size, unsafe.Pointer(read), write, unsafe.Pointer(unsafe.StringData(output+"\x00")), size2, read2, unsafe.Pointer(write2), last)
	return rv
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLast(source string, size uint64, read *uint64, output string, size2 uint64, written *uint64, last bool) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("postProcessRawDataWithSource:sourceSize:sourceRead:output:outputSize:outputWritten:isLast:"), unsafe.Pointer(unsafe.StringData(source+"\x00")), size, unsafe.Pointer(read), unsafe.Pointer(unsafe.StringData(output+"\x00")), size2, unsafe.Pointer(written), last)
	return rv
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLastError(source string, size uint64, read *uint64, output string, size2 uint64, written *uint64, last bool) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("postProcessRawDataWithSource:sourceSize:sourceRead:output:outputSize:outputWritten:isLast:error:"), unsafe.Pointer(unsafe.StringData(source+"\x00")), size, unsafe.Pointer(read), unsafe.Pointer(unsafe.StringData(output+"\x00")), size2, unsafe.Pointer(written), last)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) RequestCountersFirstErrorIndex(counters objectivec.IObject, index *uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requestCounters:firstErrorIndex:"), counters, unsafe.Pointer(index))
	return rv
}
func (o GPURawCounterSourceProtocolObject) RequestCountersFirstErrorIndexError(counters objectivec.IObject, index *uint64) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("requestCounters:firstErrorIndex:error:"), counters, unsafe.Pointer(index))
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) RequestTriggersFirstErrorIndex(triggers objectivec.IObject, index *uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requestTriggers:firstErrorIndex:"), triggers, unsafe.Pointer(index))
	return rv
}
func (o GPURawCounterSourceProtocolObject) RequestTriggersFirstErrorIndexError(triggers objectivec.IObject, index *uint64) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("requestTriggers:firstErrorIndex:error:"), triggers, unsafe.Pointer(index))
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) ResetRawDataPostProcessor() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resetRawDataPostProcessor"))
}
func (o GPURawCounterSourceProtocolObject) RingBufferInfoAtIndexBaseSizeDataOffsetDataSize(index uint32, base *int8, size *uint32, offset *uint32, size2 *uint32) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("ringBufferInfoAtIndex:base:size:dataOffset:dataSize:"), index, base, unsafe.Pointer(size), unsafe.Pointer(offset), unsafe.Pointer(size2))
	return rv
}
func (o GPURawCounterSourceProtocolObject) RingBufferInfoAtIndexBaseSizeDataOffsetDataSizeError(index uint32, base *int8, size *uint32, offset *uint32, size2 *uint32) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("ringBufferInfoAtIndex:base:size:dataOffset:dataSize:error:"), index, base, unsafe.Pointer(size), unsafe.Pointer(offset), unsafe.Pointer(size2))
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) RingBufferNum() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("ringBufferNum"))
	return rv
}
func (o GPURawCounterSourceProtocolObject) SelectedCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("selectedCounters"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceProtocolObject) SelectedTriggers() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("selectedTriggers"))
	return objectivec.Object{ID: rv}
}
