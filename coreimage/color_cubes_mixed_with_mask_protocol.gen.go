// Code generated from Apple documentation for CoreImage. DO NOT EDIT.

package coreimage

import (
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The properties you use to configure a color cube mixed with mask filter.
//
// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask
type CIColorCubesMixedWithMask interface {
	objectivec.IObject
	CIFilterProtocol

	// The working color space.
	//
	// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/colorSpace
	ColorSpace() coregraphics.CGColorSpaceRef
	SetColorSpace(value coregraphics.CGColorSpaceRef)

	// The cube texture data to use as a color lookup table.
	//
	// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/cube0Data
	Cube0Data() foundation.NSData
	SetCube0Data(value foundation.NSData)

	// The cube texture data to use as a color lookup table.
	//
	// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/cube1Data
	Cube1Data() foundation.NSData
	SetCube1Data(value foundation.NSData)

	// The length, in texels, of each side of the cube texture.
	//
	// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/cubeDimension
	CubeDimension() float32
	SetCubeDimension(value float32)

	// The image to use as an input image.
	//
	// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/inputImage
	InputImage() ICIImage
	SetInputImage(value ICIImage)

	// A masking image.
	//
	// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/maskImage
	MaskImage() ICIImage
	SetMaskImage(value ICIImage)

	// If true, then the filter extrapolates the color cube for any RGB component values outside the range 0.0 to 1.0.
	//
	// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/extrapolate
	Extrapolate() bool
	SetExtrapolate(value bool)
}

// CIColorCubesMixedWithMaskObject wraps an existing Objective-C object that conforms to the CIColorCubesMixedWithMask protocol.
type CIColorCubesMixedWithMaskObject struct {
	objectivec.Object
}

func (o CIColorCubesMixedWithMaskObject) BaseObject() objectivec.Object {
	return o.Object
}

// CIColorCubesMixedWithMaskObjectFromID constructs a [CIColorCubesMixedWithMaskObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CIColorCubesMixedWithMaskObjectFromID(id objc.ID) CIColorCubesMixedWithMaskObject {
	return CIColorCubesMixedWithMaskObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// A [CIImage] object that encapsulates the operations configured in the
// filter.
//
// See: https://developer.apple.com/documentation/CoreImage/CIFilterProtocol/outputImage
func (o CIColorCubesMixedWithMaskObject) OutputImage() ICIImage {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("outputImage"))
	return CIImageFromID(rv)
}

// The working color space.
//
// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/colorSpace
func (o CIColorCubesMixedWithMaskObject) ColorSpace() coregraphics.CGColorSpaceRef {
	rv := objc.Send[coregraphics.CGColorSpaceRef](o.ID, objc.Sel("colorSpace"))
	return coregraphics.CGColorSpaceRef(rv)
}

func (o CIColorCubesMixedWithMaskObject) SetColorSpace(value coregraphics.CGColorSpaceRef) {
	objc.Send[struct{}](o.ID, objc.Sel("setColorSpace:"), value)
}

// The cube texture data to use as a color lookup table.
//
// # Discussion
//
// This filter maps color values in the input image to new color values using
// a three-dimensional color lookup table. For each RGBA pixel in the input
// image, the filter uses the R, G, and B component values as indices to
// identify a location in the table; the RGBA value at that location becomes
// the RGBA value of the output pixel.
//
// Use the [CubeData] parameter to provide data formatted for use as a color
// lookup table, and the inputCubeDimension parameter to specify the size of
// the table. This data should be an array of texel values in 32-bit
// floating-point RGBA linear premultiplied format. The inputCubeDimension
// parameter identifies the size of the cube by specifying the length of one
// side, so the size of the array should be [CubeDimension] cubed times the
// size of a single texel value. In the color table, the R component varies
// fastest, followed by G, then B.
//
// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/cube0Data
func (o CIColorCubesMixedWithMaskObject) Cube0Data() foundation.NSData {
	rv := objc.Send[foundation.NSData](o.ID, objc.Sel("cube0Data"))
	return foundation.NSData(rv)
}

func (o CIColorCubesMixedWithMaskObject) SetCube0Data(value foundation.NSData) {
	objc.Send[struct{}](o.ID, objc.Sel("setCube0Data:"), value)
}

// The cube texture data to use as a color lookup table.
//
// # Discussion
//
// This filter maps color values in the input image to new color values using
// a three-dimensional color lookup table. For each RGBA pixel in the input
// image, the filter uses the R, G, and B component values as indices to
// identify a location in the table; the RGBA value at that location becomes
// the RGBA value of the output pixel.
//
// Use the [CubeData] parameter to provide data formatted for use as a color
// lookup table, and the inputCubeDimension parameter to specify the size of
// the table. This data should be an array of texel values in 32-bit
// floating-point RGBA linear premultiplied format. The inputCubeDimension
// parameter identifies the size of the cube by specifying the length of one
// side, so the size of the array should be [CubeDimension] cubed times the
// size of a single texel value. In the color table, the R component varies
// fastest, followed by G, then B.
//
// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/cube1Data
func (o CIColorCubesMixedWithMaskObject) Cube1Data() foundation.NSData {
	rv := objc.Send[foundation.NSData](o.ID, objc.Sel("cube1Data"))
	return foundation.NSData(rv)
}

func (o CIColorCubesMixedWithMaskObject) SetCube1Data(value foundation.NSData) {
	objc.Send[struct{}](o.ID, objc.Sel("setCube1Data:"), value)
}

// The length, in texels, of each side of the cube texture.
//
// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/cubeDimension
func (o CIColorCubesMixedWithMaskObject) CubeDimension() float32 {
	rv := objc.Send[float32](o.ID, objc.Sel("cubeDimension"))
	return float32(rv)
}

func (o CIColorCubesMixedWithMaskObject) SetCubeDimension(value float32) {
	objc.Send[struct{}](o.ID, objc.Sel("setCubeDimension:"), value)
}

// The image to use as an input image.
//
// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/inputImage
func (o CIColorCubesMixedWithMaskObject) InputImage() ICIImage {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("inputImage"))
	return CIImageFromID(rv)
}

func (o CIColorCubesMixedWithMaskObject) SetInputImage(value ICIImage) {
	objc.Send[struct{}](o.ID, objc.Sel("setInputImage:"), value)
}

// A masking image.
//
// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/maskImage
func (o CIColorCubesMixedWithMaskObject) MaskImage() ICIImage {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("maskImage"))
	return CIImageFromID(rv)
}

func (o CIColorCubesMixedWithMaskObject) SetMaskImage(value ICIImage) {
	objc.Send[struct{}](o.ID, objc.Sel("setMaskImage:"), value)
}

// If true, then the filter extrapolates the color cube for any RGB component
// values outside the range 0.0 to 1.0.
//
// See: https://developer.apple.com/documentation/CoreImage/CIColorCubesMixedWithMask/extrapolate
func (o CIColorCubesMixedWithMaskObject) Extrapolate() bool {
	rv := objc.Send[bool](o.ID, objc.Sel("extrapolate"))
	return bool(rv)
}

func (o CIColorCubesMixedWithMaskObject) SetExtrapolate(value bool) {
	objc.Send[struct{}](o.ID, objc.Sel("setExtrapolate:"), value)
}
