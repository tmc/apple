// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/audiotoolbox"
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVAudioUnitSplitter] class.
var (
	_AVAudioUnitSplitterClass     AVAudioUnitSplitterClass
	_AVAudioUnitSplitterClassOnce sync.Once
)

func getAVAudioUnitSplitterClass() AVAudioUnitSplitterClass {
	_AVAudioUnitSplitterClassOnce.Do(func() {
		_AVAudioUnitSplitterClass = AVAudioUnitSplitterClass{class: objc.GetClass("AVAudioUnitSplitter")}
	})
	return _AVAudioUnitSplitterClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioUnitSplitterClass returns the class object for AVAudioUnitSplitter.
func GetAVAudioUnitSplitterClass() AVAudioUnitSplitterClass {
	return getAVAudioUnitSplitterClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioUnitSplitterClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioUnitSplitterClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVAudioUnitSplitterClass) Alloc() AVAudioUnitSplitter {
	rv := objc.SendIfResponds[AVAudioUnitSplitter](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVAudioUnitSplitter.InitWithAudioComponentDescription]
type AVAudioUnitSplitter struct {
	publicapi.AVAudioUnit
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioUnitSplitterFromID constructs a [AVAudioUnitSplitter] from an objc.ID.
func AVAudioUnitSplitterFromID(id objc.ID) AVAudioUnitSplitter {
	return AVAudioUnitSplitter{AVAudioUnit: publicapi.AVAudioUnitFromID(id)}
}

// Ensure AVAudioUnitSplitter implements IAVAudioUnitSplitter.
var _ IAVAudioUnitSplitter = AVAudioUnitSplitter{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVAudioUnitSplitter] class.
//
// # Methods
//
//   - [IAVAudioUnitSplitter.InitWithAudioComponentDescription]
type IAVAudioUnitSplitter interface {
	publicapi.IAVAudioUnit

	// Topic: Methods

	InitWithAudioComponentDescription(description audiotoolbox.AudioComponentDescription) AVAudioUnitSplitter
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVAudioUnitSplitter) Init() AVAudioUnitSplitter {
	rv := objc.SendIfResponds[AVAudioUnitSplitter](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVAudioUnitSplitter) Autorelease() AVAudioUnitSplitter {
	rv := objc.SendIfResponds[AVAudioUnitSplitter](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVAudioUnitSplitter creates a new AVAudioUnitSplitter instance.
func NewAVAudioUnitSplitter() AVAudioUnitSplitter {
	class := getAVAudioUnitSplitterClass()
	rv := objc.SendIfResponds[AVAudioUnitSplitter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVAudioUnitSplitterWithAudioComponentDescription(description audiotoolbox.AudioComponentDescription) AVAudioUnitSplitter {
	instance := getAVAudioUnitSplitterClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAudioComponentDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVAudioUnitSplitter{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAudioComponentDescription:"), description)
	return AVAudioUnitSplitterFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVAudioUnitSplitterWithImpl(impl unsafe.Pointer) AVAudioUnitSplitter {
	instance := getAVAudioUnitSplitterClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithImpl:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVAudioUnitSplitter{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithImpl:"), impl)
	return AVAudioUnitSplitterFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitSplitter) InitWithAudioComponentDescription(description audiotoolbox.AudioComponentDescription) AVAudioUnitSplitter {
	rv := objc.SendIfResponds[AVAudioUnitSplitter](a.ID, objc.Sel("initWithAudioComponentDescription:"), description)
	return rv
}
