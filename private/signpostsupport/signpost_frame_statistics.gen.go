// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostFrameStatistics] class.
var (
	_SignpostFrameStatisticsClass     SignpostFrameStatisticsClass
	_SignpostFrameStatisticsClassOnce sync.Once
)

func getSignpostFrameStatisticsClass() SignpostFrameStatisticsClass {
	_SignpostFrameStatisticsClassOnce.Do(func() {
		_SignpostFrameStatisticsClass = SignpostFrameStatisticsClass{class: objc.GetClass("SignpostFrameStatistics")}
	})
	return _SignpostFrameStatisticsClass
}

// GetSignpostFrameStatisticsClass returns the class object for SignpostFrameStatistics.
func GetSignpostFrameStatisticsClass() SignpostFrameStatisticsClass {
	return getSignpostFrameStatisticsClass()
}

type SignpostFrameStatisticsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostFrameStatisticsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostFrameStatisticsClass) Alloc() SignpostFrameStatistics {
	rv := objc.SendIfResponds[SignpostFrameStatistics](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostFrameStatistics.DictionaryRepresentation]
//   - [SignpostFrameStatistics.JsonDescription]
//   - [SignpostFrameStatistics.UpdateTime]
//   - [SignpostFrameStatistics.RenderTime]
//   - [SignpostFrameStatistics.GpuTime]
//   - [SignpostFrameStatistics.RenderAndGPUTime]
//   - [SignpostFrameStatistics.OffscreenPassCount]
//   - [SignpostFrameStatistics.Hash]
//   - [SignpostFrameStatistics.Superclass]
//   - [SignpostFrameStatistics.Description]
//   - [SignpostFrameStatistics.DebugDescription]
type SignpostFrameStatistics struct {
	objectivec.Object
}

// SignpostFrameStatisticsFromID constructs a [SignpostFrameStatistics] from an objc.ID.
func SignpostFrameStatisticsFromID(id objc.ID) SignpostFrameStatistics {
	return SignpostFrameStatistics{objectivec.Object{ID: id}}
}

// Ensure SignpostFrameStatistics implements ISignpostFrameStatistics.
var _ ISignpostFrameStatistics = SignpostFrameStatistics{}

// An interface definition for the [SignpostFrameStatistics] class.
//
// # Methods
//
//   - [ISignpostFrameStatistics.DictionaryRepresentation]
//   - [ISignpostFrameStatistics.JsonDescription]
//   - [ISignpostFrameStatistics.UpdateTime]
//   - [ISignpostFrameStatistics.RenderTime]
//   - [ISignpostFrameStatistics.GpuTime]
//   - [ISignpostFrameStatistics.RenderAndGPUTime]
//   - [ISignpostFrameStatistics.OffscreenPassCount]
//   - [ISignpostFrameStatistics.Hash]
//   - [ISignpostFrameStatistics.Superclass]
//   - [ISignpostFrameStatistics.Description]
//   - [ISignpostFrameStatistics.DebugDescription]
type ISignpostFrameStatistics interface {
	objectivec.IObject

	// Topic: Methods

	DictionaryRepresentation() objectivec.IObject
	JsonDescription(description uint64) objectivec.IObject
	UpdateTime() ISignpostSupportValueStats
	RenderTime() ISignpostSupportValueStats
	GpuTime() ISignpostSupportValueStats
	RenderAndGPUTime() ISignpostSupportValueStats
	OffscreenPassCount() ISignpostSupportValueStats
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (s SignpostFrameStatistics) Init() SignpostFrameStatistics {
	rv := objc.SendIfResponds[SignpostFrameStatistics](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostFrameStatistics) Autorelease() SignpostFrameStatistics {
	rv := objc.SendIfResponds[SignpostFrameStatistics](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostFrameStatistics creates a new SignpostFrameStatistics instance.
func NewSignpostFrameStatistics() SignpostFrameStatistics {
	class := getSignpostFrameStatisticsClass()
	rv := objc.SendIfResponds[SignpostFrameStatistics](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostFrameStatistics) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SignpostFrameStatistics) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}

func (s SignpostFrameStatistics) UpdateTime() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("updateTime"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SignpostFrameStatistics) RenderTime() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("renderTime"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SignpostFrameStatistics) GpuTime() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gpuTime"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SignpostFrameStatistics) RenderAndGPUTime() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("renderAndGPUTime"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SignpostFrameStatistics) OffscreenPassCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("offscreenPassCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SignpostFrameStatistics) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SignpostFrameStatistics) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SignpostFrameStatistics) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostFrameStatistics) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
