// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSReportedVolatileUpdate] class.
var (
	_SSReportedVolatileUpdateClass     SSReportedVolatileUpdateClass
	_SSReportedVolatileUpdateClassOnce sync.Once
)

func getSSReportedVolatileUpdateClass() SSReportedVolatileUpdateClass {
	_SSReportedVolatileUpdateClassOnce.Do(func() {
		_SSReportedVolatileUpdateClass = SSReportedVolatileUpdateClass{class: objc.GetClass("SSReportedVolatileUpdate")}
	})
	return _SSReportedVolatileUpdateClass
}

// GetSSReportedVolatileUpdateClass returns the class object for SSReportedVolatileUpdate.
func GetSSReportedVolatileUpdateClass() SSReportedVolatileUpdateClass {
	return getSSReportedVolatileUpdateClass()
}

type SSReportedVolatileUpdateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSReportedVolatileUpdateClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSReportedVolatileUpdateClass) Alloc() SSReportedVolatileUpdate {
	rv := objc.SendIfResponds[SSReportedVolatileUpdate](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSReportedVolatileUpdate.VolatileMetadata]
//   - [SSReportedVolatileUpdate.VolatileState]
//   - [SSReportedVolatileUpdate.InitWithSignpostEventVolatileMetadata]
//   - [SSReportedVolatileUpdate.InitWithVolatileMetadataIsInferredUpdateMCTUpdateDateTimebaseRatio]
type SSReportedVolatileUpdate struct {
	SSReportedStateEvent
}

// SSReportedVolatileUpdateFromID constructs a [SSReportedVolatileUpdate] from an objc.ID.
func SSReportedVolatileUpdateFromID(id objc.ID) SSReportedVolatileUpdate {
	return SSReportedVolatileUpdate{SSReportedStateEvent: SSReportedStateEventFromID(id)}
}

// Ensure SSReportedVolatileUpdate implements ISSReportedVolatileUpdate.
var _ ISSReportedVolatileUpdate = SSReportedVolatileUpdate{}

// An interface definition for the [SSReportedVolatileUpdate] class.
//
// # Methods
//
//   - [ISSReportedVolatileUpdate.VolatileMetadata]
//   - [ISSReportedVolatileUpdate.VolatileState]
//   - [ISSReportedVolatileUpdate.InitWithSignpostEventVolatileMetadata]
//   - [ISSReportedVolatileUpdate.InitWithVolatileMetadataIsInferredUpdateMCTUpdateDateTimebaseRatio]
type ISSReportedVolatileUpdate interface {
	ISSReportedStateEvent

	// Topic: Methods

	VolatileMetadata() foundation.INSDictionary
	VolatileState() foundation.INSDictionary
	InitWithSignpostEventVolatileMetadata(event objectivec.IObject, metadata objectivec.IObject) SSReportedVolatileUpdate
	InitWithVolatileMetadataIsInferredUpdateMCTUpdateDateTimebaseRatio(metadata objectivec.IObject, inferred bool, mct uint64, date objectivec.IObject, ratio float64) SSReportedVolatileUpdate
}

// Init initializes the instance.
func (s SSReportedVolatileUpdate) Init() SSReportedVolatileUpdate {
	rv := objc.SendIfResponds[SSReportedVolatileUpdate](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSReportedVolatileUpdate) Autorelease() SSReportedVolatileUpdate {
	rv := objc.SendIfResponds[SSReportedVolatileUpdate](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSReportedVolatileUpdate creates a new SSReportedVolatileUpdate instance.
func NewSSReportedVolatileUpdate() SSReportedVolatileUpdate {
	class := getSSReportedVolatileUpdateClass()
	rv := objc.SendIfResponds[SSReportedVolatileUpdate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSReportedVolatileUpdateWithMCTDateTimebaseRatioIsInferred(mct uint64, date objectivec.IObject, ratio float64, inferred bool) SSReportedVolatileUpdate {
	instance := getSSReportedVolatileUpdateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMCT:date:timebaseRatio:isInferred:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedVolatileUpdate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMCT:date:timebaseRatio:isInferred:"), mct, date, ratio, inferred)
	return SSReportedVolatileUpdateFromID(rv)
}

func NewSSReportedVolatileUpdateWithSignpostEventVolatileMetadata(event objectivec.IObject, metadata objectivec.IObject) SSReportedVolatileUpdate {
	instance := getSSReportedVolatileUpdateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSignpostEvent:volatileMetadata:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedVolatileUpdate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSignpostEvent:volatileMetadata:"), event, metadata)
	return SSReportedVolatileUpdateFromID(rv)
}

func NewSSReportedVolatileUpdateWithSignpostIsInferred(signpost objectivec.IObject, inferred bool) SSReportedVolatileUpdate {
	instance := getSSReportedVolatileUpdateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSignpost:isInferred:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedVolatileUpdate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSignpost:isInferred:"), signpost, inferred)
	return SSReportedVolatileUpdateFromID(rv)
}

func NewSSReportedVolatileUpdateWithVolatileMetadataIsInferredUpdateMCTUpdateDateTimebaseRatio(metadata objectivec.IObject, inferred bool, mct uint64, date objectivec.IObject, ratio float64) SSReportedVolatileUpdate {
	instance := getSSReportedVolatileUpdateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVolatileMetadata:isInferred:updateMCT:updateDate:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedVolatileUpdate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVolatileMetadata:isInferred:updateMCT:updateDate:timebaseRatio:"), metadata, inferred, mct, date, ratio)
	return SSReportedVolatileUpdateFromID(rv)
}

func (s SSReportedVolatileUpdate) InitWithSignpostEventVolatileMetadata(event objectivec.IObject, metadata objectivec.IObject) SSReportedVolatileUpdate {
	rv := objc.SendIfResponds[SSReportedVolatileUpdate](s.ID, objc.Sel("initWithSignpostEvent:volatileMetadata:"), event, metadata)
	return rv
}
func (s SSReportedVolatileUpdate) InitWithVolatileMetadataIsInferredUpdateMCTUpdateDateTimebaseRatio(metadata objectivec.IObject, inferred bool, mct uint64, date objectivec.IObject, ratio float64) SSReportedVolatileUpdate {
	rv := objc.SendIfResponds[SSReportedVolatileUpdate](s.ID, objc.Sel("initWithVolatileMetadata:isInferred:updateMCT:updateDate:timebaseRatio:"), metadata, inferred, mct, date, ratio)
	return rv
}

func (s SSReportedVolatileUpdate) VolatileMetadata() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("volatileMetadata"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSReportedVolatileUpdate) VolatileState() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("volatileState"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
