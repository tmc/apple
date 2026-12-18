// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLEnhancedTaskingAgent] class.
var (
	_PLEnhancedTaskingAgentClass     PLEnhancedTaskingAgentClass
	_PLEnhancedTaskingAgentClassOnce sync.Once
)

func getPLEnhancedTaskingAgentClass() PLEnhancedTaskingAgentClass {
	_PLEnhancedTaskingAgentClassOnce.Do(func() {
		_PLEnhancedTaskingAgentClass = PLEnhancedTaskingAgentClass{class: objc.GetClass("PLEnhancedTaskingAgent")}
	})
	return _PLEnhancedTaskingAgentClass
}

// GetPLEnhancedTaskingAgentClass returns the class object for PLEnhancedTaskingAgent.
func GetPLEnhancedTaskingAgentClass() PLEnhancedTaskingAgentClass {
	return getPLEnhancedTaskingAgentClass()
}

type PLEnhancedTaskingAgentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLEnhancedTaskingAgentClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLEnhancedTaskingAgentClass) Alloc() PLEnhancedTaskingAgent {
	rv := objc.SendIfResponds[PLEnhancedTaskingAgent](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLEnhancedTaskingAgent.AggregatedSignpostDataWithEntryKeyWithStartDateWithEndDateWithSignpostNameWithProcessWithDataDict]
//   - [PLEnhancedTaskingAgent.GetSignpostNameValueGroupTypeFor]
//   - [PLEnhancedTaskingAgent.LogAggregatedDataFromSignpostWithPayloadWithStartDateWithEndDate]
type PLEnhancedTaskingAgent struct {
	PLAgent
}

// PLEnhancedTaskingAgentFromID constructs a [PLEnhancedTaskingAgent] from an objc.ID.
func PLEnhancedTaskingAgentFromID(id objc.ID) PLEnhancedTaskingAgent {
	return PLEnhancedTaskingAgent{PLAgent: PLAgentFromID(id)}
}

// Ensure PLEnhancedTaskingAgent implements IPLEnhancedTaskingAgent.
var _ IPLEnhancedTaskingAgent = PLEnhancedTaskingAgent{}

// An interface definition for the [PLEnhancedTaskingAgent] class.
//
// # Methods
//
//   - [IPLEnhancedTaskingAgent.AggregatedSignpostDataWithEntryKeyWithStartDateWithEndDateWithSignpostNameWithProcessWithDataDict]
//   - [IPLEnhancedTaskingAgent.GetSignpostNameValueGroupTypeFor]
//   - [IPLEnhancedTaskingAgent.LogAggregatedDataFromSignpostWithPayloadWithStartDateWithEndDate]
type IPLEnhancedTaskingAgent interface {
	IPLAgent

	// Topic: Methods

	AggregatedSignpostDataWithEntryKeyWithStartDateWithEndDateWithSignpostNameWithProcessWithDataDict(key objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, name objectivec.IObject, process objectivec.IObject, dict objectivec.IObject) objectivec.IObject
	GetSignpostNameValueGroupTypeFor(for_ objectivec.IObject) int32
	LogAggregatedDataFromSignpostWithPayloadWithStartDateWithEndDate(payload objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject)
}

// Init initializes the instance.
func (p PLEnhancedTaskingAgent) Init() PLEnhancedTaskingAgent {
	rv := objc.SendIfResponds[PLEnhancedTaskingAgent](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLEnhancedTaskingAgent) Autorelease() PLEnhancedTaskingAgent {
	rv := objc.SendIfResponds[PLEnhancedTaskingAgent](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLEnhancedTaskingAgent creates a new PLEnhancedTaskingAgent instance.
func NewPLEnhancedTaskingAgent() PLEnhancedTaskingAgent {
	class := getPLEnhancedTaskingAgentClass()
	rv := objc.SendIfResponds[PLEnhancedTaskingAgent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLEnhancedTaskingAgentForTest() PLEnhancedTaskingAgent {
	instance := getPLEnhancedTaskingAgentClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForTest")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLEnhancedTaskingAgent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForTest"))
	return PLEnhancedTaskingAgentFromID(rv)
}

func (p PLEnhancedTaskingAgent) AggregatedSignpostDataWithEntryKeyWithStartDateWithEndDateWithSignpostNameWithProcessWithDataDict(key objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, name objectivec.IObject, process objectivec.IObject, dict objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("aggregatedSignpostDataWithEntryKey:withStartDate:withEndDate:withSignpostName:withProcess:withDataDict:"), key, date, date2, name, process, dict)
	return objectivec.Object{ID: rv}
}
func (p PLEnhancedTaskingAgent) GetSignpostNameValueGroupTypeFor(for_ objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("getSignpostNameValueGroupTypeFor:"), for_)
	return rv
}
func (p PLEnhancedTaskingAgent) LogAggregatedDataFromSignpostWithPayloadWithStartDateWithEndDate(payload objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logAggregatedDataFromSignpostWithPayload:withStartDate:withEndDate:"), payload, date, date2)
}

func (_PLEnhancedTaskingAgentClass PLEnhancedTaskingAgentClass) AllowlistForSignpostAggregatedData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEnhancedTaskingAgentClass.class), objc.Sel("allowlistForSignpostAggregatedData"))
	return objectivec.Object{ID: rv}
}
func (_PLEnhancedTaskingAgentClass PLEnhancedTaskingAgentClass) EntryEventIntervalDefinitionInProcessAnimation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEnhancedTaskingAgentClass.class), objc.Sel("entryEventIntervalDefinitionInProcessAnimation"))
	return objectivec.Object{ID: rv}
}
func (_PLEnhancedTaskingAgentClass PLEnhancedTaskingAgentClass) EntryEventIntervalDefinitionScrollView() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEnhancedTaskingAgentClass.class), objc.Sel("entryEventIntervalDefinitionScrollView"))
	return objectivec.Object{ID: rv}
}
func (_PLEnhancedTaskingAgentClass PLEnhancedTaskingAgentClass) EntryEventIntervalDefinitionUINavigationController() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEnhancedTaskingAgentClass.class), objc.Sel("entryEventIntervalDefinitionUINavigationController"))
	return objectivec.Object{ID: rv}
}
func (_PLEnhancedTaskingAgentClass PLEnhancedTaskingAgentClass) EntryEventNoneDefinitionAppSwitchTrigger() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEnhancedTaskingAgentClass.class), objc.Sel("entryEventNoneDefinitionAppSwitchTrigger"))
	return objectivec.Object{ID: rv}
}
func (_PLEnhancedTaskingAgentClass PLEnhancedTaskingAgentClass) LogAggregatedDataFromSignpostWithStartDateWithEndDate(date objectivec.IObject, date2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLEnhancedTaskingAgentClass.class), objc.Sel("logAggregatedDataFromSignpostWithStartDate:withEndDate:"), date, date2)
}
