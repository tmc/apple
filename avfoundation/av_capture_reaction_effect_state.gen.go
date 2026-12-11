// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVCaptureReactionEffectState] class.
var (
	_AVCaptureReactionEffectStateClass     AVCaptureReactionEffectStateClass
	_AVCaptureReactionEffectStateClassOnce sync.Once
)

func getAVCaptureReactionEffectStateClass() AVCaptureReactionEffectStateClass {
	_AVCaptureReactionEffectStateClassOnce.Do(func() {
		_AVCaptureReactionEffectStateClass = AVCaptureReactionEffectStateClass{class: objc.GetClass("AVCaptureReactionEffectState")}
	})
	return _AVCaptureReactionEffectStateClass
}

// GetAVCaptureReactionEffectStateClass returns the class object for AVCaptureReactionEffectState.
func GetAVCaptureReactionEffectStateClass() AVCaptureReactionEffectStateClass {
	return getAVCaptureReactionEffectStateClass()
}

type AVCaptureReactionEffectStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVCaptureReactionEffectStateClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVCaptureReactionEffectStateClass) Alloc() AVCaptureReactionEffectState {
	rv := objc.Send[AVCaptureReactionEffectState](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that reports the state of a reaction effect performed on a
// capture device.
//
// # Overview
//
// Obtain an instance of this class by querying a capture device’s
// [AVCaptureDevice.ReactionEffectsInProgress] property. The system adds new
// entries to this array when you call
// [AVCaptureDevice.PerformEffectForReaction] or by gesture detection in the
// capture stream when the value of
// [AVCaptureDeviceClass.ReactionEffectGesturesEnabled] is true.
//
// The system renders the effect before providing frames to your app, and
// these status objects let you know when it performs the effect.
//
// # Configuring the effect state
//
//   - [AVCaptureReactionEffectState.ReactionType]: The type of reaction.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureReactionEffectState
type AVCaptureReactionEffectState struct {
	objectivec.Object
}

// AVCaptureReactionEffectStateFromID constructs a [AVCaptureReactionEffectState] from an objc.ID.
//
// An object that reports the state of a reaction effect performed on a
// capture device.
func AVCaptureReactionEffectStateFromID(id objc.ID) AVCaptureReactionEffectState {
	return AVCaptureReactionEffectState{objectivec.Object{ID: id}}
}

// NOTE: AVCaptureReactionEffectState adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVCaptureReactionEffectState] class.
//
// # Configuring the effect state
//
//   - [IAVCaptureReactionEffectState.ReactionType]: The type of reaction.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureReactionEffectState
type IAVCaptureReactionEffectState interface {
	objectivec.IObject

	// Topic: Configuring the effect state

	// The type of reaction.
	ReactionType() AVCaptureReactionType
}

// Init initializes the instance.
func (c AVCaptureReactionEffectState) Init() AVCaptureReactionEffectState {
	rv := objc.Send[AVCaptureReactionEffectState](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c AVCaptureReactionEffectState) Autorelease() AVCaptureReactionEffectState {
	rv := objc.Send[AVCaptureReactionEffectState](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVCaptureReactionEffectState creates a new AVCaptureReactionEffectState instance.
func NewAVCaptureReactionEffectState() AVCaptureReactionEffectState {
	class := getAVCaptureReactionEffectStateClass()
	rv := objc.Send[AVCaptureReactionEffectState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVCaptureReactionEffectState instead.
var NewCaptureReactionEffectState = NewAVCaptureReactionEffectState

// The type of reaction.
//
// # Discussion
//
// There may be multiple reactions of the same type at a given time. Some may
// come from calls to [AVCaptureDevice.PerformEffectForReaction] and others
// from gesture detection.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureReactionEffectState/reactionType
func (c AVCaptureReactionEffectState) ReactionType() AVCaptureReactionType {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("reactionType"))
	return AVCaptureReactionType(foundation.NSStringFromID(rv).String())
}
