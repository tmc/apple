// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSSkyLightKeyEventAuthenticationMessage] class.
var (
	_SLSSkyLightKeyEventAuthenticationMessageClass     SLSSkyLightKeyEventAuthenticationMessageClass
	_SLSSkyLightKeyEventAuthenticationMessageClassOnce sync.Once
)

func getSLSSkyLightKeyEventAuthenticationMessageClass() SLSSkyLightKeyEventAuthenticationMessageClass {
	_SLSSkyLightKeyEventAuthenticationMessageClassOnce.Do(func() {
		_SLSSkyLightKeyEventAuthenticationMessageClass = SLSSkyLightKeyEventAuthenticationMessageClass{class: objc.GetClass("SLSSkyLightKeyEventAuthenticationMessage")}
	})
	return _SLSSkyLightKeyEventAuthenticationMessageClass
}

// GetSLSSkyLightKeyEventAuthenticationMessageClass returns the class object for SLSSkyLightKeyEventAuthenticationMessage.
func GetSLSSkyLightKeyEventAuthenticationMessageClass() SLSSkyLightKeyEventAuthenticationMessageClass {
	return getSLSSkyLightKeyEventAuthenticationMessageClass()
}

type SLSSkyLightKeyEventAuthenticationMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSSkyLightKeyEventAuthenticationMessageClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSSkyLightKeyEventAuthenticationMessageClass) Alloc() SLSSkyLightKeyEventAuthenticationMessage {
	rv := objc.SendIfResponds[SLSSkyLightKeyEventAuthenticationMessage](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSSkyLightKeyEventAuthenticationMessage.CharCode]
//   - [SLSSkyLightKeyEventAuthenticationMessage.Repeat]
type SLSSkyLightKeyEventAuthenticationMessage struct {
	SLSSkyLightEventAuthenticationMessage
}

// SLSSkyLightKeyEventAuthenticationMessageFromID constructs a [SLSSkyLightKeyEventAuthenticationMessage] from an objc.ID.
func SLSSkyLightKeyEventAuthenticationMessageFromID(id objc.ID) SLSSkyLightKeyEventAuthenticationMessage {
	return SLSSkyLightKeyEventAuthenticationMessage{SLSSkyLightEventAuthenticationMessage: SLSSkyLightEventAuthenticationMessageFromID(id)}
}

// Ensure SLSSkyLightKeyEventAuthenticationMessage implements ISLSSkyLightKeyEventAuthenticationMessage.
var _ ISLSSkyLightKeyEventAuthenticationMessage = SLSSkyLightKeyEventAuthenticationMessage{}

// An interface definition for the [SLSSkyLightKeyEventAuthenticationMessage] class.
//
// # Methods
//
//   - [ISLSSkyLightKeyEventAuthenticationMessage.CharCode]
//   - [ISLSSkyLightKeyEventAuthenticationMessage.Repeat]
type ISLSSkyLightKeyEventAuthenticationMessage interface {
	ISLSSkyLightEventAuthenticationMessage

	// Topic: Methods

	CharCode() uint16
	Repeat() int16
}

// Init initializes the instance.
func (s SLSSkyLightKeyEventAuthenticationMessage) Init() SLSSkyLightKeyEventAuthenticationMessage {
	rv := objc.SendIfResponds[SLSSkyLightKeyEventAuthenticationMessage](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSSkyLightKeyEventAuthenticationMessage) Autorelease() SLSSkyLightKeyEventAuthenticationMessage {
	rv := objc.SendIfResponds[SLSSkyLightKeyEventAuthenticationMessage](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSSkyLightKeyEventAuthenticationMessage creates a new SLSSkyLightKeyEventAuthenticationMessage instance.
func NewSLSSkyLightKeyEventAuthenticationMessage() SLSSkyLightKeyEventAuthenticationMessage {
	class := getSLSSkyLightKeyEventAuthenticationMessageClass()
	rv := objc.SendIfResponds[SLSSkyLightKeyEventAuthenticationMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSSkyLightKeyEventAuthenticationMessageWithBasisSignature(basis objectivec.IObject, signature objectivec.IObject) SLSSkyLightKeyEventAuthenticationMessage {
	instance := getSLSSkyLightKeyEventAuthenticationMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBasis:signature:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSSkyLightKeyEventAuthenticationMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBasis:signature:"), basis, signature)
	return SLSSkyLightKeyEventAuthenticationMessageFromID(rv)
}

func NewSLSSkyLightKeyEventAuthenticationMessageWithCoder(coder objectivec.IObject) SLSSkyLightKeyEventAuthenticationMessage {
	instance := getSLSSkyLightKeyEventAuthenticationMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSSkyLightKeyEventAuthenticationMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSSkyLightKeyEventAuthenticationMessageFromID(rv)
}

func NewSLSSkyLightKeyEventAuthenticationMessageWithEventRecordPidVersion(record *SLSEventRecord, pid int32, version uint32) SLSSkyLightKeyEventAuthenticationMessage {
	instance := getSLSSkyLightKeyEventAuthenticationMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEventRecord:pid:version:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSSkyLightKeyEventAuthenticationMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEventRecord:pid:version:"), unsafe.Pointer(record), pid, version)
	return SLSSkyLightKeyEventAuthenticationMessageFromID(rv)
}

func NewSLSSkyLightKeyEventAuthenticationMessageWithMessageInitData(data *MessageInitData) SLSSkyLightKeyEventAuthenticationMessage {
	instance := getSLSSkyLightKeyEventAuthenticationMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMessageInitData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSSkyLightKeyEventAuthenticationMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMessageInitData:"), unsafe.Pointer(data))
	return SLSSkyLightKeyEventAuthenticationMessageFromID(rv)
}

func (s SLSSkyLightKeyEventAuthenticationMessage) CharCode() uint16 {
	rv := objc.SendIfResponds[uint16](s.ID, objc.Sel("charCode"))
	return rv
}
func (s SLSSkyLightKeyEventAuthenticationMessage) Repeat() int16 {
	rv := objc.SendIfResponds[int16](s.ID, objc.Sel("repeat"))
	return rv
}
