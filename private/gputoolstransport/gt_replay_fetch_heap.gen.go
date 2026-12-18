// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchHeap] class.
var (
	_GTReplayFetchHeapClass     GTReplayFetchHeapClass
	_GTReplayFetchHeapClassOnce sync.Once
)

func getGTReplayFetchHeapClass() GTReplayFetchHeapClass {
	_GTReplayFetchHeapClassOnce.Do(func() {
		_GTReplayFetchHeapClass = GTReplayFetchHeapClass{class: objc.GetClass("GTReplayFetchHeap")}
	})
	return _GTReplayFetchHeapClass
}

// GetGTReplayFetchHeapClass returns the class object for GTReplayFetchHeap.
func GetGTReplayFetchHeapClass() GTReplayFetchHeapClass {
	return getGTReplayFetchHeapClass()
}

type GTReplayFetchHeapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchHeapClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchHeapClass) Alloc() GTReplayFetchHeap {
	rv := objc.SendIfResponds[GTReplayFetchHeap](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchHeap.Range]
//   - [GTReplayFetchHeap.SetRange]
//   - [GTReplayFetchHeap.StreamRef]
//   - [GTReplayFetchHeap.SetStreamRef]
type GTReplayFetchHeap struct {
	GTReplayRequest
}

// GTReplayFetchHeapFromID constructs a [GTReplayFetchHeap] from an objc.ID.
func GTReplayFetchHeapFromID(id objc.ID) GTReplayFetchHeap {
	return GTReplayFetchHeap{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchHeap implements IGTReplayFetchHeap.
var _ IGTReplayFetchHeap = GTReplayFetchHeap{}

// An interface definition for the [GTReplayFetchHeap] class.
//
// # Methods
//
//   - [IGTReplayFetchHeap.Range]
//   - [IGTReplayFetchHeap.SetRange]
//   - [IGTReplayFetchHeap.StreamRef]
//   - [IGTReplayFetchHeap.SetStreamRef]
type IGTReplayFetchHeap interface {
	IGTReplayRequest

	// Topic: Methods

	Range() GTRange
	SetRange(value GTRange)
	StreamRef() uint64
	SetStreamRef(value uint64)
}

// Init initializes the instance.
func (g GTReplayFetchHeap) Init() GTReplayFetchHeap {
	rv := objc.SendIfResponds[GTReplayFetchHeap](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchHeap) Autorelease() GTReplayFetchHeap {
	rv := objc.SendIfResponds[GTReplayFetchHeap](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchHeap creates a new GTReplayFetchHeap instance.
func NewGTReplayFetchHeap() GTReplayFetchHeap {
	class := getGTReplayFetchHeapClass()
	rv := objc.SendIfResponds[GTReplayFetchHeap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchHeapNoRequestID() GTReplayFetchHeap {
	instance := getGTReplayFetchHeapClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchHeap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchHeapFromID(rv)
}

func NewGTReplayFetchHeapWithCoder(coder objectivec.IObject) GTReplayFetchHeap {
	instance := getGTReplayFetchHeapClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchHeap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchHeapFromID(rv)
}

func (g GTReplayFetchHeap) Range() GTRange {
	rv := objc.SendIfResponds[GTRange](g.ID, objc.Sel("range"))
	return GTRange(rv)
}
func (g GTReplayFetchHeap) SetRange(value GTRange) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRange:"), value)
}
func (g GTReplayFetchHeap) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayFetchHeap) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
