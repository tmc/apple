// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTransportMessageReplayer] class.
var (
	_GTTransportMessageReplayerClass     GTTransportMessageReplayerClass
	_GTTransportMessageReplayerClassOnce sync.Once
)

func getGTTransportMessageReplayerClass() GTTransportMessageReplayerClass {
	_GTTransportMessageReplayerClassOnce.Do(func() {
		_GTTransportMessageReplayerClass = GTTransportMessageReplayerClass{class: objc.GetClass("GTTransportMessage_replayer")}
	})
	return _GTTransportMessageReplayerClass
}

// GetGTTransportMessageReplayerClass returns the class object for GTTransportMessage_replayer.
func GetGTTransportMessageReplayerClass() GTTransportMessageReplayerClass {
	return getGTTransportMessageReplayerClass()
}

type GTTransportMessageReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTransportMessageReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTransportMessageReplayerClass) Alloc() GTTransportMessageReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTransportMessageReplayer._setSerialReplySerialTransport]
//   - [GTTransportMessageReplayer._setTransportSize]
//   - [GTTransportMessageReplayer.AttributeForKey]
//   - [GTTransportMessageReplayer.Attributes]
//   - [GTTransportMessageReplayer.BoolForKey]
//   - [GTTransportMessageReplayer.BoolPayload]
//   - [GTTransportMessageReplayer.DoubleForKey]
//   - [GTTransportMessageReplayer.EncodedAttributes]
//   - [GTTransportMessageReplayer.SetEncodedAttributes]
//   - [GTTransportMessageReplayer.HasBeenSent]
//   - [GTTransportMessageReplayer.Kind]
//   - [GTTransportMessageReplayer.ObjectPayload]
//   - [GTTransportMessageReplayer.Payload]
//   - [GTTransportMessageReplayer.PlistPayload]
//   - [GTTransportMessageReplayer.ReplySerial]
//   - [GTTransportMessageReplayer.Serial]
//   - [GTTransportMessageReplayer.StringPayload]
//   - [GTTransportMessageReplayer.Transport]
//   - [GTTransportMessageReplayer.TransportSize]
//   - [GTTransportMessageReplayer.Uint32ForKey]
//   - [GTTransportMessageReplayer.Uint64ForKey]
//   - [GTTransportMessageReplayer.InitWithKindAttributesBoolPayload]
//   - [GTTransportMessageReplayer.InitWithKindAttributesObjectPayload]
//   - [GTTransportMessageReplayer.InitWithKindAttributesPayload]
//   - [GTTransportMessageReplayer.InitWithKindAttributesPlistPayload]
//   - [GTTransportMessageReplayer.InitWithKindAttributesStringPayload]
type GTTransportMessageReplayer struct {
	objectivec.Object
}

// GTTransportMessageReplayerFromID constructs a [GTTransportMessageReplayer] from an objc.ID.
func GTTransportMessageReplayerFromID(id objc.ID) GTTransportMessageReplayer {
	return GTTransportMessageReplayer{objectivec.Object{ID: id}}
}

// GTTransportMessage_replayerFromID is an alias for [GTTransportMessageReplayerFromID] for cross-framework compatibility.
func GTTransportMessage_replayerFromID(id objc.ID) GTTransportMessageReplayer {
	return GTTransportMessageReplayerFromID(id)
}

// Ensure GTTransportMessageReplayer implements IGTTransportMessageReplayer.
var _ IGTTransportMessageReplayer = GTTransportMessageReplayer{}

// An interface definition for the [GTTransportMessageReplayer] class.
//
// # Methods
//
//   - [IGTTransportMessageReplayer._setSerialReplySerialTransport]
//   - [IGTTransportMessageReplayer._setTransportSize]
//   - [IGTTransportMessageReplayer.AttributeForKey]
//   - [IGTTransportMessageReplayer.Attributes]
//   - [IGTTransportMessageReplayer.BoolForKey]
//   - [IGTTransportMessageReplayer.BoolPayload]
//   - [IGTTransportMessageReplayer.DoubleForKey]
//   - [IGTTransportMessageReplayer.EncodedAttributes]
//   - [IGTTransportMessageReplayer.SetEncodedAttributes]
//   - [IGTTransportMessageReplayer.HasBeenSent]
//   - [IGTTransportMessageReplayer.Kind]
//   - [IGTTransportMessageReplayer.ObjectPayload]
//   - [IGTTransportMessageReplayer.Payload]
//   - [IGTTransportMessageReplayer.PlistPayload]
//   - [IGTTransportMessageReplayer.ReplySerial]
//   - [IGTTransportMessageReplayer.Serial]
//   - [IGTTransportMessageReplayer.StringPayload]
//   - [IGTTransportMessageReplayer.Transport]
//   - [IGTTransportMessageReplayer.TransportSize]
//   - [IGTTransportMessageReplayer.Uint32ForKey]
//   - [IGTTransportMessageReplayer.Uint64ForKey]
//   - [IGTTransportMessageReplayer.InitWithKindAttributesBoolPayload]
//   - [IGTTransportMessageReplayer.InitWithKindAttributesObjectPayload]
//   - [IGTTransportMessageReplayer.InitWithKindAttributesPayload]
//   - [IGTTransportMessageReplayer.InitWithKindAttributesPlistPayload]
//   - [IGTTransportMessageReplayer.InitWithKindAttributesStringPayload]
type IGTTransportMessageReplayer interface {
	objectivec.IObject

	// Topic: Methods

	_setSerialReplySerialTransport(serial uint32, serial2 uint32, transport objectivec.IObject)
	_setTransportSize(size uint32)
	AttributeForKey(key objectivec.IObject) objectivec.IObject
	Attributes() foundation.INSDictionary
	BoolForKey(key objectivec.IObject) bool
	BoolPayload() bool
	DoubleForKey(key objectivec.IObject) float64
	EncodedAttributes() foundation.NSData
	SetEncodedAttributes(value foundation.NSData)
	HasBeenSent() bool
	Kind() int32
	ObjectPayload() objectivec.IObject
	Payload() foundation.NSData
	PlistPayload() objectivec.IObject
	ReplySerial() uint32
	Serial() uint32
	StringPayload() objectivec.IObject
	Transport() IGTTransportReplayer
	TransportSize() uint32
	Uint32ForKey(key objectivec.IObject) uint32
	Uint64ForKey(key objectivec.IObject) uint64
	InitWithKindAttributesBoolPayload(kind int32, attributes objectivec.IObject, payload bool) GTTransportMessageReplayer
	InitWithKindAttributesObjectPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer
	InitWithKindAttributesPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer
	InitWithKindAttributesPlistPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer
	InitWithKindAttributesStringPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer
}

// Init initializes the instance.
func (g GTTransportMessageReplayer) Init() GTTransportMessageReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTransportMessageReplayer) Autorelease() GTTransportMessageReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTransportMessageReplayer creates a new GTTransportMessageReplayer instance.
func NewGTTransportMessageReplayer() GTTransportMessageReplayer {
	class := getGTTransportMessageReplayerClass()
	rv := objc.SendIfResponds[GTTransportMessageReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTransportMessageReplayerWithKindAttributesBoolPayload(kind int32, attributes objectivec.IObject, payload bool) GTTransportMessageReplayer {
	instance := getGTTransportMessageReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:attributes:boolPayload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportMessageReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:attributes:boolPayload:"), kind, attributes, payload)
	return GTTransportMessageReplayerFromID(rv)
}

func NewGTTransportMessageReplayerWithKindAttributesObjectPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer {
	instance := getGTTransportMessageReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:attributes:objectPayload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportMessageReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:attributes:objectPayload:"), kind, attributes, payload)
	return GTTransportMessageReplayerFromID(rv)
}

func NewGTTransportMessageReplayerWithKindAttributesPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer {
	instance := getGTTransportMessageReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:attributes:payload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportMessageReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:attributes:payload:"), kind, attributes, payload)
	return GTTransportMessageReplayerFromID(rv)
}

func NewGTTransportMessageReplayerWithKindAttributesPlistPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer {
	instance := getGTTransportMessageReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:attributes:plistPayload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportMessageReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:attributes:plistPayload:"), kind, attributes, payload)
	return GTTransportMessageReplayerFromID(rv)
}

func NewGTTransportMessageReplayerWithKindAttributesStringPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer {
	instance := getGTTransportMessageReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:attributes:stringPayload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportMessageReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:attributes:stringPayload:"), kind, attributes, payload)
	return GTTransportMessageReplayerFromID(rv)
}

func (g GTTransportMessageReplayer) _setSerialReplySerialTransport(serial uint32, serial2 uint32, transport objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setSerial:replySerial:transport:"), serial, serial2, transport)
}

// SetSerialReplySerialTransport is an exported wrapper for the private method _setSerialReplySerialTransport.
func (g GTTransportMessageReplayer) SetSerialReplySerialTransport(serial uint32, serial2 uint32, transport objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_setSerial:replySerial:transport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSerial:replySerial:transport:"}
		return err
	}
	g._setSerialReplySerialTransport(serial, serial2, transport)
	return nil
}

// CanSetSerialReplySerialTransport reports whether the receiver responds to the private selector _setSerial:replySerial:transport:.
func (g GTTransportMessageReplayer) CanSetSerialReplySerialTransport() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_setSerial:replySerial:transport:"))
}
func (g GTTransportMessageReplayer) _setTransportSize(size uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setTransportSize:"), size)
}
func (g GTTransportMessageReplayer) AttributeForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("attributeForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTTransportMessageReplayer) BoolForKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("boolForKey:"), key)
	return rv
}
func (g GTTransportMessageReplayer) BoolPayload() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("boolPayload"))
	return rv
}
func (g GTTransportMessageReplayer) DoubleForKey(key objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("doubleForKey:"), key)
	return rv
}
func (g GTTransportMessageReplayer) HasBeenSent() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("hasBeenSent"))
	return rv
}
func (g GTTransportMessageReplayer) ObjectPayload() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("objectPayload"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportMessageReplayer) PlistPayload() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("plistPayload"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportMessageReplayer) StringPayload() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stringPayload"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportMessageReplayer) Uint32ForKey(key objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("uint32ForKey:"), key)
	return rv
}
func (g GTTransportMessageReplayer) Uint64ForKey(key objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("uint64ForKey:"), key)
	return rv
}
func (g GTTransportMessageReplayer) InitWithKindAttributesBoolPayload(kind int32, attributes objectivec.IObject, payload bool) GTTransportMessageReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplayer](g.ID, objc.Sel("initWithKind:attributes:boolPayload:"), kind, attributes, payload)
	return rv
}
func (g GTTransportMessageReplayer) InitWithKindAttributesObjectPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplayer](g.ID, objc.Sel("initWithKind:attributes:objectPayload:"), kind, attributes, payload)
	return rv
}
func (g GTTransportMessageReplayer) InitWithKindAttributesPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplayer](g.ID, objc.Sel("initWithKind:attributes:payload:"), kind, attributes, payload)
	return rv
}
func (g GTTransportMessageReplayer) InitWithKindAttributesPlistPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplayer](g.ID, objc.Sel("initWithKind:attributes:plistPayload:"), kind, attributes, payload)
	return rv
}
func (g GTTransportMessageReplayer) InitWithKindAttributesStringPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplayer](g.ID, objc.Sel("initWithKind:attributes:stringPayload:"), kind, attributes, payload)
	return rv
}

func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKind(kind int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:"), kind)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindAttributes(kind int32, attributes objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:attributes:"), kind, attributes)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindAttributesBoolPayload(kind int32, attributes objectivec.IObject, payload bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:attributes:boolPayload:"), kind, attributes, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindAttributesObjectPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:attributes:objectPayload:"), kind, attributes, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindAttributesPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:attributes:payload:"), kind, attributes, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindAttributesPlistPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:attributes:plistPayload:"), kind, attributes, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindAttributesStringPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:attributes:stringPayload:"), kind, attributes, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindBoolPayload(kind int32, payload bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:boolPayload:"), kind, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindObjectPayload(kind int32, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:objectPayload:"), kind, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindPayload(kind int32, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:payload:"), kind, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindPlistPayload(kind int32, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:plistPayload:"), kind, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageReplayerClass GTTransportMessageReplayerClass) MessageWithKindStringPayload(kind int32, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageReplayerClass.class), objc.Sel("messageWithKind:stringPayload:"), kind, payload)
	return objectivec.Object{ID: rv}
}

func (g GTTransportMessageReplayer) Attributes() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("attributes"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTTransportMessageReplayer) EncodedAttributes() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodedAttributes"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTTransportMessageReplayer) SetEncodedAttributes(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEncodedAttributes:"), value)
}
func (g GTTransportMessageReplayer) Kind() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("kind"))
	return rv
}
func (g GTTransportMessageReplayer) Payload() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("payload"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTTransportMessageReplayer) ReplySerial() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("replySerial"))
	return rv
}
func (g GTTransportMessageReplayer) Serial() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("serial"))
	return rv
}
func (g GTTransportMessageReplayer) Transport() IGTTransportReplayer {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("transport"))
	return GTTransportReplayerFromID(objc.ID(rv))
}
func (g GTTransportMessageReplayer) TransportSize() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("transportSize"))
	return rv
}
