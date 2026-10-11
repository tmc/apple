// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement] class.
var (
	_GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass     GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass
	_GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClassOnce sync.Once
)

func getGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass() GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass {
	_GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClassOnce.Do(func() {
		_GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass = GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass{class: objc.GetClass("_TtC10GTTimeline58GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement")}
	})
	return _GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass
}

// GetGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass returns the class object for _TtC10GTTimeline58GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.
func GetGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass() GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass {
	return getGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass()
}

type GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass) Alloc() GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	rv := objc.SendIfResponds[GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.InitWithBeginTimeEndTimeAssetLabel]
//   - [GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.Hash]
type GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement struct {
	objectivec.Object
}

// GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementFromID constructs a [GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement] from an objc.ID.
func GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementFromID(id objc.ID) GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	return GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement{objectivec.Object{ID: id}}
}

// Ensure GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement implements IGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.
var _ IGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement = GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement{}

// An interface definition for the [GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement] class.
//
// # Methods
//
//   - [IGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.InitWithBeginTimeEndTimeAssetLabel]
//   - [IGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.Hash]
type IGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement interface {
	objectivec.IObject

	// Topic: Methods

	InitWithBeginTimeEndTimeAssetLabel(time uint64, time2 uint64, asset objectivec.IObject, label objectivec.IObject) GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement
	Hash() int64
}

// Init initializes the instance.
func (g GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement) Init() GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	rv := objc.SendIfResponds[GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement) Autorelease() GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	rv := objc.SendIfResponds[GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement creates a new GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement instance.
func NewGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement() GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	class := getGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass()
	rv := objc.SendIfResponds[GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline58GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementWithBeginTimeEndTimeAssetLabel(time uint64, time2 uint64, asset objectivec.IObject, label objectivec.IObject) GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	instance := getGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBeginTime:endTime:asset:label:"), time, time2, asset, label)
	return GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementFromID(rv)
}

func (g GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement) InitWithBeginTimeEndTimeAssetLabel(time uint64, time2 uint64, asset objectivec.IObject, label objectivec.IObject) GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	rv := objc.SendIfResponds[GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement](g.ID, objc.Sel("initWithBeginTime:endTime:asset:label:"), time, time2, asset, label)
	return rv
}

func (g GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement) Hash() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("hash"))
	return rv
}
