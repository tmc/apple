// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioMixingDestination] class.
var (
	_AVAudioMixingDestinationClass     AVAudioMixingDestinationClass
	_AVAudioMixingDestinationClassOnce sync.Once
)

func getAVAudioMixingDestinationClass() AVAudioMixingDestinationClass {
	_AVAudioMixingDestinationClassOnce.Do(func() {
		_AVAudioMixingDestinationClass = AVAudioMixingDestinationClass{class: objc.GetClass("AVAudioMixingDestination")}
	})
	return _AVAudioMixingDestinationClass
}

// GetAVAudioMixingDestinationClass returns the class object for AVAudioMixingDestination.
func GetAVAudioMixingDestinationClass() AVAudioMixingDestinationClass {
	return getAVAudioMixingDestinationClass()
}

type AVAudioMixingDestinationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAudioMixingDestinationClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAudioMixingDestinationClass) Alloc() AVAudioMixingDestination {
	rv := objc.Send[AVAudioMixingDestination](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that represents a connection to a mixer node from a node that
// conforms to the audio mixing protocol.
//
// # Overview
//
// You can only use a destination instance when a source node provides it. You
// can’t use it as a standalone instance.
//
// # Getting Mixing Destination Properties
//
//   - [AVAudioMixingDestination.ConnectionPoint]: The underlying mixer connection point.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioMixingDestination
type AVAudioMixingDestination struct {
	objectivec.Object
}

// AVAudioMixingDestinationFromID constructs a [AVAudioMixingDestination] from an objc.ID.
//
// An object that represents a connection to a mixer node from a node that
// conforms to the audio mixing protocol.
func AVAudioMixingDestinationFromID(id objc.ID) AVAudioMixingDestination {
	return AVAudioMixingDestination{objectivec.Object{ID: id}}
}

// NOTE: AVAudioMixingDestination adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAudioMixingDestination] class.
//
// # Getting Mixing Destination Properties
//
//   - [IAVAudioMixingDestination.ConnectionPoint]: The underlying mixer connection point.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioMixingDestination
type IAVAudioMixingDestination interface {
	objectivec.IObject

	// Topic: Getting Mixing Destination Properties

	// The underlying mixer connection point.
	ConnectionPoint() IAVAudioConnectionPoint

	// Gets the audio mixing destination object that corresponds to the specified mixer node and input bus.
	DestinationForMixerBus(mixer IAVAudioNode, bus AVAudioNodeBus) IAVAudioMixingDestination
	// A value that simulates filtering of the direct path of sound due to an obstacle.
	Obstruction() float32
	// A value that simulates filtering of the direct and reverb paths of sound due to an obstacle.
	Occlusion() float32
	// The bus’s stereo pan.
	Pan() float32
	// The in-head mode for a point source.
	PointSourceInHeadMode() AVAudio3DMixingPointSourceInHeadMode
	// The location of the source in the 3D environment.
	Position() AVAudio3DPoint
	// A value that changes the playback rate of the input signal.
	Rate() float32
	// The type of rendering algorithm the mixer uses.
	RenderingAlgorithm() AVAudio3DMixingRenderingAlgorithm
	// A value that controls the blend of dry and reverb processed audio.
	ReverbBlend() float32
	// The source mode for the input bus of the audio environment node.
	SourceMode() AVAudio3DMixingSourceMode
	// The bus’s input volume.
	Volume() float32
}

// Init initializes the instance.
func (a AVAudioMixingDestination) Init() AVAudioMixingDestination {
	rv := objc.Send[AVAudioMixingDestination](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAudioMixingDestination) Autorelease() AVAudioMixingDestination {
	rv := objc.Send[AVAudioMixingDestination](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAudioMixingDestination creates a new AVAudioMixingDestination instance.
func NewAVAudioMixingDestination() AVAudioMixingDestination {
	class := getAVAudioMixingDestinationClass()
	rv := objc.Send[AVAudioMixingDestination](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAudioMixingDestination] instead.
//
//go:fix inline
func NewAudioMixingDestination() AVAudioMixingDestination {
	return NewAVAudioMixingDestination()
}

// Gets the audio mixing destination object that corresponds to the specified
// mixer node and input bus.
//
// mixer: The mixer to get destination details for.
//
// bus: The input bus.
//
// # Return Value
//
// Returns `self` if the specified mixer or input bus matches its connection
// point. If the mixer or input bus doesn’t match its connection point, or
// if the source node isn’t in a connected state to the mixer or input bus,
// the method returns `nil.`
//
// # Discussion
//
// When you connect a source node to multiple mixers downstream, setting
// [AVAudioMixing] properties directly on the source node applies the change
// to all of them. Use this method to get the corresponding
// [AVAudioMixingDestination] for a specific mixer. Properties set on
// individual destination instances don’t reflect at the source node level.
//
// If there’s any disconnection between the source and mixer nodes, the
// return value can be invalid. Fetch the return value every time you want to
// set or get properties on a specific mixer.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioMixing/destination(forMixer:bus:)
func (a AVAudioMixingDestination) DestinationForMixerBus(mixer IAVAudioNode, bus AVAudioNodeBus) IAVAudioMixingDestination {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("destinationForMixer:bus:"), mixer, bus)
	return AVAudioMixingDestinationFromID(rv)
}

// A value that simulates filtering of the direct path of sound due to an
// obstacle.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/obstruction
func (a AVAudioMixingDestination) Obstruction() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("obstruction"))
	return rv
}

// A value that simulates filtering of the direct and reverb paths of sound
// due to an obstacle.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/occlusion
func (a AVAudioMixingDestination) Occlusion() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("occlusion"))
	return rv
}

// The bus’s stereo pan.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioStereoMixing/pan
func (a AVAudioMixingDestination) Pan() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("pan"))
	return rv
}

// The in-head mode for a point source.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/pointSourceInHeadMode
func (a AVAudioMixingDestination) PointSourceInHeadMode() AVAudio3DMixingPointSourceInHeadMode {
	rv := objc.Send[AVAudio3DMixingPointSourceInHeadMode](a.ID, objc.Sel("pointSourceInHeadMode"))
	return AVAudio3DMixingPointSourceInHeadMode(rv)
}

// The location of the source in the 3D environment.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/position
func (a AVAudioMixingDestination) Position() AVAudio3DPoint {
	rv := objc.Send[AVAudio3DPoint](a.ID, objc.Sel("position"))
	return AVAudio3DPoint(rv)
}

// A value that changes the playback rate of the input signal.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/rate
func (a AVAudioMixingDestination) Rate() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("rate"))
	return rv
}

// The type of rendering algorithm the mixer uses.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/renderingAlgorithm
func (a AVAudioMixingDestination) RenderingAlgorithm() AVAudio3DMixingRenderingAlgorithm {
	rv := objc.Send[AVAudio3DMixingRenderingAlgorithm](a.ID, objc.Sel("renderingAlgorithm"))
	return AVAudio3DMixingRenderingAlgorithm(rv)
}

// A value that controls the blend of dry and reverb processed audio.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/reverbBlend
func (a AVAudioMixingDestination) ReverbBlend() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("reverbBlend"))
	return rv
}

// The source mode for the input bus of the audio environment node.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/sourceMode
func (a AVAudioMixingDestination) SourceMode() AVAudio3DMixingSourceMode {
	rv := objc.Send[AVAudio3DMixingSourceMode](a.ID, objc.Sel("sourceMode"))
	return AVAudio3DMixingSourceMode(rv)
}

// The bus’s input volume.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioMixing/volume
func (a AVAudioMixingDestination) Volume() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("volume"))
	return rv
}

// The underlying mixer connection point.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioMixingDestination/connectionPoint
func (a AVAudioMixingDestination) ConnectionPoint() IAVAudioConnectionPoint {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("connectionPoint"))
	return AVAudioConnectionPointFromID(objc.ID(rv))
}

// Protocol methods for AVAudioMixing

// The bus’s input volume.
//
// # Discussion
//
// The default value is `1.0`, and the range of valid values is `0.0` to
// `1.0`. Only the [AVAudioEnvironmentNode] and the [AVAudioMixerNode]
// implement this property.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioMixing/volume
func (o AVAudioMixingDestination) SetVolume(value float32) {
	objc.Send[struct{}](o.ID, objc.Sel("setVolume:"), value)
}

// A value that simulates filtering of the direct path of sound due to an
// obstacle.
//
// # Discussion
//
// The value of `obstruction` is in decibels. The system blocks only the
// direct path of sound between the source and listener.
//
// The default value is `0.0`, and the range of valid values is `-100` to `0`.
// Only the [AVAudioEnvironmentNode] class implements this property.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/obstruction
func (o AVAudioMixingDestination) SetObstruction(value float32) {
	objc.Send[struct{}](o.ID, objc.Sel("setObstruction:"), value)
}

// A value that simulates filtering of the direct and reverb paths of sound
// due to an obstacle.
//
// # Discussion
//
// The value of `obstruction` is in decibels. The system blocks the direct and
// reverb paths of sound between the source and listener.
//
// The default value is `0.0`, and the range of valid values is `-100` to `0`.
// Only the [AVAudioEnvironmentNode] class implements this property.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/occlusion
func (o AVAudioMixingDestination) SetOcclusion(value float32) {
	objc.Send[struct{}](o.ID, objc.Sel("setOcclusion:"), value)
}

// The location of the source in the 3D environment.
//
// # Discussion
//
// The system specifies the coordinates in meters. Only the
// [AVAudioEnvironmentNode] class implements this property.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/position
func (o AVAudioMixingDestination) SetPosition(value AVAudio3DPoint) {
	objc.Send[struct{}](o.ID, objc.Sel("setPosition:"), value)
}

// A value that changes the playback rate of the input signal.
//
// # Discussion
//
// A value of `2.0` results in the output audio playing one octave higher. A
// value of `0.5` results in the output audio playing one octave lower.
//
// The default value is `1.0`, and the range of valid values is `0.5` to
// `2.0`. Only the [AVAudioEnvironmentNode] class implements this property.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/rate
func (o AVAudioMixingDestination) SetRate(value float32) {
	objc.Send[struct{}](o.ID, objc.Sel("setRate:"), value)
}

// The in-head mode for a point source.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/pointSourceInHeadMode
func (o AVAudioMixingDestination) SetPointSourceInHeadMode(value AVAudio3DMixingPointSourceInHeadMode) {
	objc.Send[struct{}](o.ID, objc.Sel("setPointSourceInHeadMode:"), value)
}

// A value that controls the blend of dry and reverb processed audio.
//
// # Discussion
//
// This property controls the amount of the source’s audio that the
// [AVAudioEnvironmentNode] instance processes. A value of `0.5` results in an
// equal blend of dry and processed (wet) audio.
//
// The default is `0.0`, and the range of valid values is `0.0` (completely
// dry) to `1.0` (completely wet). Only the [AVAudioEnvironmentNode] class
// implements this property.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/reverbBlend
func (o AVAudioMixingDestination) SetReverbBlend(value float32) {
	objc.Send[struct{}](o.ID, objc.Sel("setReverbBlend:"), value)
}

// The source mode for the input bus of the audio environment node.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/sourceMode
func (o AVAudioMixingDestination) SetSourceMode(value AVAudio3DMixingSourceMode) {
	objc.Send[struct{}](o.ID, objc.Sel("setSourceMode:"), value)
}

// The type of rendering algorithm the mixer uses.
//
// # Discussion
//
// Depending on the current output format of the [AVAudioEnvironmentNode]
// instance, the system may only support a subset of the rendering algorithms.
// You can retrieve an array of valid rendering algorithms by calling the
// [AVAudioEnvironmentNode.ApplicableRenderingAlgorithms] function of the
// [AVAudioEnvironmentNode] instance.
//
// The default rendering algorithm is
// [AVAudio3DMixingRenderingAlgorithmEqualPowerPanning]. Only the
// [AVAudioEnvironmentNode] class implements this property.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudio3DMixing/renderingAlgorithm
func (o AVAudioMixingDestination) SetRenderingAlgorithm(value AVAudio3DMixingRenderingAlgorithm) {
	objc.Send[struct{}](o.ID, objc.Sel("setRenderingAlgorithm:"), value)
}

// The bus’s stereo pan.
//
// # Discussion
//
// The default value is `0.0`, and the range of valid values is `-1.0` to
// `1.0`. Only the [AVAudioEnvironmentNode] class implements this property.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioStereoMixing/pan
func (o AVAudioMixingDestination) SetPan(value float32) {
	objc.Send[struct{}](o.ID, objc.Sel("setPan:"), value)
}
