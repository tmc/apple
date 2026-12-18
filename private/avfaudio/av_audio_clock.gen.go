// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioClock] class.
var (
	_AVAudioClockClass     AVAudioClockClass
	_AVAudioClockClassOnce sync.Once
)

func getAVAudioClockClass() AVAudioClockClass {
	_AVAudioClockClassOnce.Do(func() {
		_AVAudioClockClass = AVAudioClockClass{class: objc.GetClass("AVAudioClock")}
	})
	return _AVAudioClockClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioClockClass returns the class object for AVAudioClock.
func GetAVAudioClockClass() AVAudioClockClass {
	return getAVAudioClockClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioClockClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioClockClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVAudioClockClass) Alloc() AVAudioClock {
	rv := objc.SendIfResponds[AVAudioClock](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVAudioClock.AwaitIOCycle]
//   - [AVAudioClock.CurrentAudioTimeStamp]
//   - [AVAudioClock.CurrentIONumberFrames]
//   - [AVAudioClock.CurrentTime]
//   - [AVAudioClock.InitWithNode]
type AVAudioClock struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioClockFromID constructs a [AVAudioClock] from an objc.ID.
func AVAudioClockFromID(id objc.ID) AVAudioClock {
	return AVAudioClock{objectivec.Object{ID: id}}
}

// Ensure AVAudioClock implements IAVAudioClock.
var _ IAVAudioClock = AVAudioClock{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVAudioClock] class.
//
// # Methods
//
//   - [IAVAudioClock.AwaitIOCycle]
//   - [IAVAudioClock.CurrentAudioTimeStamp]
//   - [IAVAudioClock.CurrentIONumberFrames]
//   - [IAVAudioClock.CurrentTime]
//   - [IAVAudioClock.InitWithNode]
type IAVAudioClock interface {
	objectivec.IObject

	// Topic: Methods

	AwaitIOCycle(iOCycle *uint32) objectivec.IObject
	CurrentAudioTimeStamp() coreaudiotypes.AudioTimeStamp
	CurrentIONumberFrames() int64
	CurrentTime() publicapi.IAVAudioTime
	InitWithNode(node unsafe.Pointer) AVAudioClock
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVAudioClock) Init() AVAudioClock {
	rv := objc.SendIfResponds[AVAudioClock](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVAudioClock) Autorelease() AVAudioClock {
	rv := objc.SendIfResponds[AVAudioClock](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVAudioClock creates a new AVAudioClock instance.
func NewAVAudioClock() AVAudioClock {
	class := getAVAudioClockClass()
	rv := objc.SendIfResponds[AVAudioClock](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVAudioClockWithNode(node unsafe.Pointer) AVAudioClock {
	instance := getAVAudioClockClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNode:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVAudioClock{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNode:"), node)
	return AVAudioClockFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioClock) AwaitIOCycle(iOCycle *uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("awaitIOCycle:"), unsafe.Pointer(iOCycle))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioClock) CurrentAudioTimeStamp() coreaudiotypes.AudioTimeStamp {
	rv := objc.SendIfResponds[coreaudiotypes.AudioTimeStamp](a.ID, objc.Sel("currentAudioTimeStamp"))
	return coreaudiotypes.AudioTimeStamp(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioClock) CurrentIONumberFrames() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("currentIONumberFrames"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioClock) InitWithNode(node unsafe.Pointer) AVAudioClock {
	rv := objc.SendIfResponds[AVAudioClock](a.ID, objc.Sel("initWithNode:"), node)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioClock) CurrentTime() publicapi.IAVAudioTime {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("currentTime"))
	return publicapi.AVAudioTimeFromID(objc.ID(rv))
}
