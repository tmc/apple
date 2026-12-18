// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVAudioUnitDSPGraph] class.
var (
	_AVAudioUnitDSPGraphClass     AVAudioUnitDSPGraphClass
	_AVAudioUnitDSPGraphClassOnce sync.Once
)

func getAVAudioUnitDSPGraphClass() AVAudioUnitDSPGraphClass {
	_AVAudioUnitDSPGraphClassOnce.Do(func() {
		_AVAudioUnitDSPGraphClass = AVAudioUnitDSPGraphClass{class: objc.GetClass("AVAudioUnitDSPGraph")}
	})
	return _AVAudioUnitDSPGraphClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioUnitDSPGraphClass returns the class object for AVAudioUnitDSPGraph.
func GetAVAudioUnitDSPGraphClass() AVAudioUnitDSPGraphClass {
	return getAVAudioUnitDSPGraphClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioUnitDSPGraphClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioUnitDSPGraphClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVAudioUnitDSPGraphClass) Alloc() AVAudioUnitDSPGraph {
	rv := objc.SendIfResponds[AVAudioUnitDSPGraph](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVAudioUnitDSPGraph.AuProcessingStripURL]
//   - [AVAudioUnitDSPGraph.DspGraphURL]
//   - [AVAudioUnitDSPGraph.LoadAudioDSPManager]
//   - [AVAudioUnitDSPGraph.LoadAudioUnitProcessingStripAtURLError]
//   - [AVAudioUnitDSPGraph.LoadDSPGraphAtURLError]
type AVAudioUnitDSPGraph struct {
	publicapi.AVAudioUnit
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioUnitDSPGraphFromID constructs a [AVAudioUnitDSPGraph] from an objc.ID.
func AVAudioUnitDSPGraphFromID(id objc.ID) AVAudioUnitDSPGraph {
	return AVAudioUnitDSPGraph{AVAudioUnit: publicapi.AVAudioUnitFromID(id)}
}

// Ensure AVAudioUnitDSPGraph implements IAVAudioUnitDSPGraph.
var _ IAVAudioUnitDSPGraph = AVAudioUnitDSPGraph{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVAudioUnitDSPGraph] class.
//
// # Methods
//
//   - [IAVAudioUnitDSPGraph.AuProcessingStripURL]
//   - [IAVAudioUnitDSPGraph.DspGraphURL]
//   - [IAVAudioUnitDSPGraph.LoadAudioDSPManager]
//   - [IAVAudioUnitDSPGraph.LoadAudioUnitProcessingStripAtURLError]
//   - [IAVAudioUnitDSPGraph.LoadDSPGraphAtURLError]
type IAVAudioUnitDSPGraph interface {
	publicapi.IAVAudioUnit

	// Topic: Methods

	AuProcessingStripURL() foundation.NSURL
	DspGraphURL() foundation.NSURL
	LoadAudioDSPManager() bool
	LoadAudioUnitProcessingStripAtURLError(url foundation.NSURL) (bool, error)
	LoadDSPGraphAtURLError(url foundation.NSURL) (bool, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVAudioUnitDSPGraph) Init() AVAudioUnitDSPGraph {
	rv := objc.SendIfResponds[AVAudioUnitDSPGraph](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVAudioUnitDSPGraph) Autorelease() AVAudioUnitDSPGraph {
	rv := objc.SendIfResponds[AVAudioUnitDSPGraph](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVAudioUnitDSPGraph creates a new AVAudioUnitDSPGraph instance.
func NewAVAudioUnitDSPGraph() AVAudioUnitDSPGraph {
	class := getAVAudioUnitDSPGraphClass()
	rv := objc.SendIfResponds[AVAudioUnitDSPGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVAudioUnitDSPGraphWithImpl(impl unsafe.Pointer) AVAudioUnitDSPGraph {
	instance := getAVAudioUnitDSPGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithImpl:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVAudioUnitDSPGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithImpl:"), impl)
	return AVAudioUnitDSPGraphFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitDSPGraph) LoadAudioDSPManager() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("loadAudioDSPManager"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitDSPGraph) LoadAudioUnitProcessingStripAtURLError(url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("loadAudioUnitProcessingStripAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("loadAudioUnitProcessingStripAtURL:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitDSPGraph) LoadDSPGraphAtURLError(url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("loadDSPGraphAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("loadDSPGraphAtURL:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitDSPGraph) AuProcessingStripURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("auProcessingStripURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitDSPGraph) DspGraphURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("dspGraphURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
