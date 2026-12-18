// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTFaultingEncoder] class.
var (
	_GTFaultingEncoderClass     GTFaultingEncoderClass
	_GTFaultingEncoderClassOnce sync.Once
)

func getGTFaultingEncoderClass() GTFaultingEncoderClass {
	_GTFaultingEncoderClassOnce.Do(func() {
		_GTFaultingEncoderClass = GTFaultingEncoderClass{class: objc.GetClass("GTFaultingEncoder")}
	})
	return _GTFaultingEncoderClass
}

// GetGTFaultingEncoderClass returns the class object for GTFaultingEncoder.
func GetGTFaultingEncoderClass() GTFaultingEncoderClass {
	return getGTFaultingEncoderClass()
}

type GTFaultingEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTFaultingEncoderClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTFaultingEncoderClass) Alloc() GTFaultingEncoder {
	rv := objc.SendIfResponds[GTFaultingEncoder](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTFaultingEncoder.CpuCallstackData]
//   - [GTFaultingEncoder.SetCpuCallstackData]
//   - [GTFaultingEncoder.CpuCallstackFramesNum]
//   - [GTFaultingEncoder.SetCpuCallstackFramesNum]
//   - [GTFaultingEncoder.EncodeWithCoder]
//   - [GTFaultingEncoder.MetalLogMessage]
//   - [GTFaultingEncoder.SetMetalLogMessage]
//   - [GTFaultingEncoder.InitWithCoder]
type GTFaultingEncoder struct {
	objectivec.Object
}

// GTFaultingEncoderFromID constructs a [GTFaultingEncoder] from an objc.ID.
func GTFaultingEncoderFromID(id objc.ID) GTFaultingEncoder {
	return GTFaultingEncoder{objectivec.Object{ID: id}}
}

// Ensure GTFaultingEncoder implements IGTFaultingEncoder.
var _ IGTFaultingEncoder = GTFaultingEncoder{}

// An interface definition for the [GTFaultingEncoder] class.
//
// # Methods
//
//   - [IGTFaultingEncoder.CpuCallstackData]
//   - [IGTFaultingEncoder.SetCpuCallstackData]
//   - [IGTFaultingEncoder.CpuCallstackFramesNum]
//   - [IGTFaultingEncoder.SetCpuCallstackFramesNum]
//   - [IGTFaultingEncoder.EncodeWithCoder]
//   - [IGTFaultingEncoder.MetalLogMessage]
//   - [IGTFaultingEncoder.SetMetalLogMessage]
//   - [IGTFaultingEncoder.InitWithCoder]
type IGTFaultingEncoder interface {
	objectivec.IObject

	// Topic: Methods

	CpuCallstackData() foundation.NSData
	SetCpuCallstackData(value foundation.NSData)
	CpuCallstackFramesNum() uint32
	SetCpuCallstackFramesNum(value uint32)
	EncodeWithCoder(coder foundation.INSCoder)
	MetalLogMessage() string
	SetMetalLogMessage(value string)
	InitWithCoder(coder foundation.INSCoder) GTFaultingEncoder
}

// Init initializes the instance.
func (g GTFaultingEncoder) Init() GTFaultingEncoder {
	rv := objc.SendIfResponds[GTFaultingEncoder](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTFaultingEncoder) Autorelease() GTFaultingEncoder {
	rv := objc.SendIfResponds[GTFaultingEncoder](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTFaultingEncoder creates a new GTFaultingEncoder instance.
func NewGTFaultingEncoder() GTFaultingEncoder {
	class := getGTFaultingEncoderClass()
	rv := objc.SendIfResponds[GTFaultingEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTFaultingEncoderWithCoder(coder objectivec.IObject) GTFaultingEncoder {
	instance := getGTFaultingEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTFaultingEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTFaultingEncoderFromID(rv)
}

func (g GTFaultingEncoder) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTFaultingEncoder) InitWithCoder(coder foundation.INSCoder) GTFaultingEncoder {
	rv := objc.SendIfResponds[GTFaultingEncoder](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTFaultingEncoderClass GTFaultingEncoderClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTFaultingEncoderClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTFaultingEncoder) CpuCallstackData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("cpuCallstackData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTFaultingEncoder) SetCpuCallstackData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCpuCallstackData:"), value)
}
func (g GTFaultingEncoder) CpuCallstackFramesNum() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("cpuCallstackFramesNum"))
	return rv
}
func (g GTFaultingEncoder) SetCpuCallstackFramesNum(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCpuCallstackFramesNum:"), value)
}
func (g GTFaultingEncoder) MetalLogMessage() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("metalLogMessage"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTFaultingEncoder) SetMetalLogMessage(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMetalLogMessage:"), objc.String(value))
}
