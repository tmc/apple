// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMioTraceTrackLane] class.
var (
	_GTMioTraceTrackLaneClass     GTMioTraceTrackLaneClass
	_GTMioTraceTrackLaneClassOnce sync.Once
)

func getGTMioTraceTrackLaneClass() GTMioTraceTrackLaneClass {
	_GTMioTraceTrackLaneClassOnce.Do(func() {
		_GTMioTraceTrackLaneClass = GTMioTraceTrackLaneClass{class: objc.GetClass("GTMioTraceTrackLane")}
	})
	return _GTMioTraceTrackLaneClass
}

// GetGTMioTraceTrackLaneClass returns the class object for GTMioTraceTrackLane.
func GetGTMioTraceTrackLaneClass() GTMioTraceTrackLaneClass {
	return getGTMioTraceTrackLaneClass()
}

type GTMioTraceTrackLaneClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMioTraceTrackLaneClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMioTraceTrackLaneClass) Alloc() GTMioTraceTrackLane {
	rv := objc.SendIfResponds[GTMioTraceTrackLane](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMioTraceTrackLane.Add]
//   - [GTMioTraceTrackLane.IndexCount]
//   - [GTMioTraceTrackLane.Indexes]
//   - [GTMioTraceTrackLane.IsEmpty]
//   - [GTMioTraceTrackLane.LaneId]
//   - [GTMioTraceTrackLane.InitWithId]
type GTMioTraceTrackLane struct {
	objectivec.Object
}

// GTMioTraceTrackLaneFromID constructs a [GTMioTraceTrackLane] from an objc.ID.
func GTMioTraceTrackLaneFromID(id objc.ID) GTMioTraceTrackLane {
	return GTMioTraceTrackLane{objectivec.Object{ID: id}}
}

// Ensure GTMioTraceTrackLane implements IGTMioTraceTrackLane.
var _ IGTMioTraceTrackLane = GTMioTraceTrackLane{}

// An interface definition for the [GTMioTraceTrackLane] class.
//
// # Methods
//
//   - [IGTMioTraceTrackLane.Add]
//   - [IGTMioTraceTrackLane.IndexCount]
//   - [IGTMioTraceTrackLane.Indexes]
//   - [IGTMioTraceTrackLane.IsEmpty]
//   - [IGTMioTraceTrackLane.LaneId]
//   - [IGTMioTraceTrackLane.InitWithId]
type IGTMioTraceTrackLane interface {
	objectivec.IObject

	// Topic: Methods

	Add(add uint64)
	IndexCount() uint64
	Indexes() unsafe.Pointer
	IsEmpty() bool
	LaneId() int32
	InitWithId(id int32) GTMioTraceTrackLane
}

// Init initializes the instance.
func (g GTMioTraceTrackLane) Init() GTMioTraceTrackLane {
	rv := objc.SendIfResponds[GTMioTraceTrackLane](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMioTraceTrackLane) Autorelease() GTMioTraceTrackLane {
	rv := objc.SendIfResponds[GTMioTraceTrackLane](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMioTraceTrackLane creates a new GTMioTraceTrackLane instance.
func NewGTMioTraceTrackLane() GTMioTraceTrackLane {
	class := getGTMioTraceTrackLaneClass()
	rv := objc.SendIfResponds[GTMioTraceTrackLane](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMioTraceTrackLaneWithId(id int32) GTMioTraceTrackLane {
	instance := getGTMioTraceTrackLaneClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithId:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioTraceTrackLane{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithId:"), id)
	return GTMioTraceTrackLaneFromID(rv)
}

func (g GTMioTraceTrackLane) Add(add uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("add:"), add)
}
func (g GTMioTraceTrackLane) IsEmpty() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isEmpty"))
	return rv
}
func (g GTMioTraceTrackLane) InitWithId(id int32) GTMioTraceTrackLane {
	rv := objc.SendIfResponds[GTMioTraceTrackLane](g.ID, objc.Sel("initWithId:"), id)
	return rv
}

func (g GTMioTraceTrackLane) IndexCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("indexCount"))
	return rv
}
func (g GTMioTraceTrackLane) Indexes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("indexes"))
	return rv
}
func (g GTMioTraceTrackLane) LaneId() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("laneId"))
	return rv
}
