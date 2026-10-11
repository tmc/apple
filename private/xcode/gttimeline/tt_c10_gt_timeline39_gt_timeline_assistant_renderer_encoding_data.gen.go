// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineAssistantRendererEncodingData] class.
var (
	_GTTimelineAssistantRendererEncodingDataClass     GTTimelineAssistantRendererEncodingDataClass
	_GTTimelineAssistantRendererEncodingDataClassOnce sync.Once
)

func getGTTimelineAssistantRendererEncodingDataClass() GTTimelineAssistantRendererEncodingDataClass {
	_GTTimelineAssistantRendererEncodingDataClassOnce.Do(func() {
		_GTTimelineAssistantRendererEncodingDataClass = GTTimelineAssistantRendererEncodingDataClass{class: objc.GetClass("_TtC10GTTimeline39GTTimelineAssistantRendererEncodingData")}
	})
	return _GTTimelineAssistantRendererEncodingDataClass
}

// GetGTTimelineAssistantRendererEncodingDataClass returns the class object for _TtC10GTTimeline39GTTimelineAssistantRendererEncodingData.
func GetGTTimelineAssistantRendererEncodingDataClass() GTTimelineAssistantRendererEncodingDataClass {
	return getGTTimelineAssistantRendererEncodingDataClass()
}

type GTTimelineAssistantRendererEncodingDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineAssistantRendererEncodingDataClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineAssistantRendererEncodingDataClass) Alloc() GTTimelineAssistantRendererEncodingData {
	rv := objc.SendIfResponds[GTTimelineAssistantRendererEncodingData](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineAssistantRendererEncodingData struct {
	objectivec.Object
}

// GTTimelineAssistantRendererEncodingDataFromID constructs a [GTTimelineAssistantRendererEncodingData] from an objc.ID.
func GTTimelineAssistantRendererEncodingDataFromID(id objc.ID) GTTimelineAssistantRendererEncodingData {
	return GTTimelineAssistantRendererEncodingData{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineAssistantRendererEncodingData struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineAssistantRendererEncodingData embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineAssistantRendererEncodingData] class.
type IGTTimelineAssistantRendererEncodingData interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineAssistantRendererEncodingData) Init() GTTimelineAssistantRendererEncodingData {
	rv := objc.SendIfResponds[GTTimelineAssistantRendererEncodingData](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineAssistantRendererEncodingData) Autorelease() GTTimelineAssistantRendererEncodingData {
	rv := objc.SendIfResponds[GTTimelineAssistantRendererEncodingData](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineAssistantRendererEncodingData creates a new GTTimelineAssistantRendererEncodingData instance.
func NewGTTimelineAssistantRendererEncodingData() GTTimelineAssistantRendererEncodingData {
	class := getGTTimelineAssistantRendererEncodingDataClass()
	rv := objc.SendIfResponds[GTTimelineAssistantRendererEncodingData](objc.ID(class.class), objc.Sel("new"))
	return rv
}
