//go:build darwin && amd64

// Code generated from Apple documentation for CoreMedia. DO NOT EDIT.

package coremedia

import (
	"github.com/tmc/apple/corefoundation"
)

var _cMVideoFormatDescriptionGetCleanAperture func(videoDesc CMVideoFormatDescriptionRef, originIsAtTopLeft bool) corefoundation.CGRect
var _cMVideoFormatDescriptionGetCleanApertureErr error

// TryCMVideoFormatDescriptionGetCleanAperture is like [CMVideoFormatDescriptionGetCleanAperture] but returns an error
// instead of panicking if CMVideoFormatDescriptionGetCleanAperture is unavailable at run time.
func TryCMVideoFormatDescriptionGetCleanAperture(videoDesc CMVideoFormatDescriptionRef, originIsAtTopLeft bool) (corefoundation.CGRect, error) {
	if _cMVideoFormatDescriptionGetCleanAperture == nil {
		return corefoundation.CGRect{}, symbolCallError("CMVideoFormatDescriptionGetCleanAperture", "10.7", _cMVideoFormatDescriptionGetCleanApertureErr)
	}
	return _cMVideoFormatDescriptionGetCleanAperture(videoDesc, originIsAtTopLeft), nil
}

// CMVideoFormatDescriptionGetCleanAperture returns a rectangle that defines the portion of the encoded pixel dimensions that represent the image data that’s valid for displaying.
//
// It panics if CMVideoFormatDescriptionGetCleanAperture is unavailable at run time;
// use [TryCMVideoFormatDescriptionGetCleanAperture] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionGetCleanAperture(_:originIsAtTopLeft:)
func CMVideoFormatDescriptionGetCleanAperture(videoDesc CMVideoFormatDescriptionRef, originIsAtTopLeft bool) corefoundation.CGRect {
	result, callErr := TryCMVideoFormatDescriptionGetCleanAperture(videoDesc, originIsAtTopLeft)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cMVideoFormatDescriptionGetCleanAperture, &_cMVideoFormatDescriptionGetCleanApertureErr, frameworkHandle, "CMVideoFormatDescriptionGetCleanAperture", "10.7")
}
