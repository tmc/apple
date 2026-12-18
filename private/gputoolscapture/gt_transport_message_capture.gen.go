// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTransportMessageCapture] class.
var (
	_GTTransportMessageCaptureClass     GTTransportMessageCaptureClass
	_GTTransportMessageCaptureClassOnce sync.Once
)

func getGTTransportMessageCaptureClass() GTTransportMessageCaptureClass {
	_GTTransportMessageCaptureClassOnce.Do(func() {
		_GTTransportMessageCaptureClass = GTTransportMessageCaptureClass{class: objc.GetClass("GTTransportMessage_capture")}
	})
	return _GTTransportMessageCaptureClass
}

// GetGTTransportMessageCaptureClass returns the class object for GTTransportMessage_capture.
func GetGTTransportMessageCaptureClass() GTTransportMessageCaptureClass {
	return getGTTransportMessageCaptureClass()
}

type GTTransportMessageCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTransportMessageCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTransportMessageCaptureClass) Alloc() GTTransportMessageCapture {
	rv := objc.SendIfResponds[GTTransportMessageCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTransportMessageCapture._setSerialReplySerialTransport]
//   - [GTTransportMessageCapture._setTransportSize]
//   - [GTTransportMessageCapture.AttributeForKey]
//   - [GTTransportMessageCapture.Attributes]
//   - [GTTransportMessageCapture.BoolForKey]
//   - [GTTransportMessageCapture.BoolPayload]
//   - [GTTransportMessageCapture.DoubleForKey]
//   - [GTTransportMessageCapture.EncodedAttributes]
//   - [GTTransportMessageCapture.SetEncodedAttributes]
//   - [GTTransportMessageCapture.HasBeenSent]
//   - [GTTransportMessageCapture.Kind]
//   - [GTTransportMessageCapture.ObjectPayload]
//   - [GTTransportMessageCapture.Payload]
//   - [GTTransportMessageCapture.PlistPayload]
//   - [GTTransportMessageCapture.ReplySerial]
//   - [GTTransportMessageCapture.Serial]
//   - [GTTransportMessageCapture.StringPayload]
//   - [GTTransportMessageCapture.Transport]
//   - [GTTransportMessageCapture.TransportSize]
//   - [GTTransportMessageCapture.Uint32ForKey]
//   - [GTTransportMessageCapture.Uint64ForKey]
//   - [GTTransportMessageCapture.InitWithKindAttributesBoolPayload]
//   - [GTTransportMessageCapture.InitWithKindAttributesObjectPayload]
//   - [GTTransportMessageCapture.InitWithKindAttributesPayload]
//   - [GTTransportMessageCapture.InitWithKindAttributesPlistPayload]
//   - [GTTransportMessageCapture.InitWithKindAttributesStringPayload]
type GTTransportMessageCapture struct {
	objectivec.Object
}

// GTTransportMessageCaptureFromID constructs a [GTTransportMessageCapture] from an objc.ID.
func GTTransportMessageCaptureFromID(id objc.ID) GTTransportMessageCapture {
	return GTTransportMessageCapture{objectivec.Object{ID: id}}
}

// GTTransportMessage_captureFromID is an alias for [GTTransportMessageCaptureFromID] for cross-framework compatibility.
func GTTransportMessage_captureFromID(id objc.ID) GTTransportMessageCapture {
	return GTTransportMessageCaptureFromID(id)
}

// Ensure GTTransportMessageCapture implements IGTTransportMessageCapture.
var _ IGTTransportMessageCapture = GTTransportMessageCapture{}

// An interface definition for the [GTTransportMessageCapture] class.
//
// # Methods
//
//   - [IGTTransportMessageCapture._setSerialReplySerialTransport]
//   - [IGTTransportMessageCapture._setTransportSize]
//   - [IGTTransportMessageCapture.AttributeForKey]
//   - [IGTTransportMessageCapture.Attributes]
//   - [IGTTransportMessageCapture.BoolForKey]
//   - [IGTTransportMessageCapture.BoolPayload]
//   - [IGTTransportMessageCapture.DoubleForKey]
//   - [IGTTransportMessageCapture.EncodedAttributes]
//   - [IGTTransportMessageCapture.SetEncodedAttributes]
//   - [IGTTransportMessageCapture.HasBeenSent]
//   - [IGTTransportMessageCapture.Kind]
//   - [IGTTransportMessageCapture.ObjectPayload]
//   - [IGTTransportMessageCapture.Payload]
//   - [IGTTransportMessageCapture.PlistPayload]
//   - [IGTTransportMessageCapture.ReplySerial]
//   - [IGTTransportMessageCapture.Serial]
//   - [IGTTransportMessageCapture.StringPayload]
//   - [IGTTransportMessageCapture.Transport]
//   - [IGTTransportMessageCapture.TransportSize]
//   - [IGTTransportMessageCapture.Uint32ForKey]
//   - [IGTTransportMessageCapture.Uint64ForKey]
//   - [IGTTransportMessageCapture.InitWithKindAttributesBoolPayload]
//   - [IGTTransportMessageCapture.InitWithKindAttributesObjectPayload]
//   - [IGTTransportMessageCapture.InitWithKindAttributesPayload]
//   - [IGTTransportMessageCapture.InitWithKindAttributesPlistPayload]
//   - [IGTTransportMessageCapture.InitWithKindAttributesStringPayload]
type IGTTransportMessageCapture interface {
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
	Transport() IGTTransportCapture
	TransportSize() uint32
	Uint32ForKey(key objectivec.IObject) uint32
	Uint64ForKey(key objectivec.IObject) uint64
	InitWithKindAttributesBoolPayload(kind int32, attributes objectivec.IObject, payload bool) GTTransportMessageCapture
	InitWithKindAttributesObjectPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture
	InitWithKindAttributesPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture
	InitWithKindAttributesPlistPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture
	InitWithKindAttributesStringPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture
}

// Init initializes the instance.
func (g GTTransportMessageCapture) Init() GTTransportMessageCapture {
	rv := objc.SendIfResponds[GTTransportMessageCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTransportMessageCapture) Autorelease() GTTransportMessageCapture {
	rv := objc.SendIfResponds[GTTransportMessageCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTransportMessageCapture creates a new GTTransportMessageCapture instance.
func NewGTTransportMessageCapture() GTTransportMessageCapture {
	class := getGTTransportMessageCaptureClass()
	rv := objc.SendIfResponds[GTTransportMessageCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTransportMessageCaptureWithKindAttributesBoolPayload(kind int32, attributes objectivec.IObject, payload bool) GTTransportMessageCapture {
	instance := getGTTransportMessageCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:attributes:boolPayload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportMessageCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:attributes:boolPayload:"), kind, attributes, payload)
	return GTTransportMessageCaptureFromID(rv)
}

func NewGTTransportMessageCaptureWithKindAttributesObjectPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture {
	instance := getGTTransportMessageCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:attributes:objectPayload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportMessageCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:attributes:objectPayload:"), kind, attributes, payload)
	return GTTransportMessageCaptureFromID(rv)
}

func NewGTTransportMessageCaptureWithKindAttributesPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture {
	instance := getGTTransportMessageCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:attributes:payload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportMessageCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:attributes:payload:"), kind, attributes, payload)
	return GTTransportMessageCaptureFromID(rv)
}

func NewGTTransportMessageCaptureWithKindAttributesPlistPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture {
	instance := getGTTransportMessageCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:attributes:plistPayload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportMessageCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:attributes:plistPayload:"), kind, attributes, payload)
	return GTTransportMessageCaptureFromID(rv)
}

func NewGTTransportMessageCaptureWithKindAttributesStringPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture {
	instance := getGTTransportMessageCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:attributes:stringPayload:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportMessageCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:attributes:stringPayload:"), kind, attributes, payload)
	return GTTransportMessageCaptureFromID(rv)
}

func (g GTTransportMessageCapture) _setSerialReplySerialTransport(serial uint32, serial2 uint32, transport objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setSerial:replySerial:transport:"), serial, serial2, transport)
}

// SetSerialReplySerialTransport is an exported wrapper for the private method _setSerialReplySerialTransport.
func (g GTTransportMessageCapture) SetSerialReplySerialTransport(serial uint32, serial2 uint32, transport objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_setSerial:replySerial:transport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSerial:replySerial:transport:"}
		return err
	}
	g._setSerialReplySerialTransport(serial, serial2, transport)
	return nil
}

// CanSetSerialReplySerialTransport reports whether the receiver responds to the private selector _setSerial:replySerial:transport:.
func (g GTTransportMessageCapture) CanSetSerialReplySerialTransport() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_setSerial:replySerial:transport:"))
}
func (g GTTransportMessageCapture) _setTransportSize(size uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setTransportSize:"), size)
}
func (g GTTransportMessageCapture) AttributeForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("attributeForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTTransportMessageCapture) BoolForKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("boolForKey:"), key)
	return rv
}
func (g GTTransportMessageCapture) BoolPayload() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("boolPayload"))
	return rv
}
func (g GTTransportMessageCapture) DoubleForKey(key objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("doubleForKey:"), key)
	return rv
}
func (g GTTransportMessageCapture) HasBeenSent() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("hasBeenSent"))
	return rv
}
func (g GTTransportMessageCapture) ObjectPayload() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("objectPayload"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportMessageCapture) PlistPayload() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("plistPayload"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportMessageCapture) StringPayload() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stringPayload"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportMessageCapture) Uint32ForKey(key objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("uint32ForKey:"), key)
	return rv
}
func (g GTTransportMessageCapture) Uint64ForKey(key objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("uint64ForKey:"), key)
	return rv
}
func (g GTTransportMessageCapture) InitWithKindAttributesBoolPayload(kind int32, attributes objectivec.IObject, payload bool) GTTransportMessageCapture {
	rv := objc.SendIfResponds[GTTransportMessageCapture](g.ID, objc.Sel("initWithKind:attributes:boolPayload:"), kind, attributes, payload)
	return rv
}
func (g GTTransportMessageCapture) InitWithKindAttributesObjectPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture {
	rv := objc.SendIfResponds[GTTransportMessageCapture](g.ID, objc.Sel("initWithKind:attributes:objectPayload:"), kind, attributes, payload)
	return rv
}
func (g GTTransportMessageCapture) InitWithKindAttributesPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture {
	rv := objc.SendIfResponds[GTTransportMessageCapture](g.ID, objc.Sel("initWithKind:attributes:payload:"), kind, attributes, payload)
	return rv
}
func (g GTTransportMessageCapture) InitWithKindAttributesPlistPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture {
	rv := objc.SendIfResponds[GTTransportMessageCapture](g.ID, objc.Sel("initWithKind:attributes:plistPayload:"), kind, attributes, payload)
	return rv
}
func (g GTTransportMessageCapture) InitWithKindAttributesStringPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) GTTransportMessageCapture {
	rv := objc.SendIfResponds[GTTransportMessageCapture](g.ID, objc.Sel("initWithKind:attributes:stringPayload:"), kind, attributes, payload)
	return rv
}

func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKind(kind int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:"), kind)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindAttributes(kind int32, attributes objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:attributes:"), kind, attributes)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindAttributesBoolPayload(kind int32, attributes objectivec.IObject, payload bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:attributes:boolPayload:"), kind, attributes, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindAttributesObjectPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:attributes:objectPayload:"), kind, attributes, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindAttributesPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:attributes:payload:"), kind, attributes, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindAttributesPlistPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:attributes:plistPayload:"), kind, attributes, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindAttributesStringPayload(kind int32, attributes objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:attributes:stringPayload:"), kind, attributes, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindBoolPayload(kind int32, payload bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:boolPayload:"), kind, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindObjectPayload(kind int32, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:objectPayload:"), kind, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindPayload(kind int32, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:payload:"), kind, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindPlistPayload(kind int32, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:plistPayload:"), kind, payload)
	return objectivec.Object{ID: rv}
}
func (_GTTransportMessageCaptureClass GTTransportMessageCaptureClass) MessageWithKindStringPayload(kind int32, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTransportMessageCaptureClass.class), objc.Sel("messageWithKind:stringPayload:"), kind, payload)
	return objectivec.Object{ID: rv}
}

func (g GTTransportMessageCapture) Attributes() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("attributes"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTTransportMessageCapture) EncodedAttributes() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodedAttributes"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTTransportMessageCapture) SetEncodedAttributes(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEncodedAttributes:"), value)
}
func (g GTTransportMessageCapture) Kind() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("kind"))
	return rv
}
func (g GTTransportMessageCapture) Payload() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("payload"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTTransportMessageCapture) ReplySerial() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("replySerial"))
	return rv
}
func (g GTTransportMessageCapture) Serial() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("serial"))
	return rv
}
func (g GTTransportMessageCapture) Transport() IGTTransportCapture {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("transport"))
	return GTTransportCaptureFromID(objc.ID(rv))
}
func (g GTTransportMessageCapture) TransportSize() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("transportSize"))
	return rv
}
