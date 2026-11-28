// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineBackgroundDataFetcher] class.
var (
	_GTTimelineGTTimelineBackgroundDataFetcherClass     GTTimelineGTTimelineBackgroundDataFetcherClass
	_GTTimelineGTTimelineBackgroundDataFetcherClassOnce sync.Once
)

func getGTTimelineGTTimelineBackgroundDataFetcherClass() GTTimelineGTTimelineBackgroundDataFetcherClass {
	_GTTimelineGTTimelineBackgroundDataFetcherClassOnce.Do(func() {
		_GTTimelineGTTimelineBackgroundDataFetcherClass = GTTimelineGTTimelineBackgroundDataFetcherClass{class: objc.GetClass("GTTimeline.GTTimelineBackgroundDataFetcher")}
	})
	return _GTTimelineGTTimelineBackgroundDataFetcherClass
}

// GetGTTimelineGTTimelineBackgroundDataFetcherClass returns the class object for GTTimeline.GTTimelineBackgroundDataFetcher.
func GetGTTimelineGTTimelineBackgroundDataFetcherClass() GTTimelineGTTimelineBackgroundDataFetcherClass {
	return getGTTimelineGTTimelineBackgroundDataFetcherClass()
}

type GTTimelineGTTimelineBackgroundDataFetcherClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineBackgroundDataFetcherClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineBackgroundDataFetcherClass) Alloc() GTTimelineGTTimelineBackgroundDataFetcher {
	rv := objc.SendIfResponds[GTTimelineGTTimelineBackgroundDataFetcher](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineBackgroundDataFetcher struct {
	objectivec.Object
}

// GTTimelineGTTimelineBackgroundDataFetcherFromID constructs a [GTTimelineGTTimelineBackgroundDataFetcher] from an objc.ID.
func GTTimelineGTTimelineBackgroundDataFetcherFromID(id objc.ID) GTTimelineGTTimelineBackgroundDataFetcher {
	return GTTimelineGTTimelineBackgroundDataFetcher{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineBackgroundDataFetcher implements IGTTimelineGTTimelineBackgroundDataFetcher.
var _ IGTTimelineGTTimelineBackgroundDataFetcher = GTTimelineGTTimelineBackgroundDataFetcher{}

// An interface definition for the [GTTimelineGTTimelineBackgroundDataFetcher] class.
type IGTTimelineGTTimelineBackgroundDataFetcher interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineBackgroundDataFetcher) Autorelease() GTTimelineGTTimelineBackgroundDataFetcher {
	rv := objc.SendIfResponds[GTTimelineGTTimelineBackgroundDataFetcher](g.ID, objc.Sel("autorelease"))
	return rv
}
