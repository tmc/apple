// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchThreadgroup] class.
var (
	_GTReplayFetchThreadgroupClass     GTReplayFetchThreadgroupClass
	_GTReplayFetchThreadgroupClassOnce sync.Once
)

func getGTReplayFetchThreadgroupClass() GTReplayFetchThreadgroupClass {
	_GTReplayFetchThreadgroupClassOnce.Do(func() {
		_GTReplayFetchThreadgroupClass = GTReplayFetchThreadgroupClass{class: objc.GetClass("GTReplayFetchThreadgroup")}
	})
	return _GTReplayFetchThreadgroupClass
}

// GetGTReplayFetchThreadgroupClass returns the class object for GTReplayFetchThreadgroup.
func GetGTReplayFetchThreadgroupClass() GTReplayFetchThreadgroupClass {
	return getGTReplayFetchThreadgroupClass()
}

type GTReplayFetchThreadgroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchThreadgroupClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchThreadgroupClass) Alloc() GTReplayFetchThreadgroup {
	rv := objc.SendIfResponds[GTReplayFetchThreadgroup](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchThreadgroup.DispatchUID]
//   - [GTReplayFetchThreadgroup.SetDispatchUID]
//   - [GTReplayFetchThreadgroup.Index]
//   - [GTReplayFetchThreadgroup.SetIndex]
type GTReplayFetchThreadgroup struct {
	GTReplayRequest
}

// GTReplayFetchThreadgroupFromID constructs a [GTReplayFetchThreadgroup] from an objc.ID.
func GTReplayFetchThreadgroupFromID(id objc.ID) GTReplayFetchThreadgroup {
	return GTReplayFetchThreadgroup{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchThreadgroup implements IGTReplayFetchThreadgroup.
var _ IGTReplayFetchThreadgroup = GTReplayFetchThreadgroup{}

// An interface definition for the [GTReplayFetchThreadgroup] class.
//
// # Methods
//
//   - [IGTReplayFetchThreadgroup.DispatchUID]
//   - [IGTReplayFetchThreadgroup.SetDispatchUID]
//   - [IGTReplayFetchThreadgroup.Index]
//   - [IGTReplayFetchThreadgroup.SetIndex]
type IGTReplayFetchThreadgroup interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	Index() uint32
	SetIndex(value uint32)
}

// Init initializes the instance.
func (g GTReplayFetchThreadgroup) Init() GTReplayFetchThreadgroup {
	rv := objc.SendIfResponds[GTReplayFetchThreadgroup](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchThreadgroup) Autorelease() GTReplayFetchThreadgroup {
	rv := objc.SendIfResponds[GTReplayFetchThreadgroup](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchThreadgroup creates a new GTReplayFetchThreadgroup instance.
func NewGTReplayFetchThreadgroup() GTReplayFetchThreadgroup {
	class := getGTReplayFetchThreadgroupClass()
	rv := objc.SendIfResponds[GTReplayFetchThreadgroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchThreadgroupNoRequestID() GTReplayFetchThreadgroup {
	instance := getGTReplayFetchThreadgroupClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchThreadgroupFromID(rv)
}

func NewGTReplayFetchThreadgroupWithCoder(coder objectivec.IObject) GTReplayFetchThreadgroup {
	instance := getGTReplayFetchThreadgroupClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchThreadgroupFromID(rv)
}

func (g GTReplayFetchThreadgroup) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayFetchThreadgroup) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayFetchThreadgroup) Index() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("index"))
	return rv
}
func (g GTReplayFetchThreadgroup) SetIndex(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndex:"), value)
}
