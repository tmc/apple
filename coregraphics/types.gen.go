// Code generated from Apple documentation for CoreGraphics. DO NOT EDIT.

package coregraphics

import (
	"github.com/tmc/apple/corefoundation"
)

// C struct types

// CGBitmapParameters
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGBitmapParameters-1cm7j
type CGBitmapParameters struct {
	Width                 uintptr
	Height                uintptr
	BytesPerPixel         uintptr
	AlignedBytesPerRow    uintptr
	Component             CGComponent
	Layout                CGBitmapLayout
	Format                CGImagePixelFormatInfo
	ColorSpace            CGColorSpaceRef
	HasPremultipliedAlpha bool
	ByteOrder             int
	EdrTargetHeadroom     float32
}

// CGColorBufferFormat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGColorBufferFormat
type CGColorBufferFormat struct {
	Version          uint32
	BitmapInfo       CGBitmapInfo
	BitsPerComponent uintptr
	BitsPerPixel     uintptr
	BytesPerRow      uintptr
}

// CGColorDataFormat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGColorDataFormat
type CGColorDataFormat struct {
	Version            uint32
	Colorspace_info    corefoundation.CFTypeRef
	Bitmap_info        CGBitmapInfo
	Bits_per_component uintptr
	Bytes_per_row      uintptr
	Intent             CGColorRenderingIntent
	Decode             *float64
}

// CGContentInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGContentInfo
type CGContentInfo struct {
	DeepestImageComponent  CGComponent
	ContentColorModels     CGColorModel
	HasWideGamut           bool
	HasTransparency        bool
	LargestContentHeadroom float32
}

// CGContentToneMappingInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGContentToneMappingInfo-c.struct
type CGContentToneMappingInfo struct {
	Method  CGToneMapping
	Options corefoundation.CFDictionaryRef
}

// CGDataConsumerCallbacks - A structure that contains pointers to callback functions that manage the copying of data for a data consumer.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGDataConsumerCallbacks
type CGDataConsumerCallbacks struct {
	// C: CGDataConsumerPutBytesCallback (unsigned long (*)(void *, const void *, unsigned long))
	PutBytes uintptr // A pointer to a function that copies data to the data consumer. For more information, see [CGDataConsumerPutBytesCallback](<https://developer.apple.com/documentation/CoreGraphics/CGDataConsumerPutBytesCallback>).
	// C: CGDataConsumerReleaseInfoCallback (void (*)(void *))
	ReleaseConsumer uintptr // A pointer to a function that handles clean-up for the data consumer, or [NULL].

}

// CGDataProviderDirectCallbacks - Defines pointers to client-defined callback functions that manage the sending of data for a direct-access data provider.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGDataProviderDirectCallbacks
type CGDataProviderDirectCallbacks struct {
	Version uint32 // The version of this structure. It should be set to 0.
	// C: CGDataProviderGetBytePointerCallback (const void *(*)(void *))
	GetBytePointer uintptr // A pointer to a function that returns a pointer to the provider’s data. For more information, see [CGDataProviderGetBytePointerCallback](<https://developer.apple.com/documentation/CoreGraphics/CGDataProviderGetBytePointerCallback>).
	// C: CGDataProviderReleaseBytePointerCallback (void (*)(void *, const void *))
	ReleaseBytePointer uintptr // A pointer to a function that Core Graphics calls to release a pointer to the provider’s data. For more information, see [CGDataProviderReleaseBytePointerCallback](<https://developer.apple.com/documentation/CoreGraphics/CGDataProviderReleaseBytePointerCallback>).
	// C: CGDataProviderGetBytesAtPositionCallback (unsigned long (*)(void *, void *, long long, unsigned long))
	GetBytesAtPosition uintptr // A pointer to a function that copies data from the provider.
	// C: CGDataProviderReleaseInfoCallback (void (*)(void *))
	ReleaseInfo uintptr // A pointer to a function that handles clean-up for the data provider, or [NULL]. For more information, see [CGDataProviderReleaseInfoCallback](<https://developer.apple.com/documentation/CoreGraphics/CGDataProviderReleaseInfoCallback>).

}

// CGDataProviderSequentialCallbacks - Defines a structure containing pointers to client-defined callback functions that manage the sending of data for a sequential-access data provider.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGDataProviderSequentialCallbacks
type CGDataProviderSequentialCallbacks struct {
	Version uint32 // The version of this structure. It should be set to 0.
	// C: CGDataProviderGetBytesCallback (unsigned long (*)(void *, void *, unsigned long))
	GetBytes uintptr // A pointer to a function that copies data from the provider. For more information, see [CGDataProviderGetBytesCallback](<https://developer.apple.com/documentation/CoreGraphics/CGDataProviderGetBytesCallback>).
	// C: CGDataProviderSkipForwardCallback (long long (*)(void *, long long))
	SkipForward uintptr // A pointer to a function that Core Graphics calls to advance the stream of data supplied by the provider.
	// C: CGDataProviderRewindCallback (void (*)(void *))
	Rewind uintptr // A pointer to a function Core Graphics calls to return the provider to the beginning of the data stream. For more information, see [CGDataProviderRewindCallback](<https://developer.apple.com/documentation/CoreGraphics/CGDataProviderRewindCallback>).
	// C: CGDataProviderReleaseInfoCallback (void (*)(void *))
	ReleaseInfo uintptr // A pointer to a function that handles clean-up for the data provider, or [NULL]. For more information, see [CGDataProviderReleaseInfoCallback](<https://developer.apple.com/documentation/CoreGraphics/CGDataProviderReleaseInfoCallback>).

}

// CGDeviceColor
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGDeviceColor
type CGDeviceColor struct {
	Red   float32
	Green float32
	Blue  float32
}

// CGFunctionCallbacks - A structure that contains callbacks needed by a [CGFunctionRef] object.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGFunctionCallbacks
type CGFunctionCallbacks struct {
	Version uint32 // The structure version number. For this structure,the version should be `0`.
	// C: CGFunctionEvaluateCallback (void (*)(void *, const double *, double *))
	Evaluate uintptr // The callback that evaluates the function.
	// C: CGFunctionReleaseInfoCallback (void (*)(void *))
	ReleaseInfo uintptr // If non-[NULL],the callback used to release the `info` parameterpassed to [init(info:domainDimension:domain:rangeDimension:range:callbacks:)](<https://developer.apple.com/documentation/CoreGraphics/CGFunction/init(info:domainDimension:domain:rangeDimension:range:callbacks:)>).

}

// CGPSConverterCallbacks - A structure for holding the callbacks provided when you create a PostScript converter object.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGPSConverterCallbacks
type CGPSConverterCallbacks struct {
	Version uint32 // The version number of the structure passed in as a parameter to the converter creation functions. The structure defined below is version `0`.
	// C: CGPSConverterBeginDocumentCallback (void (*)(void *))
	BeginDocument uintptr // The callback called at the beginning of the conversion of the PostScript document, or [NULL].
	// C: CGPSConverterEndDocumentCallback (void (*)(void *, _Bool))
	EndDocument uintptr // The callback called at the end of conversion of the PostScript document, or [NULL].
	// C: CGPSConverterBeginPageCallback (void (*)(void *, unsigned long, const struct __CFDictionary *))
	BeginPage uintptr // The callback called at the start of the conversion of each page in the PostScript document, or [NULL].
	// C: CGPSConverterEndPageCallback (void (*)(void *, unsigned long, const struct __CFDictionary *))
	EndPage uintptr // The callback called at the end of the conversion of each page in the PostScript document, or [NULL].
	// C: CGPSConverterProgressCallback (void (*)(void *))
	NoteProgress uintptr // The callback called periodically during the conversion to indicate that conversion is proceeding, or [NULL].
	// C: CGPSConverterMessageCallback (void (*)(void *, const struct __CFString *))
	NoteMessage uintptr // The callback called to pass any messages that might result during the conversion, or [NULL].
	// C: CGPSConverterReleaseInfoCallback (void (*)(void *))
	ReleaseInfo uintptr // The callback called when the converter is deallocated, or [NULL].

}

// CGPathElement - A data structure that provides information about a path element.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGPathElement
type CGPathElement struct {
	Type   CGPathElementType       // An element type (or operation).
	Points *corefoundation.CGPoint // An array of one or more points that serve as arguments.

}

// CGPatternCallbacks - A structure that holds a version and two callback functions for drawing a custom pattern.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGPatternCallbacks
type CGPatternCallbacks struct {
	Version uint32 // The version of the structure passed in as a parameterto the [init(info:bounds:matrix:xStep:yStep:tiling:isColored:callbacks:)](<https://developer.apple.com/documentation/CoreGraphics/CGPattern/init(info:bounds:matrix:xStep:yStep:tiling:isColored:callbacks:)>). Forthis version of the structure, you should set this value to zero.
	// C: CGPatternDrawPatternCallback (void (*)(void *, struct CGContext *))
	DrawPattern uintptr // A pointer to a custom function that draws thepattern. For information about this callback function, see [CGPatternDrawPatternCallback](<https://developer.apple.com/documentation/CoreGraphics/CGPatternDrawPatternCallback>).
	// C: CGPatternReleaseInfoCallback (void (*)(void *))
	ReleaseInfo uintptr // An optional pointer to a custom function that’sinvoked when the pattern is released. [CGPatternReleaseInfoCallback](<https://developer.apple.com/documentation/CoreGraphics/CGPatternReleaseInfoCallback>).

}

// CGScreenUpdateMoveDelta - The distance, in pixel units, that an onscreen region moves.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreGraphics/CGScreenUpdateMoveDelta
type CGScreenUpdateMoveDelta struct {
	DX int32
	DY int32
}
