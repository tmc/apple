// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLStorageOperator] class.
var (
	_PLStorageOperatorClass     PLStorageOperatorClass
	_PLStorageOperatorClassOnce sync.Once
)

func getPLStorageOperatorClass() PLStorageOperatorClass {
	_PLStorageOperatorClassOnce.Do(func() {
		_PLStorageOperatorClass = PLStorageOperatorClass{class: objc.GetClass("PLStorageOperator")}
	})
	return _PLStorageOperatorClass
}

// GetPLStorageOperatorClass returns the class object for PLStorageOperator.
func GetPLStorageOperatorClass() PLStorageOperatorClass {
	return getPLStorageOperatorClass()
}

type PLStorageOperatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLStorageOperatorClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLStorageOperatorClass) Alloc() PLStorageOperator {
	rv := objc.SendIfResponds[PLStorageOperator](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLStorageOperator.LogEventForwardConfiguration]
//   - [PLStorageOperator.LogEventForwardSchemaChange]
//   - [PLStorageOperator.LogEventForwardTaskingMode]
//   - [PLStorageOperator.LogEventForwardTimeOffset]
//   - [PLStorageOperator.LogEventNoneAdditionalTablesTurnedOn]
//   - [PLStorageOperator.LogEventPointArchive]
//   - [PLStorageOperator.LogEventPointCacheFlush]
//   - [PLStorageOperator.LogEventPointOTA]
//   - [PLStorageOperator.LogEventPointPLLog]
//   - [PLStorageOperator.LogEventPointPreUnlock]
//   - [PLStorageOperator.LogEventPointTimeCorrection]
type PLStorageOperator struct {
	PLOperator
}

// PLStorageOperatorFromID constructs a [PLStorageOperator] from an objc.ID.
func PLStorageOperatorFromID(id objc.ID) PLStorageOperator {
	return PLStorageOperator{PLOperator: PLOperatorFromID(id)}
}

// Ensure PLStorageOperator implements IPLStorageOperator.
var _ IPLStorageOperator = PLStorageOperator{}

// An interface definition for the [PLStorageOperator] class.
//
// # Methods
//
//   - [IPLStorageOperator.LogEventForwardConfiguration]
//   - [IPLStorageOperator.LogEventForwardSchemaChange]
//   - [IPLStorageOperator.LogEventForwardTaskingMode]
//   - [IPLStorageOperator.LogEventForwardTimeOffset]
//   - [IPLStorageOperator.LogEventNoneAdditionalTablesTurnedOn]
//   - [IPLStorageOperator.LogEventPointArchive]
//   - [IPLStorageOperator.LogEventPointCacheFlush]
//   - [IPLStorageOperator.LogEventPointOTA]
//   - [IPLStorageOperator.LogEventPointPLLog]
//   - [IPLStorageOperator.LogEventPointPreUnlock]
//   - [IPLStorageOperator.LogEventPointTimeCorrection]
type IPLStorageOperator interface {
	IPLOperator

	// Topic: Methods

	LogEventForwardConfiguration(configuration objectivec.IObject)
	LogEventForwardSchemaChange(change objectivec.IObject)
	LogEventForwardTaskingMode(mode objectivec.IObject)
	LogEventForwardTimeOffset(offset objectivec.IObject)
	LogEventNoneAdditionalTablesTurnedOn(on objectivec.IObject)
	LogEventPointArchive(archive objectivec.IObject)
	LogEventPointCacheFlush(flush objectivec.IObject)
	LogEventPointOTA(ota objectivec.IObject)
	LogEventPointPLLog(pLLog objectivec.IObject)
	LogEventPointPreUnlock(unlock objectivec.IObject)
	LogEventPointTimeCorrection(correction objectivec.IObject)
}

// Init initializes the instance.
func (p PLStorageOperator) Init() PLStorageOperator {
	rv := objc.SendIfResponds[PLStorageOperator](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLStorageOperator) Autorelease() PLStorageOperator {
	rv := objc.SendIfResponds[PLStorageOperator](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLStorageOperator creates a new PLStorageOperator instance.
func NewPLStorageOperator() PLStorageOperator {
	class := getPLStorageOperatorClass()
	rv := objc.SendIfResponds[PLStorageOperator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLStorageOperatorForTest() PLStorageOperator {
	instance := getPLStorageOperatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForTest")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLStorageOperator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForTest"))
	return PLStorageOperatorFromID(rv)
}

func (p PLStorageOperator) LogEventForwardConfiguration(configuration objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventForwardConfiguration:"), configuration)
}
func (p PLStorageOperator) LogEventForwardSchemaChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventForwardSchemaChange:"), change)
}
func (p PLStorageOperator) LogEventForwardTaskingMode(mode objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventForwardTaskingMode:"), mode)
}
func (p PLStorageOperator) LogEventForwardTimeOffset(offset objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventForwardTimeOffset:"), offset)
}
func (p PLStorageOperator) LogEventNoneAdditionalTablesTurnedOn(on objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventNoneAdditionalTablesTurnedOn:"), on)
}
func (p PLStorageOperator) LogEventPointArchive(archive objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventPointArchive:"), archive)
}
func (p PLStorageOperator) LogEventPointCacheFlush(flush objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventPointCacheFlush:"), flush)
}
func (p PLStorageOperator) LogEventPointOTA(ota objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventPointOTA:"), ota)
}
func (p PLStorageOperator) LogEventPointPLLog(pLLog objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventPointPLLog:"), pLLog)
}
func (p PLStorageOperator) LogEventPointPreUnlock(unlock objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventPointPreUnlock:"), unlock)
}
func (p PLStorageOperator) LogEventPointTimeCorrection(correction objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEventPointTimeCorrection:"), correction)
}

func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventForwardDefinitionActivityStates() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventForwardDefinitionActivityStates"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventForwardDefinitionConfiguration() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventForwardDefinitionConfiguration"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventForwardDefinitionSchemaChange() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventForwardDefinitionSchemaChange"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventForwardDefinitionSubmissionTag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventForwardDefinitionSubmissionTag"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventForwardDefinitionTaskingMode() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventForwardDefinitionTaskingMode"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventForwardDefinitionTimeOffset() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventForwardDefinitionTimeOffset"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventIntervalDefinitionCacheSize() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventIntervalDefinitionCacheSize"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventNoneDefinitionActivity() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventNoneDefinitionActivity"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventNoneDefinitionAdditionalTablesTurnedOn() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventNoneDefinitionAdditionalTablesTurnedOn"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventPointDefinitionArchive() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventPointDefinitionArchive"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventPointDefinitionCacheFlush() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventPointDefinitionCacheFlush"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventPointDefinitionOTA() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventPointDefinitionOTA"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventPointDefinitionPLLog() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventPointDefinitionPLLog"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EntryEventPointDefinitionTimeCorrection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("entryEventPointDefinitionTimeCorrection"))
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EventIntervalCacheSizeWithPayloadWithEntryDate(payload objectivec.IObject, date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("eventIntervalCacheSizeWithPayload:withEntryDate:"), payload, date)
	return objectivec.Object{ID: rv}
}
func (_PLStorageOperatorClass PLStorageOperatorClass) EventPointCacheFlushWithPayload(payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageOperatorClass.class), objc.Sel("eventPointCacheFlushWithPayload:"), payload)
	return objectivec.Object{ID: rv}
}
