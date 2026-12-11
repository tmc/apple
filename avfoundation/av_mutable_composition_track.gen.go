// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVMutableCompositionTrack] class.
var (
	_AVMutableCompositionTrackClass     AVMutableCompositionTrackClass
	_AVMutableCompositionTrackClassOnce sync.Once
)

func getAVMutableCompositionTrackClass() AVMutableCompositionTrackClass {
	_AVMutableCompositionTrackClassOnce.Do(func() {
		_AVMutableCompositionTrackClass = AVMutableCompositionTrackClass{class: objc.GetClass("AVMutableCompositionTrack")}
	})
	return _AVMutableCompositionTrackClass
}

// GetAVMutableCompositionTrackClass returns the class object for AVMutableCompositionTrack.
func GetAVMutableCompositionTrackClass() AVMutableCompositionTrackClass {
	return getAVMutableCompositionTrackClass()
}

type AVMutableCompositionTrackClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMutableCompositionTrackClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMutableCompositionTrackClass) Alloc() AVMutableCompositionTrack {
	rv := objc.Send[AVMutableCompositionTrack](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A mutable track in a composition that you use to insert, remove, and scale
// track segments without affecting their low-level representation.
//
// # Overview
//
// Use this object to define constraints for the temporal arrangement of the
// track segments. If you set the composition’s track segments, you can test
// whether they meet the constraints by calling the
// [AVMutableCompositionTrack.ValidateTrackSegmentsError] method.
//
// # Associating tracks
//
//   - [AVMutableCompositionTrack.AddTrackAssociationToTrackType]: Establishes a track association of a specific type between two tracks.
//   - [AVMutableCompositionTrack.RemoveTrackAssociationToTrackType]: Removes an association from a composition track.
//
// # Replacing format descriptions
//
//   - [AVMutableCompositionTrack.ReplaceFormatDescriptionWithFormatDescription]: Replaces a format description with another or cancels a previous replacement.
//
// # Validating segments
//
//   - [AVMutableCompositionTrack.ValidateTrackSegmentsError]: Returns a Boolean value that indicates whether a given array of track segments conform to the timing rules for a composition track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCompositionTrack
type AVMutableCompositionTrack struct {
	AVCompositionTrack
}

// AVMutableCompositionTrackFromID constructs a [AVMutableCompositionTrack] from an objc.ID.
//
// A mutable track in a composition that you use to insert, remove, and scale
// track segments without affecting their low-level representation.
func AVMutableCompositionTrackFromID(id objc.ID) AVMutableCompositionTrack {
	return AVMutableCompositionTrack{AVCompositionTrack: AVCompositionTrackFromID(id)}
}

// NOTE: AVMutableCompositionTrack adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVMutableCompositionTrack] class.
//
// # Associating tracks
//
//   - [IAVMutableCompositionTrack.AddTrackAssociationToTrackType]: Establishes a track association of a specific type between two tracks.
//   - [IAVMutableCompositionTrack.RemoveTrackAssociationToTrackType]: Removes an association from a composition track.
//
// # Replacing format descriptions
//
//   - [IAVMutableCompositionTrack.ReplaceFormatDescriptionWithFormatDescription]: Replaces a format description with another or cancels a previous replacement.
//
// # Validating segments
//
//   - [IAVMutableCompositionTrack.ValidateTrackSegmentsError]: Returns a Boolean value that indicates whether a given array of track segments conform to the timing rules for a composition track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCompositionTrack
type IAVMutableCompositionTrack interface {
	IAVCompositionTrack

	// Topic: Associating tracks

	// Establishes a track association of a specific type between two tracks.
	AddTrackAssociationToTrackType(compositionTrack IAVCompositionTrack, trackAssociationType AVTrackAssociationType)
	// Removes an association from a composition track.
	RemoveTrackAssociationToTrackType(compositionTrack IAVCompositionTrack, trackAssociationType AVTrackAssociationType)

	// Topic: Replacing format descriptions

	// Replaces a format description with another or cancels a previous replacement.
	ReplaceFormatDescriptionWithFormatDescription(originalFormatDescription coremedia.CMFormatDescriptionRef, replacementFormatDescription coremedia.CMFormatDescriptionRef)

	// Topic: Validating segments

	// Returns a Boolean value that indicates whether a given array of track segments conform to the timing rules for a composition track.
	ValidateTrackSegmentsError(trackSegments []AVCompositionTrackSegment) (bool, error)
}

// Init initializes the instance.
func (m AVMutableCompositionTrack) Init() AVMutableCompositionTrack {
	rv := objc.Send[AVMutableCompositionTrack](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m AVMutableCompositionTrack) Autorelease() AVMutableCompositionTrack {
	rv := objc.Send[AVMutableCompositionTrack](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMutableCompositionTrack creates a new AVMutableCompositionTrack instance.
func NewAVMutableCompositionTrack() AVMutableCompositionTrack {
	class := getAVMutableCompositionTrackClass()
	rv := objc.Send[AVMutableCompositionTrack](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVMutableCompositionTrack instead.
var NewMutableCompositionTrack = NewAVMutableCompositionTrack

// Establishes a track association of a specific type between two tracks.
//
// compositionTrack: A composition track to associate.
//
// trackAssociationType: The type of track association to create between tracks.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCompositionTrack/addTrackAssociation(to:type:)
func (m AVMutableCompositionTrack) AddTrackAssociationToTrackType(compositionTrack IAVCompositionTrack, trackAssociationType AVTrackAssociationType) {
	objc.Send[struct{}](m.ID, objc.Sel("addTrackAssociationToTrack:type:"), compositionTrack, objc.String(string(trackAssociationType)))
}

// Removes an association from a composition track.
//
// compositionTrack: A composition track to remove the association from.
//
// trackAssociationType: The type of track association to remove.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCompositionTrack/removeTrackAssociation(to:type:)
func (m AVMutableCompositionTrack) RemoveTrackAssociationToTrackType(compositionTrack IAVCompositionTrack, trackAssociationType AVTrackAssociationType) {
	objc.Send[struct{}](m.ID, objc.Sel("removeTrackAssociationToTrack:type:"), compositionTrack, objc.String(string(trackAssociationType)))
}

// Replaces a format description with another or cancels a previous
// replacement.
//
// originalFormatDescription: The original format description.
//
// replacementFormatDescription: A replacement format description.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCompositionTrack/replaceFormatDescription(_:with:)
func (m AVMutableCompositionTrack) ReplaceFormatDescriptionWithFormatDescription(originalFormatDescription coremedia.CMFormatDescriptionRef, replacementFormatDescription coremedia.CMFormatDescriptionRef) {
	objc.Send[struct{}](m.ID, objc.Sel("replaceFormatDescription:withFormatDescription:"), originalFormatDescription, replacementFormatDescription)
}

// Returns a Boolean value that indicates whether a given array of track
// segments conform to the timing rules for a composition track.
//
// trackSegments: The track segments to validate.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCompositionTrack/validateSegments(_:)
func (m AVMutableCompositionTrack) ValidateTrackSegmentsError(trackSegments []AVCompositionTrackSegment) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](m.ID, objc.Sel("validateTrackSegments:error:"), objectivec.IObjectSliceToNSArray(trackSegments), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("validateTrackSegments:error: returned NO with nil NSError")
	}
	return rv, nil

}
