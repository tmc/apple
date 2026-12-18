// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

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
//   - [SSCAMetalLayerClientSession._clientSessionFromLayerSessionDictFilteredResourceUsageSnapshots]
//   - [SSCAMetalLayerClientSession._dictionaryRepresentation]
//   - [SSCAMetalLayerClientSession._handleResourceSnapshot]
//   - [SSCAMetalLayerClientSession._metalLayerSessionForIDTimebaseRatio]
//   - [SSCAMetalLayerClientSession.BundleID]
//   - [SSCAMetalLayerClientSession.SetBundleID]
//   - [SSCAMetalLayerClientSession.BundleShortVersion]
//   - [SSCAMetalLayerClientSession.SetBundleShortVersion]
//   - [SSCAMetalLayerClientSession.BundleVersion]
//   - [SSCAMetalLayerClientSession.SetBundleVersion]
//   - [SSCAMetalLayerClientSession.ClientSessionFilteredToStartDateEndDateErrorOut]
//   - [SSCAMetalLayerClientSession.ClientSessionFilteredToStartMCTEndMCTErrorOut]
//   - [SSCAMetalLayerClientSession.CoreAnalyticsEvent]
//   - [SSCAMetalLayerClientSession.DictionaryRepresentation]
//   - [SSCAMetalLayerClientSession.DurationMachContinuousTime]
//   - [SSCAMetalLayerClientSession.DurationMs]
//   - [SSCAMetalLayerClientSession.DurationNanoseconds]
//   - [SSCAMetalLayerClientSession.DurationSeconds]
//   - [SSCAMetalLayerClientSession.EarliestSnapshot]
//   - [SSCAMetalLayerClientSession.SetEarliestSnapshot]
//   - [SSCAMetalLayerClientSession.EndDate]
//   - [SSCAMetalLayerClientSession.EndMachContinuousTime]
//   - [SSCAMetalLayerClientSession.EndMs]
//   - [SSCAMetalLayerClientSession.EndNanoseconds]
//   - [SSCAMetalLayerClientSession.EndSeconds]
//   - [SSCAMetalLayerClientSession.GameModeSupported]
//   - [SSCAMetalLayerClientSession.SetGameModeSupported]
//   - [SSCAMetalLayerClientSession.GameSession]
//   - [SSCAMetalLayerClientSession.SetGameSession]
//   - [SSCAMetalLayerClientSession.GptkBundleVersion]
//   - [SSCAMetalLayerClientSession.SetGptkBundleVersion]
//   - [SSCAMetalLayerClientSession.GptkExecName]
//   - [SSCAMetalLayerClientSession.SetGptkExecName]
//   - [SSCAMetalLayerClientSession.GptkGraphicsAPI]
//   - [SSCAMetalLayerClientSession.SetGptkGraphicsAPI]
//   - [SSCAMetalLayerClientSession.GptkMPLBundleVersion]
//   - [SSCAMetalLayerClientSession.SetGptkMPLBundleVersion]
//   - [SSCAMetalLayerClientSession.HasMetal4APIUsage]
//   - [SSCAMetalLayerClientSession.SetHasMetal4APIUsage]
//   - [SSCAMetalLayerClientSession.IncludeTimelines]
//   - [SSCAMetalLayerClientSession.IsProcessTranslated]
//   - [SSCAMetalLayerClientSession.SetIsProcessTranslated]
//   - [SSCAMetalLayerClientSession.JsonDescription]
//   - [SSCAMetalLayerClientSession.LatestSnapshot]
//   - [SSCAMetalLayerClientSession.SetLatestSnapshot]
//   - [SSCAMetalLayerClientSession.LayerIDToLayerSession]
//   - [SSCAMetalLayerClientSession.MutableLayerIDToLayerSession]
//   - [SSCAMetalLayerClientSession.MutableResourceSnapshotTimeline]
//   - [SSCAMetalLayerClientSession.SetMutableResourceSnapshotTimeline]
//   - [SSCAMetalLayerClientSession.OverallResourceUsageInterval]
//   - [SSCAMetalLayerClientSession.ProcessID]
//   - [SSCAMetalLayerClientSession.SetProcessID]
//   - [SSCAMetalLayerClientSession.ProcessName]
//   - [SSCAMetalLayerClientSession.SetProcessName]
//   - [SSCAMetalLayerClientSession.ResourceSnapshotTimeline]
//   - [SSCAMetalLayerClientSession.ResourceUsageIntervalTimeline]
//   - [SSCAMetalLayerClientSession.StartDate]
//   - [SSCAMetalLayerClientSession.StartMachContinuousTime]
//   - [SSCAMetalLayerClientSession.StartMs]
//   - [SSCAMetalLayerClientSession.StartNanoseconds]
//   - [SSCAMetalLayerClientSession.StartSeconds]
//   - [SSCAMetalLayerClientSession.TimebaseRatio]
//   - [SSCAMetalLayerClientSession.InitWithPIDIncludeTimelinesTimebaseRatio]
//   - [SSCAMetalLayerClientSession.DebugDescription]
//   - [SSCAMetalLayerClientSession.Description]
//   - [SSCAMetalLayerClientSession.Hash]
//   - [SSCAMetalLayerClientSession.Superclass]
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
//   - [ISSCAMetalLayerClientSession._clientSessionFromLayerSessionDictFilteredResourceUsageSnapshots]
//   - [ISSCAMetalLayerClientSession._dictionaryRepresentation]
//   - [ISSCAMetalLayerClientSession._handleResourceSnapshot]
//   - [ISSCAMetalLayerClientSession._metalLayerSessionForIDTimebaseRatio]
//   - [ISSCAMetalLayerClientSession.BundleID]
//   - [ISSCAMetalLayerClientSession.SetBundleID]
//   - [ISSCAMetalLayerClientSession.BundleShortVersion]
//   - [ISSCAMetalLayerClientSession.SetBundleShortVersion]
//   - [ISSCAMetalLayerClientSession.BundleVersion]
//   - [ISSCAMetalLayerClientSession.SetBundleVersion]
//   - [ISSCAMetalLayerClientSession.ClientSessionFilteredToStartDateEndDateErrorOut]
//   - [ISSCAMetalLayerClientSession.ClientSessionFilteredToStartMCTEndMCTErrorOut]
//   - [ISSCAMetalLayerClientSession.CoreAnalyticsEvent]
//   - [ISSCAMetalLayerClientSession.DictionaryRepresentation]
//   - [ISSCAMetalLayerClientSession.DurationMachContinuousTime]
//   - [ISSCAMetalLayerClientSession.DurationMs]
//   - [ISSCAMetalLayerClientSession.DurationNanoseconds]
//   - [ISSCAMetalLayerClientSession.DurationSeconds]
//   - [ISSCAMetalLayerClientSession.EarliestSnapshot]
//   - [ISSCAMetalLayerClientSession.SetEarliestSnapshot]
//   - [ISSCAMetalLayerClientSession.EndDate]
//   - [ISSCAMetalLayerClientSession.EndMachContinuousTime]
//   - [ISSCAMetalLayerClientSession.EndMs]
//   - [ISSCAMetalLayerClientSession.EndNanoseconds]
//   - [ISSCAMetalLayerClientSession.EndSeconds]
//   - [ISSCAMetalLayerClientSession.GameModeSupported]
//   - [ISSCAMetalLayerClientSession.SetGameModeSupported]
//   - [ISSCAMetalLayerClientSession.GameSession]
//   - [ISSCAMetalLayerClientSession.SetGameSession]
//   - [ISSCAMetalLayerClientSession.GptkBundleVersion]
//   - [ISSCAMetalLayerClientSession.SetGptkBundleVersion]
//   - [ISSCAMetalLayerClientSession.GptkExecName]
//   - [ISSCAMetalLayerClientSession.SetGptkExecName]
//   - [ISSCAMetalLayerClientSession.GptkGraphicsAPI]
//   - [ISSCAMetalLayerClientSession.SetGptkGraphicsAPI]
//   - [ISSCAMetalLayerClientSession.GptkMPLBundleVersion]
//   - [ISSCAMetalLayerClientSession.SetGptkMPLBundleVersion]
//   - [ISSCAMetalLayerClientSession.HasMetal4APIUsage]
//   - [ISSCAMetalLayerClientSession.SetHasMetal4APIUsage]
//   - [ISSCAMetalLayerClientSession.IncludeTimelines]
//   - [ISSCAMetalLayerClientSession.IsProcessTranslated]
//   - [ISSCAMetalLayerClientSession.SetIsProcessTranslated]
//   - [ISSCAMetalLayerClientSession.JsonDescription]
//   - [ISSCAMetalLayerClientSession.LatestSnapshot]
//   - [ISSCAMetalLayerClientSession.SetLatestSnapshot]
//   - [ISSCAMetalLayerClientSession.LayerIDToLayerSession]
//   - [ISSCAMetalLayerClientSession.MutableLayerIDToLayerSession]
//   - [ISSCAMetalLayerClientSession.MutableResourceSnapshotTimeline]
//   - [ISSCAMetalLayerClientSession.SetMutableResourceSnapshotTimeline]
//   - [ISSCAMetalLayerClientSession.OverallResourceUsageInterval]
//   - [ISSCAMetalLayerClientSession.ProcessID]
//   - [ISSCAMetalLayerClientSession.SetProcessID]
//   - [ISSCAMetalLayerClientSession.ProcessName]
//   - [ISSCAMetalLayerClientSession.SetProcessName]
//   - [ISSCAMetalLayerClientSession.ResourceSnapshotTimeline]
//   - [ISSCAMetalLayerClientSession.ResourceUsageIntervalTimeline]
//   - [ISSCAMetalLayerClientSession.StartDate]
//   - [ISSCAMetalLayerClientSession.StartMachContinuousTime]
//   - [ISSCAMetalLayerClientSession.StartMs]
//   - [ISSCAMetalLayerClientSession.StartNanoseconds]
//   - [ISSCAMetalLayerClientSession.StartSeconds]
//   - [ISSCAMetalLayerClientSession.TimebaseRatio]
//   - [ISSCAMetalLayerClientSession.InitWithPIDIncludeTimelinesTimebaseRatio]
//   - [ISSCAMetalLayerClientSession.DebugDescription]
//   - [ISSCAMetalLayerClientSession.Description]
//   - [ISSCAMetalLayerClientSession.Hash]
//   - [ISSCAMetalLayerClientSession.Superclass]
type ISSCAMetalLayerClientSession interface {
	objectivec.IObject

	// Topic: Methods

	_clientSessionFromLayerSessionDictFilteredResourceUsageSnapshots(dict objectivec.IObject, snapshots objectivec.IObject) objectivec.IObject
	_dictionaryRepresentation(representation bool) objectivec.IObject
	_handleResourceSnapshot(snapshot objectivec.IObject)
	_metalLayerSessionForIDTimebaseRatio(id uint64, ratio float64) objectivec.IObject
	BundleID() string
	SetBundleID(value string)
	BundleShortVersion() string
	SetBundleShortVersion(value string)
	BundleVersion() string
	SetBundleVersion(value string)
	ClientSessionFilteredToStartDateEndDateErrorOut(date objectivec.IObject, date2 objectivec.IObject, out *objc.ID) objectivec.IObject
	ClientSessionFilteredToStartMCTEndMCTErrorOut(mct uint64, mct2 uint64, out *objc.ID) objectivec.IObject
	CoreAnalyticsEvent() foundation.INSDictionary
	DictionaryRepresentation() objectivec.IObject
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EarliestSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot
	SetEarliestSnapshot(value ISSCAMetalLayerClientResourceUsageSnapshot)
	EndDate() foundation.NSDate
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	GameModeSupported() int32
	SetGameModeSupported(value int32)
	GameSession() ISSGameSessionInterval
	SetGameSession(value ISSGameSessionInterval)
	GptkBundleVersion() string
	SetGptkBundleVersion(value string)
	GptkExecName() string
	SetGptkExecName(value string)
	GptkGraphicsAPI() string
	SetGptkGraphicsAPI(value string)
	GptkMPLBundleVersion() string
	SetGptkMPLBundleVersion(value string)
	HasMetal4APIUsage() foundation.NSNumber
	SetHasMetal4APIUsage(value foundation.NSNumber)
	IncludeTimelines() bool
	IsProcessTranslated() foundation.NSNumber
	SetIsProcessTranslated(value foundation.NSNumber)
	JsonDescription(description uint64) objectivec.IObject
	LatestSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot
	SetLatestSnapshot(value ISSCAMetalLayerClientResourceUsageSnapshot)
	LayerIDToLayerSession() foundation.INSDictionary
	MutableLayerIDToLayerSession() foundation.INSDictionary
	MutableResourceSnapshotTimeline() foundation.INSArray
	SetMutableResourceSnapshotTimeline(value foundation.INSArray)
	OverallResourceUsageInterval() ISSCAMetalLayerClientResourceUsageInterval
	ProcessID() int32
	SetProcessID(value int32)
	ProcessName() string
	SetProcessName(value string)
	ResourceSnapshotTimeline() foundation.INSArray
	ResourceUsageIntervalTimeline() foundation.INSArray
	StartDate() foundation.NSDate
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	InitWithPIDIncludeTimelinesTimebaseRatio(pid int32, timelines bool, ratio float64) SSCAMetalLayerClientSession
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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

func NewSSCAMetalLayerClientSessionWithPIDIncludeTimelinesTimebaseRatio(pid int32, timelines bool, ratio float64) SSCAMetalLayerClientSession {
	instance := getSSCAMetalLayerClientSessionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:includeTimelines:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerClientSession{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:includeTimelines:timebaseRatio:"), pid, timelines, ratio)
	return SSCAMetalLayerClientSessionFromID(rv)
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
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_handleResourceSnapshot:"), snapshot)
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
func (s SSCAMetalLayerClientSession) ClientSessionFilteredToStartDateEndDateErrorOut(date objectivec.IObject, date2 objectivec.IObject, out *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("clientSessionFilteredToStartDate:endDate:errorOut:"), date, date2, unsafe.Pointer(out))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSession) ClientSessionFilteredToStartMCTEndMCTErrorOut(mct uint64, mct2 uint64, out *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("clientSessionFilteredToStartMCT:endMCT:errorOut:"), mct, mct2, unsafe.Pointer(out))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSession) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSession) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientSession) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMetalLayerClientSession) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSCAMetalLayerClientSession) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCAMetalLayerClientSession) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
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
func (s SSCAMetalLayerClientSession) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSession) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientSession) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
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
func (s SSCAMetalLayerClientSession) InitWithPIDIncludeTimelinesTimebaseRatio(pid int32, timelines bool, ratio float64) SSCAMetalLayerClientSession {
	rv := objc.SendIfResponds[SSCAMetalLayerClientSession](s.ID, objc.Sel("initWithPID:includeTimelines:timebaseRatio:"), pid, timelines, ratio)
	return rv
}

func (s SSCAMetalLayerClientSession) BundleID() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("bundleID"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetBundleID(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBundleID:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) BundleShortVersion() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("bundleShortVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetBundleShortVersion(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBundleShortVersion:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) BundleVersion() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("bundleVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetBundleVersion(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBundleVersion:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) CoreAnalyticsEvent() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("coreAnalyticsEvent"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) EarliestSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("earliestSnapshot"))
	return SSCAMetalLayerClientResourceUsageSnapshotFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) SetEarliestSnapshot(value ISSCAMetalLayerClientResourceUsageSnapshot) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEarliestSnapshot:"), value)
}
func (s SSCAMetalLayerClientSession) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) GameModeSupported() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("gameModeSupported"))
	return rv
}
func (s SSCAMetalLayerClientSession) SetGameModeSupported(value int32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGameModeSupported:"), value)
}
func (s SSCAMetalLayerClientSession) GameSession() ISSGameSessionInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gameSession"))
	return SSGameSessionIntervalFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) SetGameSession(value ISSGameSessionInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGameSession:"), value)
}
func (s SSCAMetalLayerClientSession) GptkBundleVersion() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkBundleVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetGptkBundleVersion(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGptkBundleVersion:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) GptkExecName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkExecName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetGptkExecName(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGptkExecName:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) GptkGraphicsAPI() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkGraphicsAPI"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetGptkGraphicsAPI(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGptkGraphicsAPI:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) GptkMPLBundleVersion() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkMPLBundleVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetGptkMPLBundleVersion(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGptkMPLBundleVersion:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) HasMetal4APIUsage() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("hasMetal4APIUsage"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) SetHasMetal4APIUsage(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setHasMetal4APIUsage:"), value)
}
func (s SSCAMetalLayerClientSession) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerClientSession) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSCAMetalLayerClientSession) IsProcessTranslated() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("isProcessTranslated"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) SetIsProcessTranslated(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIsProcessTranslated:"), value)
}
func (s SSCAMetalLayerClientSession) LatestSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latestSnapshot"))
	return SSCAMetalLayerClientResourceUsageSnapshotFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) SetLatestSnapshot(value ISSCAMetalLayerClientResourceUsageSnapshot) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatestSnapshot:"), value)
}
func (s SSCAMetalLayerClientSession) LayerIDToLayerSession() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("layerIDToLayerSession"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) MutableLayerIDToLayerSession() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableLayerIDToLayerSession"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) MutableResourceSnapshotTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableResourceSnapshotTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) SetMutableResourceSnapshotTimeline(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMutableResourceSnapshotTimeline:"), value)
}
func (s SSCAMetalLayerClientSession) OverallResourceUsageInterval() ISSCAMetalLayerClientResourceUsageInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("overallResourceUsageInterval"))
	return SSCAMetalLayerClientResourceUsageIntervalFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) ProcessID() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("processID"))
	return rv
}
func (s SSCAMetalLayerClientSession) SetProcessID(value int32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessID:"), value)
}
func (s SSCAMetalLayerClientSession) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSession) SetProcessName(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessName:"), objc.String(value))
}
func (s SSCAMetalLayerClientSession) ResourceSnapshotTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("resourceSnapshotTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) ResourceUsageIntervalTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("resourceUsageIntervalTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSession) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCAMetalLayerClientSession) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
