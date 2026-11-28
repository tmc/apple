// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DataChunkSpanTextureAtlas] class.
var (
	_DataChunkSpanTextureAtlasClass     DataChunkSpanTextureAtlasClass
	_DataChunkSpanTextureAtlasClassOnce sync.Once
)

func getDataChunkSpanTextureAtlasClass() DataChunkSpanTextureAtlasClass {
	_DataChunkSpanTextureAtlasClassOnce.Do(func() {
		_DataChunkSpanTextureAtlasClass = DataChunkSpanTextureAtlasClass{class: objc.GetClass("_TtCFC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684414drawBackgroundFT5layerCC7Ganache17GanacheRenderList5Layer20partialStateSnapshotVS0_20PartialStateSnapshot31coordinatorPartialStateSnapshotVS_41GTTimelineCoordinatorPartialStateSnapshot51coordinatorAdditionalBackgroundPartialStateSnapshotVS_61GTTimelineCoordinatorAdditionalBackgroundPartialStateSnapshot34backgroundListPartialStateSnapshotVCS1_33GanacheResizableListTopLevelGroup20PartialStateSnapshot16backgroundLayoutVS0_P33_66FAD4364F5386B79C082E8628B2684416BackgroundLayout26backgroundVisualDefinitionVS0_P33_66FAD4364F5386B79C082E8628B2684426BackgroundVisualDefinition_T_L_25DataChunkSpanTextureAtlas")}
	})
	return _DataChunkSpanTextureAtlasClass
}

// GetDataChunkSpanTextureAtlasClass returns the class object for _TtCFC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684414drawBackgroundFT5layerCC7Ganache17GanacheRenderList5Layer20partialStateSnapshotVS0_20PartialStateSnapshot31coordinatorPartialStateSnapshotVS_41GTTimelineCoordinatorPartialStateSnapshot51coordinatorAdditionalBackgroundPartialStateSnapshotVS_61GTTimelineCoordinatorAdditionalBackgroundPartialStateSnapshot34backgroundListPartialStateSnapshotVCS1_33GanacheResizableListTopLevelGroup20PartialStateSnapshot16backgroundLayoutVS0_P33_66FAD4364F5386B79C082E8628B2684416BackgroundLayout26backgroundVisualDefinitionVS0_P33_66FAD4364F5386B79C082E8628B2684426BackgroundVisualDefinition_T_L_25DataChunkSpanTextureAtlas.
func GetDataChunkSpanTextureAtlasClass() DataChunkSpanTextureAtlasClass {
	return getDataChunkSpanTextureAtlasClass()
}

type DataChunkSpanTextureAtlasClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DataChunkSpanTextureAtlasClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DataChunkSpanTextureAtlasClass) Alloc() DataChunkSpanTextureAtlas {
	rv := objc.SendIfResponds[DataChunkSpanTextureAtlas](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DataChunkSpanTextureAtlas struct {
	objectivec.Object
}

// DataChunkSpanTextureAtlasFromID constructs a [DataChunkSpanTextureAtlas] from an objc.ID.
func DataChunkSpanTextureAtlasFromID(id objc.ID) DataChunkSpanTextureAtlas {
	return DataChunkSpanTextureAtlas{objectivec.Object{ID: id}}
}

// Ensure DataChunkSpanTextureAtlas implements IDataChunkSpanTextureAtlas.
var _ IDataChunkSpanTextureAtlas = DataChunkSpanTextureAtlas{}

// An interface definition for the [DataChunkSpanTextureAtlas] class.
type IDataChunkSpanTextureAtlas interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DataChunkSpanTextureAtlas) Autorelease() DataChunkSpanTextureAtlas {
	rv := objc.SendIfResponds[DataChunkSpanTextureAtlas](d.ID, objc.Sel("autorelease"))
	return rv
}
