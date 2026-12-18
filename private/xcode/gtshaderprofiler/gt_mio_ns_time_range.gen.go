// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMioNSTimeRange] class.
var (
	_GTMioNSTimeRangeClass     GTMioNSTimeRangeClass
	_GTMioNSTimeRangeClassOnce sync.Once
)

func getGTMioNSTimeRangeClass() GTMioNSTimeRangeClass {
	_GTMioNSTimeRangeClassOnce.Do(func() {
		_GTMioNSTimeRangeClass = GTMioNSTimeRangeClass{class: objc.GetClass("GTMioNSTimeRange")}
	})
	return _GTMioNSTimeRangeClass
}

// GetGTMioNSTimeRangeClass returns the class object for GTMioNSTimeRange.
func GetGTMioNSTimeRangeClass() GTMioNSTimeRangeClass {
	return getGTMioNSTimeRangeClass()
}

type GTMioNSTimeRangeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMioNSTimeRangeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMioNSTimeRangeClass) Alloc() GTMioNSTimeRange {
	rv := objc.SendIfResponds[GTMioNSTimeRange](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMioNSTimeRange.Begin]
//   - [GTMioNSTimeRange.SetBegin]
//   - [GTMioNSTimeRange.End]
//   - [GTMioNSTimeRange.SetEnd]
//   - [GTMioNSTimeRange.Join]
//   - [GTMioNSTimeRange.Overlaps]
//   - [GTMioNSTimeRange.InitEnd]
type GTMioNSTimeRange struct {
	objectivec.Object
}

// GTMioNSTimeRangeFromID constructs a [GTMioNSTimeRange] from an objc.ID.
func GTMioNSTimeRangeFromID(id objc.ID) GTMioNSTimeRange {
	return GTMioNSTimeRange{objectivec.Object{ID: id}}
}

// Ensure GTMioNSTimeRange implements IGTMioNSTimeRange.
var _ IGTMioNSTimeRange = GTMioNSTimeRange{}

// An interface definition for the [GTMioNSTimeRange] class.
//
// # Methods
//
//   - [IGTMioNSTimeRange.Begin]
//   - [IGTMioNSTimeRange.SetBegin]
//   - [IGTMioNSTimeRange.End]
//   - [IGTMioNSTimeRange.SetEnd]
//   - [IGTMioNSTimeRange.Join]
//   - [IGTMioNSTimeRange.Overlaps]
//   - [IGTMioNSTimeRange.InitEnd]
type IGTMioNSTimeRange interface {
	objectivec.IObject

	// Topic: Methods

	Begin() uint64
	SetBegin(value uint64)
	End() uint64
	SetEnd(value uint64)
	Join(join objectivec.IObject)
	Overlaps(overlaps objectivec.IObject) bool
	InitEnd(init_ uint64, end uint64) GTMioNSTimeRange
}

// Init initializes the instance.
func (g GTMioNSTimeRange) Init() GTMioNSTimeRange {
	rv := objc.SendIfResponds[GTMioNSTimeRange](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMioNSTimeRange) Autorelease() GTMioNSTimeRange {
	rv := objc.SendIfResponds[GTMioNSTimeRange](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMioNSTimeRange creates a new GTMioNSTimeRange instance.
func NewGTMioNSTimeRange() GTMioNSTimeRange {
	class := getGTMioNSTimeRangeClass()
	rv := objc.SendIfResponds[GTMioNSTimeRange](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMioNSTimeRangeEnd(init_ uint64, end uint64) GTMioNSTimeRange {
	instance := getGTMioNSTimeRangeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init:end:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioNSTimeRange{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:end:"), init_, end)
	return GTMioNSTimeRangeFromID(rv)
}

func (g GTMioNSTimeRange) Join(join objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("join:"), join)
}
func (g GTMioNSTimeRange) Overlaps(overlaps objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("overlaps:"), overlaps)
	return rv
}
func (g GTMioNSTimeRange) InitEnd(init_ uint64, end uint64) GTMioNSTimeRange {
	rv := objc.SendIfResponds[GTMioNSTimeRange](g.ID, objc.Sel("init:end:"), init_, end)
	return rv
}

func (g GTMioNSTimeRange) Begin() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("begin"))
	return rv
}
func (g GTMioNSTimeRange) SetBegin(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBegin:"), value)
}
func (g GTMioNSTimeRange) End() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("end"))
	return rv
}
func (g GTMioNSTimeRange) SetEnd(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnd:"), value)
}
