// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DataFetcherLinkedResources] class.
var (
	_DataFetcherLinkedResourcesClass     DataFetcherLinkedResourcesClass
	_DataFetcherLinkedResourcesClassOnce sync.Once
)

func getDataFetcherLinkedResourcesClass() DataFetcherLinkedResourcesClass {
	_DataFetcherLinkedResourcesClassOnce.Do(func() {
		_DataFetcherLinkedResourcesClass = DataFetcherLinkedResourcesClass{class: objc.GetClass("_TtCC10GTTimeline27GTTimelineAssistantRendererP33_767A7E573B21A31EFE5F5D947DE7D6FA26DataFetcherLinkedResources")}
	})
	return _DataFetcherLinkedResourcesClass
}

// GetDataFetcherLinkedResourcesClass returns the class object for _TtCC10GTTimeline27GTTimelineAssistantRendererP33_767A7E573B21A31EFE5F5D947DE7D6FA26DataFetcherLinkedResources.
func GetDataFetcherLinkedResourcesClass() DataFetcherLinkedResourcesClass {
	return getDataFetcherLinkedResourcesClass()
}

type DataFetcherLinkedResourcesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DataFetcherLinkedResourcesClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DataFetcherLinkedResourcesClass) Alloc() DataFetcherLinkedResources {
	rv := objc.SendIfResponds[DataFetcherLinkedResources](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DataFetcherLinkedResources struct {
	objectivec.Object
}

// DataFetcherLinkedResourcesFromID constructs a [DataFetcherLinkedResources] from an objc.ID.
func DataFetcherLinkedResourcesFromID(id objc.ID) DataFetcherLinkedResources {
	return DataFetcherLinkedResources{objectivec.Object{ID: id}}
}

// NOTE: DataFetcherLinkedResources struct embeds objectivec.Object (parent type unavailable) but
// IDataFetcherLinkedResources embeds the parent interface; skip compile-time assertion.

// An interface definition for the [DataFetcherLinkedResources] class.
type IDataFetcherLinkedResources interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DataFetcherLinkedResources) Init() DataFetcherLinkedResources {
	rv := objc.SendIfResponds[DataFetcherLinkedResources](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DataFetcherLinkedResources) Autorelease() DataFetcherLinkedResources {
	rv := objc.SendIfResponds[DataFetcherLinkedResources](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDataFetcherLinkedResources creates a new DataFetcherLinkedResources instance.
func NewDataFetcherLinkedResources() DataFetcherLinkedResources {
	class := getDataFetcherLinkedResourcesClass()
	rv := objc.SendIfResponds[DataFetcherLinkedResources](objc.ID(class.class), objc.Sel("new"))
	return rv
}
