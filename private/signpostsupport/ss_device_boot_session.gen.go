// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSDeviceBootSession] class.
var (
	_SSDeviceBootSessionClass     SSDeviceBootSessionClass
	_SSDeviceBootSessionClassOnce sync.Once
)

func getSSDeviceBootSessionClass() SSDeviceBootSessionClass {
	_SSDeviceBootSessionClassOnce.Do(func() {
		_SSDeviceBootSessionClass = SSDeviceBootSessionClass{class: objc.GetClass("SSDeviceBootSession")}
	})
	return _SSDeviceBootSessionClass
}

// GetSSDeviceBootSessionClass returns the class object for SSDeviceBootSession.
func GetSSDeviceBootSessionClass() SSDeviceBootSessionClass {
	return getSSDeviceBootSessionClass()
}

type SSDeviceBootSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSDeviceBootSessionClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSDeviceBootSessionClass) Alloc() SSDeviceBootSession {
	rv := objc.SendIfResponds[SSDeviceBootSession](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSDeviceBootSession._clientSessionForPIDTimebaseRatio]
//   - [SSDeviceBootSession._updateDates]
//   - [SSDeviceBootSession.CoreAnalyticsEvents]
//   - [SSDeviceBootSession.DictionaryRepresentation]
//   - [SSDeviceBootSession.EarliestDate]
//   - [SSDeviceBootSession.SetEarliestDate]
//   - [SSDeviceBootSession.IncludeTimelines]
//   - [SSDeviceBootSession.JsonDescription]
//   - [SSDeviceBootSession.LatestDate]
//   - [SSDeviceBootSession.SetLatestDate]
//   - [SSDeviceBootSession.MutableChronologicalClientSessions]
//   - [SSDeviceBootSession.MutableProcessIDToClientSession]
//   - [SSDeviceBootSession.ParentAccumulator]
//   - [SSDeviceBootSession.ProcessIDToClientSession]
//   - [SSDeviceBootSession.ProcessNameToClientSessions]
//   - [SSDeviceBootSession.InitWithIncludeTimelines]
//   - [SSDeviceBootSession.DebugDescription]
//   - [SSDeviceBootSession.Description]
//   - [SSDeviceBootSession.Hash]
//   - [SSDeviceBootSession.Superclass]
type SSDeviceBootSession struct {
	objectivec.Object
}

// SSDeviceBootSessionFromID constructs a [SSDeviceBootSession] from an objc.ID.
func SSDeviceBootSessionFromID(id objc.ID) SSDeviceBootSession {
	return SSDeviceBootSession{objectivec.Object{ID: id}}
}

// Ensure SSDeviceBootSession implements ISSDeviceBootSession.
var _ ISSDeviceBootSession = SSDeviceBootSession{}

// An interface definition for the [SSDeviceBootSession] class.
//
// # Methods
//
//   - [ISSDeviceBootSession._clientSessionForPIDTimebaseRatio]
//   - [ISSDeviceBootSession._updateDates]
//   - [ISSDeviceBootSession.CoreAnalyticsEvents]
//   - [ISSDeviceBootSession.DictionaryRepresentation]
//   - [ISSDeviceBootSession.EarliestDate]
//   - [ISSDeviceBootSession.SetEarliestDate]
//   - [ISSDeviceBootSession.IncludeTimelines]
//   - [ISSDeviceBootSession.JsonDescription]
//   - [ISSDeviceBootSession.LatestDate]
//   - [ISSDeviceBootSession.SetLatestDate]
//   - [ISSDeviceBootSession.MutableChronologicalClientSessions]
//   - [ISSDeviceBootSession.MutableProcessIDToClientSession]
//   - [ISSDeviceBootSession.ParentAccumulator]
//   - [ISSDeviceBootSession.ProcessIDToClientSession]
//   - [ISSDeviceBootSession.ProcessNameToClientSessions]
//   - [ISSDeviceBootSession.InitWithIncludeTimelines]
//   - [ISSDeviceBootSession.DebugDescription]
//   - [ISSDeviceBootSession.Description]
//   - [ISSDeviceBootSession.Hash]
//   - [ISSDeviceBootSession.Superclass]
type ISSDeviceBootSession interface {
	objectivec.IObject

	// Topic: Methods

	_clientSessionForPIDTimebaseRatio(pid int32, ratio float64) objectivec.IObject
	_updateDates(dates objectivec.IObject)
	CoreAnalyticsEvents() objectivec.IObject
	DictionaryRepresentation() objectivec.IObject
	EarliestDate() foundation.NSDate
	SetEarliestDate(value foundation.NSDate)
	IncludeTimelines() bool
	JsonDescription(description uint64) objectivec.IObject
	LatestDate() foundation.NSDate
	SetLatestDate(value foundation.NSDate)
	MutableChronologicalClientSessions() foundation.INSArray
	MutableProcessIDToClientSession() foundation.INSDictionary
	ParentAccumulator() ISSCAMetalLayerClientSessionAccumulator
	ProcessIDToClientSession() foundation.INSDictionary
	ProcessNameToClientSessions() foundation.INSDictionary
	InitWithIncludeTimelines(timelines bool) SSDeviceBootSession
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSDeviceBootSession) Init() SSDeviceBootSession {
	rv := objc.SendIfResponds[SSDeviceBootSession](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSDeviceBootSession) Autorelease() SSDeviceBootSession {
	rv := objc.SendIfResponds[SSDeviceBootSession](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSDeviceBootSession creates a new SSDeviceBootSession instance.
func NewSSDeviceBootSession() SSDeviceBootSession {
	class := getSSDeviceBootSessionClass()
	rv := objc.SendIfResponds[SSDeviceBootSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSDeviceBootSessionWithIncludeTimelines(timelines bool) SSDeviceBootSession {
	instance := getSSDeviceBootSessionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIncludeTimelines:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSDeviceBootSession{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIncludeTimelines:"), timelines)
	return SSDeviceBootSessionFromID(rv)
}

func (s SSDeviceBootSession) _clientSessionForPIDTimebaseRatio(pid int32, ratio float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_clientSessionForPID:timebaseRatio:"), pid, ratio)
	return objectivec.Object{ID: rv}
}

// ClientSessionForPIDTimebaseRatio is an exported wrapper for the private method _clientSessionForPIDTimebaseRatio.
func (s SSDeviceBootSession) ClientSessionForPIDTimebaseRatio(pid int32, ratio float64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_clientSessionForPID:timebaseRatio:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clientSessionForPID:timebaseRatio:"}
		return nil, err
	}
	return s._clientSessionForPIDTimebaseRatio(pid, ratio), nil
}

// CanClientSessionForPIDTimebaseRatio reports whether the receiver responds to the private selector _clientSessionForPID:timebaseRatio:.
func (s SSDeviceBootSession) CanClientSessionForPIDTimebaseRatio() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_clientSessionForPID:timebaseRatio:"))
}
func (s SSDeviceBootSession) _updateDates(dates objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_updateDates:"), dates)
}

// UpdateDates is an exported wrapper for the private method _updateDates.
func (s SSDeviceBootSession) UpdateDates(dates objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_updateDates:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateDates:"}
		return err
	}
	s._updateDates(dates)
	return nil
}

// CanUpdateDates reports whether the receiver responds to the private selector _updateDates:.
func (s SSDeviceBootSession) CanUpdateDates() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_updateDates:"))
}
func (s SSDeviceBootSession) CoreAnalyticsEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("coreAnalyticsEvents"))
	return objectivec.Object{ID: rv}
}
func (s SSDeviceBootSession) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSDeviceBootSession) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSDeviceBootSession) InitWithIncludeTimelines(timelines bool) SSDeviceBootSession {
	rv := objc.SendIfResponds[SSDeviceBootSession](s.ID, objc.Sel("initWithIncludeTimelines:"), timelines)
	return rv
}

func (s SSDeviceBootSession) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSDeviceBootSession) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSDeviceBootSession) EarliestDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("earliestDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) SetEarliestDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEarliestDate:"), value)
}
func (s SSDeviceBootSession) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSDeviceBootSession) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSDeviceBootSession) LatestDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latestDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) SetLatestDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatestDate:"), value)
}
func (s SSDeviceBootSession) MutableChronologicalClientSessions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableChronologicalClientSessions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) MutableProcessIDToClientSession() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableProcessIDToClientSession"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) ParentAccumulator() ISSCAMetalLayerClientSessionAccumulator {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("parentAccumulator"))
	return SSCAMetalLayerClientSessionAccumulatorFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) ProcessIDToClientSession() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processIDToClientSession"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) ProcessNameToClientSessions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processNameToClientSessions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
