// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCommandBufferIssue] class.
var (
	_GTCommandBufferIssueClass     GTCommandBufferIssueClass
	_GTCommandBufferIssueClassOnce sync.Once
)

func getGTCommandBufferIssueClass() GTCommandBufferIssueClass {
	_GTCommandBufferIssueClassOnce.Do(func() {
		_GTCommandBufferIssueClass = GTCommandBufferIssueClass{class: objc.GetClass("GTCommandBufferIssue")}
	})
	return _GTCommandBufferIssueClass
}

// GetGTCommandBufferIssueClass returns the class object for GTCommandBufferIssue.
func GetGTCommandBufferIssueClass() GTCommandBufferIssueClass {
	return getGTCommandBufferIssueClass()
}

type GTCommandBufferIssueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCommandBufferIssueClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCommandBufferIssueClass) Alloc() GTCommandBufferIssue {
	rv := objc.SendIfResponds[GTCommandBufferIssue](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCommandBufferIssue.CommandBufferCommitCallstackData]
//   - [GTCommandBufferIssue.SetCommandBufferCommitCallstackData]
//   - [GTCommandBufferIssue.CommandBufferCommitCallstackFramesNum]
//   - [GTCommandBufferIssue.SetCommandBufferCommitCallstackFramesNum]
//   - [GTCommandBufferIssue.EncodeWithCoder]
//   - [GTCommandBufferIssue.FaultingEncoders]
//   - [GTCommandBufferIssue.SetFaultingEncoders]
//   - [GTCommandBufferIssue.MetalLogMessage]
//   - [GTCommandBufferIssue.SetMetalLogMessage]
//   - [GTCommandBufferIssue.InitWithCoder]
type GTCommandBufferIssue struct {
	objectivec.Object
}

// GTCommandBufferIssueFromID constructs a [GTCommandBufferIssue] from an objc.ID.
func GTCommandBufferIssueFromID(id objc.ID) GTCommandBufferIssue {
	return GTCommandBufferIssue{objectivec.Object{ID: id}}
}

// Ensure GTCommandBufferIssue implements IGTCommandBufferIssue.
var _ IGTCommandBufferIssue = GTCommandBufferIssue{}

// An interface definition for the [GTCommandBufferIssue] class.
//
// # Methods
//
//   - [IGTCommandBufferIssue.CommandBufferCommitCallstackData]
//   - [IGTCommandBufferIssue.SetCommandBufferCommitCallstackData]
//   - [IGTCommandBufferIssue.CommandBufferCommitCallstackFramesNum]
//   - [IGTCommandBufferIssue.SetCommandBufferCommitCallstackFramesNum]
//   - [IGTCommandBufferIssue.EncodeWithCoder]
//   - [IGTCommandBufferIssue.FaultingEncoders]
//   - [IGTCommandBufferIssue.SetFaultingEncoders]
//   - [IGTCommandBufferIssue.MetalLogMessage]
//   - [IGTCommandBufferIssue.SetMetalLogMessage]
//   - [IGTCommandBufferIssue.InitWithCoder]
type IGTCommandBufferIssue interface {
	objectivec.IObject

	// Topic: Methods

	CommandBufferCommitCallstackData() foundation.NSData
	SetCommandBufferCommitCallstackData(value foundation.NSData)
	CommandBufferCommitCallstackFramesNum() uint32
	SetCommandBufferCommitCallstackFramesNum(value uint32)
	EncodeWithCoder(coder foundation.INSCoder)
	FaultingEncoders() foundation.INSArray
	SetFaultingEncoders(value foundation.INSArray)
	MetalLogMessage() string
	SetMetalLogMessage(value string)
	InitWithCoder(coder foundation.INSCoder) GTCommandBufferIssue
}

// Init initializes the instance.
func (g GTCommandBufferIssue) Init() GTCommandBufferIssue {
	rv := objc.SendIfResponds[GTCommandBufferIssue](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCommandBufferIssue) Autorelease() GTCommandBufferIssue {
	rv := objc.SendIfResponds[GTCommandBufferIssue](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCommandBufferIssue creates a new GTCommandBufferIssue instance.
func NewGTCommandBufferIssue() GTCommandBufferIssue {
	class := getGTCommandBufferIssueClass()
	rv := objc.SendIfResponds[GTCommandBufferIssue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCommandBufferIssueWithCoder(coder objectivec.IObject) GTCommandBufferIssue {
	instance := getGTCommandBufferIssueClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCommandBufferIssue{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCommandBufferIssueFromID(rv)
}

func (g GTCommandBufferIssue) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCommandBufferIssue) InitWithCoder(coder foundation.INSCoder) GTCommandBufferIssue {
	rv := objc.SendIfResponds[GTCommandBufferIssue](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCommandBufferIssueClass GTCommandBufferIssueClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCommandBufferIssueClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCommandBufferIssue) CommandBufferCommitCallstackData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commandBufferCommitCallstackData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTCommandBufferIssue) SetCommandBufferCommitCallstackData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCommandBufferCommitCallstackData:"), value)
}
func (g GTCommandBufferIssue) CommandBufferCommitCallstackFramesNum() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("commandBufferCommitCallstackFramesNum"))
	return rv
}
func (g GTCommandBufferIssue) SetCommandBufferCommitCallstackFramesNum(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCommandBufferCommitCallstackFramesNum:"), value)
}
func (g GTCommandBufferIssue) FaultingEncoders() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("faultingEncoders"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTCommandBufferIssue) SetFaultingEncoders(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFaultingEncoders:"), value)
}
func (g GTCommandBufferIssue) MetalLogMessage() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("metalLogMessage"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTCommandBufferIssue) SetMetalLogMessage(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMetalLogMessage:"), objc.String(value))
}
