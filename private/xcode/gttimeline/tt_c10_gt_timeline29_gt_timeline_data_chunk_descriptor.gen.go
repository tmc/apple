// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkDescriptor] class.
var (
	_GTTimelineDataChunkDescriptorClass     GTTimelineDataChunkDescriptorClass
	_GTTimelineDataChunkDescriptorClassOnce sync.Once
)

func getGTTimelineDataChunkDescriptorClass() GTTimelineDataChunkDescriptorClass {
	_GTTimelineDataChunkDescriptorClassOnce.Do(func() {
		_GTTimelineDataChunkDescriptorClass = GTTimelineDataChunkDescriptorClass{class: objc.GetClass("_TtC10GTTimeline29GTTimelineDataChunkDescriptor")}
	})
	return _GTTimelineDataChunkDescriptorClass
}

// GetGTTimelineDataChunkDescriptorClass returns the class object for _TtC10GTTimeline29GTTimelineDataChunkDescriptor.
func GetGTTimelineDataChunkDescriptorClass() GTTimelineDataChunkDescriptorClass {
	return getGTTimelineDataChunkDescriptorClass()
}

type GTTimelineDataChunkDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkDescriptorClass) Alloc() GTTimelineDataChunkDescriptor {
	rv := objc.SendIfResponds[GTTimelineDataChunkDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineDataChunkDescriptor.InitWithBufferDescriptorsLabelsIconsUserElementsTooltipAreasInteractiveAreasValueRanges]
type GTTimelineDataChunkDescriptor struct {
	objectivec.Object
}

// GTTimelineDataChunkDescriptorFromID constructs a [GTTimelineDataChunkDescriptor] from an objc.ID.
func GTTimelineDataChunkDescriptorFromID(id objc.ID) GTTimelineDataChunkDescriptor {
	return GTTimelineDataChunkDescriptor{objectivec.Object{ID: id}}
}

// Ensure GTTimelineDataChunkDescriptor implements IGTTimelineDataChunkDescriptor.
var _ IGTTimelineDataChunkDescriptor = GTTimelineDataChunkDescriptor{}

// An interface definition for the [GTTimelineDataChunkDescriptor] class.
//
// # Methods
//
//   - [IGTTimelineDataChunkDescriptor.InitWithBufferDescriptorsLabelsIconsUserElementsTooltipAreasInteractiveAreasValueRanges]
type IGTTimelineDataChunkDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	InitWithBufferDescriptorsLabelsIconsUserElementsTooltipAreasInteractiveAreasValueRanges(descriptors objectivec.IObject, labels objectivec.IObject, icons objectivec.IObject, elements objectivec.IObject, areas objectivec.IObject, areas2 objectivec.IObject, ranges objectivec.IObject) GTTimelineDataChunkDescriptor
}

// Init initializes the instance.
func (g GTTimelineDataChunkDescriptor) Init() GTTimelineDataChunkDescriptor {
	rv := objc.SendIfResponds[GTTimelineDataChunkDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkDescriptor) Autorelease() GTTimelineDataChunkDescriptor {
	rv := objc.SendIfResponds[GTTimelineDataChunkDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkDescriptor creates a new GTTimelineDataChunkDescriptor instance.
func NewGTTimelineDataChunkDescriptor() GTTimelineDataChunkDescriptor {
	class := getGTTimelineDataChunkDescriptorClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline29GTTimelineDataChunkDescriptorWithBufferDescriptorsLabelsIconsUserElementsTooltipAreasInteractiveAreasValueRanges(descriptors objectivec.IObject, labels objectivec.IObject, icons objectivec.IObject, elements objectivec.IObject, areas objectivec.IObject, areas2 objectivec.IObject, ranges objectivec.IObject) GTTimelineDataChunkDescriptor {
	instance := getGTTimelineDataChunkDescriptorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufferDescriptors:labels:icons:userElements:tooltipAreas:interactiveAreas:valueRanges:"), descriptors, labels, icons, elements, areas, areas2, ranges)
	return GTTimelineDataChunkDescriptorFromID(rv)
}

func (g GTTimelineDataChunkDescriptor) InitWithBufferDescriptorsLabelsIconsUserElementsTooltipAreasInteractiveAreasValueRanges(descriptors objectivec.IObject, labels objectivec.IObject, icons objectivec.IObject, elements objectivec.IObject, areas objectivec.IObject, areas2 objectivec.IObject, ranges objectivec.IObject) GTTimelineDataChunkDescriptor {
	rv := objc.SendIfResponds[GTTimelineDataChunkDescriptor](g.ID, objc.Sel("initWithBufferDescriptors:labels:icons:userElements:tooltipAreas:interactiveAreas:valueRanges:"), descriptors, labels, icons, elements, areas, areas2, ranges)
	return rv
}
