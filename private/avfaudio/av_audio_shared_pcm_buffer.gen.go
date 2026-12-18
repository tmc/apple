// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioSharedPCMBuffer] class.
var (
	_AVAudioSharedPCMBufferClass     AVAudioSharedPCMBufferClass
	_AVAudioSharedPCMBufferClassOnce sync.Once
)

func getAVAudioSharedPCMBufferClass() AVAudioSharedPCMBufferClass {
	_AVAudioSharedPCMBufferClassOnce.Do(func() {
		_AVAudioSharedPCMBufferClass = AVAudioSharedPCMBufferClass{class: objc.GetClass("AVAudioSharedPCMBuffer")}
	})
	return _AVAudioSharedPCMBufferClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioSharedPCMBufferClass returns the class object for AVAudioSharedPCMBuffer.
func GetAVAudioSharedPCMBufferClass() AVAudioSharedPCMBufferClass {
	return getAVAudioSharedPCMBufferClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioSharedPCMBufferClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioSharedPCMBufferClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVAudioSharedPCMBufferClass) Alloc() AVAudioSharedPCMBuffer {
	rv := objc.SendIfResponds[AVAudioSharedPCMBuffer](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVAudioSharedPCMBuffer.BackedBySharedMemory]
//   - [AVAudioSharedPCMBuffer.SharedBufferToken]
//   - [AVAudioSharedPCMBuffer.InitWithPCMFormatSharedBufferToken]
type AVAudioSharedPCMBuffer struct {
	publicapi.AVAudioPCMBuffer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioSharedPCMBufferFromID constructs a [AVAudioSharedPCMBuffer] from an objc.ID.
func AVAudioSharedPCMBufferFromID(id objc.ID) AVAudioSharedPCMBuffer {
	return AVAudioSharedPCMBuffer{AVAudioPCMBuffer: publicapi.AVAudioPCMBufferFromID(id)}
}

// Ensure AVAudioSharedPCMBuffer implements IAVAudioSharedPCMBuffer.
var _ IAVAudioSharedPCMBuffer = AVAudioSharedPCMBuffer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVAudioSharedPCMBuffer] class.
//
// # Methods
//
//   - [IAVAudioSharedPCMBuffer.BackedBySharedMemory]
//   - [IAVAudioSharedPCMBuffer.SharedBufferToken]
//   - [IAVAudioSharedPCMBuffer.InitWithPCMFormatSharedBufferToken]
type IAVAudioSharedPCMBuffer interface {
	publicapi.IAVAudioPCMBuffer

	// Topic: Methods

	BackedBySharedMemory() bool
	SharedBufferToken() IAVAudioSharedBufferToken

	InitWithPCMFormatSharedBufferToken(pCMFormat objectivec.IObject, token objectivec.IObject) AVAudioSharedPCMBuffer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVAudioSharedPCMBuffer) Init() AVAudioSharedPCMBuffer {
	rv := objc.SendIfResponds[AVAudioSharedPCMBuffer](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVAudioSharedPCMBuffer) Autorelease() AVAudioSharedPCMBuffer {
	rv := objc.SendIfResponds[AVAudioSharedPCMBuffer](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVAudioSharedPCMBuffer creates a new AVAudioSharedPCMBuffer instance.
func NewAVAudioSharedPCMBuffer() AVAudioSharedPCMBuffer {
	class := getAVAudioSharedPCMBufferClass()
	rv := objc.SendIfResponds[AVAudioSharedPCMBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVAudioSharedPCMBufferWithFormatByteCapacity(format objectivec.IObject, capacity uint32) AVAudioSharedPCMBuffer {
	instance := getAVAudioSharedPCMBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFormat:byteCapacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVAudioSharedPCMBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFormat:byteCapacity:"), format, capacity)
	return AVAudioSharedPCMBufferFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVAudioSharedPCMBufferWithPCMFormatFrameCapacity(pCMFormat objectivec.IObject, capacity uint32) AVAudioSharedPCMBuffer {
	instance := getAVAudioSharedPCMBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPCMFormat:frameCapacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVAudioSharedPCMBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPCMFormat:frameCapacity:"), pCMFormat, capacity)
	return AVAudioSharedPCMBufferFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVAudioSharedPCMBufferWithPCMFormatSharedBufferToken(pCMFormat objectivec.IObject, token objectivec.IObject) AVAudioSharedPCMBuffer {
	instance := getAVAudioSharedPCMBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPCMFormat:sharedBufferToken:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVAudioSharedPCMBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPCMFormat:sharedBufferToken:"), pCMFormat, token)
	return AVAudioSharedPCMBufferFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSharedPCMBuffer) InitWithPCMFormatSharedBufferToken(pCMFormat objectivec.IObject, token objectivec.IObject) AVAudioSharedPCMBuffer {
	rv := objc.SendIfResponds[AVAudioSharedPCMBuffer](a.ID, objc.Sel("initWithPCMFormat:sharedBufferToken:"), pCMFormat, token)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSharedPCMBuffer) BackedBySharedMemory() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("backedBySharedMemory"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSharedPCMBuffer) SharedBufferToken() IAVAudioSharedBufferToken {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("sharedBufferToken"))
	return AVAudioSharedBufferTokenFromID(objc.ID(rv))
}
