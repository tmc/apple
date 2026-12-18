// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSRSInFlightInfo] class.
var (
	_SSRSInFlightInfoClass     SSRSInFlightInfoClass
	_SSRSInFlightInfoClassOnce sync.Once
)

func getSSRSInFlightInfoClass() SSRSInFlightInfoClass {
	_SSRSInFlightInfoClassOnce.Do(func() {
		_SSRSInFlightInfoClass = SSRSInFlightInfoClass{class: objc.GetClass("_SSRSInFlightInfo")}
	})
	return _SSRSInFlightInfoClass
}

// GetSSRSInFlightInfoClass returns the class object for _SSRSInFlightInfo.
func GetSSRSInFlightInfoClass() SSRSInFlightInfoClass {
	return getSSRSInFlightInfoClass()
}

type SSRSInFlightInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSRSInFlightInfoClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSRSInFlightInfoClass) Alloc() SSRSInFlightInfo {
	rv := objc.SendIfResponds[SSRSInFlightInfo](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSRSInFlightInfo.MostRecentVolatileMetadata]
//   - [SSRSInFlightInfo.SetMostRecentVolatileMetadata]
//   - [SSRSInFlightInfo.State]
//   - [SSRSInFlightInfo.InitWithStartEvent]
type SSRSInFlightInfo struct {
	objectivec.Object
}

// SSRSInFlightInfoFromID constructs a [SSRSInFlightInfo] from an objc.ID.
func SSRSInFlightInfoFromID(id objc.ID) SSRSInFlightInfo {
	return SSRSInFlightInfo{objectivec.Object{ID: id}}
}

// Ensure SSRSInFlightInfo implements ISSRSInFlightInfo.
var _ ISSRSInFlightInfo = SSRSInFlightInfo{}

// An interface definition for the [SSRSInFlightInfo] class.
//
// # Methods
//
//   - [ISSRSInFlightInfo.MostRecentVolatileMetadata]
//   - [ISSRSInFlightInfo.SetMostRecentVolatileMetadata]
//   - [ISSRSInFlightInfo.State]
//   - [ISSRSInFlightInfo.InitWithStartEvent]
type ISSRSInFlightInfo interface {
	objectivec.IObject

	// Topic: Methods

	MostRecentVolatileMetadata() foundation.INSDictionary
	SetMostRecentVolatileMetadata(value foundation.INSDictionary)
	State() ISSReportedState
	InitWithStartEvent(event objectivec.IObject) SSRSInFlightInfo
}

// Init initializes the instance.
func (s SSRSInFlightInfo) Init() SSRSInFlightInfo {
	rv := objc.SendIfResponds[SSRSInFlightInfo](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSRSInFlightInfo) Autorelease() SSRSInFlightInfo {
	rv := objc.SendIfResponds[SSRSInFlightInfo](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSRSInFlightInfo creates a new SSRSInFlightInfo instance.
func NewSSRSInFlightInfo() SSRSInFlightInfo {
	class := getSSRSInFlightInfoClass()
	rv := objc.SendIfResponds[SSRSInFlightInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSRSInFlightInfoWithStartEvent(event objectivec.IObject) SSRSInFlightInfo {
	instance := getSSRSInFlightInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSRSInFlightInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartEvent:"), event)
	return SSRSInFlightInfoFromID(rv)
}

func (s SSRSInFlightInfo) InitWithStartEvent(event objectivec.IObject) SSRSInFlightInfo {
	rv := objc.SendIfResponds[SSRSInFlightInfo](s.ID, objc.Sel("initWithStartEvent:"), event)
	return rv
}

func (s SSRSInFlightInfo) MostRecentVolatileMetadata() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mostRecentVolatileMetadata"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSRSInFlightInfo) SetMostRecentVolatileMetadata(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMostRecentVolatileMetadata:"), value)
}
func (s SSRSInFlightInfo) State() ISSReportedState {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("state"))
	return SSReportedStateFromID(objc.ID(rv))
}
