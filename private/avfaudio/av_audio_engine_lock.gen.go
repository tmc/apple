// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioEngineLock] class.
var (
	_AVAudioEngineLockClass     AVAudioEngineLockClass
	_AVAudioEngineLockClassOnce sync.Once
)

func getAVAudioEngineLockClass() AVAudioEngineLockClass {
	_AVAudioEngineLockClassOnce.Do(func() {
		_AVAudioEngineLockClass = AVAudioEngineLockClass{class: objc.GetClass("AVAudioEngineLock")}
	})
	return _AVAudioEngineLockClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioEngineLockClass returns the class object for AVAudioEngineLock.
func GetAVAudioEngineLockClass() AVAudioEngineLockClass {
	return getAVAudioEngineLockClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioEngineLockClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioEngineLockClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVAudioEngineLockClass) Alloc() AVAudioEngineLock {
	rv := objc.SendIfResponds[AVAudioEngineLock](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVAudioEngineLock.Unlock]
//   - [AVAudioEngineLock.InitWithLock]
type AVAudioEngineLock struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioEngineLockFromID constructs a [AVAudioEngineLock] from an objc.ID.
func AVAudioEngineLockFromID(id objc.ID) AVAudioEngineLock {
	return AVAudioEngineLock{objectivec.Object{ID: id}}
}

// Ensure AVAudioEngineLock implements IAVAudioEngineLock.
var _ IAVAudioEngineLock = AVAudioEngineLock{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVAudioEngineLock] class.
//
// # Methods
//
//   - [IAVAudioEngineLock.Unlock]
//   - [IAVAudioEngineLock.InitWithLock]
type IAVAudioEngineLock interface {
	objectivec.IObject

	// Topic: Methods

	Unlock()
	InitWithLock(lock unsafe.Pointer) AVAudioEngineLock
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVAudioEngineLock) Init() AVAudioEngineLock {
	rv := objc.SendIfResponds[AVAudioEngineLock](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVAudioEngineLock) Autorelease() AVAudioEngineLock {
	rv := objc.SendIfResponds[AVAudioEngineLock](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVAudioEngineLock creates a new AVAudioEngineLock instance.
func NewAVAudioEngineLock() AVAudioEngineLock {
	class := getAVAudioEngineLockClass()
	rv := objc.SendIfResponds[AVAudioEngineLock](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVAudioEngineLockWithLock(lock unsafe.Pointer) AVAudioEngineLock {
	instance := getAVAudioEngineLockClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLock:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVAudioEngineLock{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLock:"), lock)
	return AVAudioEngineLockFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngineLock) Unlock() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("unlock"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngineLock) InitWithLock(lock unsafe.Pointer) AVAudioEngineLock {
	rv := objc.SendIfResponds[AVAudioEngineLock](a.ID, objc.Sel("initWithLock:"), lock)
	return rv
}
