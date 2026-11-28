// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement] class.
var (
	_GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass     GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass
	_GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClassOnce sync.Once
)

func getGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass() GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass {
	_GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClassOnce.Do(func() {
		_GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass = GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass{class: objc.GetClass("GTTimeline.GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement")}
	})
	return _GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass
}

// GetGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass returns the class object for GTTimeline.GTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.
func GetGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass() GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass {
	return getGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass()
}

type GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass) Alloc() GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.InitWithBeginTimeEndTimeAssetLabel]
//   - [GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.Hash]
type GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementFromID constructs a [GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement] from an objc.ID.
func GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementFromID(id objc.ID) GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	return GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement implements IGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.
var _ IGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement = GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement{}

// An interface definition for the [GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.InitWithBeginTimeEndTimeAssetLabel]
//   - [IGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement.Hash]
type IGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement interface {
	objectivec.IObject

	// Topic: Methods

	InitWithBeginTimeEndTimeAssetLabel(time uint64, time2 uint64, asset objectivec.IObject, label objectivec.IObject) GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement
	Hash() int64
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement) Init() GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement) Autorelease() GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement creates a new GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement instance.
func NewGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement() GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	class := getGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementWithBeginTimeEndTimeAssetLabel(time uint64, time2 uint64, asset objectivec.IObject, label objectivec.IObject) GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	instance := getGTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBeginTime:endTime:asset:label:"), time, time2, asset, label)
	return GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElementFromID(rv)
}

func (g GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement) InitWithBeginTimeEndTimeAssetLabel(time uint64, time2 uint64, asset objectivec.IObject, label objectivec.IObject) GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement](g.ID, objc.Sel("initWithBeginTime:endTime:asset:label:"), time, time2, asset, label)
	return rv
}

func (g GTTimelineGTTimelineDataSourceAVAssetVisualThumbnailsLazyUserElement) Hash() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("hash"))
	return rv
}
