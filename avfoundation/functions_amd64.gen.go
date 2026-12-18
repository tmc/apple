//go:build darwin && amd64

// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"github.com/tmc/apple/corefoundation"
)

var _aVMakeRectWithAspectRatioInsideRect func(aspectRatio corefoundation.CGSize, boundingRect corefoundation.CGRect) corefoundation.CGRect
var _aVMakeRectWithAspectRatioInsideRectErr error

// TryAVMakeRectWithAspectRatioInsideRect is like [AVMakeRectWithAspectRatioInsideRect] but returns an error
// instead of panicking if AVMakeRectWithAspectRatioInsideRect is unavailable at run time.
func TryAVMakeRectWithAspectRatioInsideRect(aspectRatio corefoundation.CGSize, boundingRect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _aVMakeRectWithAspectRatioInsideRect == nil {
		return corefoundation.CGRect{}, symbolCallError("AVMakeRectWithAspectRatioInsideRect", "10.7", _aVMakeRectWithAspectRatioInsideRectErr)
	}
	return _aVMakeRectWithAspectRatioInsideRect(aspectRatio, boundingRect), nil
}

// AVMakeRectWithAspectRatioInsideRect returns a scaled rectangle that maintains the specified aspect ratio within a bounding rectangle.
//
// It panics if AVMakeRectWithAspectRatioInsideRect is unavailable at run time;
// use [TryAVMakeRectWithAspectRatioInsideRect] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMakeRect(aspectRatio:insideRect:)
func AVMakeRectWithAspectRatioInsideRect(aspectRatio corefoundation.CGSize, boundingRect corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryAVMakeRectWithAspectRatioInsideRect(aspectRatio, boundingRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_aVMakeRectWithAspectRatioInsideRect, &_aVMakeRectWithAspectRatioInsideRectErr, frameworkHandle, "AVMakeRectWithAspectRatioInsideRect", "10.7")
}
