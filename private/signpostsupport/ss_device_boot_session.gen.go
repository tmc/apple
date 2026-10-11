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
//   - [SSDeviceBootSession.DictionaryRepresentation]
//   - [SSDeviceBootSession.JsonDescription]
//   - [SSDeviceBootSession._clientSessionForPIDTimebaseRatio]
//   - [SSDeviceBootSession._updateDates]
//   - [SSDeviceBootSession.CoreAnalyticsEvents]
//   - [SSDeviceBootSession.InitWithIncludeTimelines]
//   - [SSDeviceBootSession.MutableChronologicalClientSessions]
//   - [SSDeviceBootSession.EarliestDate]
//   - [SSDeviceBootSession.SetEarliestDate]
//   - [SSDeviceBootSession.LatestDate]
//   - [SSDeviceBootSession.SetLatestDate]
//   - [SSDeviceBootSession.ParentAccumulator]
//   - [SSDeviceBootSession.MutableProcessIDToClientSession]
//   - [SSDeviceBootSession.ProcessIDToClientSession]
//   - [SSDeviceBootSession.ProcessNameToClientSessions]
//   - [SSDeviceBootSession.IncludeTimelines]
//   - [SSDeviceBootSession.Hash]
//   - [SSDeviceBootSession.Superclass]
//   - [SSDeviceBootSession.Description]
//   - [SSDeviceBootSession.DebugDescription]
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
//   - [ISSDeviceBootSession.DictionaryRepresentation]
//   - [ISSDeviceBootSession.JsonDescription]
//   - [ISSDeviceBootSession._clientSessionForPIDTimebaseRatio]
//   - [ISSDeviceBootSession._updateDates]
//   - [ISSDeviceBootSession.CoreAnalyticsEvents]
//   - [ISSDeviceBootSession.InitWithIncludeTimelines]
//   - [ISSDeviceBootSession.MutableChronologicalClientSessions]
//   - [ISSDeviceBootSession.EarliestDate]
//   - [ISSDeviceBootSession.SetEarliestDate]
//   - [ISSDeviceBootSession.LatestDate]
//   - [ISSDeviceBootSession.SetLatestDate]
//   - [ISSDeviceBootSession.ParentAccumulator]
//   - [ISSDeviceBootSession.MutableProcessIDToClientSession]
//   - [ISSDeviceBootSession.ProcessIDToClientSession]
//   - [ISSDeviceBootSession.ProcessNameToClientSessions]
//   - [ISSDeviceBootSession.IncludeTimelines]
//   - [ISSDeviceBootSession.Hash]
//   - [ISSDeviceBootSession.Superclass]
//   - [ISSDeviceBootSession.Description]
//   - [ISSDeviceBootSession.DebugDescription]
type ISSDeviceBootSession interface {
	objectivec.IObject

	// Topic: Methods

	DictionaryRepresentation() objectivec.IObject
	JsonDescription(description uint64) objectivec.IObject
	_clientSessionForPIDTimebaseRatio(pid int, ratio float64) objectivec.IObject
	_updateDates(dates objectivec.IObject)
	CoreAnalyticsEvents() objectivec.IObject
	InitWithIncludeTimelines(timelines bool) SSDeviceBootSession
	MutableChronologicalClientSessions() foundation.INSArray
	EarliestDate() foundation.NSDate
	SetEarliestDate(value foundation.NSDate)
	LatestDate() foundation.NSDate
	SetLatestDate(value foundation.NSDate)
	ParentAccumulator() ISSCAMetalLayerClientSessionAccumulator
	MutableProcessIDToClientSession() foundation.INSDictionary
	ProcessIDToClientSession() foundation.INSDictionary
	ProcessNameToClientSessions() foundation.INSDictionary
	IncludeTimelines() bool
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIncludeTimelines:"), timelines)
	return SSDeviceBootSessionFromID(rv)
}

func (s SSDeviceBootSession) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSDeviceBootSession) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSDeviceBootSession) _clientSessionForPIDTimebaseRatio(pid int, ratio float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_clientSessionForPID:timebaseRatio:"), pid, ratio)
	return objectivec.Object{ID: rv}
}

// ClientSessionForPIDTimebaseRatio is an exported wrapper for the private method _clientSessionForPIDTimebaseRatio.
func (s SSDeviceBootSession) ClientSessionForPIDTimebaseRatio(pid int, ratio float64) (objectivec.IObject, error) {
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
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_updateDates:"), dates)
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
func (s SSDeviceBootSession) InitWithIncludeTimelines(timelines bool) SSDeviceBootSession {
	rv := objc.SendIfResponds[SSDeviceBootSession](s.ID, objc.Sel("initWithIncludeTimelines:"), timelines)
	return rv
}

func (s SSDeviceBootSession) MutableChronologicalClientSessions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableChronologicalClientSessions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) EarliestDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("earliestDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) SetEarliestDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEarliestDate:"), value)
}
func (s SSDeviceBootSession) LatestDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latestDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) SetLatestDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatestDate:"), value)
}
func (s SSDeviceBootSession) ParentAccumulator() ISSCAMetalLayerClientSessionAccumulator {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("parentAccumulator"))
	return SSCAMetalLayerClientSessionAccumulatorFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) MutableProcessIDToClientSession() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableProcessIDToClientSession"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) ProcessIDToClientSession() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processIDToClientSession"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) ProcessNameToClientSessions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processNameToClientSessions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSDeviceBootSession) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSDeviceBootSession) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSDeviceBootSession) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSDeviceBootSession) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSDeviceBootSession) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
