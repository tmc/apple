//go:build darwin && amd64

// Code generated from Apple documentation for CoreVideo. DO NOT EDIT.

package corevideo

import (
	"github.com/tmc/apple/corefoundation"
)

var _cVImageBufferGetCleanRect func(imageBuffer CVImageBufferRef) corefoundation.CGRect
var _cVImageBufferGetCleanRectErr error

// TryCVImageBufferGetCleanRect is like [CVImageBufferGetCleanRect] but returns an error
// instead of panicking if CVImageBufferGetCleanRect is unavailable at run time.
func TryCVImageBufferGetCleanRect(imageBuffer CVImageBufferRef) (corefoundation.CGRect, error) {
	if _cVImageBufferGetCleanRect == nil {
		return corefoundation.CGRect{}, symbolCallError("CVImageBufferGetCleanRect", "10.4", _cVImageBufferGetCleanRectErr)
	}
	return _cVImageBufferGetCleanRect(imageBuffer), nil
}

// CVImageBufferGetCleanRect returns the source rectangle of a Core Video image buffer that represents the clean aperture of the buffer in encoded pixels.
//
// It panics if CVImageBufferGetCleanRect is unavailable at run time;
// use [TryCVImageBufferGetCleanRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVImageBufferGetCleanRect(_:)
func CVImageBufferGetCleanRect(imageBuffer CVImageBufferRef) corefoundation.CGRect {
	result, callErr := TryCVImageBufferGetCleanRect(imageBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cVImageBufferGetCleanRect, &_cVImageBufferGetCleanRectErr, frameworkHandle, "CVImageBufferGetCleanRect", "10.4")
}
