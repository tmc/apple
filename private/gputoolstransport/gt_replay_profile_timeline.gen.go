// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayProfileTimeline] class.
var (
	_GTReplayProfileTimelineClass     GTReplayProfileTimelineClass
	_GTReplayProfileTimelineClassOnce sync.Once
)

func getGTReplayProfileTimelineClass() GTReplayProfileTimelineClass {
	_GTReplayProfileTimelineClassOnce.Do(func() {
		_GTReplayProfileTimelineClass = GTReplayProfileTimelineClass{class: objc.GetClass("GTReplayProfileTimeline")}
	})
	return _GTReplayProfileTimelineClass
}

// GetGTReplayProfileTimelineClass returns the class object for GTReplayProfileTimeline.
func GetGTReplayProfileTimelineClass() GTReplayProfileTimelineClass {
	return getGTReplayProfileTimelineClass()
}

type GTReplayProfileTimelineClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayProfileTimelineClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayProfileTimelineClass) Alloc() GTReplayProfileTimeline {
	rv := objc.SendIfResponds[GTReplayProfileTimeline](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayProfileTimeline.SaveProfilerRaw]
//   - [GTReplayProfileTimeline.SetSaveProfilerRaw]
//   - [GTReplayProfileTimeline.ShaderProfiling]
//   - [GTReplayProfileTimeline.SetShaderProfiling]
type GTReplayProfileTimeline struct {
	GTReplayProfileRequest
}

// GTReplayProfileTimelineFromID constructs a [GTReplayProfileTimeline] from an objc.ID.
func GTReplayProfileTimelineFromID(id objc.ID) GTReplayProfileTimeline {
	return GTReplayProfileTimeline{GTReplayProfileRequest: GTReplayProfileRequestFromID(id)}
}

// Ensure GTReplayProfileTimeline implements IGTReplayProfileTimeline.
var _ IGTReplayProfileTimeline = GTReplayProfileTimeline{}

// An interface definition for the [GTReplayProfileTimeline] class.
//
// # Methods
//
//   - [IGTReplayProfileTimeline.SaveProfilerRaw]
//   - [IGTReplayProfileTimeline.SetSaveProfilerRaw]
//   - [IGTReplayProfileTimeline.ShaderProfiling]
//   - [IGTReplayProfileTimeline.SetShaderProfiling]
type IGTReplayProfileTimeline interface {
	IGTReplayProfileRequest

	// Topic: Methods

	SaveProfilerRaw() bool
	SetSaveProfilerRaw(value bool)
	ShaderProfiling() bool
	SetShaderProfiling(value bool)
}

// Init initializes the instance.
func (g GTReplayProfileTimeline) Init() GTReplayProfileTimeline {
	rv := objc.SendIfResponds[GTReplayProfileTimeline](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayProfileTimeline) Autorelease() GTReplayProfileTimeline {
	rv := objc.SendIfResponds[GTReplayProfileTimeline](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayProfileTimeline creates a new GTReplayProfileTimeline instance.
func NewGTReplayProfileTimeline() GTReplayProfileTimeline {
	class := getGTReplayProfileTimelineClass()
	rv := objc.SendIfResponds[GTReplayProfileTimeline](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayProfileTimelineNoRequestID() GTReplayProfileTimeline {
	instance := getGTReplayProfileTimelineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayProfileTimeline{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayProfileTimelineFromID(rv)
}

func NewGTReplayProfileTimelineWithCoder(coder objectivec.IObject) GTReplayProfileTimeline {
	instance := getGTReplayProfileTimelineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayProfileTimeline{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayProfileTimelineFromID(rv)
}

func (g GTReplayProfileTimeline) SaveProfilerRaw() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("saveProfilerRaw"))
	return rv
}
func (g GTReplayProfileTimeline) SetSaveProfilerRaw(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSaveProfilerRaw:"), value)
}
func (g GTReplayProfileTimeline) ShaderProfiling() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("shaderProfiling"))
	return rv
}
func (g GTReplayProfileTimeline) SetShaderProfiling(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShaderProfiling:"), value)
}
