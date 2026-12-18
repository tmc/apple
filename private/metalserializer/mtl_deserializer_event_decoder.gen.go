// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLDeserializerEventDecoder] class.
var (
	_MTLDeserializerEventDecoderClass     MTLDeserializerEventDecoderClass
	_MTLDeserializerEventDecoderClassOnce sync.Once
)

func getMTLDeserializerEventDecoderClass() MTLDeserializerEventDecoderClass {
	_MTLDeserializerEventDecoderClassOnce.Do(func() {
		_MTLDeserializerEventDecoderClass = MTLDeserializerEventDecoderClass{class: objc.GetClass("MTLDeserializerEventDecoder")}
	})
	return _MTLDeserializerEventDecoderClass
}

// GetMTLDeserializerEventDecoderClass returns the class object for MTLDeserializerEventDecoder.
func GetMTLDeserializerEventDecoderClass() MTLDeserializerEventDecoderClass {
	return getMTLDeserializerEventDecoderClass()
}

type MTLDeserializerEventDecoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLDeserializerEventDecoderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLDeserializerEventDecoderClass) Alloc() MTLDeserializerEventDecoder {
	rv := objc.SendIfResponds[MTLDeserializerEventDecoder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLDeserializerEventDecoder.DecodeSignalEventWithIterator]
//   - [MTLDeserializerEventDecoder.DecodeWaitForEventWithIterator]
//   - [MTLDeserializerEventDecoder.DecodeWaitForEventTimeoutWithIterator]
//   - [MTLDeserializerEventDecoder.DecodeWithHeaderWithIterator]
//   - [MTLDeserializerEventDecoder.Fault]
//   - [MTLDeserializerEventDecoder.ReadCommandWithIteratorExpectedSizeInto]
//   - [MTLDeserializerEventDecoder.Type]
//   - [MTLDeserializerEventDecoder.InitWithDeserializerCommandBuffer]
//   - [MTLDeserializerEventDecoder.DebugDescription]
//   - [MTLDeserializerEventDecoder.Description]
//   - [MTLDeserializerEventDecoder.Hash]
//   - [MTLDeserializerEventDecoder.Superclass]
type MTLDeserializerEventDecoder struct {
	objectivec.Object
}

// MTLDeserializerEventDecoderFromID constructs a [MTLDeserializerEventDecoder] from an objc.ID.
func MTLDeserializerEventDecoderFromID(id objc.ID) MTLDeserializerEventDecoder {
	return MTLDeserializerEventDecoder{objectivec.Object{ID: id}}
}

// Ensure MTLDeserializerEventDecoder implements IMTLDeserializerEventDecoder.
var _ IMTLDeserializerEventDecoder = MTLDeserializerEventDecoder{}

// An interface definition for the [MTLDeserializerEventDecoder] class.
//
// # Methods
//
//   - [IMTLDeserializerEventDecoder.DecodeSignalEventWithIterator]
//   - [IMTLDeserializerEventDecoder.DecodeWaitForEventWithIterator]
//   - [IMTLDeserializerEventDecoder.DecodeWaitForEventTimeoutWithIterator]
//   - [IMTLDeserializerEventDecoder.DecodeWithHeaderWithIterator]
//   - [IMTLDeserializerEventDecoder.Fault]
//   - [IMTLDeserializerEventDecoder.ReadCommandWithIteratorExpectedSizeInto]
//   - [IMTLDeserializerEventDecoder.Type]
//   - [IMTLDeserializerEventDecoder.InitWithDeserializerCommandBuffer]
//   - [IMTLDeserializerEventDecoder.DebugDescription]
//   - [IMTLDeserializerEventDecoder.Description]
//   - [IMTLDeserializerEventDecoder.Hash]
//   - [IMTLDeserializerEventDecoder.Superclass]
type IMTLDeserializerEventDecoder interface {
	objectivec.IObject

	// Topic: Methods

	DecodeSignalEventWithIterator(event unsafe.Pointer, iterator objectivec.IObject)
	DecodeWaitForEventWithIterator(event unsafe.Pointer, iterator objectivec.IObject)
	DecodeWaitForEventTimeoutWithIterator(timeout unsafe.Pointer, iterator objectivec.IObject)
	DecodeWithHeaderWithIterator(header unsafe.Pointer, iterator objectivec.IObject)
	Fault()
	ReadCommandWithIteratorExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer)
	Type() byte
	InitWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerEventDecoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (m MTLDeserializerEventDecoder) Init() MTLDeserializerEventDecoder {
	rv := objc.SendIfResponds[MTLDeserializerEventDecoder](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLDeserializerEventDecoder) Autorelease() MTLDeserializerEventDecoder {
	rv := objc.SendIfResponds[MTLDeserializerEventDecoder](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLDeserializerEventDecoder creates a new MTLDeserializerEventDecoder instance.
func NewMTLDeserializerEventDecoder() MTLDeserializerEventDecoder {
	class := getMTLDeserializerEventDecoderClass()
	rv := objc.SendIfResponds[MTLDeserializerEventDecoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMTLDeserializerEventDecoderWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerEventDecoder {
	instance := getMTLDeserializerEventDecoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDeserializer:commandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLDeserializerEventDecoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDeserializer:commandBuffer:"), deserializer, buffer)
	return MTLDeserializerEventDecoderFromID(rv)
}

func (m MTLDeserializerEventDecoder) DecodeSignalEventWithIterator(event unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSignalEvent:withIterator:"), event, iterator)
}
func (m MTLDeserializerEventDecoder) DecodeWaitForEventWithIterator(event unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeWaitForEvent:withIterator:"), event, iterator)
}
func (m MTLDeserializerEventDecoder) DecodeWaitForEventTimeoutWithIterator(timeout unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeWaitForEventTimeout:withIterator:"), timeout, iterator)
}
func (m MTLDeserializerEventDecoder) DecodeWithHeaderWithIterator(header unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeWithHeader:withIterator:"), header, iterator)
}
func (m MTLDeserializerEventDecoder) Fault() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("fault"))
}
func (m MTLDeserializerEventDecoder) ReadCommandWithIteratorExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("readCommand:withIterator:expectedSize:into:"), command, iterator, size, into)
}
func (m MTLDeserializerEventDecoder) InitWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerEventDecoder {
	rv := objc.SendIfResponds[MTLDeserializerEventDecoder](m.ID, objc.Sel("initWithDeserializer:commandBuffer:"), deserializer, buffer)
	return rv
}

func (m MTLDeserializerEventDecoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializerEventDecoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializerEventDecoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLDeserializerEventDecoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
func (m MTLDeserializerEventDecoder) Type() byte {
	rv := objc.SendIfResponds[byte](m.ID, objc.Sel("type"))
	return rv
}
