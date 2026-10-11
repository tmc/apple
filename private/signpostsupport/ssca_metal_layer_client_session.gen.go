// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerClientSession] class.
var (
	_SSCAMetalLayerClientSessionClass     SSCAMetalLayerClientSessionClass
	_SSCAMetalLayerClientSessionClassOnce sync.Once
)

func getSSCAMetalLayerClientSessionClass() SSCAMetalLayerClientSessionClass {
	_SSCAMetalLayerClientSessionClassOnce.Do(func() {
		_SSCAMetalLayerClientSessionClass = SSCAMetalLayerClientSessionClass{class: objc.GetClass("SSCAMetalLayerClientSession")}
	})
	return _SSCAMetalLayerClientSessionClass
}

// GetSSCAMetalLayerClientSessionClass returns the class object for SSCAMetalLayerClientSession.
func GetSSCAMetalLayerClientSessionClass() SSCAMetalLayerClientSessionClass {
	return getSSCAMetalLayerClientSessionClass()
}

type SSCAMetalLayerClientSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerClientSessionClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerClientSessionClass) Alloc() SSCAMetalLayerClientSession {
	rv := objc.SendIfResponds[SSCAMetalLayerClientSession](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerClientSession.EndMachContinuousTime]
//   - [SSCAMetalLayerClientSession.DurationSeconds]
//   - [SSCAMetalLayerClientSession.StartMachContinuousTime]
//   - [SSCAMetalLayerClientSession.DurationMachContinuousTime]
//   - [SSCAMetalLayerClientSession.DictionaryRepresentation]
//   - [SSCAMetalLayerClientSession.DurationMs]
//   - [SSCAMetalLayerClientSession.JsonDescription]
//   - [SSCAMetalLayerClientSession.StartMs]
//   - [SSCAMetalLayerClientSession._clientSessionFromLayerSessionDictFilteredResourceUsageSnapshots]
//   - [SSCAMetalLayerClientSession._dictionaryRepresentation]
//   - [SSCAMetalLayerClientSession._handleResourceSnapshot]
//   - [SSCAMetalLayerClientSession._metalLayerSessionForIDTimebaseRatio]
//   - [SSCAMetalLayerClientSession.ClientSessionFilteredToStartDateEndDateErrorOut]
//   - [SSCAMetalLayerClientSession.ClientSessionFilteredToStartMCTEndMCTErrorOut]
//   - [SSCAMetalLayerClientSession.DurationNanoseconds]
//   - [SSCAMetalLayerClientSession.EndMs]
//   - [SSCAMetalLayerClientSession.EndNanoseconds]
//   - [SSCAMetalLayerClientSession.EndSeconds]
//   - [SSCAMetalLayerClientSession.StartNanoseconds]
//   - [SSCAMetalLayerClientSession.StartSeconds]
//   - [SSCAMetalLayerClientSession.InitWithPIDIncludeTimelinesTimebaseRatio]
//   - [SSCAMetalLayerClientSession.ProcessName]
//   - [SSCAMetalLayerClientSession.SetProcessName]
//   - [SSCAMetalLayerClientSession.ProcessID]
//   - [SSCAMetalLayerClientSession.SetProcessID]
//   - [SSCAMetalLayerClientSession.BundleID]
//   - [SSCAMetalLayerClientSession.SetBundleID]
//   - [SSCAMetalLayerClientSession.BundleVersion]
//   - [SSCAMetalLayerClientSession.SetBundleVersion]
//   - [SSCAMetalLayerClientSession.BundleShortVersion]
//   - [SSCAMetalLayerClientSession.SetBundleShortVersion]
//   - [SSCAMetalLayerClientSession.MutableResourceSnapshotTimeline]
//   - [SSCAMetalLayerClientSession.SetMutableResourceSnapshotTimeline]
//   - [SSCAMetalLayerClientSession.GameSession]
//   - [SSCAMetalLayerClientSession.SetGameSession]
//   - [SSCAMetalLayerClientSession.MutableLayerIDToLayerSession]
//   - [SSCAMetalLayerClientSession.EarliestSnapshot]
//   - [SSCAMetalLayerClientSession.SetEarliestSnapshot]
//   - [SSCAMetalLayerClientSession.LatestSnapshot]
//   - [SSCAMetalLayerClientSession.SetLatestSnapshot]
//   - [SSCAMetalLayerClientSession.CoreAnalyticsEvent]
//   - [SSCAMetalLayerClientSession.TimebaseRatio]
//   - [SSCAMetalLayerClientSession.ResourceSnapshotTimeline]
//   - [SSCAMetalLayerClientSession.LayerIDToLayerSession]
//   - [SSCAMetalLayerClientSession.OverallResourceUsageInterval]
//   - [SSCAMetalLayerClientSession.ResourceUsageIntervalTimeline]
//   - [SSCAMetalLayerClientSession.IncludeTimelines]
//   - [SSCAMetalLayerClientSession.Hash]
//   - [SSCAMetalLayerClientSession.Superclass]
//   - [SSCAMetalLayerClientSession.Description]
//   - [SSCAMetalLayerClientSession.DebugDescription]
//   - [SSCAMetalLayerClientSession.StartDate]
//   - [SSCAMetalLayerClientSession.EndDate]
type SSCAMetalLayerClientSession struct {
	objectivec.Object
}

// SSCAMetalLayerClientSessionFromID constructs a [SSCAMetalLayerClientSession] from an objc.ID.
func SSCAMetalLayerClientSessionFromID(id objc.ID) SSCAMetalLayerClientSession {
	return SSCAMetalLayerClientSession{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerClientSession implements ISSCAMetalLayerClientSession.
var _ ISSCAMetalLayerClientSession = SSCAMetalLayerClientSession{}

// An interface definition for the [SSCAMetalLayerClientSession] class.
//
// # Methods
//
//   - [ISSCAMetalLayerClientSession.EndMachContinuousTime]
//   - [ISSCAMetalLayerClientSession.DurationSeconds]
//   - [ISSCAMetalLayerClientSession.StartMachContinuousTime]
//   - [ISSCAMetalLayerClientSession.DurationMachContinuousTime]
//   - [ISSCAMetalLayerClientSession.DictionaryRepresentation]
//   - [ISSCAMetalLayerClientSession.DurationMs]
//   - [ISSCAMetalLayerClientSession.JsonDescription]
//   - [ISSCAMetalLayerClientSession.StartMs]
//   - [ISSCAMetalLayerClientSession._clientSessionFromLayerSessionDictFilteredResourceUsageSnapshots]
//   - [ISSCAMetalLayerClientSession._dictionaryRepresentation]
//   - [ISSCAMetalLayerClientSession._handleResourceSnapshot]
//   - [ISSCAMetalLayerClientSession._metalLayerSessionForIDTimebaseRatio]
//   - [ISSCAMetalLayerClientSession.ClientSessionFilteredToStartDateEndDateErrorOut]
//   - [ISSCAMetalLayerClientSession.ClientSessionFilteredToStartMCTEndMCTErrorOut]
//   - [ISSCAMetalLayerClientSession.DurationNanoseconds]
//   - [ISSCAMetalLayerClientSession.EndMs]
//   - [ISSCAMetalLayerClientSession.EndNanoseconds]
//   - [ISSCAMetalLayerClientSession.EndSeconds]
//   - [ISSCAMetalLayerClientSession.StartNanoseconds]
//   - [ISSCAMetalLayerClientSession.StartSeconds]
//   - [ISSCAMetalLayerClientSession.InitWithPIDIncludeTimelinesTimebaseRatio]
//   - [ISSCAMetalLayerClientSession.ProcessName]
//   - [ISSCAMetalLayerClientSession.SetProcessName]
//   - [ISSCAMetalLayerClientSession.ProcessID]
//   - [ISSCAMetalLayerClientSession.SetProcessID]
//   - [ISSCAMetalLayerClientSession.BundleID]
//   - [ISSCAMetalLayerClientSession.SetBundleID]
//   - [ISSCAMetalLayerClientSession.BundleVersion]
//   - [ISSCAMetalLayerClientSession.SetBundleVersion]
//   - [ISSCAMetalLayerClientSession.BundleShortVersion]
//   - [ISSCAMetalLayerClientSession.SetBundleShortVersion]
//   - [ISSCAMetalLayerClientSession.MutableResourceSnapshotTimeline]
//   - [ISSCAMetalLayerClientSession.SetMutableResourceSnapshotTimeline]
//   - [ISSCAMetalLayerClientSession.GameSession]
//   - [ISSCAMetalLayerClientSession.SetGameSession]
//   - [ISSCAMetalLayerClientSession.MutableLayerIDToLayerSession]
//   - [ISSCAMetalLayerClientSession.EarliestSnapshot]
//   - [ISSCAMetalLayerClientSession.SetEarliestSnapshot]
//   - [ISSCAMetalLayerClientSession.LatestSnapshot]
//   - [ISSCAMetalLayerClientSession.SetLatestSnapshot]
//   - [ISSCAMetalLayerClientSession.CoreAnalyticsEvent]
//   - [ISSCAMetalLayerClientSession.TimebaseRatio]
//   - [ISSCAMetalLayerClientSession.ResourceSnapshotTimeline]
//   - [ISSCAMetalLayerClientSession.LayerIDToLayerSession]
//   - [ISSCAMetalLayerClientSession.OverallResourceUsageInterval]
//   - [ISSCAMetalLayerClientSession.ResourceUsageIntervalTimeline]
//   - [ISSCAMetalLayerClientSession.IncludeTimelines]
//   - [ISSCAMetalLayerClientSession.Hash]
//   - [ISSCAMetalLayerClientSession.Superclass]
//   - [ISSCAMetalLayerClientSession.Description]
//   - [ISSCAMetalLayerClientSession.DebugDescription]
//   - [ISSCAMetalLayerClientSession.StartDate]
//   - [ISSCAMetalLayerClientSession.EndDate]
type ISSCAMetalLayerClientSession interface {
	objectivec.IObject

	// Topic: Methods

	EndMachContinuousTime() uint64
	DurationSeconds() float32
	StartMachContinuousTime() uint64
	DurationMachContinuousTime() uint64
	DictionaryRepresentation() objectivec.IObject
	DurationMs() float64
	JsonDescription(description uint64) objectivec.IObject
	StartMs() float64
	_clientSessionFromLayerSessionDictFilteredResourceUsageSnapshots(dict objectivec.IObject, snapshots objectivec.IObject) objectivec.IObject
	_dictionaryRepresentation(representation bool) objectivec.IObject
	_handleResourceSnapshot(snapshot objectivec.IObject)
	_metalLayerSessionForIDTimebaseRatio(id uint64, ratio float64) objectivec.IObject
	ClientSessionFilteredToStartDateEndDateErrorOut(date objectivec.IObject, date2 objectivec.IObject, out []objectivec.IObject) objectivec.IObject
	ClientSessionFilteredToStartMCTEndMCTErrorOut(mct uint64, mct2 uint64, out []objectivec.IObject) objectivec.IObject
	DurationNanoseconds() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	InitWithPIDIncludeTimelinesTimebaseRatio(pid int, timelines bool, ratio float64) SSCAMetalLayerClientSession
	ProcessName() string
	SetProcessName(value string)
	ProcessID() int
	SetProcessID(value int)
	BundleID() string
	SetBundleID(value string)
	BundleVersion() string
	SetBundleVersion(value string)
	BundleShortVersion() string
	SetBundleShortVersion(value string)
	MutableResourceSnapshotTimeline() foundation.INSArray
	SetMutableResourceSnapshotTimeline(value foundation.INSArray)
	GameSession() ISSGameSessionInterval
	SetGameSession(value ISSGameSessionInterval)
	MutableLayerIDToLayerSession() foundation.INSDictionary
	EarliestSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot
	SetEarliestSnapshot(value ISSCAMetalLayerClientResourceUsageSnapshot)
	LatestSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot
	SetLatestSnapshot(value ISSCAMetalLayerClientResourceUsageSnapshot)
	CoreAnalyticsEvent() foundation.INSDictionary
	TimebaseRatio() float64
	ResourceSnapshotTimeline() foundation.INSArray
	LayerIDToLayerSession() foundation.INSDictionary
	OverallResourceUsageInterval() ISSCAMetalLayerClientResourceUsageInterval
	ResourceUsageIntervalTimeline() foundation.INSArray
	IncludeTimelines() bool
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
	StartDate() foundation.NSDate
	EndDate() foundation.NSDate
}

// Init initializes the instance.
func (s SSCAMetalLayerClientSession) Init() SSCAMetalLayerClientSession {
	rv := objc.SendIfResponds[SSCAMetalLayerClientSession](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerClientSession) Autorelease() SSCAMetalLayerClientSession {
	rv := objc.SendIfResponds[SSCAMetalLayerClientSession](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerClientSession creates a new SSCAMetalLayerClientSession instance.
func NewSSCAMetalLayerClientSession() SSCAMetalLayerClientSession {
	class := getSSCAMetalLayerClientSessionClass()
	rv := objc.SendIfResponds[SSCAMetalLayerClientSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerClientSessionWithPIDIncludeTimelinesTimebaseRatio(pid int, timelines bool, ratio float64) SSCAMetalLayerClientSession {
	instance := getSSCAMetalLayerClientSessionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:includeTimelines:timebaseRatio:"), pid, timelines, ratio)
	return SSCAMetalLayerClientSessionFromID(rv)
}

func (s SSCAMetalLayerClientSession) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientSession) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCAMetalLayerClientSession) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientSession) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientSession) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSession) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMetalLayerClientSession) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSession) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSCAMetalLayerClientSession) _clientSessionFromLayerSessionDictFilteredResourceUsageSnapshots(dict objectivec.IObject, snapshots objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_clientSessionFromLayerSessionDict:filteredResourceUsageSnapshots:"), dict, snapshots)
	return objectivec.Object{ID: rv}
}

// ClientSessionFromLayerSessionDictFilteredResourceUsageSnapshots is an exported wrapper for the private method _clientSessionFromLayerSessionDictFilteredResourceUsageSnapshots.
func (s SSCAMetalLayerClientSession) ClientSessionFromLayerSessionDictFilteredResourceUsageSnapshots(dict objectivec.IObject, snapshots objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_clientSessionFromLayerSessionDict:filteredResourceUsageSnapshots:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clientSessionFromLayerSessionDict:filteredResourceUsageSnapshots:"}
		return nil, err
	}
	return s._clientSessionFromLayerSessionDictFilteredResourceUsageSnapshots(dict, snapshots), nil
}

// CanClientSessionFromLayerSessionDictFilteredResourceUsageSnapshots reports whether the receiver responds to the private selector _clientSessionFromLayerSessionDict:filteredResourceUsageSnapshots:.
func (s SSCAMetalLayerClientSession) CanClientSessionFromLayerSessionDictFilteredResourceUsageSnapshots() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_clientSessionFromLayerSessionDict:filteredResourceUsageSnapshots:"))
}
func (s SSCAMetalLayerClientSession) _dictionaryRepresentation(representation bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dictionaryRepresentation:"), representation)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSession) _handleResourceSnapshot(snapshot objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleResourceSnapshot:"), snapshot)
}

// HandleResourceSnapshot is an exported wrapper for the private method _handleResourceSnapshot.
func (s SSCAMetalLayerClientSession) HandleResourceSnapshot(snapshot objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleResourceSnapshot:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleResourceSnapshot:"}
		return err
	}
	s._handleResourceSnapshot(snapshot)
	return nil
}

// CanHandleResourceSnapshot reports whether the receiver responds to the private selector _handleResourceSnapshot:.
func (s SSCAMetalLayerClientSession) CanHandleResourceSnapshot() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleResourceSnapshot:"))
}
func (s SSCAMetalLayerClientSession) _metalLayerSessionForIDTimebaseRatio(id uint64, ratio float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_metalLayerSessionForID:timebaseRatio:"), id, ratio)
	return objectivec.Object{ID: rv}
}

// MetalLayerSessionForIDTimebaseRatio is an exported wrapper for the private method _metalLayerSessionForIDTimebaseRatio.
func (s SSCAMetalLayerClientSession) MetalLayerSessionForIDTimebaseRatio(id uint64, ratio float64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_metalLayerSessionForID:timebaseRatio:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_metalLayerSessionForID:timebaseRatio:"}
		return nil, err
	}
	return s._metalLayerSessionForIDTimebaseRatio(id, ratio), nil
}

// CanMetalLayerSessionForIDTimebaseRatio reports whether the receiver responds to the private selector _metalLayerSessionForID:timebaseRatio:.
func (s SSCAMetalLayerClientSession) CanMetalLayerSessionForIDTimebaseRatio() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_metalLayerSessionForID:timebaseRatio:"))
}
func (s SSCAMetalLayerClientSession) ClientSessionFilteredToStartDateEndDateErrorOut(date objectivec.IObject, date2 objectivec.IObject, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("clientSessionFilteredToStartDate:endDate:errorOut:"), date, date2, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSession) ClientSessionFilteredToStartMCTEndMCTErrorOut(mct uint64, mct2 uint64, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("clientSessionFilteredToStartMCT:endMCT:errorOut:"), mct, mct2, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSession) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSCAMetalLayerClientSession) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSCAMetalLayerClientSession) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSCAMetalLayerClientSession) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSCAMetalLayerClientSession) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSCAMetalLayerClientSession) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSCAMetalLayerClientSession) InitWithPIDIncludeTimelinesTimebaseRatio(pid int, timelines bool, ratio float64) SSCAMetalLayerClientSession {
	rv := objc.SendIfResponds[SSCAMetalLayerClientSession](s.ID, objc.Sel("initWithPID:includeTimelines:timebaseRatio:"), pid, timelines, ratio)
	return rv
}

func (s SSCAMetalLayerClientSession) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetProcessName(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessName:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) ProcessID() int {
	rv := objc.SendIfResponds[int](s.ID, objc.Sel("processID"))
	return rv
}
func (s SSCAMetalLayerClientSession) SetProcessID(value int) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessID:"), value)
}
func (s SSCAMetalLayerClientSession) BundleID() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("bundleID"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetBundleID(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBundleID:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) BundleVersion() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("bundleVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetBundleVersion(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBundleVersion:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) BundleShortVersion() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("bundleShortVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetBundleShortVersion(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBundleShortVersion:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) MutableResourceSnapshotTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableResourceSnapshotTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) SetMutableResourceSnapshotTimeline(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMutableResourceSnapshotTimeline:"), value)
}
func (s SSCAMetalLayerClientSession) GameSession() ISSGameSessionInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gameSession"))
	return SSGameSessionIntervalFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) SetGameSession(value ISSGameSessionInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGameSession:"), value)
}
func (s SSCAMetalLayerClientSession) MutableLayerIDToLayerSession() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableLayerIDToLayerSession"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) EarliestSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("earliestSnapshot"))
	return SSCAMetalLayerClientResourceUsageSnapshotFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) SetEarliestSnapshot(value ISSCAMetalLayerClientResourceUsageSnapshot) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEarliestSnapshot:"), value)
}
func (s SSCAMetalLayerClientSession) LatestSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latestSnapshot"))
	return SSCAMetalLayerClientResourceUsageSnapshotFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) SetLatestSnapshot(value ISSCAMetalLayerClientResourceUsageSnapshot) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatestSnapshot:"), value)
}
func (s SSCAMetalLayerClientSession) CoreAnalyticsEvent() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("coreAnalyticsEvent"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSCAMetalLayerClientSession) ResourceSnapshotTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("resourceSnapshotTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) LayerIDToLayerSession() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("layerIDToLayerSession"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) OverallResourceUsageInterval() ISSCAMetalLayerClientResourceUsageInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("overallResourceUsageInterval"))
	return SSCAMetalLayerClientResourceUsageIntervalFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) ResourceUsageIntervalTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("resourceUsageIntervalTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSCAMetalLayerClientSession) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerClientSession) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSCAMetalLayerClientSession) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
