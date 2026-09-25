// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVAudioInputNode] class.
var (
	_AVAudioInputNodeClass     AVAudioInputNodeClass
	_AVAudioInputNodeClassOnce sync.Once
)

func getAVAudioInputNodeClass() AVAudioInputNodeClass {
	_AVAudioInputNodeClassOnce.Do(func() {
		_AVAudioInputNodeClass = AVAudioInputNodeClass{class: objc.GetClass("AVAudioInputNode")}
	})
	return _AVAudioInputNodeClass
}

// GetAVAudioInputNodeClass returns the class object for AVAudioInputNode.
func GetAVAudioInputNodeClass() AVAudioInputNodeClass {
	return getAVAudioInputNodeClass()
}

type AVAudioInputNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAudioInputNodeClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAudioInputNodeClass) Alloc() AVAudioInputNode {
	rv := objc.SendIfResponds[AVAudioInputNode](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [AVAudioInputNode.DebugDescription]
//   - [AVAudioInputNode.Description]
//   - [AVAudioInputNode.Hash]
//   - [AVAudioInputNode.Superclass]
//   - [AVAudioInputNode.IsVoiceProcessingAGCEnabled]
//   - [AVAudioInputNode.SetVoiceProcessingAGCEnabled]
//   - [AVAudioInputNode.IsVoiceProcessingBypassed]
//   - [AVAudioInputNode.SetVoiceProcessingBypassed]
//   - [AVAudioInputNode.IsVoiceProcessingInputMuted]
//   - [AVAudioInputNode.SetVoiceProcessingInputMuted]
type AVAudioInputNode struct {
	AVAudioIONode
}

// AVAudioInputNodeFromID constructs a [AVAudioInputNode] from an objc.ID.
func AVAudioInputNodeFromID(id objc.ID) AVAudioInputNode {
	return AVAudioInputNode{AVAudioIONode: AVAudioIONodeFromID(id)}
}

// Ensure AVAudioInputNode implements IAVAudioInputNode.
var _ IAVAudioInputNode = AVAudioInputNode{}

// An interface definition for the [AVAudioInputNode] class.
//
// # Methods
//
//   - [IAVAudioInputNode.DebugDescription]
//   - [IAVAudioInputNode.Description]
//   - [IAVAudioInputNode.Hash]
//   - [IAVAudioInputNode.Superclass]
//   - [IAVAudioInputNode.IsVoiceProcessingAGCEnabled]
//   - [IAVAudioInputNode.SetVoiceProcessingAGCEnabled]
//   - [IAVAudioInputNode.IsVoiceProcessingBypassed]
//   - [IAVAudioInputNode.SetVoiceProcessingBypassed]
//   - [IAVAudioInputNode.IsVoiceProcessingInputMuted]
//   - [IAVAudioInputNode.SetVoiceProcessingInputMuted]
type IAVAudioInputNode interface {
	IAVAudioIONode

	// Topic: Methods

	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
	IsVoiceProcessingAGCEnabled() bool
	SetVoiceProcessingAGCEnabled(value bool)
	IsVoiceProcessingBypassed() bool
	SetVoiceProcessingBypassed(value bool)
	IsVoiceProcessingInputMuted() bool
	SetVoiceProcessingInputMuted(value bool)
}

// Init initializes the instance.
func (a AVAudioInputNode) Init() AVAudioInputNode {
	rv := objc.SendIfResponds[AVAudioInputNode](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAudioInputNode) Autorelease() AVAudioInputNode {
	rv := objc.SendIfResponds[AVAudioInputNode](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAudioInputNode creates a new AVAudioInputNode instance.
func NewAVAudioInputNode() AVAudioInputNode {
	class := getAVAudioInputNodeClass()
	rv := objc.SendIfResponds[AVAudioInputNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewAVAudioInputNodeWithIOUnitIsInput(iOUnit unsafe.Pointer, input bool) AVAudioInputNode {
	instance := getAVAudioInputNodeClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIOUnit:isInput:"), iOUnit, input)
	return AVAudioInputNodeFromID(rv)
}

func NewAVAudioInputNodeWithImpl(impl unsafe.Pointer) AVAudioInputNode {
	instance := getAVAudioInputNodeClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithImpl:"), impl)
	return AVAudioInputNodeFromID(rv)
}

func (a AVAudioInputNode) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (a AVAudioInputNode) Description() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (a AVAudioInputNode) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hash"))
	return rv
}
func (a AVAudioInputNode) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](a.ID, objc.Sel("superclass"))
	return rv
}
func (a AVAudioInputNode) IsVoiceProcessingAGCEnabled() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isVoiceProcessingAGCEnabled"))
	return rv
}
func (a AVAudioInputNode) SetVoiceProcessingAGCEnabled(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setVoiceProcessingAGCEnabled:"), value)
}
func (a AVAudioInputNode) IsVoiceProcessingBypassed() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isVoiceProcessingBypassed"))
	return rv
}
func (a AVAudioInputNode) SetVoiceProcessingBypassed(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setVoiceProcessingBypassed:"), value)
}
func (a AVAudioInputNode) IsVoiceProcessingInputMuted() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isVoiceProcessingInputMuted"))
	return rv
}
func (a AVAudioInputNode) SetVoiceProcessingInputMuted(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setVoiceProcessingInputMuted:"), value)
}
