// Code generated from Apple documentation for gpurawcounter. DO NOT EDIT.

package gpurawcounter

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GPURawCounterSource] class.
var (
	_GPURawCounterSourceClass     GPURawCounterSourceClass
	_GPURawCounterSourceClassOnce sync.Once
)

func getGPURawCounterSourceClass() GPURawCounterSourceClass {
	_GPURawCounterSourceClassOnce.Do(func() {
		_GPURawCounterSourceClass = GPURawCounterSourceClass{class: objc.GetClass("_GPURawCounterSource")}
	})
	return _GPURawCounterSourceClass
}

// GetGPURawCounterSourceClass returns the class object for _GPURawCounterSource.
func GetGPURawCounterSourceClass() GPURawCounterSourceClass {
	return getGPURawCounterSourceClass()
}

type GPURawCounterSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GPURawCounterSourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GPURawCounterSourceClass) Alloc() GPURawCounterSource {
	rv := objc.SendIfResponds[GPURawCounterSource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GPURawCounterSource.AvailableCounters]
//   - [GPURawCounterSource.AvailableTriggers]
//   - [GPURawCounterSource.DrainRingBufferAtIndexDataSize]
//   - [GPURawCounterSource.DrainRingBufferAtIndexDataSizeError]
//   - [GPURawCounterSource.Features]
//   - [GPURawCounterSource.FlushRingBuffers]
//   - [GPURawCounterSource.IsEnabled]
//   - [GPURawCounterSource.Name]
//   - [GPURawCounterSource.Options]
//   - [GPURawCounterSource.SetOptions]
//   - [GPURawCounterSource.PollCountersAtBufferIndexWithBlock]
//   - [GPURawCounterSource.PollCountersAtBufferIndexWithBlockError]
//   - [GPURawCounterSource.PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast]
//   - [GPURawCounterSource.PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError]
//   - [GPURawCounterSource.PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast]
//   - [GPURawCounterSource.PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError]
//   - [GPURawCounterSource.PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLast]
//   - [GPURawCounterSource.PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLastError]
//   - [GPURawCounterSource.RequestCountersFirstErrorIndex]
//   - [GPURawCounterSource.RequestCountersFirstErrorIndexError]
//   - [GPURawCounterSource.RequestTriggersFirstErrorIndex]
//   - [GPURawCounterSource.RequestTriggersFirstErrorIndexError]
//   - [GPURawCounterSource.ResetRawDataPostProcessor]
//   - [GPURawCounterSource.RingBufferInfoAtIndexBaseSizeDataOffsetDataSize]
//   - [GPURawCounterSource.RingBufferInfoAtIndexBaseSizeDataOffsetDataSizeError]
//   - [GPURawCounterSource.RingBufferNum]
//   - [GPURawCounterSource.SelectedCounters]
//   - [GPURawCounterSource.SelectedTriggers]
//   - [GPURawCounterSource.SetEnabled]
//   - [GPURawCounterSource.SetEnabledError]
//   - [GPURawCounterSource.SourceGroup]
//   - [GPURawCounterSource.InitWithSourceGroupName]
//   - [GPURawCounterSource.DebugDescription]
//   - [GPURawCounterSource.Description]
//   - [GPURawCounterSource.Hash]
//   - [GPURawCounterSource.Superclass]
type GPURawCounterSource struct {
	objectivec.Object
}

// GPURawCounterSourceFromID constructs a [GPURawCounterSource] from an objc.ID.
func GPURawCounterSourceFromID(id objc.ID) GPURawCounterSource {
	return GPURawCounterSource{objectivec.Object{ID: id}}
}

// Ensure GPURawCounterSource implements IGPURawCounterSource.
var _ IGPURawCounterSource = GPURawCounterSource{}

// An interface definition for the [GPURawCounterSource] class.
//
// # Methods
//
//   - [IGPURawCounterSource.AvailableCounters]
//   - [IGPURawCounterSource.AvailableTriggers]
//   - [IGPURawCounterSource.DrainRingBufferAtIndexDataSize]
//   - [IGPURawCounterSource.DrainRingBufferAtIndexDataSizeError]
//   - [IGPURawCounterSource.Features]
//   - [IGPURawCounterSource.FlushRingBuffers]
//   - [IGPURawCounterSource.IsEnabled]
//   - [IGPURawCounterSource.Name]
//   - [IGPURawCounterSource.Options]
//   - [IGPURawCounterSource.SetOptions]
//   - [IGPURawCounterSource.PollCountersAtBufferIndexWithBlock]
//   - [IGPURawCounterSource.PollCountersAtBufferIndexWithBlockError]
//   - [IGPURawCounterSource.PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast]
//   - [IGPURawCounterSource.PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError]
//   - [IGPURawCounterSource.PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast]
//   - [IGPURawCounterSource.PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError]
//   - [IGPURawCounterSource.PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLast]
//   - [IGPURawCounterSource.PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLastError]
//   - [IGPURawCounterSource.RequestCountersFirstErrorIndex]
//   - [IGPURawCounterSource.RequestCountersFirstErrorIndexError]
//   - [IGPURawCounterSource.RequestTriggersFirstErrorIndex]
//   - [IGPURawCounterSource.RequestTriggersFirstErrorIndexError]
//   - [IGPURawCounterSource.ResetRawDataPostProcessor]
//   - [IGPURawCounterSource.RingBufferInfoAtIndexBaseSizeDataOffsetDataSize]
//   - [IGPURawCounterSource.RingBufferInfoAtIndexBaseSizeDataOffsetDataSizeError]
//   - [IGPURawCounterSource.RingBufferNum]
//   - [IGPURawCounterSource.SelectedCounters]
//   - [IGPURawCounterSource.SelectedTriggers]
//   - [IGPURawCounterSource.SetEnabled]
//   - [IGPURawCounterSource.SetEnabledError]
//   - [IGPURawCounterSource.SourceGroup]
//   - [IGPURawCounterSource.InitWithSourceGroupName]
//   - [IGPURawCounterSource.DebugDescription]
//   - [IGPURawCounterSource.Description]
//   - [IGPURawCounterSource.Hash]
//   - [IGPURawCounterSource.Superclass]
type IGPURawCounterSource interface {
	objectivec.IObject

	// Topic: Methods

	AvailableCounters() objectivec.IObject
	AvailableTriggers() objectivec.IObject
	DrainRingBufferAtIndexDataSize(index uint32, size uint32) uint32
	DrainRingBufferAtIndexDataSizeError(index uint32, size uint32) (uint32, error)
	Features() foundation.INSDictionary
	FlushRingBuffers()
	IsEnabled() bool
	Name() string
	Options() foundation.INSDictionary
	SetOptions(value foundation.INSDictionary)
	PollCountersAtBufferIndexWithBlock(index uint32, block VoidHandler) bool
	PollCountersAtBufferIndexWithBlockError(index uint32, block func()) (bool, error)
	PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(index uint32, source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, bool)
	PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(index uint32, source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, error)
	PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, bool)
	PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, error)
	PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLast(source string, size uint64, output string, size2 uint64, last bool) (uint64, uint64, bool)
	PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLastError(source string, size uint64, output string, size2 uint64, last bool) (uint64, uint64, error)
	RequestCountersFirstErrorIndex(counters objectivec.IObject) (uint64, bool)
	RequestCountersFirstErrorIndexError(counters objectivec.IObject) (uint64, error)
	RequestTriggersFirstErrorIndex(triggers objectivec.IObject) (uint64, bool)
	RequestTriggersFirstErrorIndexError(triggers objectivec.IObject) (uint64, error)
	ResetRawDataPostProcessor()
	RingBufferInfoAtIndexBaseSizeDataOffsetDataSize(index uint32, base *int8, size *uint32, offset *uint32, size2 *uint32) bool
	RingBufferInfoAtIndexBaseSizeDataOffsetDataSizeError(index uint32, base *int8, size *uint32, offset *uint32, size2 *uint32) (bool, error)
	RingBufferNum() uint32
	SelectedCounters() objectivec.IObject
	SelectedTriggers() objectivec.IObject
	SetEnabled(enabled bool) bool
	SetEnabledError(enabled bool) (bool, error)
	SourceGroup() unsafe.Pointer
	InitWithSourceGroupName(group objectivec.IObject, name objectivec.IObject) GPURawCounterSource
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GPURawCounterSource) Init() GPURawCounterSource {
	rv := objc.SendIfResponds[GPURawCounterSource](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GPURawCounterSource) Autorelease() GPURawCounterSource {
	rv := objc.SendIfResponds[GPURawCounterSource](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGPURawCounterSource creates a new GPURawCounterSource instance.
func NewGPURawCounterSource() GPURawCounterSource {
	class := getGPURawCounterSourceClass()
	rv := objc.SendIfResponds[GPURawCounterSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGPURawCounterSourceWithSourceGroupName(group objectivec.IObject, name objectivec.IObject) GPURawCounterSource {
	instance := getGPURawCounterSourceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSourceGroup:name:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GPURawCounterSource{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSourceGroup:name:"), group, name)
	return GPURawCounterSourceFromID(rv)
}

func (g GPURawCounterSource) AvailableCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("availableCounters"))
	return objectivec.Object{ID: rv}
}
func (g GPURawCounterSource) AvailableTriggers() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("availableTriggers"))
	return objectivec.Object{ID: rv}
}
func (g GPURawCounterSource) DrainRingBufferAtIndexDataSize(index uint32, size uint32) uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("drainRingBufferAtIndex:dataSize:"), index, size)
	return rv
}
func (g GPURawCounterSource) DrainRingBufferAtIndexDataSizeError(index uint32, size uint32) (uint32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("drainRingBufferAtIndex:dataSize:error:"), index, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (g GPURawCounterSource) FlushRingBuffers() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("flushRingBuffers"))
}
func (g GPURawCounterSource) IsEnabled() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isEnabled"))
	return rv
}
func (g GPURawCounterSource) PollCountersAtBufferIndexWithBlock(index uint32, block VoidHandler) bool {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("pollCountersAtBufferIndex:withBlock:"), index, _block1)
	return rv
}
func (g GPURawCounterSource) PollCountersAtBufferIndexWithBlockError(index uint32, block func()) (bool, error) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("pollCountersAtBufferIndex:withBlock:error:"), index, objc.ID(_block1), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("pollCountersAtBufferIndex:withBlock:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GPURawCounterSource) PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(index uint32, source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, bool) {
	var read uint64
	var write2 uint64
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("postProcessRawDataWithRingBufferIndex:source:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:"), index, source, size, unsafe.Pointer(&read), write, output, size2, read2, unsafe.Pointer(&write2), last)
	return read, write2, rv
}
func (g GPURawCounterSource) PostProcessRawDataWithRingBufferIndexSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(index uint32, source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, error) {
	var read uint64
	var write2 uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("postProcessRawDataWithRingBufferIndex:source:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:error:"), index, source, size, unsafe.Pointer(&read), write, output, size2, read2, unsafe.Pointer(&write2), last, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, 0, errors.New("postProcessRawDataWithRingBufferIndex:source:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:error: returned NO with nil NSError")
	}
	return read, write2, nil
}
func (g GPURawCounterSource) PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLast(source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, bool) {
	var read uint64
	var write2 uint64
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("postProcessRawDataWithRingBufferSource:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:"), source, size, unsafe.Pointer(&read), write, output, size2, read2, unsafe.Pointer(&write2), last)
	return read, write2, rv
}
func (g GPURawCounterSource) PostProcessRawDataWithRingBufferSourceSourceSizeSourceReadSourceWriteOutputOutputSizeOutputReadOutputWriteIsLastError(source string, size uint64, write uint64, output string, size2 uint64, read2 uint64, last bool) (uint64, uint64, error) {
	var read uint64
	var write2 uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("postProcessRawDataWithRingBufferSource:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:error:"), source, size, unsafe.Pointer(&read), write, output, size2, read2, unsafe.Pointer(&write2), last, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, 0, errors.New("postProcessRawDataWithRingBufferSource:sourceSize:sourceRead:sourceWrite:output:outputSize:outputRead:outputWrite:isLast:error: returned NO with nil NSError")
	}
	return read, write2, nil
}
func (g GPURawCounterSource) PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLast(source string, size uint64, output string, size2 uint64, last bool) (uint64, uint64, bool) {
	var read uint64
	var written uint64
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("postProcessRawDataWithSource:sourceSize:sourceRead:output:outputSize:outputWritten:isLast:"), source, size, unsafe.Pointer(&read), output, size2, unsafe.Pointer(&written), last)
	return read, written, rv
}
func (g GPURawCounterSource) PostProcessRawDataWithSourceSourceSizeSourceReadOutputOutputSizeOutputWrittenIsLastError(source string, size uint64, output string, size2 uint64, last bool) (uint64, uint64, error) {
	var read uint64
	var written uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("postProcessRawDataWithSource:sourceSize:sourceRead:output:outputSize:outputWritten:isLast:error:"), source, size, unsafe.Pointer(&read), output, size2, unsafe.Pointer(&written), last, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, 0, errors.New("postProcessRawDataWithSource:sourceSize:sourceRead:output:outputSize:outputWritten:isLast:error: returned NO with nil NSError")
	}
	return read, written, nil
}
func (g GPURawCounterSource) RequestCountersFirstErrorIndex(counters objectivec.IObject) (uint64, bool) {
	var index uint64
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("requestCounters:firstErrorIndex:"), counters, unsafe.Pointer(&index))
	return index, rv
}
func (g GPURawCounterSource) RequestCountersFirstErrorIndexError(counters objectivec.IObject) (uint64, error) {
	var index uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("requestCounters:firstErrorIndex:error:"), counters, unsafe.Pointer(&index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("requestCounters:firstErrorIndex:error: returned NO with nil NSError")
	}
	return index, nil
}
func (g GPURawCounterSource) RequestTriggersFirstErrorIndex(triggers objectivec.IObject) (uint64, bool) {
	var index uint64
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("requestTriggers:firstErrorIndex:"), triggers, unsafe.Pointer(&index))
	return index, rv
}
func (g GPURawCounterSource) RequestTriggersFirstErrorIndexError(triggers objectivec.IObject) (uint64, error) {
	var index uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("requestTriggers:firstErrorIndex:error:"), triggers, unsafe.Pointer(&index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("requestTriggers:firstErrorIndex:error: returned NO with nil NSError")
	}
	return index, nil
}
func (g GPURawCounterSource) ResetRawDataPostProcessor() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("resetRawDataPostProcessor"))
}
func (g GPURawCounterSource) RingBufferInfoAtIndexBaseSizeDataOffsetDataSize(index uint32, base *int8, size *uint32, offset *uint32, size2 *uint32) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("ringBufferInfoAtIndex:base:size:dataOffset:dataSize:"), index, base, unsafe.Pointer(size), unsafe.Pointer(offset), unsafe.Pointer(size2))
	return rv
}
func (g GPURawCounterSource) RingBufferInfoAtIndexBaseSizeDataOffsetDataSizeError(index uint32, base *int8, size *uint32, offset *uint32, size2 *uint32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("ringBufferInfoAtIndex:base:size:dataOffset:dataSize:error:"), index, base, unsafe.Pointer(size), unsafe.Pointer(offset), unsafe.Pointer(size2), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("ringBufferInfoAtIndex:base:size:dataOffset:dataSize:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GPURawCounterSource) RingBufferNum() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("ringBufferNum"))
	return rv
}
func (g GPURawCounterSource) SelectedCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("selectedCounters"))
	return objectivec.Object{ID: rv}
}
func (g GPURawCounterSource) SelectedTriggers() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("selectedTriggers"))
	return objectivec.Object{ID: rv}
}
func (g GPURawCounterSource) SetEnabled(enabled bool) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("setEnabled:"), enabled)
	return rv
}
func (g GPURawCounterSource) SetEnabledError(enabled bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("setEnabled:error:"), enabled, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setEnabled:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GPURawCounterSource) InitWithSourceGroupName(group objectivec.IObject, name objectivec.IObject) GPURawCounterSource {
	rv := objc.SendIfResponds[GPURawCounterSource](g.ID, objc.Sel("initWithSourceGroup:name:"), group, name)
	return rv
}

func (g GPURawCounterSource) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounterSource) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounterSource) Features() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("features"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GPURawCounterSource) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GPURawCounterSource) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounterSource) Options() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("options"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GPURawCounterSource) SetOptions(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOptions:"), value)
}
func (g GPURawCounterSource) SourceGroup() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("sourceGroup"))
	return rv
}
func (g GPURawCounterSource) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}

// PollCountersAtBufferIndexWithBlockSync is a synchronous wrapper around [GPURawCounterSource.PollCountersAtBufferIndexWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GPURawCounterSource) PollCountersAtBufferIndexWithBlockSync(ctx context.Context, index uint32) error {
	done := make(chan struct{}, 1)
	g.PollCountersAtBufferIndexWithBlock(index, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
