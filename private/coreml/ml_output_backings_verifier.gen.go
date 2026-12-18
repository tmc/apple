// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOutputBackingsVerifier] class.
var (
	_MLOutputBackingsVerifierClass     MLOutputBackingsVerifierClass
	_MLOutputBackingsVerifierClassOnce sync.Once
)

func getMLOutputBackingsVerifierClass() MLOutputBackingsVerifierClass {
	_MLOutputBackingsVerifierClassOnce.Do(func() {
		_MLOutputBackingsVerifierClass = MLOutputBackingsVerifierClass{class: objc.GetClass("MLOutputBackingsVerifier")}
	})
	return _MLOutputBackingsVerifierClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLOutputBackingsVerifierClass returns the class object for MLOutputBackingsVerifier.
func GetMLOutputBackingsVerifierClass() MLOutputBackingsVerifierClass {
	return getMLOutputBackingsVerifierClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLOutputBackingsVerifierClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLOutputBackingsVerifierClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLOutputBackingsVerifierClass) Alloc() MLOutputBackingsVerifier {
	rv := objc.SendIfResponds[MLOutputBackingsVerifier](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLOutputBackingsVerifier._verifyMultiArrayOutputBackingForFeatureError]
//   - [MLOutputBackingsVerifier._verifyOutputBackingForFeatureError]
//   - [MLOutputBackingsVerifier._verifyPixelBufferOutputBackingForFeatureError]
//   - [MLOutputBackingsVerifier.OutputDescriptions]
//   - [MLOutputBackingsVerifier.VerifyOutputBackingsPredictionUsesBatchError]
//   - [MLOutputBackingsVerifier.InitWithOutputDescriptions]
type MLOutputBackingsVerifier struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLOutputBackingsVerifierFromID constructs a [MLOutputBackingsVerifier] from an objc.ID.
func MLOutputBackingsVerifierFromID(id objc.ID) MLOutputBackingsVerifier {
	return MLOutputBackingsVerifier{objectivec.Object{ID: id}}
}

// Ensure MLOutputBackingsVerifier implements IMLOutputBackingsVerifier.
var _ IMLOutputBackingsVerifier = MLOutputBackingsVerifier{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLOutputBackingsVerifier] class.
//
// # Methods
//
//   - [IMLOutputBackingsVerifier._verifyMultiArrayOutputBackingForFeatureError]
//   - [IMLOutputBackingsVerifier._verifyOutputBackingForFeatureError]
//   - [IMLOutputBackingsVerifier._verifyPixelBufferOutputBackingForFeatureError]
//   - [IMLOutputBackingsVerifier.OutputDescriptions]
//   - [IMLOutputBackingsVerifier.VerifyOutputBackingsPredictionUsesBatchError]
//   - [IMLOutputBackingsVerifier.InitWithOutputDescriptions]
type IMLOutputBackingsVerifier interface {
	objectivec.IObject

	// Topic: Methods

	_verifyMultiArrayOutputBackingForFeatureError(backing objectivec.IObject, feature objectivec.IObject) (bool, error)
	_verifyOutputBackingForFeatureError(backing objectivec.IObject, feature objectivec.IObject) (bool, error)
	_verifyPixelBufferOutputBackingForFeatureError(backing corevideo.CVImageBufferRef, feature objectivec.IObject) (bool, error)
	OutputDescriptions() foundation.INSDictionary
	VerifyOutputBackingsPredictionUsesBatchError(backings objectivec.IObject, batch bool) (bool, error)
	InitWithOutputDescriptions(descriptions objectivec.IObject) MLOutputBackingsVerifier
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLOutputBackingsVerifier) Init() MLOutputBackingsVerifier {
	rv := objc.SendIfResponds[MLOutputBackingsVerifier](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLOutputBackingsVerifier) Autorelease() MLOutputBackingsVerifier {
	rv := objc.SendIfResponds[MLOutputBackingsVerifier](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLOutputBackingsVerifier creates a new MLOutputBackingsVerifier instance.
func NewMLOutputBackingsVerifier() MLOutputBackingsVerifier {
	class := getMLOutputBackingsVerifierClass()
	rv := objc.SendIfResponds[MLOutputBackingsVerifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLOutputBackingsVerifierWithOutputDescriptions(descriptions objectivec.IObject) MLOutputBackingsVerifier {
	instance := getMLOutputBackingsVerifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOutputDescriptions:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLOutputBackingsVerifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOutputDescriptions:"), descriptions)
	return MLOutputBackingsVerifierFromID(rv)
}

func (m MLOutputBackingsVerifier) _verifyMultiArrayOutputBackingForFeatureError(backing objectivec.IObject, feature objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_verifyMultiArrayOutputBacking:forFeature:error:"), backing, feature, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_verifyMultiArrayOutputBacking:forFeature:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// VerifyMultiArrayOutputBackingForFeatureError is an exported wrapper for the private method _verifyMultiArrayOutputBackingForFeatureError.
func (m MLOutputBackingsVerifier) VerifyMultiArrayOutputBackingForFeatureError(backing objectivec.IObject, feature objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_verifyMultiArrayOutputBacking:forFeature:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_verifyMultiArrayOutputBacking:forFeature:error:"}
		return false, err
	}
	return m._verifyMultiArrayOutputBackingForFeatureError(backing, feature)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanVerifyMultiArrayOutputBackingForFeatureError reports whether the receiver responds to the private selector _verifyMultiArrayOutputBacking:forFeature:error:.
func (m MLOutputBackingsVerifier) CanVerifyMultiArrayOutputBackingForFeatureError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_verifyMultiArrayOutputBacking:forFeature:error:"))
}
func (m MLOutputBackingsVerifier) _verifyOutputBackingForFeatureError(backing objectivec.IObject, feature objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_verifyOutputBacking:forFeature:error:"), backing, feature, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_verifyOutputBacking:forFeature:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// VerifyOutputBackingForFeatureError is an exported wrapper for the private method _verifyOutputBackingForFeatureError.
func (m MLOutputBackingsVerifier) VerifyOutputBackingForFeatureError(backing objectivec.IObject, feature objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_verifyOutputBacking:forFeature:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_verifyOutputBacking:forFeature:error:"}
		return false, err
	}
	return m._verifyOutputBackingForFeatureError(backing, feature)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanVerifyOutputBackingForFeatureError reports whether the receiver responds to the private selector _verifyOutputBacking:forFeature:error:.
func (m MLOutputBackingsVerifier) CanVerifyOutputBackingForFeatureError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_verifyOutputBacking:forFeature:error:"))
}
func (m MLOutputBackingsVerifier) _verifyPixelBufferOutputBackingForFeatureError(backing corevideo.CVImageBufferRef, feature objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_verifyPixelBufferOutputBacking:forFeature:error:"), backing, feature, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_verifyPixelBufferOutputBacking:forFeature:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// VerifyPixelBufferOutputBackingForFeatureError is an exported wrapper for the private method _verifyPixelBufferOutputBackingForFeatureError.
func (m MLOutputBackingsVerifier) VerifyPixelBufferOutputBackingForFeatureError(backing corevideo.CVImageBufferRef, feature objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_verifyPixelBufferOutputBacking:forFeature:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_verifyPixelBufferOutputBacking:forFeature:error:"}
		return false, err
	}
	return m._verifyPixelBufferOutputBackingForFeatureError(backing, feature)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanVerifyPixelBufferOutputBackingForFeatureError reports whether the receiver responds to the private selector _verifyPixelBufferOutputBacking:forFeature:error:.
func (m MLOutputBackingsVerifier) CanVerifyPixelBufferOutputBackingForFeatureError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_verifyPixelBufferOutputBacking:forFeature:error:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOutputBackingsVerifier) VerifyOutputBackingsPredictionUsesBatchError(backings objectivec.IObject, batch bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("verifyOutputBackings:predictionUsesBatch:error:"), backings, batch, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("verifyOutputBackings:predictionUsesBatch:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOutputBackingsVerifier) InitWithOutputDescriptions(descriptions objectivec.IObject) MLOutputBackingsVerifier {
	rv := objc.SendIfResponds[MLOutputBackingsVerifier](m.ID, objc.Sel("initWithOutputDescriptions:"), descriptions)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOutputBackingsVerifier) OutputDescriptions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputDescriptions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
