// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVMutableCaptionRegion] class.
var (
	_AVMutableCaptionRegionClass     AVMutableCaptionRegionClass
	_AVMutableCaptionRegionClassOnce sync.Once
)

func getAVMutableCaptionRegionClass() AVMutableCaptionRegionClass {
	_AVMutableCaptionRegionClassOnce.Do(func() {
		_AVMutableCaptionRegionClass = AVMutableCaptionRegionClass{class: objc.GetClass("AVMutableCaptionRegion")}
	})
	return _AVMutableCaptionRegionClass
}

// GetAVMutableCaptionRegionClass returns the class object for AVMutableCaptionRegion.
func GetAVMutableCaptionRegionClass() AVMutableCaptionRegionClass {
	return getAVMutableCaptionRegionClass()
}

type AVMutableCaptionRegionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMutableCaptionRegionClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMutableCaptionRegionClass) Alloc() AVMutableCaptionRegion {
	rv := objc.Send[AVMutableCaptionRegion](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A mutable caption region subclass that you use to create new caption
// regions.
//
// # Creating a caption region
//
//   - [AVMutableCaptionRegion.InitWithIdentifier]: Creates a caption region that has an identifier.
//
// # Configuring the region
//
//   - [AVMutableCaptionRegion.SetOrigin]: The region’s top-left position.
//   - [AVMutableCaptionRegion.SetSize]: The height and width of the region.
//   - [AVMutableCaptionRegion.SetDisplayAlignment]: The alignment of lines for the region.
//   - [AVMutableCaptionRegion.SetScroll]: The scroll mode of the region.
//   - [AVMutableCaptionRegion.SetWritingMode]: The block and inline progression direction of the region.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCaptionRegion
type AVMutableCaptionRegion struct {
	AVCaptionRegion
}

// AVMutableCaptionRegionFromID constructs a [AVMutableCaptionRegion] from an objc.ID.
//
// A mutable caption region subclass that you use to create new caption
// regions.
func AVMutableCaptionRegionFromID(id objc.ID) AVMutableCaptionRegion {
	return AVMutableCaptionRegion{AVCaptionRegion: AVCaptionRegionFromID(id)}
}

// NOTE: AVMutableCaptionRegion adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVMutableCaptionRegion] class.
//
// # Creating a caption region
//
//   - [IAVMutableCaptionRegion.InitWithIdentifier]: Creates a caption region that has an identifier.
//
// # Configuring the region
//
//   - [IAVMutableCaptionRegion.SetOrigin]: The region’s top-left position.
//   - [IAVMutableCaptionRegion.SetSize]: The height and width of the region.
//   - [IAVMutableCaptionRegion.SetDisplayAlignment]: The alignment of lines for the region.
//   - [IAVMutableCaptionRegion.SetScroll]: The scroll mode of the region.
//   - [IAVMutableCaptionRegion.SetWritingMode]: The block and inline progression direction of the region.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCaptionRegion
type IAVMutableCaptionRegion interface {
	IAVCaptionRegion

	// Topic: Creating a caption region

	// Creates a caption region that has an identifier.
	InitWithIdentifier(identifier string) AVMutableCaptionRegion

	// Topic: Configuring the region

	// The region’s top-left position.
	SetOrigin(value AVCaptionPoint)
	// The height and width of the region.
	SetSize(value AVCaptionSize)
	// The alignment of lines for the region.
	SetDisplayAlignment(value AVCaptionRegionDisplayAlignment)
	// The scroll mode of the region.
	SetScroll(value AVCaptionRegionScroll)
	// The block and inline progression direction of the region.
	SetWritingMode(value AVCaptionRegionWritingMode)
}

// Init initializes the instance.
func (m AVMutableCaptionRegion) Init() AVMutableCaptionRegion {
	rv := objc.Send[AVMutableCaptionRegion](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m AVMutableCaptionRegion) Autorelease() AVMutableCaptionRegion {
	rv := objc.Send[AVMutableCaptionRegion](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMutableCaptionRegion creates a new AVMutableCaptionRegion instance.
func NewAVMutableCaptionRegion() AVMutableCaptionRegion {
	class := getAVMutableCaptionRegionClass()
	rv := objc.Send[AVMutableCaptionRegion](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVMutableCaptionRegion] instead.
//
//go:fix inline
func NewMutableCaptionRegion() AVMutableCaptionRegion {
	return NewAVMutableCaptionRegion()
}

// See: https://developer.apple.com/documentation/AVFoundation/AVCaptionRegion/init(coder:)
func NewAVMutableCaptionRegionWithCoder(coder foundation.INSCoder) AVMutableCaptionRegion {
	instance := getAVMutableCaptionRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return AVMutableCaptionRegionFromID(rv)
}

// Deprecated: Use [NewAVMutableCaptionRegionWithCoder] instead.
//
//go:fix inline
func NewMutableCaptionRegionWithCoder(coder foundation.INSCoder) AVMutableCaptionRegion {
	return NewAVMutableCaptionRegionWithCoder(coder)
}

// Creates a caption region that has an identifier.
//
// identifier: The identifier of the caption region.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCaptionRegion/init(identifier:)
func NewAVMutableCaptionRegionWithIdentifier(identifier string) AVMutableCaptionRegion {
	instance := getAVMutableCaptionRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithIdentifier:"), objc.String(identifier))
	return AVMutableCaptionRegionFromID(rv)
}

// Deprecated: Use [NewAVMutableCaptionRegionWithIdentifier] instead.
//
//go:fix inline
func NewMutableCaptionRegionWithIdentifier(identifier string) AVMutableCaptionRegion {
	return NewAVMutableCaptionRegionWithIdentifier(identifier)
}

// Creates a caption region that has an identifier.
//
// identifier: The identifier of the caption region.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCaptionRegion/init(identifier:)
func (m AVMutableCaptionRegion) InitWithIdentifier(identifier string) AVMutableCaptionRegion {
	rv := objc.Send[AVMutableCaptionRegion](m.ID, objc.Sel("initWithIdentifier:"), objc.String(identifier))
	return rv
}

// SetOrigin sets the origin property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCaptionRegion/origin
func (m AVMutableCaptionRegion) SetOrigin(value AVCaptionPoint) {
	objc.Send[struct{}](m.ID, objc.Sel("setOrigin:"), value)
}

// SetSize sets the size property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCaptionRegion/size
func (m AVMutableCaptionRegion) SetSize(value AVCaptionSize) {
	objc.Send[struct{}](m.ID, objc.Sel("setSize:"), value)
}

// SetDisplayAlignment sets the displayAlignment property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCaptionRegion/displayAlignment
func (m AVMutableCaptionRegion) SetDisplayAlignment(value AVCaptionRegionDisplayAlignment) {
	objc.Send[struct{}](m.ID, objc.Sel("setDisplayAlignment:"), value)
}

// SetScroll sets the scroll property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCaptionRegion/scroll
func (m AVMutableCaptionRegion) SetScroll(value AVCaptionRegionScroll) {
	objc.Send[struct{}](m.ID, objc.Sel("setScroll:"), value)
}

// SetWritingMode sets the writingMode property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableCaptionRegion/writingMode
func (m AVMutableCaptionRegion) SetWritingMode(value AVCaptionRegionWritingMode) {
	objc.Send[struct{}](m.ID, objc.Sel("setWritingMode:"), value)
}
