// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayQueryRasterMap] class.
var (
	_GTReplayQueryRasterMapClass     GTReplayQueryRasterMapClass
	_GTReplayQueryRasterMapClassOnce sync.Once
)

func getGTReplayQueryRasterMapClass() GTReplayQueryRasterMapClass {
	_GTReplayQueryRasterMapClassOnce.Do(func() {
		_GTReplayQueryRasterMapClass = GTReplayQueryRasterMapClass{class: objc.GetClass("GTReplayQueryRasterMap")}
	})
	return _GTReplayQueryRasterMapClass
}

// GetGTReplayQueryRasterMapClass returns the class object for GTReplayQueryRasterMap.
func GetGTReplayQueryRasterMapClass() GTReplayQueryRasterMapClass {
	return getGTReplayQueryRasterMapClass()
}

type GTReplayQueryRasterMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayQueryRasterMapClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayQueryRasterMapClass) Alloc() GTReplayQueryRasterMap {
	rv := objc.SendIfResponds[GTReplayQueryRasterMap](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayQueryRasterMap.DispatchUID]
//   - [GTReplayQueryRasterMap.SetDispatchUID]
//   - [GTReplayQueryRasterMap.StreamRef]
//   - [GTReplayQueryRasterMap.SetStreamRef]
type GTReplayQueryRasterMap struct {
	GTReplayRequest
}

// GTReplayQueryRasterMapFromID constructs a [GTReplayQueryRasterMap] from an objc.ID.
func GTReplayQueryRasterMapFromID(id objc.ID) GTReplayQueryRasterMap {
	return GTReplayQueryRasterMap{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayQueryRasterMap implements IGTReplayQueryRasterMap.
var _ IGTReplayQueryRasterMap = GTReplayQueryRasterMap{}

// An interface definition for the [GTReplayQueryRasterMap] class.
//
// # Methods
//
//   - [IGTReplayQueryRasterMap.DispatchUID]
//   - [IGTReplayQueryRasterMap.SetDispatchUID]
//   - [IGTReplayQueryRasterMap.StreamRef]
//   - [IGTReplayQueryRasterMap.SetStreamRef]
type IGTReplayQueryRasterMap interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
}

// Init initializes the instance.
func (g GTReplayQueryRasterMap) Init() GTReplayQueryRasterMap {
	rv := objc.SendIfResponds[GTReplayQueryRasterMap](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayQueryRasterMap) Autorelease() GTReplayQueryRasterMap {
	rv := objc.SendIfResponds[GTReplayQueryRasterMap](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayQueryRasterMap creates a new GTReplayQueryRasterMap instance.
func NewGTReplayQueryRasterMap() GTReplayQueryRasterMap {
	class := getGTReplayQueryRasterMapClass()
	rv := objc.SendIfResponds[GTReplayQueryRasterMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayQueryRasterMapNoRequestID() GTReplayQueryRasterMap {
	instance := getGTReplayQueryRasterMapClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayQueryRasterMapFromID(rv)
}

func NewGTReplayQueryRasterMapWithCoder(coder objectivec.IObject) GTReplayQueryRasterMap {
	instance := getGTReplayQueryRasterMapClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayQueryRasterMapFromID(rv)
}

func (g GTReplayQueryRasterMap) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayQueryRasterMap) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayQueryRasterMap) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayQueryRasterMap) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
