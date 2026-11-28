// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineAssistantRendererEncodingData] class.
var (
	_GTTimelineGTTimelineAssistantRendererEncodingDataClass     GTTimelineGTTimelineAssistantRendererEncodingDataClass
	_GTTimelineGTTimelineAssistantRendererEncodingDataClassOnce sync.Once
)

func getGTTimelineGTTimelineAssistantRendererEncodingDataClass() GTTimelineGTTimelineAssistantRendererEncodingDataClass {
	_GTTimelineGTTimelineAssistantRendererEncodingDataClassOnce.Do(func() {
		_GTTimelineGTTimelineAssistantRendererEncodingDataClass = GTTimelineGTTimelineAssistantRendererEncodingDataClass{class: objc.GetClass("GTTimeline.GTTimelineAssistantRendererEncodingData")}
	})
	return _GTTimelineGTTimelineAssistantRendererEncodingDataClass
}

// GetGTTimelineGTTimelineAssistantRendererEncodingDataClass returns the class object for GTTimeline.GTTimelineAssistantRendererEncodingData.
func GetGTTimelineGTTimelineAssistantRendererEncodingDataClass() GTTimelineGTTimelineAssistantRendererEncodingDataClass {
	return getGTTimelineGTTimelineAssistantRendererEncodingDataClass()
}

type GTTimelineGTTimelineAssistantRendererEncodingDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineAssistantRendererEncodingDataClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineAssistantRendererEncodingDataClass) Alloc() GTTimelineGTTimelineAssistantRendererEncodingData {
	rv := objc.SendIfResponds[GTTimelineGTTimelineAssistantRendererEncodingData](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineAssistantRendererEncodingData struct {
	objectivec.Object
}

// GTTimelineGTTimelineAssistantRendererEncodingDataFromID constructs a [GTTimelineGTTimelineAssistantRendererEncodingData] from an objc.ID.
func GTTimelineGTTimelineAssistantRendererEncodingDataFromID(id objc.ID) GTTimelineGTTimelineAssistantRendererEncodingData {
	return GTTimelineGTTimelineAssistantRendererEncodingData{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineAssistantRendererEncodingData implements IGTTimelineGTTimelineAssistantRendererEncodingData.
var _ IGTTimelineGTTimelineAssistantRendererEncodingData = GTTimelineGTTimelineAssistantRendererEncodingData{}

// An interface definition for the [GTTimelineGTTimelineAssistantRendererEncodingData] class.
type IGTTimelineGTTimelineAssistantRendererEncodingData interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineAssistantRendererEncodingData) Autorelease() GTTimelineGTTimelineAssistantRendererEncodingData {
	rv := objc.SendIfResponds[GTTimelineGTTimelineAssistantRendererEncodingData](g.ID, objc.Sel("autorelease"))
	return rv
}
