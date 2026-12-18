// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayDecodeAB] class.
var (
	_GTReplayDecodeABClass     GTReplayDecodeABClass
	_GTReplayDecodeABClassOnce sync.Once
)

func getGTReplayDecodeABClass() GTReplayDecodeABClass {
	_GTReplayDecodeABClassOnce.Do(func() {
		_GTReplayDecodeABClass = GTReplayDecodeABClass{class: objc.GetClass("GTReplayDecodeAB")}
	})
	return _GTReplayDecodeABClass
}

// GetGTReplayDecodeABClass returns the class object for GTReplayDecodeAB.
func GetGTReplayDecodeABClass() GTReplayDecodeABClass {
	return getGTReplayDecodeABClass()
}

type GTReplayDecodeABClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayDecodeABClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayDecodeABClass) Alloc() GTReplayDecodeAB {
	rv := objc.SendIfResponds[GTReplayDecodeAB](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayDecodeAB.Index]
//   - [GTReplayDecodeAB.SetIndex]
//   - [GTReplayDecodeAB.Type]
//   - [GTReplayDecodeAB.SetType]
type GTReplayDecodeAB struct {
	GTReplayRequest
}

// GTReplayDecodeABFromID constructs a [GTReplayDecodeAB] from an objc.ID.
func GTReplayDecodeABFromID(id objc.ID) GTReplayDecodeAB {
	return GTReplayDecodeAB{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayDecodeAB implements IGTReplayDecodeAB.
var _ IGTReplayDecodeAB = GTReplayDecodeAB{}

// An interface definition for the [GTReplayDecodeAB] class.
//
// # Methods
//
//   - [IGTReplayDecodeAB.Index]
//   - [IGTReplayDecodeAB.SetIndex]
//   - [IGTReplayDecodeAB.Type]
//   - [IGTReplayDecodeAB.SetType]
type IGTReplayDecodeAB interface {
	IGTReplayRequest

	// Topic: Methods

	Index() uint32
	SetIndex(value uint32)
	Type() uint16
	SetType(value uint16)
}

// Init initializes the instance.
func (g GTReplayDecodeAB) Init() GTReplayDecodeAB {
	rv := objc.SendIfResponds[GTReplayDecodeAB](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayDecodeAB) Autorelease() GTReplayDecodeAB {
	rv := objc.SendIfResponds[GTReplayDecodeAB](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayDecodeAB creates a new GTReplayDecodeAB instance.
func NewGTReplayDecodeAB() GTReplayDecodeAB {
	class := getGTReplayDecodeABClass()
	rv := objc.SendIfResponds[GTReplayDecodeAB](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayDecodeABNoRequestID() GTReplayDecodeAB {
	instance := getGTReplayDecodeABClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayDecodeAB{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayDecodeABFromID(rv)
}

func NewGTReplayDecodeABWithCoder(coder objectivec.IObject) GTReplayDecodeAB {
	instance := getGTReplayDecodeABClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayDecodeAB{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayDecodeABFromID(rv)
}

func (g GTReplayDecodeAB) Index() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("index"))
	return rv
}
func (g GTReplayDecodeAB) SetIndex(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndex:"), value)
}
func (g GTReplayDecodeAB) Type() uint16 {
	rv := objc.SendIfResponds[uint16](g.ID, objc.Sel("type"))
	return rv
}
func (g GTReplayDecodeAB) SetType(value uint16) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setType:"), value)
}
