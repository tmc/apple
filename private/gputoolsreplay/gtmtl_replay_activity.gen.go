// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivity] class.
var (
	_GTMTLReplayActivityClass     GTMTLReplayActivityClass
	_GTMTLReplayActivityClassOnce sync.Once
)

func getGTMTLReplayActivityClass() GTMTLReplayActivityClass {
	_GTMTLReplayActivityClassOnce.Do(func() {
		_GTMTLReplayActivityClass = GTMTLReplayActivityClass{class: objc.GetClass("GTMTLReplayActivity")}
	})
	return _GTMTLReplayActivityClass
}

// GetGTMTLReplayActivityClass returns the class object for GTMTLReplayActivity.
func GetGTMTLReplayActivityClass() GTMTLReplayActivityClass {
	return getGTMTLReplayActivityClass()
}

type GTMTLReplayActivityClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityClass) Alloc() GTMTLReplayActivity {
	rv := objc.SendIfResponds[GTMTLReplayActivity](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayActivity.EndTime]
//   - [GTMTLReplayActivity.SetEndTime]
//   - [GTMTLReplayActivity.JsonObject]
//   - [GTMTLReplayActivity.MessageSerial]
//   - [GTMTLReplayActivity.OutputToLog]
//   - [GTMTLReplayActivity.PreviousActivity]
//   - [GTMTLReplayActivity.SetPreviousActivity]
//   - [GTMTLReplayActivity.SignpostIntervalBegin]
//   - [GTMTLReplayActivity.Summary]
//   - [GTMTLReplayActivity.InitWithType]
type GTMTLReplayActivity struct {
	objectivec.Object
}

// GTMTLReplayActivityFromID constructs a [GTMTLReplayActivity] from an objc.ID.
func GTMTLReplayActivityFromID(id objc.ID) GTMTLReplayActivity {
	return GTMTLReplayActivity{objectivec.Object{ID: id}}
}

// Ensure GTMTLReplayActivity implements IGTMTLReplayActivity.
var _ IGTMTLReplayActivity = GTMTLReplayActivity{}

// An interface definition for the [GTMTLReplayActivity] class.
//
// # Methods
//
//   - [IGTMTLReplayActivity.EndTime]
//   - [IGTMTLReplayActivity.SetEndTime]
//   - [IGTMTLReplayActivity.JsonObject]
//   - [IGTMTLReplayActivity.MessageSerial]
//   - [IGTMTLReplayActivity.OutputToLog]
//   - [IGTMTLReplayActivity.PreviousActivity]
//   - [IGTMTLReplayActivity.SetPreviousActivity]
//   - [IGTMTLReplayActivity.SignpostIntervalBegin]
//   - [IGTMTLReplayActivity.Summary]
//   - [IGTMTLReplayActivity.InitWithType]
type IGTMTLReplayActivity interface {
	objectivec.IObject

	// Topic: Methods

	EndTime() uint64
	SetEndTime(value uint64)
	JsonObject() objectivec.IObject
	MessageSerial() uint32
	OutputToLog(log objectivec.IObject)
	PreviousActivity() IGTMTLReplayActivity
	SetPreviousActivity(value IGTMTLReplayActivity)
	SignpostIntervalBegin(begin uint64)
	Summary() objectivec.IObject
	InitWithType(type_ objectivec.IObject) GTMTLReplayActivity
}

// Init initializes the instance.
func (g GTMTLReplayActivity) Init() GTMTLReplayActivity {
	rv := objc.SendIfResponds[GTMTLReplayActivity](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivity) Autorelease() GTMTLReplayActivity {
	rv := objc.SendIfResponds[GTMTLReplayActivity](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivity creates a new GTMTLReplayActivity instance.
func NewGTMTLReplayActivity() GTMTLReplayActivity {
	class := getGTMTLReplayActivityClass()
	rv := objc.SendIfResponds[GTMTLReplayActivity](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityWithType(type_ objectivec.IObject) GTMTLReplayActivity {
	instance := getGTMTLReplayActivityClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivity{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:"), type_)
	return GTMTLReplayActivityFromID(rv)
}

func (g GTMTLReplayActivity) JsonObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("jsonObject"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayActivity) MessageSerial() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("messageSerial"))
	return rv
}
func (g GTMTLReplayActivity) OutputToLog(log objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("outputToLog:"), log)
}
func (g GTMTLReplayActivity) SignpostIntervalBegin(begin uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("signpostIntervalBegin:"), begin)
}
func (g GTMTLReplayActivity) Summary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("summary"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayActivity) InitWithType(type_ objectivec.IObject) GTMTLReplayActivity {
	rv := objc.SendIfResponds[GTMTLReplayActivity](g.ID, objc.Sel("initWithType:"), type_)
	return rv
}

func (g GTMTLReplayActivity) EndTime() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("endTime"))
	return rv
}
func (g GTMTLReplayActivity) SetEndTime(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEndTime:"), value)
}
func (g GTMTLReplayActivity) PreviousActivity() IGTMTLReplayActivity {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("previousActivity"))
	return GTMTLReplayActivityFromID(objc.ID(rv))
}
func (g GTMTLReplayActivity) SetPreviousActivity(value IGTMTLReplayActivity) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreviousActivity:"), value)
}
