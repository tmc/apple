// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TrackSelectionManagerDataSource] class.
var (
	_TrackSelectionManagerDataSourceClass     TrackSelectionManagerDataSourceClass
	_TrackSelectionManagerDataSourceClassOnce sync.Once
)

func getTrackSelectionManagerDataSourceClass() TrackSelectionManagerDataSourceClass {
	_TrackSelectionManagerDataSourceClassOnce.Do(func() {
		_TrackSelectionManagerDataSourceClass = TrackSelectionManagerDataSourceClass{class: objc.GetClass("_TtCC10GTTimeline21GTTimelineBaseElement31TrackSelectionManagerDataSource")}
	})
	return _TrackSelectionManagerDataSourceClass
}

// GetTrackSelectionManagerDataSourceClass returns the class object for _TtCC10GTTimeline21GTTimelineBaseElement31TrackSelectionManagerDataSource.
func GetTrackSelectionManagerDataSourceClass() TrackSelectionManagerDataSourceClass {
	return getTrackSelectionManagerDataSourceClass()
}

type TrackSelectionManagerDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TrackSelectionManagerDataSourceClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TrackSelectionManagerDataSourceClass) Alloc() TrackSelectionManagerDataSource {
	rv := objc.SendIfResponds[TrackSelectionManagerDataSource](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

type TrackSelectionManagerDataSource struct {
	objectivec.Object
}

// TrackSelectionManagerDataSourceFromID constructs a [TrackSelectionManagerDataSource] from an objc.ID.
func TrackSelectionManagerDataSourceFromID(id objc.ID) TrackSelectionManagerDataSource {
	return TrackSelectionManagerDataSource{objectivec.Object{ID: id}}
}

// NOTE: TrackSelectionManagerDataSource struct embeds objectivec.Object (parent type unavailable) but
// ITrackSelectionManagerDataSource embeds the parent interface; skip compile-time assertion.

// An interface definition for the [TrackSelectionManagerDataSource] class.
type ITrackSelectionManagerDataSource interface {
	objectivec.IObject
}

// Init initializes the instance.
func (t TrackSelectionManagerDataSource) Init() TrackSelectionManagerDataSource {
	rv := objc.SendIfResponds[TrackSelectionManagerDataSource](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TrackSelectionManagerDataSource) Autorelease() TrackSelectionManagerDataSource {
	rv := objc.SendIfResponds[TrackSelectionManagerDataSource](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewTrackSelectionManagerDataSource creates a new TrackSelectionManagerDataSource instance.
func NewTrackSelectionManagerDataSource() TrackSelectionManagerDataSource {
	class := getTrackSelectionManagerDataSourceClass()
	rv := objc.SendIfResponds[TrackSelectionManagerDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}
