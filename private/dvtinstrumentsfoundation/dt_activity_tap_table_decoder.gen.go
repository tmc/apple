// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTActivityTapTableDecoder] class.
var (
	_DTActivityTapTableDecoderClass     DTActivityTapTableDecoderClass
	_DTActivityTapTableDecoderClassOnce sync.Once
)

func getDTActivityTapTableDecoderClass() DTActivityTapTableDecoderClass {
	_DTActivityTapTableDecoderClassOnce.Do(func() {
		_DTActivityTapTableDecoderClass = DTActivityTapTableDecoderClass{class: objc.GetClass("DTActivityTapTableDecoder")}
	})
	return _DTActivityTapTableDecoderClass
}

// GetDTActivityTapTableDecoderClass returns the class object for DTActivityTapTableDecoder.
func GetDTActivityTapTableDecoderClass() DTActivityTapTableDecoderClass {
	return getDTActivityTapTableDecoderClass()
}

type DTActivityTapTableDecoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTActivityTapTableDecoderClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTActivityTapTableDecoderClass) Alloc() DTActivityTapTableDecoder {
	rv := objc.SendIfResponds[DTActivityTapTableDecoder](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTActivityTapTableDecoder.AddData]
//   - [DTActivityTapTableDecoder.AddMemo]
//   - [DTActivityTapTableDecoder.Backtrace]
//   - [DTActivityTapTableDecoder.Category]
//   - [DTActivityTapTableDecoder.EventType]
//   - [DTActivityTapTableDecoder.Format]
//   - [DTActivityTapTableDecoder.Message]
//   - [DTActivityTapTableDecoder.MessageType]
//   - [DTActivityTapTableDecoder.Next]
//   - [DTActivityTapTableDecoder.Process]
//   - [DTActivityTapTableDecoder.ProcessImagePath]
//   - [DTActivityTapTableDecoder.ProcessName]
//   - [DTActivityTapTableDecoder.SenderImageName]
//   - [DTActivityTapTableDecoder.SenderImageOffset]
//   - [DTActivityTapTableDecoder.SenderImagePath]
//   - [DTActivityTapTableDecoder.SenderImageUUID]
//   - [DTActivityTapTableDecoder.SignpostEventType]
//   - [DTActivityTapTableDecoder.SignpostIdentifier]
//   - [DTActivityTapTableDecoder.SignpostName]
//   - [DTActivityTapTableDecoder.SignpostScope]
//   - [DTActivityTapTableDecoder.Subsystem]
//   - [DTActivityTapTableDecoder.Thread]
//   - [DTActivityTapTableDecoder.Time]
//   - [DTActivityTapTableDecoder.TimeZone]
//   - [DTActivityTapTableDecoder.UnixTimeInterval]
//   - [DTActivityTapTableDecoder.Failed]
//   - [DTActivityTapTableDecoder.IsOutOfData]
type DTActivityTapTableDecoder struct {
	objectivec.Object
}

// DTActivityTapTableDecoderFromID constructs a [DTActivityTapTableDecoder] from an objc.ID.
func DTActivityTapTableDecoderFromID(id objc.ID) DTActivityTapTableDecoder {
	return DTActivityTapTableDecoder{objectivec.Object{ID: id}}
}

// Ensure DTActivityTapTableDecoder implements IDTActivityTapTableDecoder.
var _ IDTActivityTapTableDecoder = DTActivityTapTableDecoder{}

// An interface definition for the [DTActivityTapTableDecoder] class.
//
// # Methods
//
//   - [IDTActivityTapTableDecoder.AddData]
//   - [IDTActivityTapTableDecoder.AddMemo]
//   - [IDTActivityTapTableDecoder.Backtrace]
//   - [IDTActivityTapTableDecoder.Category]
//   - [IDTActivityTapTableDecoder.EventType]
//   - [IDTActivityTapTableDecoder.Format]
//   - [IDTActivityTapTableDecoder.Message]
//   - [IDTActivityTapTableDecoder.MessageType]
//   - [IDTActivityTapTableDecoder.Next]
//   - [IDTActivityTapTableDecoder.Process]
//   - [IDTActivityTapTableDecoder.ProcessImagePath]
//   - [IDTActivityTapTableDecoder.ProcessName]
//   - [IDTActivityTapTableDecoder.SenderImageName]
//   - [IDTActivityTapTableDecoder.SenderImageOffset]
//   - [IDTActivityTapTableDecoder.SenderImagePath]
//   - [IDTActivityTapTableDecoder.SenderImageUUID]
//   - [IDTActivityTapTableDecoder.SignpostEventType]
//   - [IDTActivityTapTableDecoder.SignpostIdentifier]
//   - [IDTActivityTapTableDecoder.SignpostName]
//   - [IDTActivityTapTableDecoder.SignpostScope]
//   - [IDTActivityTapTableDecoder.Subsystem]
//   - [IDTActivityTapTableDecoder.Thread]
//   - [IDTActivityTapTableDecoder.Time]
//   - [IDTActivityTapTableDecoder.TimeZone]
//   - [IDTActivityTapTableDecoder.UnixTimeInterval]
//   - [IDTActivityTapTableDecoder.Failed]
//   - [IDTActivityTapTableDecoder.IsOutOfData]
type IDTActivityTapTableDecoder interface {
	objectivec.IObject

	// Topic: Methods

	AddData(data objectivec.IObject)
	AddMemo(memo objectivec.IObject)
	Backtrace() unsafe.Pointer
	Category() string
	EventType() int64
	Format() string
	Message() unsafe.Pointer
	MessageType() byte
	Next() bool
	Process() unsafe.Pointer
	ProcessImagePath() string
	ProcessName() string
	SenderImageName() string
	SenderImageOffset() uint64
	SenderImagePath() string
	SenderImageUUID() unsafe.Pointer
	SignpostEventType() byte
	SignpostIdentifier() uint64
	SignpostName() string
	SignpostScope() int64
	Subsystem() string
	Thread() unsafe.Pointer
	Time() uint64
	TimeZone() foundation.NSTimeZone
	UnixTimeInterval() float64
	Failed() bool
	IsOutOfData() bool
}

// Init initializes the instance.
func (d DTActivityTapTableDecoder) Init() DTActivityTapTableDecoder {
	rv := objc.SendIfResponds[DTActivityTapTableDecoder](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTActivityTapTableDecoder) Autorelease() DTActivityTapTableDecoder {
	rv := objc.SendIfResponds[DTActivityTapTableDecoder](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTActivityTapTableDecoder creates a new DTActivityTapTableDecoder instance.
func NewDTActivityTapTableDecoder() DTActivityTapTableDecoder {
	class := getDTActivityTapTableDecoderClass()
	rv := objc.SendIfResponds[DTActivityTapTableDecoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTActivityTapTableDecoder) AddData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addData:"), data)
}
func (d DTActivityTapTableDecoder) AddMemo(memo objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addMemo:"), memo)
}
func (d DTActivityTapTableDecoder) Next() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("next"))
	return rv
}

func (d DTActivityTapTableDecoder) Backtrace() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("backtrace"))
	return rv
}
func (d DTActivityTapTableDecoder) Category() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("category"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTapTableDecoder) EventType() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("eventType"))
	return rv
}
func (d DTActivityTapTableDecoder) Failed() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasFailed"))
	return rv
}
func (d DTActivityTapTableDecoder) Format() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("format"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTapTableDecoder) Message() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("message"))
	return rv
}
func (d DTActivityTapTableDecoder) MessageType() byte {
	rv := objc.SendIfResponds[byte](d.ID, objc.Sel("messageType"))
	return rv
}
func (d DTActivityTapTableDecoder) IsOutOfData() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isOutOfData"))
	return rv
}
func (d DTActivityTapTableDecoder) Process() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("process"))
	return rv
}
func (d DTActivityTapTableDecoder) ProcessImagePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTapTableDecoder) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTapTableDecoder) SenderImageName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("senderImageName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTapTableDecoder) SenderImageOffset() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("senderImageOffset"))
	return rv
}
func (d DTActivityTapTableDecoder) SenderImagePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("senderImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTapTableDecoder) SenderImageUUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("senderImageUUID"))
	return rv
}
func (d DTActivityTapTableDecoder) SignpostEventType() byte {
	rv := objc.SendIfResponds[byte](d.ID, objc.Sel("signpostEventType"))
	return rv
}
func (d DTActivityTapTableDecoder) SignpostIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("signpostIdentifier"))
	return rv
}
func (d DTActivityTapTableDecoder) SignpostName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("signpostName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTapTableDecoder) SignpostScope() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("signpostScope"))
	return rv
}
func (d DTActivityTapTableDecoder) Subsystem() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("subsystem"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTapTableDecoder) Thread() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("thread"))
	return rv
}
func (d DTActivityTapTableDecoder) Time() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("time"))
	return rv
}
func (d DTActivityTapTableDecoder) TimeZone() foundation.NSTimeZone {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("timeZone"))
	return foundation.NSTimeZoneFromID(objc.ID(rv))
}
func (d DTActivityTapTableDecoder) UnixTimeInterval() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("unixTimeInterval"))
	return rv
}
