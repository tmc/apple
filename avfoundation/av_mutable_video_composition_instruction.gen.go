// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVMutableVideoCompositionInstruction] class.
var (
	_AVMutableVideoCompositionInstructionClass     AVMutableVideoCompositionInstructionClass
	_AVMutableVideoCompositionInstructionClassOnce sync.Once
)

func getAVMutableVideoCompositionInstructionClass() AVMutableVideoCompositionInstructionClass {
	_AVMutableVideoCompositionInstructionClassOnce.Do(func() {
		_AVMutableVideoCompositionInstructionClass = AVMutableVideoCompositionInstructionClass{class: objc.GetClass("AVMutableVideoCompositionInstruction")}
	})
	return _AVMutableVideoCompositionInstructionClass
}

// GetAVMutableVideoCompositionInstructionClass returns the class object for AVMutableVideoCompositionInstruction.
func GetAVMutableVideoCompositionInstructionClass() AVMutableVideoCompositionInstructionClass {
	return getAVMutableVideoCompositionInstructionClass()
}

type AVMutableVideoCompositionInstructionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMutableVideoCompositionInstructionClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMutableVideoCompositionInstructionClass) Alloc() AVMutableVideoCompositionInstruction {
	rv := objc.Send[AVMutableVideoCompositionInstruction](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A mutable video composition instruction subclass.
//
// # Overview
//
// An [AVVideoComposition] object maintains an array of
// [AVVideoComposition.Instructions] to perform its composition.
//
// # Configuring the instructions
//
//   - [AVMutableVideoCompositionInstruction.SetBackgroundColor]: The background color of the composition.
//   - [AVMutableVideoCompositionInstruction.SetLayerInstructions]: Instructions that specify how to layer and compose video frames from source tracks.
//   - [AVMutableVideoCompositionInstruction.SetTimeRange]: The time range to which the instruction applies.
//   - [AVMutableVideoCompositionInstruction.SetEnablePostProcessing]: A Boolean value that indicates whether the instruction requires post processing.
//
// # Configuring source tracks
//
//   - [AVMutableVideoCompositionInstruction.SetRequiredSourceSampleDataTrackIDs]: The track identifiers of source sample data that the compositor requires to compose frames for the instruction.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoCompositionInstruction
type AVMutableVideoCompositionInstruction struct {
	AVVideoCompositionInstruction
}

// AVMutableVideoCompositionInstructionFromID constructs a [AVMutableVideoCompositionInstruction] from an objc.ID.
//
// A mutable video composition instruction subclass.
func AVMutableVideoCompositionInstructionFromID(id objc.ID) AVMutableVideoCompositionInstruction {
	return AVMutableVideoCompositionInstruction{AVVideoCompositionInstruction: AVVideoCompositionInstructionFromID(id)}
}

// NOTE: AVMutableVideoCompositionInstruction adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVMutableVideoCompositionInstruction] class.
//
// # Configuring the instructions
//
//   - [IAVMutableVideoCompositionInstruction.SetBackgroundColor]: The background color of the composition.
//   - [IAVMutableVideoCompositionInstruction.SetLayerInstructions]: Instructions that specify how to layer and compose video frames from source tracks.
//   - [IAVMutableVideoCompositionInstruction.SetTimeRange]: The time range to which the instruction applies.
//   - [IAVMutableVideoCompositionInstruction.SetEnablePostProcessing]: A Boolean value that indicates whether the instruction requires post processing.
//
// # Configuring source tracks
//
//   - [IAVMutableVideoCompositionInstruction.SetRequiredSourceSampleDataTrackIDs]: The track identifiers of source sample data that the compositor requires to compose frames for the instruction.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoCompositionInstruction
type IAVMutableVideoCompositionInstruction interface {
	IAVVideoCompositionInstruction

	// Topic: Configuring the instructions

	// The background color of the composition.
	SetBackgroundColor(value coregraphics.CGColorRef)
	// Instructions that specify how to layer and compose video frames from source tracks.
	SetLayerInstructions(value []AVVideoCompositionLayerInstruction)
	// The time range to which the instruction applies.
	SetTimeRange(value coremedia.CMTimeRange)
	// A Boolean value that indicates whether the instruction requires post processing.
	SetEnablePostProcessing(value bool)

	// Topic: Configuring source tracks

	// The track identifiers of source sample data that the compositor requires to compose frames for the instruction.
	SetRequiredSourceSampleDataTrackIDs(value []foundation.NSNumber)
}

// Init initializes the instance.
func (m AVMutableVideoCompositionInstruction) Init() AVMutableVideoCompositionInstruction {
	rv := objc.Send[AVMutableVideoCompositionInstruction](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m AVMutableVideoCompositionInstruction) Autorelease() AVMutableVideoCompositionInstruction {
	rv := objc.Send[AVMutableVideoCompositionInstruction](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMutableVideoCompositionInstruction creates a new AVMutableVideoCompositionInstruction instance.
func NewAVMutableVideoCompositionInstruction() AVMutableVideoCompositionInstruction {
	class := getAVMutableVideoCompositionInstructionClass()
	rv := objc.Send[AVMutableVideoCompositionInstruction](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVMutableVideoCompositionInstruction] instead.
//
//go:fix inline
func NewMutableVideoCompositionInstruction() AVMutableVideoCompositionInstruction {
	return NewAVMutableVideoCompositionInstruction()
}

// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionInstruction-swift.class/init(coder:)
func NewAVMutableVideoCompositionInstructionWithCoder(coder foundation.INSCoder) AVMutableVideoCompositionInstruction {
	instance := getAVMutableVideoCompositionInstructionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return AVMutableVideoCompositionInstructionFromID(rv)
}

// Deprecated: Use [NewAVMutableVideoCompositionInstructionWithCoder] instead.
//
//go:fix inline
func NewMutableVideoCompositionInstructionWithCoder(coder foundation.INSCoder) AVMutableVideoCompositionInstruction {
	return NewAVMutableVideoCompositionInstructionWithCoder(coder)
}

// Returns a new mutable video composition instruction.
//
// # Return Value
//
// A new mutable video composition instruction.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoCompositionInstruction/videoCompositionInstruction
func (_AVMutableVideoCompositionInstructionClass AVMutableVideoCompositionInstructionClass) VideoCompositionInstruction() AVMutableVideoCompositionInstruction {
	rv := objc.Send[objc.ID](objc.ID(_AVMutableVideoCompositionInstructionClass.class), objc.Sel("videoCompositionInstruction"))
	return AVMutableVideoCompositionInstructionFromID(rv)
}

// SetBackgroundColor sets the backgroundColor property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoCompositionInstruction/backgroundColor
func (m AVMutableVideoCompositionInstruction) SetBackgroundColor(value coregraphics.CGColorRef) {
	objc.Send[struct{}](m.ID, objc.Sel("setBackgroundColor:"), value)
}

// SetLayerInstructions sets the layerInstructions property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoCompositionInstruction/layerInstructions
func (m AVMutableVideoCompositionInstruction) SetLayerInstructions(value []AVVideoCompositionLayerInstruction) {
	objc.Send[struct{}](m.ID, objc.Sel("setLayerInstructions:"), objectivec.IObjectSliceToNSArray(value))
}

// SetTimeRange sets the timeRange property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoCompositionInstruction/timeRange
func (m AVMutableVideoCompositionInstruction) SetTimeRange(value coremedia.CMTimeRange) {
	objc.Send[struct{}](m.ID, objc.Sel("setTimeRange:"), value)
}

// SetEnablePostProcessing sets the enablePostProcessing property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoCompositionInstruction/enablePostProcessing
func (m AVMutableVideoCompositionInstruction) SetEnablePostProcessing(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setEnablePostProcessing:"), value)
}

// SetRequiredSourceSampleDataTrackIDs sets the requiredSourceSampleDataTrackIDs property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoCompositionInstruction/requiredSourceSampleDataTrackIDs
func (m AVMutableVideoCompositionInstruction) SetRequiredSourceSampleDataTrackIDs(value []foundation.NSNumber) {
	objc.Send[struct{}](m.ID, objc.Sel("setRequiredSourceSampleDataTrackIDs:"), objectivec.IObjectSliceToNSArray(value))
}
