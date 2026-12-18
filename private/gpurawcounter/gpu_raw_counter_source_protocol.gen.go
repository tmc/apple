// Code generated from Apple documentation for gpurawcounter. DO NOT EDIT.

package gpurawcounter

import (
	"errors"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GPURawCounterSource protocol.
type GPURawCounterSourceProtocol interface {
	objectivec.IObject

	// AvailableCounters protocol.
	AvailableCounters() objectivec.IObject

	// AvailableTriggers protocol.
	AvailableTriggers() objectivec.IObject

	// DrainRingBufferAtIndexDataSize protocol.
	DrainRingBufferAtIndexDataSize(index uint32, size uint32) uint32

	// DrainRingBufferAtIndexDataSizeError protocol.
	DrainRingBufferAtIndexDataSizeError(index uint32, size uint32) (uint32, error)

	// Features protocol.
	Features() objectivec.IObject

	// FlushRingBuffers protocol.
	FlushRingBuffers()

	// IsEnabled protocol.
	IsEnabled() bool

	// Name protocol.
	Name() objectivec.IObject

	// Options protocol.
	Options() objectivec.IObject

	// PollCountersAtBufferIndexWithBlock protocol.
	PollCountersAtBufferIndexWithBlock(index uint32, block Uint64Uint64Uint64Handler) bool

	// PollCountersAtBufferIndexWithBlockError protocol.
	PollCountersAtBufferIndexWithBlockError(index uint32, block func(*uint64, uint64, uint64)) (bool, error)

	// PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast protocol.
	PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(index uint32, source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, bool)

	// PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError protocol.
	PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(index uint32, source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, error)

	// PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast protocol.
	PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, bool)

	// PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError protocol.
	PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, error)

	// PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLast protocol.
	PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLast(source string, size uint64, output string, size2 uint64, last bool) (uint64, uint64, bool)

	// PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLastError protocol.
	PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLastError(source string, size uint64, output string, size2 uint64, last bool) (uint64, uint64, error)

	// RequestCountersFirstErrorIndex protocol.
	RequestCountersFirstErrorIndex(counters objectivec.IObject) (uint64, bool)

	// RequestCountersFirstErrorIndexError protocol.
	RequestCountersFirstErrorIndexError(counters objectivec.IObject) (uint64, error)

	// RequestTriggersFirstErrorIndex protocol.
	RequestTriggersFirstErrorIndex(triggers objectivec.IObject) (uint64, bool)

	// RequestTriggersFirstErrorIndexError protocol.
	RequestTriggersFirstErrorIndexError(triggers objectivec.IObject) (uint64, error)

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

	// SetEnabled protocol.
	SetEnabled(enabled bool) bool

	// SetEnabledError protocol.
	SetEnabledError(enabled bool) (bool, error)

	// SetOptions protocol.
	SetOptions(options objectivec.IObject)

	// SourceGroup protocol.
	SourceGroup() objectivec.IObject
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

func (o GPURawCounterSourceProtocolObject) AvailableCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("availableCounters"))
	return objectivec.Object{ID: rv}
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
	if !objc.RespondsToSelector(o.ID, objc.Sel("drainRingBufferAtIndex:dataSize:error:")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "drainRingBufferAtIndex:dataSize:error:"}
	}
	rv, err := objc.SendWithError[uint32](o.ID, objc.Sel("drainRingBufferAtIndex:dataSize:error:"), index, size)
	if err != nil {
		return 0, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) Features() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("features"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceProtocolObject) FlushRingBuffers() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("flushRingBuffers"))
}
func (o GPURawCounterSourceProtocolObject) IsEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isEnabled"))
	return rv
}
func (o GPURawCounterSourceProtocolObject) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceProtocolObject) Options() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("options"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceProtocolObject) PollCountersAtBufferIndexWithBlock(index uint32, block Uint64Uint64Uint64Handler) bool {
	_block1, _cleanup1 := NewUint64Uint64Uint64Block(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("pollCountersAtBufferIndex:withBlock:"), index, objc.ID(_block1))
	return rv
}
func (o GPURawCounterSourceProtocolObject) PollCountersAtBufferIndexWithBlockError(index uint32, block func(*uint64, uint64, uint64)) (bool, error) {
	_block1, _cleanup1 := NewUint64Uint64Uint64Block(block)
	defer _cleanup1()
	if !objc.RespondsToSelector(o.ID, objc.Sel("pollCountersAtBufferIndex:withBlock:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "pollCountersAtBufferIndex:withBlock:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("pollCountersAtBufferIndex:withBlock:error:"), index, _block1)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(index uint32, source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, bool) {
	var read uint64
	var write2 uint64
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("postProcessRawDataWithRingBufferIndex:source:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:"), index, source, size, unsafe.Pointer(&read), write, output, size2, read2, unsafe.Pointer(&write2), last)
	return read, write2, rv
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(index uint32, source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, error) {
	var read uint64
	var write2 uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("postProcessRawDataWithRingBufferIndex:source:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:error:"), index, source, size, unsafe.Pointer(&read), write, output, size2, read2, unsafe.Pointer(&write2), last, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, 0, errors.New("postProcessRawDataWithRingBufferIndex:source:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:error: returned NO with nil NSError")
	}
	return read, write2, nil
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, bool) {
	var read uint64
	var write2 uint64
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("postProcessRawDataWithRingBufferSource:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:"), source, size, unsafe.Pointer(&read), write, output, size2, read2, unsafe.Pointer(&write2), last)
	return read, write2, rv
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, error) {
	var read uint64
	var write2 uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("postProcessRawDataWithRingBufferSource:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:error:"), source, size, unsafe.Pointer(&read), write, output, size2, read2, unsafe.Pointer(&write2), last, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, 0, errors.New("postProcessRawDataWithRingBufferSource:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:error: returned NO with nil NSError")
	}
	return read, write2, nil
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLast(source string, size uint64, output string, size2 uint64, last bool) (uint64, uint64, bool) {
	var read uint64
	var written uint64
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("postProcessRawDataWithSource:sourceSize:sourceRead:output:outputSize:outputWritten:isLast:"), source, size, unsafe.Pointer(&read), output, size2, unsafe.Pointer(&written), last)
	return read, written, rv
}
func (o GPURawCounterSourceProtocolObject) PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLastError(source string, size uint64, output string, size2 uint64, last bool) (uint64, uint64, error) {
	var read uint64
	var written uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("postProcessRawDataWithSource:sourceSize:sourceRead:output:outputSize:outputWritten:isLast:error:"), source, size, unsafe.Pointer(&read), output, size2, unsafe.Pointer(&written), last, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, 0, errors.New("postProcessRawDataWithSource:sourceSize:sourceRead:output:outputSize:outputWritten:isLast:error: returned NO with nil NSError")
	}
	return read, written, nil
}
func (o GPURawCounterSourceProtocolObject) RequestCountersFirstErrorIndex(counters objectivec.IObject) (uint64, bool) {
	var index uint64
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requestCounters:firstErrorIndex:"), counters, unsafe.Pointer(&index))
	return index, rv
}
func (o GPURawCounterSourceProtocolObject) RequestCountersFirstErrorIndexError(counters objectivec.IObject) (uint64, error) {
	var index uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requestCounters:firstErrorIndex:error:"), counters, unsafe.Pointer(&index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("requestCounters:firstErrorIndex:error: returned NO with nil NSError")
	}
	return index, nil
}
func (o GPURawCounterSourceProtocolObject) RequestTriggersFirstErrorIndex(triggers objectivec.IObject) (uint64, bool) {
	var index uint64
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requestTriggers:firstErrorIndex:"), triggers, unsafe.Pointer(&index))
	return index, rv
}
func (o GPURawCounterSourceProtocolObject) RequestTriggersFirstErrorIndexError(triggers objectivec.IObject) (uint64, error) {
	var index uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requestTriggers:firstErrorIndex:error:"), triggers, unsafe.Pointer(&index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("requestTriggers:firstErrorIndex:error: returned NO with nil NSError")
	}
	return index, nil
}
func (o GPURawCounterSourceProtocolObject) ResetRawDataPostProcessor() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resetRawDataPostProcessor"))
}
func (o GPURawCounterSourceProtocolObject) RingBufferInfoAtIndexBaseSizeDataOffsetDataSize(index uint32, base *int8, size *uint32, offset *uint32, size2 *uint32) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("ringBufferInfoAtIndex:base:size:dataOffset:dataSize:"), index, base, unsafe.Pointer(size), unsafe.Pointer(offset), unsafe.Pointer(size2))
	return rv
}
func (o GPURawCounterSourceProtocolObject) RingBufferInfoAtIndexBaseSizeDataOffsetDataSizeError(index uint32, base *int8, size *uint32, offset *uint32, size2 *uint32) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("ringBufferInfoAtIndex:base:size:dataOffset:dataSize:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "ringBufferInfoAtIndex:base:size:dataOffset:dataSize:error:"}
	}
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
func (o GPURawCounterSourceProtocolObject) SetEnabled(enabled bool) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("setEnabled:"), enabled)
	return rv
}
func (o GPURawCounterSourceProtocolObject) SetEnabledError(enabled bool) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setEnabled:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setEnabled:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setEnabled:error:"), enabled)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceProtocolObject) SetOptions(options objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOptions:"), options)
}
func (o GPURawCounterSourceProtocolObject) SourceGroup() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sourceGroup"))
	return objectivec.Object{ID: rv}
}
