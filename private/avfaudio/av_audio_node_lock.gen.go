// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioNodeLock] class.
var (
	_AVAudioNodeLockClass     AVAudioNodeLockClass
	_AVAudioNodeLockClassOnce sync.Once
)

func getAVAudioNodeLockClass() AVAudioNodeLockClass {
	_AVAudioNodeLockClassOnce.Do(func() {
		_AVAudioNodeLockClass = AVAudioNodeLockClass{class: objc.GetClass("AVAudioNodeLock")}
	})
	return _AVAudioNodeLockClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioNodeLockClass returns the class object for AVAudioNodeLock.
func GetAVAudioNodeLockClass() AVAudioNodeLockClass {
	return getAVAudioNodeLockClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioNodeLockClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioNodeLockClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVAudioNodeLockClass) Alloc() AVAudioNodeLock {
	rv := objc.SendIfResponds[AVAudioNodeLock](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVAudioNodeLock.Unlock]
//   - [AVAudioNodeLock.InitWithLock]
type AVAudioNodeLock struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioNodeLockFromID constructs a [AVAudioNodeLock] from an objc.ID.
func AVAudioNodeLockFromID(id objc.ID) AVAudioNodeLock {
	return AVAudioNodeLock{objectivec.Object{ID: id}}
}

// Ensure AVAudioNodeLock implements IAVAudioNodeLock.
var _ IAVAudioNodeLock = AVAudioNodeLock{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVAudioNodeLock] class.
//
// # Methods
//
//   - [IAVAudioNodeLock.Unlock]
//   - [IAVAudioNodeLock.InitWithLock]
type IAVAudioNodeLock interface {
	objectivec.IObject

	// Topic: Methods

	Unlock()
	InitWithLock(lock unsafe.Pointer) AVAudioNodeLock
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVAudioNodeLock) Init() AVAudioNodeLock {
	rv := objc.SendIfResponds[AVAudioNodeLock](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVAudioNodeLock) Autorelease() AVAudioNodeLock {
	rv := objc.SendIfResponds[AVAudioNodeLock](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVAudioNodeLock creates a new AVAudioNodeLock instance.
func NewAVAudioNodeLock() AVAudioNodeLock {
	class := getAVAudioNodeLockClass()
	rv := objc.SendIfResponds[AVAudioNodeLock](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVAudioNodeLockWithLock(lock unsafe.Pointer) AVAudioNodeLock {
	instance := getAVAudioNodeLockClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLock:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVAudioNodeLock{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLock:"), lock)
	return AVAudioNodeLockFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNodeLock) Unlock() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("unlock"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNodeLock) InitWithLock(lock unsafe.Pointer) AVAudioNodeLock {
	rv := objc.SendIfResponds[AVAudioNodeLock](a.ID, objc.Sel("initWithLock:"), lock)
	return rv
}
