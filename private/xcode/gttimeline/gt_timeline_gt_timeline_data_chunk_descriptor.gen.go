// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunkDescriptor] class.
var (
	_GTTimelineGTTimelineDataChunkDescriptorClass     GTTimelineGTTimelineDataChunkDescriptorClass
	_GTTimelineGTTimelineDataChunkDescriptorClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkDescriptorClass() GTTimelineGTTimelineDataChunkDescriptorClass {
	_GTTimelineGTTimelineDataChunkDescriptorClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkDescriptorClass = GTTimelineGTTimelineDataChunkDescriptorClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkDescriptor")}
	})
	return _GTTimelineGTTimelineDataChunkDescriptorClass
}

// GetGTTimelineGTTimelineDataChunkDescriptorClass returns the class object for GTTimeline.GTTimelineDataChunkDescriptor.
func GetGTTimelineGTTimelineDataChunkDescriptorClass() GTTimelineGTTimelineDataChunkDescriptorClass {
	return getGTTimelineGTTimelineDataChunkDescriptorClass()
}

type GTTimelineGTTimelineDataChunkDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkDescriptorClass) Alloc() GTTimelineGTTimelineDataChunkDescriptor {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineDataChunkDescriptor.InitWithBufferDescriptorsLabelsIconsUserElementsTooltipAreasInteractiveAreasValueRanges]
type GTTimelineGTTimelineDataChunkDescriptor struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkDescriptorFromID constructs a [GTTimelineGTTimelineDataChunkDescriptor] from an objc.ID.
func GTTimelineGTTimelineDataChunkDescriptorFromID(id objc.ID) GTTimelineGTTimelineDataChunkDescriptor {
	return GTTimelineGTTimelineDataChunkDescriptor{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunkDescriptor implements IGTTimelineGTTimelineDataChunkDescriptor.
var _ IGTTimelineGTTimelineDataChunkDescriptor = GTTimelineGTTimelineDataChunkDescriptor{}

// An interface definition for the [GTTimelineGTTimelineDataChunkDescriptor] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineDataChunkDescriptor.InitWithBufferDescriptorsLabelsIconsUserElementsTooltipAreasInteractiveAreasValueRanges]
type IGTTimelineGTTimelineDataChunkDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	InitWithBufferDescriptorsLabelsIconsUserElementsTooltipAreasInteractiveAreasValueRanges(descriptors objectivec.IObject, labels objectivec.IObject, icons objectivec.IObject, elements objectivec.IObject, areas objectivec.IObject, areas2 objectivec.IObject, ranges objectivec.IObject) GTTimelineGTTimelineDataChunkDescriptor
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDataChunkDescriptor) Init() GTTimelineGTTimelineDataChunkDescriptor {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkDescriptor) Autorelease() GTTimelineGTTimelineDataChunkDescriptor {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDataChunkDescriptor creates a new GTTimelineGTTimelineDataChunkDescriptor instance.
func NewGTTimelineGTTimelineDataChunkDescriptor() GTTimelineGTTimelineDataChunkDescriptor {
	class := getGTTimelineGTTimelineDataChunkDescriptorClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineDataChunkDescriptorWithBufferDescriptorsLabelsIconsUserElementsTooltipAreasInteractiveAreasValueRanges(descriptors objectivec.IObject, labels objectivec.IObject, icons objectivec.IObject, elements objectivec.IObject, areas objectivec.IObject, areas2 objectivec.IObject, ranges objectivec.IObject) GTTimelineGTTimelineDataChunkDescriptor {
	instance := getGTTimelineGTTimelineDataChunkDescriptorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufferDescriptors:labels:icons:userElements:tooltipAreas:interactiveAreas:valueRanges:"), descriptors, labels, icons, elements, areas, areas2, ranges)
	return GTTimelineGTTimelineDataChunkDescriptorFromID(rv)
}

func (g GTTimelineGTTimelineDataChunkDescriptor) InitWithBufferDescriptorsLabelsIconsUserElementsTooltipAreasInteractiveAreasValueRanges(descriptors objectivec.IObject, labels objectivec.IObject, icons objectivec.IObject, elements objectivec.IObject, areas objectivec.IObject, areas2 objectivec.IObject, ranges objectivec.IObject) GTTimelineGTTimelineDataChunkDescriptor {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkDescriptor](g.ID, objc.Sel("initWithBufferDescriptors:labels:icons:userElements:tooltipAreas:interactiveAreas:valueRanges:"), descriptors, labels, icons, elements, areas, areas2, ranges)
	return rv
}
