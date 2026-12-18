// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMLRawStats] class.
var (
	_SSCAMLRawStatsClass     SSCAMLRawStatsClass
	_SSCAMLRawStatsClassOnce sync.Once
)

func getSSCAMLRawStatsClass() SSCAMLRawStatsClass {
	_SSCAMLRawStatsClassOnce.Do(func() {
		_SSCAMLRawStatsClass = SSCAMLRawStatsClass{class: objc.GetClass("SSCAMLRawStats")}
	})
	return _SSCAMLRawStatsClass
}

// GetSSCAMLRawStatsClass returns the class object for SSCAMLRawStats.
func GetSSCAMLRawStatsClass() SSCAMLRawStatsClass {
	return getSSCAMLRawStatsClass()
}

type SSCAMLRawStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMLRawStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMLRawStatsClass) Alloc() SSCAMLRawStats {
	rv := objc.SendIfResponds[SSCAMLRawStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMLRawStats.Average]
//   - [SSCAMLRawStats.Count]
//   - [SSCAMLRawStats.DictionaryRepresentation]
//   - [SSCAMLRawStats.JsonDescription]
//   - [SSCAMLRawStats.Max]
//   - [SSCAMLRawStats.Min]
//   - [SSCAMLRawStats.Stddev]
//   - [SSCAMLRawStats.Total]
//   - [SSCAMLRawStats.Unit]
//   - [SSCAMLRawStats.InitWithCountTotalMinMaxStddevUnit]
//   - [SSCAMLRawStats.InitWithMeasuredValue]
//   - [SSCAMLRawStats.DebugDescription]
//   - [SSCAMLRawStats.Description]
//   - [SSCAMLRawStats.Hash]
//   - [SSCAMLRawStats.Superclass]
type SSCAMLRawStats struct {
	objectivec.Object
}

// SSCAMLRawStatsFromID constructs a [SSCAMLRawStats] from an objc.ID.
func SSCAMLRawStatsFromID(id objc.ID) SSCAMLRawStats {
	return SSCAMLRawStats{objectivec.Object{ID: id}}
}

// Ensure SSCAMLRawStats implements ISSCAMLRawStats.
var _ ISSCAMLRawStats = SSCAMLRawStats{}

// An interface definition for the [SSCAMLRawStats] class.
//
// # Methods
//
//   - [ISSCAMLRawStats.Average]
//   - [ISSCAMLRawStats.Count]
//   - [ISSCAMLRawStats.DictionaryRepresentation]
//   - [ISSCAMLRawStats.JsonDescription]
//   - [ISSCAMLRawStats.Max]
//   - [ISSCAMLRawStats.Min]
//   - [ISSCAMLRawStats.Stddev]
//   - [ISSCAMLRawStats.Total]
//   - [ISSCAMLRawStats.Unit]
//   - [ISSCAMLRawStats.InitWithCountTotalMinMaxStddevUnit]
//   - [ISSCAMLRawStats.InitWithMeasuredValue]
//   - [ISSCAMLRawStats.DebugDescription]
//   - [ISSCAMLRawStats.Description]
//   - [ISSCAMLRawStats.Hash]
//   - [ISSCAMLRawStats.Superclass]
type ISSCAMLRawStats interface {
	objectivec.IObject

	// Topic: Methods

	Average() float64
	Count() uint64
	DictionaryRepresentation() objectivec.IObject
	JsonDescription(description uint64) objectivec.IObject
	Max() float64
	Min() float64
	Stddev() float64
	Total() float64
	Unit() string
	InitWithCountTotalMinMaxStddevUnit(count uint64, total float64, min float64, max float64, stddev float64, unit objectivec.IObject) SSCAMLRawStats
	InitWithMeasuredValue(value objectivec.IObject) SSCAMLRawStats
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCAMLRawStats) Init() SSCAMLRawStats {
	rv := objc.SendIfResponds[SSCAMLRawStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMLRawStats) Autorelease() SSCAMLRawStats {
	rv := objc.SendIfResponds[SSCAMLRawStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMLRawStats creates a new SSCAMLRawStats instance.
func NewSSCAMLRawStats() SSCAMLRawStats {
	class := getSSCAMLRawStatsClass()
	rv := objc.SendIfResponds[SSCAMLRawStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMLRawStatsWithCountTotalMinMaxStddevUnit(count uint64, total float64, min float64, max float64, stddev float64, unit objectivec.IObject) SSCAMLRawStats {
	instance := getSSCAMLRawStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCount:total:min:max:stddev:unit:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMLRawStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCount:total:min:max:stddev:unit:"), count, total, min, max, stddev, unit)
	return SSCAMLRawStatsFromID(rv)
}

func NewSSCAMLRawStatsWithMeasuredValue(value objectivec.IObject) SSCAMLRawStats {
	instance := getSSCAMLRawStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMeasuredValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMLRawStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMeasuredValue:"), value)
	return SSCAMLRawStatsFromID(rv)
}

func (s SSCAMLRawStats) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMLRawStats) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMLRawStats) InitWithCountTotalMinMaxStddevUnit(count uint64, total float64, min float64, max float64, stddev float64, unit objectivec.IObject) SSCAMLRawStats {
	rv := objc.SendIfResponds[SSCAMLRawStats](s.ID, objc.Sel("initWithCount:total:min:max:stddev:unit:"), count, total, min, max, stddev, unit)
	return rv
}
func (s SSCAMLRawStats) InitWithMeasuredValue(value objectivec.IObject) SSCAMLRawStats {
	rv := objc.SendIfResponds[SSCAMLRawStats](s.ID, objc.Sel("initWithMeasuredValue:"), value)
	return rv
}

func (s SSCAMLRawStats) Average() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("average"))
	return rv
}
func (s SSCAMLRawStats) Count() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("count"))
	return rv
}
func (s SSCAMLRawStats) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMLRawStats) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMLRawStats) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMLRawStats) Max() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("max"))
	return rv
}
func (s SSCAMLRawStats) Min() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("min"))
	return rv
}
func (s SSCAMLRawStats) Stddev() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("stddev"))
	return rv
}
func (s SSCAMLRawStats) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCAMLRawStats) Total() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("total"))
	return rv
}
func (s SSCAMLRawStats) Unit() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("unit"))
	return foundation.NSStringFromID(rv).String()
}
