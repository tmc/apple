// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVideoCompositionLayerInstruction] class.
var (
	_AVVideoCompositionLayerInstructionClass     AVVideoCompositionLayerInstructionClass
	_AVVideoCompositionLayerInstructionClassOnce sync.Once
)

func getAVVideoCompositionLayerInstructionClass() AVVideoCompositionLayerInstructionClass {
	_AVVideoCompositionLayerInstructionClassOnce.Do(func() {
		_AVVideoCompositionLayerInstructionClass = AVVideoCompositionLayerInstructionClass{class: objc.GetClass("AVVideoCompositionLayerInstruction")}
	})
	return _AVVideoCompositionLayerInstructionClass
}

// GetAVVideoCompositionLayerInstructionClass returns the class object for AVVideoCompositionLayerInstruction.
func GetAVVideoCompositionLayerInstructionClass() AVVideoCompositionLayerInstructionClass {
	return getAVVideoCompositionLayerInstructionClass()
}

type AVVideoCompositionLayerInstructionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVVideoCompositionLayerInstructionClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVVideoCompositionLayerInstructionClass) Alloc() AVVideoCompositionLayerInstruction {
	rv := objc.Send[AVVideoCompositionLayerInstruction](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object used to modify the transform, cropping, and opacity ramps applied
// to a given track in a composition.
//
// # Getting the track ID
//
//   - [AVVideoCompositionLayerInstruction.TrackID]: The track identifier of the source track to which the compositor will apply the instruction.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionLayerInstruction
type AVVideoCompositionLayerInstruction struct {
	objectivec.Object
}

// AVVideoCompositionLayerInstructionFromID constructs a [AVVideoCompositionLayerInstruction] from an objc.ID.
//
// An object used to modify the transform, cropping, and opacity ramps applied
// to a given track in a composition.
func AVVideoCompositionLayerInstructionFromID(id objc.ID) AVVideoCompositionLayerInstruction {
	return AVVideoCompositionLayerInstruction{objectivec.Object{ID: id}}
}

// NOTE: AVVideoCompositionLayerInstruction adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVVideoCompositionLayerInstruction] class.
//
// # Getting the track ID
//
//   - [IAVVideoCompositionLayerInstruction.TrackID]: The track identifier of the source track to which the compositor will apply the instruction.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionLayerInstruction
type IAVVideoCompositionLayerInstruction interface {
	objectivec.IObject

	// Topic: Getting the track ID

	// The track identifier of the source track to which the compositor will apply the instruction.
	TrackID() coremedia.CMPersistentTrackID

	InitWithCoder(coder foundation.INSCoder) AVVideoCompositionLayerInstruction
	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (v AVVideoCompositionLayerInstruction) Init() AVVideoCompositionLayerInstruction {
	rv := objc.Send[AVVideoCompositionLayerInstruction](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v AVVideoCompositionLayerInstruction) Autorelease() AVVideoCompositionLayerInstruction {
	rv := objc.Send[AVVideoCompositionLayerInstruction](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVVideoCompositionLayerInstruction creates a new AVVideoCompositionLayerInstruction instance.
func NewAVVideoCompositionLayerInstruction() AVVideoCompositionLayerInstruction {
	class := getAVVideoCompositionLayerInstructionClass()
	rv := objc.Send[AVVideoCompositionLayerInstruction](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVVideoCompositionLayerInstruction instead.
var NewVideoCompositionLayerInstruction = NewAVVideoCompositionLayerInstruction

// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionLayerInstruction/init(coder:)
func NewAVVideoCompositionLayerInstructionWithCoder(coder foundation.INSCoder) AVVideoCompositionLayerInstruction {
	instance := getAVVideoCompositionLayerInstructionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return AVVideoCompositionLayerInstructionFromID(rv)
}

// Deprecated: use NewAVVideoCompositionLayerInstructionWithCoder instead.
var NewVideoCompositionLayerInstructionWithCoder = NewAVVideoCompositionLayerInstructionWithCoder

// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionLayerInstruction/init(coder:)
func (v AVVideoCompositionLayerInstruction) InitWithCoder(coder foundation.INSCoder) AVVideoCompositionLayerInstruction {
	rv := objc.Send[AVVideoCompositionLayerInstruction](v.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (v AVVideoCompositionLayerInstruction) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](v.ID, objc.Sel("encodeWithCoder:"), coder)
}

// Pass-through initializer, for internal use in AVFoundation only
//
// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionLayerInstruction/videoCompositionLayerInstructionWithLayerInstruction:
func (_AVVideoCompositionLayerInstructionClass AVVideoCompositionLayerInstructionClass) VideoCompositionLayerInstructionWithLayerInstruction(instruction IAVVideoCompositionLayerInstruction) AVVideoCompositionLayerInstruction {
	rv := objc.Send[objc.ID](objc.ID(_AVVideoCompositionLayerInstructionClass.class), objc.Sel("videoCompositionLayerInstructionWithLayerInstruction:"), instruction)
	return AVVideoCompositionLayerInstructionFromID(rv)
}

// The track identifier of the source track to which the compositor will apply
// the instruction.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionLayerInstruction/trackID
func (v AVVideoCompositionLayerInstruction) TrackID() coremedia.CMPersistentTrackID {
	rv := objc.Send[coremedia.CMPersistentTrackID](v.ID, objc.Sel("trackID"))
	return coremedia.CMPersistentTrackID(rv)
}
