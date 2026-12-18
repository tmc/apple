// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureProgress] class.
var (
	_GTCaptureProgressClass     GTCaptureProgressClass
	_GTCaptureProgressClassOnce sync.Once
)

func getGTCaptureProgressClass() GTCaptureProgressClass {
	_GTCaptureProgressClassOnce.Do(func() {
		_GTCaptureProgressClass = GTCaptureProgressClass{class: objc.GetClass("GTCaptureProgress")}
	})
	return _GTCaptureProgressClass
}

// GetGTCaptureProgressClass returns the class object for GTCaptureProgress.
func GetGTCaptureProgressClass() GTCaptureProgressClass {
	return getGTCaptureProgressClass()
}

type GTCaptureProgressClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureProgressClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureProgressClass) Alloc() GTCaptureProgress {
	rv := objc.SendIfResponds[GTCaptureProgress](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureProgress.CaptureState]
//   - [GTCaptureProgress.SetCaptureState]
//   - [GTCaptureProgress.CapturedCommandsBuffers]
//   - [GTCaptureProgress.SetCapturedCommandsBuffers]
//   - [GTCaptureProgress.CompletionState]
//   - [GTCaptureProgress.SetCompletionState]
//   - [GTCaptureProgress.Descriptor]
//   - [GTCaptureProgress.SetDescriptor]
//   - [GTCaptureProgress.EncodeWithCoder]
//   - [GTCaptureProgress.Stats]
//   - [GTCaptureProgress.SetStats]
//   - [GTCaptureProgress.InitWithCoder]
type GTCaptureProgress struct {
	objectivec.Object
}

// GTCaptureProgressFromID constructs a [GTCaptureProgress] from an objc.ID.
func GTCaptureProgressFromID(id objc.ID) GTCaptureProgress {
	return GTCaptureProgress{objectivec.Object{ID: id}}
}

// Ensure GTCaptureProgress implements IGTCaptureProgress.
var _ IGTCaptureProgress = GTCaptureProgress{}

// An interface definition for the [GTCaptureProgress] class.
//
// # Methods
//
//   - [IGTCaptureProgress.CaptureState]
//   - [IGTCaptureProgress.SetCaptureState]
//   - [IGTCaptureProgress.CapturedCommandsBuffers]
//   - [IGTCaptureProgress.SetCapturedCommandsBuffers]
//   - [IGTCaptureProgress.CompletionState]
//   - [IGTCaptureProgress.SetCompletionState]
//   - [IGTCaptureProgress.Descriptor]
//   - [IGTCaptureProgress.SetDescriptor]
//   - [IGTCaptureProgress.EncodeWithCoder]
//   - [IGTCaptureProgress.Stats]
//   - [IGTCaptureProgress.SetStats]
//   - [IGTCaptureProgress.InitWithCoder]
type IGTCaptureProgress interface {
	objectivec.IObject

	// Topic: Methods

	CaptureState() uint64
	SetCaptureState(value uint64)
	CapturedCommandsBuffers() uint64
	SetCapturedCommandsBuffers(value uint64)
	CompletionState() IGTCaptureCompletionState
	SetCompletionState(value IGTCaptureCompletionState)
	Descriptor() IGTCaptureDescriptor
	SetDescriptor(value IGTCaptureDescriptor)
	EncodeWithCoder(coder foundation.INSCoder)
	Stats() IGTCaptureProgressStatistics
	SetStats(value IGTCaptureProgressStatistics)
	InitWithCoder(coder foundation.INSCoder) GTCaptureProgress
}

// Init initializes the instance.
func (g GTCaptureProgress) Init() GTCaptureProgress {
	rv := objc.SendIfResponds[GTCaptureProgress](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureProgress) Autorelease() GTCaptureProgress {
	rv := objc.SendIfResponds[GTCaptureProgress](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureProgress creates a new GTCaptureProgress instance.
func NewGTCaptureProgress() GTCaptureProgress {
	class := getGTCaptureProgressClass()
	rv := objc.SendIfResponds[GTCaptureProgress](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureProgressWithCoder(coder objectivec.IObject) GTCaptureProgress {
	instance := getGTCaptureProgressClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureProgress{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureProgressFromID(rv)
}

func (g GTCaptureProgress) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureProgress) InitWithCoder(coder foundation.INSCoder) GTCaptureProgress {
	rv := objc.SendIfResponds[GTCaptureProgress](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCaptureProgressClass GTCaptureProgressClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureProgressClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureProgress) CaptureState() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("captureState"))
	return rv
}
func (g GTCaptureProgress) SetCaptureState(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCaptureState:"), value)
}
func (g GTCaptureProgress) CapturedCommandsBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("capturedCommandsBuffers"))
	return rv
}
func (g GTCaptureProgress) SetCapturedCommandsBuffers(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCapturedCommandsBuffers:"), value)
}
func (g GTCaptureProgress) CompletionState() IGTCaptureCompletionState {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("completionState"))
	return GTCaptureCompletionStateFromID(objc.ID(rv))
}
func (g GTCaptureProgress) SetCompletionState(value IGTCaptureCompletionState) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionState:"), value)
}
func (g GTCaptureProgress) Descriptor() IGTCaptureDescriptor {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("descriptor"))
	return GTCaptureDescriptorFromID(objc.ID(rv))
}
func (g GTCaptureProgress) SetDescriptor(value IGTCaptureDescriptor) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDescriptor:"), value)
}
func (g GTCaptureProgress) Stats() IGTCaptureProgressStatistics {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stats"))
	return GTCaptureProgressStatisticsFromID(objc.ID(rv))
}
func (g GTCaptureProgress) SetStats(value IGTCaptureProgressStatistics) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStats:"), value)
}
