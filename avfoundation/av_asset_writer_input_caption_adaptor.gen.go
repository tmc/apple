// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAssetWriterInputCaptionAdaptor] class.
var (
	_AVAssetWriterInputCaptionAdaptorClass     AVAssetWriterInputCaptionAdaptorClass
	_AVAssetWriterInputCaptionAdaptorClassOnce sync.Once
)

func getAVAssetWriterInputCaptionAdaptorClass() AVAssetWriterInputCaptionAdaptorClass {
	_AVAssetWriterInputCaptionAdaptorClassOnce.Do(func() {
		_AVAssetWriterInputCaptionAdaptorClass = AVAssetWriterInputCaptionAdaptorClass{class: objc.GetClass("AVAssetWriterInputCaptionAdaptor")}
	})
	return _AVAssetWriterInputCaptionAdaptorClass
}

// GetAVAssetWriterInputCaptionAdaptorClass returns the class object for AVAssetWriterInputCaptionAdaptor.
func GetAVAssetWriterInputCaptionAdaptorClass() AVAssetWriterInputCaptionAdaptorClass {
	return getAVAssetWriterInputCaptionAdaptorClass()
}

type AVAssetWriterInputCaptionAdaptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAssetWriterInputCaptionAdaptorClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAssetWriterInputCaptionAdaptorClass) Alloc() AVAssetWriterInputCaptionAdaptor {
	rv := objc.Send[AVAssetWriterInputCaptionAdaptor](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that appends captions to an asset writer input.
//
// # Accessing the writer input
//
//   - [AVAssetWriterInputCaptionAdaptor.AssetWriterInput]: The associated asset writer input.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputCaptionAdaptor
type AVAssetWriterInputCaptionAdaptor struct {
	objectivec.Object
}

// AVAssetWriterInputCaptionAdaptorFromID constructs a [AVAssetWriterInputCaptionAdaptor] from an objc.ID.
//
// An object that appends captions to an asset writer input.
func AVAssetWriterInputCaptionAdaptorFromID(id objc.ID) AVAssetWriterInputCaptionAdaptor {
	return AVAssetWriterInputCaptionAdaptor{objectivec.Object{ID: id}}
}

// NOTE: AVAssetWriterInputCaptionAdaptor adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAssetWriterInputCaptionAdaptor] class.
//
// # Accessing the writer input
//
//   - [IAVAssetWriterInputCaptionAdaptor.AssetWriterInput]: The associated asset writer input.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputCaptionAdaptor
type IAVAssetWriterInputCaptionAdaptor interface {
	objectivec.IObject

	// Topic: Accessing the writer input

	// The associated asset writer input.
	AssetWriterInput() IAVAssetWriterInput
}

// Init initializes the instance.
func (a AVAssetWriterInputCaptionAdaptor) Init() AVAssetWriterInputCaptionAdaptor {
	rv := objc.Send[AVAssetWriterInputCaptionAdaptor](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAssetWriterInputCaptionAdaptor) Autorelease() AVAssetWriterInputCaptionAdaptor {
	rv := objc.Send[AVAssetWriterInputCaptionAdaptor](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAssetWriterInputCaptionAdaptor creates a new AVAssetWriterInputCaptionAdaptor instance.
func NewAVAssetWriterInputCaptionAdaptor() AVAssetWriterInputCaptionAdaptor {
	class := getAVAssetWriterInputCaptionAdaptorClass()
	rv := objc.Send[AVAssetWriterInputCaptionAdaptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAssetWriterInputCaptionAdaptor] instead.
//
//go:fix inline
func NewAssetWriterInputCaptionAdaptor() AVAssetWriterInputCaptionAdaptor {
	return NewAVAssetWriterInputCaptionAdaptor()
}

// Creates a new caption adaptor that writes to the specified asset writer
// input.
//
// input: The asset writer input.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputCaptionAdaptor/init(assetWriterInput:)
func NewAVAssetWriterInputCaptionAdaptorWithAssetWriterInput(input IAVAssetWriterInput) AVAssetWriterInputCaptionAdaptor {
	instance := getAVAssetWriterInputCaptionAdaptorClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithAssetWriterInput:"), input)
	return AVAssetWriterInputCaptionAdaptorFromID(rv)
}

// Deprecated: Use [NewAVAssetWriterInputCaptionAdaptorWithAssetWriterInput] instead.
//
//go:fix inline
func NewAssetWriterInputCaptionAdaptorWithAssetWriterInput(input IAVAssetWriterInput) AVAssetWriterInputCaptionAdaptor {
	return NewAVAssetWriterInputCaptionAdaptorWithAssetWriterInput(input)
}

// A class method that creates a new caption adaptor that writes to the
// specified asset writer input.
//
// input: The asset writer input.
//
// # Return Value
//
// A new instance of [AVAssetWriterInputCaptionAdaptor]
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputCaptionAdaptor/assetWriterInputCaptionAdaptorWithAssetWriterInput:
func (_AVAssetWriterInputCaptionAdaptorClass AVAssetWriterInputCaptionAdaptorClass) AssetWriterInputCaptionAdaptorWithAssetWriterInput(input IAVAssetWriterInput) AVAssetWriterInputCaptionAdaptor {
	rv := objc.Send[objc.ID](objc.ID(_AVAssetWriterInputCaptionAdaptorClass.class), objc.Sel("assetWriterInputCaptionAdaptorWithAssetWriterInput:"), input)
	return AVAssetWriterInputCaptionAdaptorFromID(rv)
}

// The associated asset writer input.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputCaptionAdaptor/assetWriterInput
func (a AVAssetWriterInputCaptionAdaptor) AssetWriterInput() IAVAssetWriterInput {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("assetWriterInput"))
	return AVAssetWriterInputFromID(objc.ID(rv))
}
