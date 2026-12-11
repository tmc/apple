//go:build darwin && amd64

// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"github.com/tmc/apple/corefoundation"
)

var _vNImagePointForNormalizedPointUsingRegionOfInterest func(normalizedPoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGPoint
var _vNImagePointForNormalizedPointUsingRegionOfInterestErr error

// TryVNImagePointForNormalizedPointUsingRegionOfInterest is like [VNImagePointForNormalizedPointUsingRegionOfInterest] but returns an error
// instead of panicking if VNImagePointForNormalizedPointUsingRegionOfInterest is unavailable at run time.
func TryVNImagePointForNormalizedPointUsingRegionOfInterest(normalizedPoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) (corefoundation.CGPoint, error) {
	if _vNImagePointForNormalizedPointUsingRegionOfInterest == nil {
		return corefoundation.CGPoint{}, symbolCallError("VNImagePointForNormalizedPointUsingRegionOfInterest", "12.0", _vNImagePointForNormalizedPointUsingRegionOfInterestErr)
	}
	return _vNImagePointForNormalizedPointUsingRegionOfInterest(normalizedPoint, imageWidth, imageHeight, roi), nil
}

// VNImagePointForNormalizedPointUsingRegionOfInterest projects a point from a region of interest within the normalized coordinates into image coordinates.
//
// It panics if VNImagePointForNormalizedPointUsingRegionOfInterest is unavailable at run time;
// use [TryVNImagePointForNormalizedPointUsingRegionOfInterest] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Vision/VNImagePointForNormalizedPointUsingRegionOfInterest(_:_:_:_:)
func VNImagePointForNormalizedPointUsingRegionOfInterest(normalizedPoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGPoint {
	result, callErr := TryVNImagePointForNormalizedPointUsingRegionOfInterest(normalizedPoint, imageWidth, imageHeight, roi)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNImageRectForNormalizedRect func(normalizedRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr) corefoundation.CGRect
var _vNImageRectForNormalizedRectErr error

// TryVNImageRectForNormalizedRect is like [VNImageRectForNormalizedRect] but returns an error
// instead of panicking if VNImageRectForNormalizedRect is unavailable at run time.
func TryVNImageRectForNormalizedRect(normalizedRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr) (corefoundation.CGRect, error) {
	if _vNImageRectForNormalizedRect == nil {
		return corefoundation.CGRect{}, symbolCallError("VNImageRectForNormalizedRect", "10.13", _vNImageRectForNormalizedRectErr)
	}
	return _vNImageRectForNormalizedRect(normalizedRect, imageWidth, imageHeight), nil
}

// VNImageRectForNormalizedRect projects a rectangle from normalized coordinates into image coordinates.
//
// It panics if VNImageRectForNormalizedRect is unavailable at run time;
// use [TryVNImageRectForNormalizedRect] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRectForNormalizedRect(_:_:_:)
func VNImageRectForNormalizedRect(normalizedRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr) corefoundation.CGRect {
	result, callErr := TryVNImageRectForNormalizedRect(normalizedRect, imageWidth, imageHeight)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNImageRectForNormalizedRectUsingRegionOfInterest func(normalizedRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGRect
var _vNImageRectForNormalizedRectUsingRegionOfInterestErr error

// TryVNImageRectForNormalizedRectUsingRegionOfInterest is like [VNImageRectForNormalizedRectUsingRegionOfInterest] but returns an error
// instead of panicking if VNImageRectForNormalizedRectUsingRegionOfInterest is unavailable at run time.
func TryVNImageRectForNormalizedRectUsingRegionOfInterest(normalizedRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _vNImageRectForNormalizedRectUsingRegionOfInterest == nil {
		return corefoundation.CGRect{}, symbolCallError("VNImageRectForNormalizedRectUsingRegionOfInterest", "12.0", _vNImageRectForNormalizedRectUsingRegionOfInterestErr)
	}
	return _vNImageRectForNormalizedRectUsingRegionOfInterest(normalizedRect, imageWidth, imageHeight, roi), nil
}

// VNImageRectForNormalizedRectUsingRegionOfInterest projects a rectangle from a region of interest within the normalized coordinates into image coordinates.
//
// It panics if VNImageRectForNormalizedRectUsingRegionOfInterest is unavailable at run time;
// use [TryVNImageRectForNormalizedRectUsingRegionOfInterest] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRectForNormalizedRectUsingRegionOfInterest(_:_:_:_:)
func VNImageRectForNormalizedRectUsingRegionOfInterest(normalizedRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryVNImageRectForNormalizedRectUsingRegionOfInterest(normalizedRect, imageWidth, imageHeight, roi)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNNormalizedPointForImagePointUsingRegionOfInterest func(imagePoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGPoint
var _vNNormalizedPointForImagePointUsingRegionOfInterestErr error

// TryVNNormalizedPointForImagePointUsingRegionOfInterest is like [VNNormalizedPointForImagePointUsingRegionOfInterest] but returns an error
// instead of panicking if VNNormalizedPointForImagePointUsingRegionOfInterest is unavailable at run time.
func TryVNNormalizedPointForImagePointUsingRegionOfInterest(imagePoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) (corefoundation.CGPoint, error) {
	if _vNNormalizedPointForImagePointUsingRegionOfInterest == nil {
		return corefoundation.CGPoint{}, symbolCallError("VNNormalizedPointForImagePointUsingRegionOfInterest", "12.0", _vNNormalizedPointForImagePointUsingRegionOfInterestErr)
	}
	return _vNNormalizedPointForImagePointUsingRegionOfInterest(imagePoint, imageWidth, imageHeight, roi), nil
}

// VNNormalizedPointForImagePointUsingRegionOfInterest projects a point from a region of interest within the image coordinates into normalized coordinates.
//
// It panics if VNNormalizedPointForImagePointUsingRegionOfInterest is unavailable at run time;
// use [TryVNNormalizedPointForImagePointUsingRegionOfInterest] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Vision/VNNormalizedPointForImagePointUsingRegionOfInterest(_:_:_:_:)
func VNNormalizedPointForImagePointUsingRegionOfInterest(imagePoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGPoint {
	result, callErr := TryVNNormalizedPointForImagePointUsingRegionOfInterest(imagePoint, imageWidth, imageHeight, roi)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNNormalizedRectForImageRect func(imageRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr) corefoundation.CGRect
var _vNNormalizedRectForImageRectErr error

// TryVNNormalizedRectForImageRect is like [VNNormalizedRectForImageRect] but returns an error
// instead of panicking if VNNormalizedRectForImageRect is unavailable at run time.
func TryVNNormalizedRectForImageRect(imageRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr) (corefoundation.CGRect, error) {
	if _vNNormalizedRectForImageRect == nil {
		return corefoundation.CGRect{}, symbolCallError("VNNormalizedRectForImageRect", "10.13", _vNNormalizedRectForImageRectErr)
	}
	return _vNNormalizedRectForImageRect(imageRect, imageWidth, imageHeight), nil
}

// VNNormalizedRectForImageRect projects a rectangle from image coordinates into normalized coordinates.
//
// It panics if VNNormalizedRectForImageRect is unavailable at run time;
// use [TryVNNormalizedRectForImageRect] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/Vision/VNNormalizedRectForImageRect(_:_:_:)
func VNNormalizedRectForImageRect(imageRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr) corefoundation.CGRect {
	result, callErr := TryVNNormalizedRectForImageRect(imageRect, imageWidth, imageHeight)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNNormalizedRectForImageRectUsingRegionOfInterest func(imageRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGRect
var _vNNormalizedRectForImageRectUsingRegionOfInterestErr error

// TryVNNormalizedRectForImageRectUsingRegionOfInterest is like [VNNormalizedRectForImageRectUsingRegionOfInterest] but returns an error
// instead of panicking if VNNormalizedRectForImageRectUsingRegionOfInterest is unavailable at run time.
func TryVNNormalizedRectForImageRectUsingRegionOfInterest(imageRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _vNNormalizedRectForImageRectUsingRegionOfInterest == nil {
		return corefoundation.CGRect{}, symbolCallError("VNNormalizedRectForImageRectUsingRegionOfInterest", "12.0", _vNNormalizedRectForImageRectUsingRegionOfInterestErr)
	}
	return _vNNormalizedRectForImageRectUsingRegionOfInterest(imageRect, imageWidth, imageHeight, roi), nil
}

// VNNormalizedRectForImageRectUsingRegionOfInterest projects a rectangle from a region of interest within the image coordinates space into normalized coordinates.
//
// It panics if VNNormalizedRectForImageRectUsingRegionOfInterest is unavailable at run time;
// use [TryVNNormalizedRectForImageRectUsingRegionOfInterest] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Vision/VNNormalizedRectForImageRectUsingRegionOfInterest(_:_:_:_:)
func VNNormalizedRectForImageRectUsingRegionOfInterest(imageRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryVNNormalizedRectForImageRectUsingRegionOfInterest(imageRect, imageWidth, imageHeight, roi)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNNormalizedRectIsIdentityRect func(normalizedRect corefoundation.CGRect) bool
var _vNNormalizedRectIsIdentityRectErr error

// TryVNNormalizedRectIsIdentityRect is like [VNNormalizedRectIsIdentityRect] but returns an error
// instead of panicking if VNNormalizedRectIsIdentityRect is unavailable at run time.
func TryVNNormalizedRectIsIdentityRect(normalizedRect corefoundation.CGRect) (bool, error) {
	if _vNNormalizedRectIsIdentityRect == nil {
		return false, symbolCallError("VNNormalizedRectIsIdentityRect", "10.13", _vNNormalizedRectIsIdentityRectErr)
	}
	return _vNNormalizedRectIsIdentityRect(normalizedRect), nil
}

// VNNormalizedRectIsIdentityRect returns a Boolean value that indicates whether the rectangle has an origin of zero and unit length and width.
//
// It panics if VNNormalizedRectIsIdentityRect is unavailable at run time;
// use [TryVNNormalizedRectIsIdentityRect] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/Vision/VNNormalizedRectIsIdentityRect(_:)
func VNNormalizedRectIsIdentityRect(normalizedRect corefoundation.CGRect) bool {
	result, callErr := TryVNNormalizedRectIsIdentityRect(normalizedRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_vNImagePointForNormalizedPointUsingRegionOfInterest, &_vNImagePointForNormalizedPointUsingRegionOfInterestErr, frameworkHandle, "VNImagePointForNormalizedPointUsingRegionOfInterest", "12.0")
	registerFunc(&_vNImageRectForNormalizedRect, &_vNImageRectForNormalizedRectErr, frameworkHandle, "VNImageRectForNormalizedRect", "10.13")
	registerFunc(&_vNImageRectForNormalizedRectUsingRegionOfInterest, &_vNImageRectForNormalizedRectUsingRegionOfInterestErr, frameworkHandle, "VNImageRectForNormalizedRectUsingRegionOfInterest", "12.0")
	registerFunc(&_vNNormalizedPointForImagePointUsingRegionOfInterest, &_vNNormalizedPointForImagePointUsingRegionOfInterestErr, frameworkHandle, "VNNormalizedPointForImagePointUsingRegionOfInterest", "12.0")
	registerFunc(&_vNNormalizedRectForImageRect, &_vNNormalizedRectForImageRectErr, frameworkHandle, "VNNormalizedRectForImageRect", "10.13")
	registerFunc(&_vNNormalizedRectForImageRectUsingRegionOfInterest, &_vNNormalizedRectForImageRectUsingRegionOfInterestErr, frameworkHandle, "VNNormalizedRectForImageRectUsingRegionOfInterest", "12.0")
	registerFunc(&_vNNormalizedRectIsIdentityRect, &_vNNormalizedRectIsIdentityRectErr, frameworkHandle, "VNNormalizedRectIsIdentityRect", "10.13")
}
