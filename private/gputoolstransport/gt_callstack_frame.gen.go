// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCallstackFrame] class.
var (
	_GTCallstackFrameClass     GTCallstackFrameClass
	_GTCallstackFrameClassOnce sync.Once
)

func getGTCallstackFrameClass() GTCallstackFrameClass {
	_GTCallstackFrameClassOnce.Do(func() {
		_GTCallstackFrameClass = GTCallstackFrameClass{class: objc.GetClass("GTCallstackFrame")}
	})
	return _GTCallstackFrameClass
}

// GetGTCallstackFrameClass returns the class object for GTCallstackFrame.
func GetGTCallstackFrameClass() GTCallstackFrameClass {
	return getGTCallstackFrameClass()
}

type GTCallstackFrameClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCallstackFrameClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCallstackFrameClass) Alloc() GTCallstackFrame {
	rv := objc.SendIfResponds[GTCallstackFrame](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCallstackFrame.Column]
//   - [GTCallstackFrame.SetColumn]
//   - [GTCallstackFrame.EncodeWithCoder]
//   - [GTCallstackFrame.File]
//   - [GTCallstackFrame.SetFile]
//   - [GTCallstackFrame.FunctionName]
//   - [GTCallstackFrame.SetFunctionName]
//   - [GTCallstackFrame.Line]
//   - [GTCallstackFrame.SetLine]
//   - [GTCallstackFrame.InitWithCoder]
type GTCallstackFrame struct {
	objectivec.Object
}

// GTCallstackFrameFromID constructs a [GTCallstackFrame] from an objc.ID.
func GTCallstackFrameFromID(id objc.ID) GTCallstackFrame {
	return GTCallstackFrame{objectivec.Object{ID: id}}
}

// Ensure GTCallstackFrame implements IGTCallstackFrame.
var _ IGTCallstackFrame = GTCallstackFrame{}

// An interface definition for the [GTCallstackFrame] class.
//
// # Methods
//
//   - [IGTCallstackFrame.Column]
//   - [IGTCallstackFrame.SetColumn]
//   - [IGTCallstackFrame.EncodeWithCoder]
//   - [IGTCallstackFrame.File]
//   - [IGTCallstackFrame.SetFile]
//   - [IGTCallstackFrame.FunctionName]
//   - [IGTCallstackFrame.SetFunctionName]
//   - [IGTCallstackFrame.Line]
//   - [IGTCallstackFrame.SetLine]
//   - [IGTCallstackFrame.InitWithCoder]
type IGTCallstackFrame interface {
	objectivec.IObject

	// Topic: Methods

	Column() uint32
	SetColumn(value uint32)
	EncodeWithCoder(coder foundation.INSCoder)
	File() foundation.NSURL
	SetFile(value foundation.NSURL)
	FunctionName() string
	SetFunctionName(value string)
	Line() uint32
	SetLine(value uint32)
	InitWithCoder(coder foundation.INSCoder) GTCallstackFrame
}

// Init initializes the instance.
func (g GTCallstackFrame) Init() GTCallstackFrame {
	rv := objc.SendIfResponds[GTCallstackFrame](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCallstackFrame) Autorelease() GTCallstackFrame {
	rv := objc.SendIfResponds[GTCallstackFrame](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCallstackFrame creates a new GTCallstackFrame instance.
func NewGTCallstackFrame() GTCallstackFrame {
	class := getGTCallstackFrameClass()
	rv := objc.SendIfResponds[GTCallstackFrame](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCallstackFrameWithCoder(coder objectivec.IObject) GTCallstackFrame {
	instance := getGTCallstackFrameClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCallstackFrame{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCallstackFrameFromID(rv)
}

func (g GTCallstackFrame) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCallstackFrame) InitWithCoder(coder foundation.INSCoder) GTCallstackFrame {
	rv := objc.SendIfResponds[GTCallstackFrame](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCallstackFrameClass GTCallstackFrameClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCallstackFrameClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCallstackFrame) Column() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("column"))
	return rv
}
func (g GTCallstackFrame) SetColumn(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColumn:"), value)
}
func (g GTCallstackFrame) File() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("file"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTCallstackFrame) SetFile(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFile:"), value)
}
func (g GTCallstackFrame) FunctionName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("functionName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTCallstackFrame) SetFunctionName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFunctionName:"), objc.String(value))
}
func (g GTCallstackFrame) Line() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("line"))
	return rv
}
func (g GTCallstackFrame) SetLine(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLine:"), value)
}
