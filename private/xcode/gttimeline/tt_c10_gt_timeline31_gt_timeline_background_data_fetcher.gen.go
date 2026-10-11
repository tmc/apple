// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineBackgroundDataFetcher] class.
var (
	_GTTimelineBackgroundDataFetcherClass     GTTimelineBackgroundDataFetcherClass
	_GTTimelineBackgroundDataFetcherClassOnce sync.Once
)

func getGTTimelineBackgroundDataFetcherClass() GTTimelineBackgroundDataFetcherClass {
	_GTTimelineBackgroundDataFetcherClassOnce.Do(func() {
		_GTTimelineBackgroundDataFetcherClass = GTTimelineBackgroundDataFetcherClass{class: objc.GetClass("_TtC10GTTimeline31GTTimelineBackgroundDataFetcher")}
	})
	return _GTTimelineBackgroundDataFetcherClass
}

// GetGTTimelineBackgroundDataFetcherClass returns the class object for _TtC10GTTimeline31GTTimelineBackgroundDataFetcher.
func GetGTTimelineBackgroundDataFetcherClass() GTTimelineBackgroundDataFetcherClass {
	return getGTTimelineBackgroundDataFetcherClass()
}

type GTTimelineBackgroundDataFetcherClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineBackgroundDataFetcherClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineBackgroundDataFetcherClass) Alloc() GTTimelineBackgroundDataFetcher {
	rv := objc.SendIfResponds[GTTimelineBackgroundDataFetcher](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineBackgroundDataFetcher struct {
	objectivec.Object
}

// GTTimelineBackgroundDataFetcherFromID constructs a [GTTimelineBackgroundDataFetcher] from an objc.ID.
func GTTimelineBackgroundDataFetcherFromID(id objc.ID) GTTimelineBackgroundDataFetcher {
	return GTTimelineBackgroundDataFetcher{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineBackgroundDataFetcher struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineBackgroundDataFetcher embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineBackgroundDataFetcher] class.
type IGTTimelineBackgroundDataFetcher interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineBackgroundDataFetcher) Init() GTTimelineBackgroundDataFetcher {
	rv := objc.SendIfResponds[GTTimelineBackgroundDataFetcher](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineBackgroundDataFetcher) Autorelease() GTTimelineBackgroundDataFetcher {
	rv := objc.SendIfResponds[GTTimelineBackgroundDataFetcher](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineBackgroundDataFetcher creates a new GTTimelineBackgroundDataFetcher instance.
func NewGTTimelineBackgroundDataFetcher() GTTimelineBackgroundDataFetcher {
	class := getGTTimelineBackgroundDataFetcherClass()
	rv := objc.SendIfResponds[GTTimelineBackgroundDataFetcher](objc.ID(class.class), objc.Sel("new"))
	return rv
}
