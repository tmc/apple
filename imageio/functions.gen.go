// Code generated from Apple documentation for ImageIO. DO NOT EDIT.

package imageio

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/objc"
)

type unavailableSymbolError struct {
	symbol     string
	introduced string
	cause      error
}

func (e *unavailableSymbolError) Error() string {
	if e == nil {
		return ""
	}
	if e.introduced != "" {
		return fmt.Sprintf("ImageIO: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("ImageIO: symbol %s unavailable on this system", e.symbol)
}

func (e *unavailableSymbolError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func missingSymbolError(name, introduced string, cause error) error {
	return &unavailableSymbolError{
		symbol:     name,
		introduced: introduced,
		cause:      cause,
	}
}

func symbolCallError(name, introduced string, err error) error {
	if err != nil {
		return err
	}
	if frameworkHandle == 0 {
		return fmt.Errorf("ImageIO: symbol %s unavailable because the framework could not be loaded", name)
	}
	return missingSymbolError(name, introduced, nil)
}

// registerFunc resolves a framework symbol and registers it as a Go function.
func registerFunc(fptr any, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	defer func() {
		if r := recover(); r != nil {
			*errDst = fmt.Errorf("ImageIO: register symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	*errDst = nil
}

// registerSymbol resolves a framework symbol and stores its raw address.
func registerSymbol(dst *uintptr, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	*dst = sym
	*errDst = nil
}

// SymbolAddress returns the address of name in ImageIO, whether or not
// this package generated a binding for it.
//
// What is generated is bounded by what is documented, and for a private
// framework that is whatever a manifest happened to enumerate. The dylib
// usually exports far more. Without this, a symbol nobody wrote down is
// unreachable from a package that has already loaded the image holding it, and
// the generated surface becomes a ceiling instead of a floor.
//
// The lookup is scoped to this framework's handle, not RTLD_DEFAULT, so a
// symbol some other loaded image exports is not reported as this one's.
func SymbolAddress(name string) (uintptr, error) {
	if frameworkHandle == 0 {
		return 0, fmt.Errorf("ImageIO: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the ImageIO symbol name into fptr, which must be a
// pointer to a func variable.
//
// The caller supplies the signature, and nothing checks it. A dylib records no
// argument count or types for a C symbol, so a wrong signature here is not a
// type error: it is the wrong number of machine words moved on a live stack,
// and the failure surfaces somewhere else entirely. Prefer a generated binding,
// whose signature carries recorded evidence, and reach for this only for a
// symbol that has none.
// purego.RegisterFunc panics on a signature it cannot lower; that is recovered
// and returned, because an escape hatch that takes down the process on a
// mistyped experiment is not one anybody can experiment with.
func BindFunc(fptr any, name string) (err error) {
	sym, err := SymbolAddress(name)
	if err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("ImageIO: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _cGAnimateImageAtURLWithBlock func(url corefoundation.CFURLRef, options corefoundation.CFDictionaryRef, block unsafe.Pointer) int32
var _cGAnimateImageAtURLWithBlockErr error

// TryCGAnimateImageAtURLWithBlock is like [CGAnimateImageAtURLWithBlock] but returns an error
// instead of panicking if CGAnimateImageAtURLWithBlock is unavailable at run time.
func TryCGAnimateImageAtURLWithBlock(url corefoundation.CFURLRef, options corefoundation.CFDictionaryRef, block CGImageSourceAnimationBlock) (int32, error) {
	if _cGAnimateImageAtURLWithBlock == nil {
		return 0, symbolCallError("CGAnimateImageAtURLWithBlock", "10.15", _cGAnimateImageAtURLWithBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 uint64, blockArg1 unsafe.Pointer, blockArg2 *bool) {
		block(blockArg0, (*coregraphics.CGImageRef)(blockArg1), blockArg2)
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cGAnimateImageAtURLWithBlock(url, options, _block0), nil
}

// CGAnimateImageAtURLWithBlock animate the sequence of images in the Graphics Interchange Format (GIF) or Animated Portable Network Graphics (APNG) file at the specified URL.
//
// It panics if CGAnimateImageAtURLWithBlock is unavailable at run time;
// use [TryCGAnimateImageAtURLWithBlock] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGAnimateImageAtURLWithBlock(_:_:_:)
func CGAnimateImageAtURLWithBlock(url corefoundation.CFURLRef, options corefoundation.CFDictionaryRef, block CGImageSourceAnimationBlock) int32 {
	result, callErr := TryCGAnimateImageAtURLWithBlock(url, options, block)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAnimateImageDataWithBlock func(data corefoundation.CFDataRef, options corefoundation.CFDictionaryRef, block unsafe.Pointer) int32
var _cGAnimateImageDataWithBlockErr error

// TryCGAnimateImageDataWithBlock is like [CGAnimateImageDataWithBlock] but returns an error
// instead of panicking if CGAnimateImageDataWithBlock is unavailable at run time.
func TryCGAnimateImageDataWithBlock(data corefoundation.CFDataRef, options corefoundation.CFDictionaryRef, block CGImageSourceAnimationBlock) (int32, error) {
	if _cGAnimateImageDataWithBlock == nil {
		return 0, symbolCallError("CGAnimateImageDataWithBlock", "10.15", _cGAnimateImageDataWithBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 uint64, blockArg1 unsafe.Pointer, blockArg2 *bool) {
		block(blockArg0, (*coregraphics.CGImageRef)(blockArg1), blockArg2)
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cGAnimateImageDataWithBlock(data, options, _block0), nil
}

// CGAnimateImageDataWithBlock animate the sequence of images using data from a Graphics Interchange Format (GIF) or Animated Portable Network Graphics (APNG) file file.
//
// It panics if CGAnimateImageDataWithBlock is unavailable at run time;
// use [TryCGAnimateImageDataWithBlock] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGAnimateImageDataWithBlock(_:_:_:)
func CGAnimateImageDataWithBlock(data corefoundation.CFDataRef, options corefoundation.CFDictionaryRef, block CGImageSourceAnimationBlock) int32 {
	result, callErr := TryCGAnimateImageDataWithBlock(data, options, block)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageDestinationAddAuxiliaryDataInfo func(idst CGImageDestinationRef, auxiliaryImageDataType corefoundation.CFStringRef, auxiliaryDataInfoDictionary corefoundation.CFDictionaryRef)
var _cGImageDestinationAddAuxiliaryDataInfoErr error

// TryCGImageDestinationAddAuxiliaryDataInfo is like [CGImageDestinationAddAuxiliaryDataInfo] but returns an error
// instead of panicking if CGImageDestinationAddAuxiliaryDataInfo is unavailable at run time.
func TryCGImageDestinationAddAuxiliaryDataInfo(idst CGImageDestinationRef, auxiliaryImageDataType corefoundation.CFStringRef, auxiliaryDataInfoDictionary corefoundation.CFDictionaryRef) error {
	if _cGImageDestinationAddAuxiliaryDataInfo == nil {
		return symbolCallError("CGImageDestinationAddAuxiliaryDataInfo", "10.13", _cGImageDestinationAddAuxiliaryDataInfoErr)
	}
	_cGImageDestinationAddAuxiliaryDataInfo(idst, auxiliaryImageDataType, auxiliaryDataInfoDictionary)
	return nil
}

// CGImageDestinationAddAuxiliaryDataInfo sets the auxiliary data, such as mattes and depth information, that accompany the image.
//
// It panics if CGImageDestinationAddAuxiliaryDataInfo is unavailable at run time;
// use [TryCGImageDestinationAddAuxiliaryDataInfo] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationAddAuxiliaryDataInfo(_:_:_:)
func CGImageDestinationAddAuxiliaryDataInfo(idst CGImageDestinationRef, auxiliaryImageDataType corefoundation.CFStringRef, auxiliaryDataInfoDictionary corefoundation.CFDictionaryRef) {
	if callErr := TryCGImageDestinationAddAuxiliaryDataInfo(idst, auxiliaryImageDataType, auxiliaryDataInfoDictionary); callErr != nil {
		panic(callErr)
	}
}

var _cGImageDestinationAddImage func(idst CGImageDestinationRef, image coregraphics.CGImageRef, properties corefoundation.CFDictionaryRef)
var _cGImageDestinationAddImageErr error

// TryCGImageDestinationAddImage is like [CGImageDestinationAddImage] but returns an error
// instead of panicking if CGImageDestinationAddImage is unavailable at run time.
func TryCGImageDestinationAddImage(idst CGImageDestinationRef, image coregraphics.CGImageRef, properties corefoundation.CFDictionaryRef) error {
	if _cGImageDestinationAddImage == nil {
		return symbolCallError("CGImageDestinationAddImage", "10.4", _cGImageDestinationAddImageErr)
	}
	_cGImageDestinationAddImage(idst, image, properties)
	return nil
}

// CGImageDestinationAddImage adds an image to an image destination.
//
// It panics if CGImageDestinationAddImage is unavailable at run time;
// use [TryCGImageDestinationAddImage] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationAddImage(_:_:_:)
func CGImageDestinationAddImage(idst CGImageDestinationRef, image coregraphics.CGImageRef, properties corefoundation.CFDictionaryRef) {
	if callErr := TryCGImageDestinationAddImage(idst, image, properties); callErr != nil {
		panic(callErr)
	}
}

var _cGImageDestinationAddImageAndMetadata func(idst CGImageDestinationRef, image coregraphics.CGImageRef, metadata CGImageMetadataRef, options corefoundation.CFDictionaryRef)
var _cGImageDestinationAddImageAndMetadataErr error

// TryCGImageDestinationAddImageAndMetadata is like [CGImageDestinationAddImageAndMetadata] but returns an error
// instead of panicking if CGImageDestinationAddImageAndMetadata is unavailable at run time.
func TryCGImageDestinationAddImageAndMetadata(idst CGImageDestinationRef, image coregraphics.CGImageRef, metadata CGImageMetadataRef, options corefoundation.CFDictionaryRef) error {
	if _cGImageDestinationAddImageAndMetadata == nil {
		return symbolCallError("CGImageDestinationAddImageAndMetadata", "10.8", _cGImageDestinationAddImageAndMetadataErr)
	}
	_cGImageDestinationAddImageAndMetadata(idst, image, metadata, options)
	return nil
}

// CGImageDestinationAddImageAndMetadata.
//
// It panics if CGImageDestinationAddImageAndMetadata is unavailable at run time;
// use [TryCGImageDestinationAddImageAndMetadata] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationAddImageAndMetadata(_:_:_:_:)
func CGImageDestinationAddImageAndMetadata(idst CGImageDestinationRef, image coregraphics.CGImageRef, metadata CGImageMetadataRef, options corefoundation.CFDictionaryRef) {
	if callErr := TryCGImageDestinationAddImageAndMetadata(idst, image, metadata, options); callErr != nil {
		panic(callErr)
	}
}

var _cGImageDestinationAddImageFromSource func(idst CGImageDestinationRef, isrc CGImageSourceRef, index uintptr, properties corefoundation.CFDictionaryRef)
var _cGImageDestinationAddImageFromSourceErr error

// TryCGImageDestinationAddImageFromSource is like [CGImageDestinationAddImageFromSource] but returns an error
// instead of panicking if CGImageDestinationAddImageFromSource is unavailable at run time.
func TryCGImageDestinationAddImageFromSource(idst CGImageDestinationRef, isrc CGImageSourceRef, index uintptr, properties corefoundation.CFDictionaryRef) error {
	if _cGImageDestinationAddImageFromSource == nil {
		return symbolCallError("CGImageDestinationAddImageFromSource", "10.4", _cGImageDestinationAddImageFromSourceErr)
	}
	_cGImageDestinationAddImageFromSource(idst, isrc, index, properties)
	return nil
}

// CGImageDestinationAddImageFromSource adds an image from an image source to an image destination.
//
// It panics if CGImageDestinationAddImageFromSource is unavailable at run time;
// use [TryCGImageDestinationAddImageFromSource] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationAddImageFromSource(_:_:_:_:)
func CGImageDestinationAddImageFromSource(idst CGImageDestinationRef, isrc CGImageSourceRef, index uintptr, properties corefoundation.CFDictionaryRef) {
	if callErr := TryCGImageDestinationAddImageFromSource(idst, isrc, index, properties); callErr != nil {
		panic(callErr)
	}
}

var _cGImageDestinationCopyImageSource func(idst CGImageDestinationRef, isrc CGImageSourceRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool
var _cGImageDestinationCopyImageSourceErr error

// TryCGImageDestinationCopyImageSource is like [CGImageDestinationCopyImageSource] but returns an error
// instead of panicking if CGImageDestinationCopyImageSource is unavailable at run time.
func TryCGImageDestinationCopyImageSource(idst CGImageDestinationRef, isrc CGImageSourceRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _cGImageDestinationCopyImageSource == nil {
		return false, symbolCallError("CGImageDestinationCopyImageSource", "10.8", _cGImageDestinationCopyImageSourceErr)
	}
	return _cGImageDestinationCopyImageSource(idst, isrc, options, err), nil
}

// CGImageDestinationCopyImageSource.
//
// It panics if CGImageDestinationCopyImageSource is unavailable at run time;
// use [TryCGImageDestinationCopyImageSource] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationCopyImageSource(_:_:_:_:)
func CGImageDestinationCopyImageSource(idst CGImageDestinationRef, isrc CGImageSourceRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryCGImageDestinationCopyImageSource(idst, isrc, options, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageDestinationCopyTypeIdentifiers func() corefoundation.CFArrayRef
var _cGImageDestinationCopyTypeIdentifiersErr error

// TryCGImageDestinationCopyTypeIdentifiers is like [CGImageDestinationCopyTypeIdentifiers] but returns an error
// instead of panicking if CGImageDestinationCopyTypeIdentifiers is unavailable at run time.
func TryCGImageDestinationCopyTypeIdentifiers() (corefoundation.CFArrayRef, error) {
	if _cGImageDestinationCopyTypeIdentifiers == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGImageDestinationCopyTypeIdentifiers", "10.4", _cGImageDestinationCopyTypeIdentifiersErr)
	}
	return _cGImageDestinationCopyTypeIdentifiers(), nil
}

// CGImageDestinationCopyTypeIdentifiers returns an array of the uniform type identifiers that are supported for image destinations.
//
// It panics if CGImageDestinationCopyTypeIdentifiers is unavailable at run time;
// use [TryCGImageDestinationCopyTypeIdentifiers] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationCopyTypeIdentifiers()
func CGImageDestinationCopyTypeIdentifiers() corefoundation.CFArrayRef {
	result, callErr := TryCGImageDestinationCopyTypeIdentifiers()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageDestinationCreateWithData func(data corefoundation.CFMutableDataRef, type_ corefoundation.CFStringRef, count uintptr, options corefoundation.CFDictionaryRef) CGImageDestinationRef
var _cGImageDestinationCreateWithDataErr error

// TryCGImageDestinationCreateWithData is like [CGImageDestinationCreateWithData] but returns an error
// instead of panicking if CGImageDestinationCreateWithData is unavailable at run time.
func TryCGImageDestinationCreateWithData(data corefoundation.CFMutableDataRef, type_ corefoundation.CFStringRef, count uintptr, options corefoundation.CFDictionaryRef) (CGImageDestinationRef, error) {
	if _cGImageDestinationCreateWithData == nil {
		return *new(CGImageDestinationRef), symbolCallError("CGImageDestinationCreateWithData", "10.4", _cGImageDestinationCreateWithDataErr)
	}
	return _cGImageDestinationCreateWithData(data, type_, count, options), nil
}

// CGImageDestinationCreateWithData creates an image destination that writes to a Core Foundation mutable data object.
//
// It panics if CGImageDestinationCreateWithData is unavailable at run time;
// use [TryCGImageDestinationCreateWithData] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationCreateWithData(_:_:_:_:)
func CGImageDestinationCreateWithData(data corefoundation.CFMutableDataRef, type_ corefoundation.CFStringRef, count uintptr, options corefoundation.CFDictionaryRef) CGImageDestinationRef {
	result, callErr := TryCGImageDestinationCreateWithData(data, type_, count, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageDestinationCreateWithDataConsumer func(consumer coregraphics.CGDataConsumerRef, type_ corefoundation.CFStringRef, count uintptr, options corefoundation.CFDictionaryRef) CGImageDestinationRef
var _cGImageDestinationCreateWithDataConsumerErr error

// TryCGImageDestinationCreateWithDataConsumer is like [CGImageDestinationCreateWithDataConsumer] but returns an error
// instead of panicking if CGImageDestinationCreateWithDataConsumer is unavailable at run time.
func TryCGImageDestinationCreateWithDataConsumer(consumer coregraphics.CGDataConsumerRef, type_ corefoundation.CFStringRef, count uintptr, options corefoundation.CFDictionaryRef) (CGImageDestinationRef, error) {
	if _cGImageDestinationCreateWithDataConsumer == nil {
		return *new(CGImageDestinationRef), symbolCallError("CGImageDestinationCreateWithDataConsumer", "10.4", _cGImageDestinationCreateWithDataConsumerErr)
	}
	return _cGImageDestinationCreateWithDataConsumer(consumer, type_, count, options), nil
}

// CGImageDestinationCreateWithDataConsumer creates an image destination that writes to the specified data consumer.
//
// It panics if CGImageDestinationCreateWithDataConsumer is unavailable at run time;
// use [TryCGImageDestinationCreateWithDataConsumer] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationCreateWithDataConsumer(_:_:_:_:)
func CGImageDestinationCreateWithDataConsumer(consumer coregraphics.CGDataConsumerRef, type_ corefoundation.CFStringRef, count uintptr, options corefoundation.CFDictionaryRef) CGImageDestinationRef {
	result, callErr := TryCGImageDestinationCreateWithDataConsumer(consumer, type_, count, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageDestinationCreateWithURL func(url corefoundation.CFURLRef, type_ corefoundation.CFStringRef, count uintptr, options corefoundation.CFDictionaryRef) CGImageDestinationRef
var _cGImageDestinationCreateWithURLErr error

// TryCGImageDestinationCreateWithURL is like [CGImageDestinationCreateWithURL] but returns an error
// instead of panicking if CGImageDestinationCreateWithURL is unavailable at run time.
func TryCGImageDestinationCreateWithURL(url corefoundation.CFURLRef, type_ corefoundation.CFStringRef, count uintptr, options corefoundation.CFDictionaryRef) (CGImageDestinationRef, error) {
	if _cGImageDestinationCreateWithURL == nil {
		return *new(CGImageDestinationRef), symbolCallError("CGImageDestinationCreateWithURL", "10.4", _cGImageDestinationCreateWithURLErr)
	}
	return _cGImageDestinationCreateWithURL(url, type_, count, options), nil
}

// CGImageDestinationCreateWithURL creates an image destination that writes image data to the specified URL.
//
// It panics if CGImageDestinationCreateWithURL is unavailable at run time;
// use [TryCGImageDestinationCreateWithURL] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationCreateWithURL(_:_:_:_:)
func CGImageDestinationCreateWithURL(url corefoundation.CFURLRef, type_ corefoundation.CFStringRef, count uintptr, options corefoundation.CFDictionaryRef) CGImageDestinationRef {
	result, callErr := TryCGImageDestinationCreateWithURL(url, type_, count, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageDestinationFinalize func(idst CGImageDestinationRef) bool
var _cGImageDestinationFinalizeErr error

// TryCGImageDestinationFinalize is like [CGImageDestinationFinalize] but returns an error
// instead of panicking if CGImageDestinationFinalize is unavailable at run time.
func TryCGImageDestinationFinalize(idst CGImageDestinationRef) (bool, error) {
	if _cGImageDestinationFinalize == nil {
		return false, symbolCallError("CGImageDestinationFinalize", "10.4", _cGImageDestinationFinalizeErr)
	}
	return _cGImageDestinationFinalize(idst), nil
}

// CGImageDestinationFinalize writes image data and properties to the data, URL, or data consumer associated with the image destination.
//
// It panics if CGImageDestinationFinalize is unavailable at run time;
// use [TryCGImageDestinationFinalize] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationFinalize(_:)
func CGImageDestinationFinalize(idst CGImageDestinationRef) bool {
	result, callErr := TryCGImageDestinationFinalize(idst)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageDestinationGetTypeID func() uint
var _cGImageDestinationGetTypeIDErr error

// TryCGImageDestinationGetTypeID is like [CGImageDestinationGetTypeID] but returns an error
// instead of panicking if CGImageDestinationGetTypeID is unavailable at run time.
func TryCGImageDestinationGetTypeID() (uint, error) {
	if _cGImageDestinationGetTypeID == nil {
		return 0, symbolCallError("CGImageDestinationGetTypeID", "10.4", _cGImageDestinationGetTypeIDErr)
	}
	return _cGImageDestinationGetTypeID(), nil
}

// CGImageDestinationGetTypeID returns the unique type identifier of an image destination opaque type.
//
// It panics if CGImageDestinationGetTypeID is unavailable at run time;
// use [TryCGImageDestinationGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationGetTypeID()
func CGImageDestinationGetTypeID() uint {
	result, callErr := TryCGImageDestinationGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageDestinationSetProperties func(idst CGImageDestinationRef, properties corefoundation.CFDictionaryRef)
var _cGImageDestinationSetPropertiesErr error

// TryCGImageDestinationSetProperties is like [CGImageDestinationSetProperties] but returns an error
// instead of panicking if CGImageDestinationSetProperties is unavailable at run time.
func TryCGImageDestinationSetProperties(idst CGImageDestinationRef, properties corefoundation.CFDictionaryRef) error {
	if _cGImageDestinationSetProperties == nil {
		return symbolCallError("CGImageDestinationSetProperties", "10.4", _cGImageDestinationSetPropertiesErr)
	}
	_cGImageDestinationSetProperties(idst, properties)
	return nil
}

// CGImageDestinationSetProperties applies one or more properties to all images in an image destination.
//
// It panics if CGImageDestinationSetProperties is unavailable at run time;
// use [TryCGImageDestinationSetProperties] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageDestinationSetProperties(_:_:)
func CGImageDestinationSetProperties(idst CGImageDestinationRef, properties corefoundation.CFDictionaryRef) {
	if callErr := TryCGImageDestinationSetProperties(idst, properties); callErr != nil {
		panic(callErr)
	}
}

var _cGImageMetadataCopyStringValueWithPath func(metadata CGImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef) corefoundation.CFStringRef
var _cGImageMetadataCopyStringValueWithPathErr error

// TryCGImageMetadataCopyStringValueWithPath is like [CGImageMetadataCopyStringValueWithPath] but returns an error
// instead of panicking if CGImageMetadataCopyStringValueWithPath is unavailable at run time.
func TryCGImageMetadataCopyStringValueWithPath(metadata CGImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _cGImageMetadataCopyStringValueWithPath == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGImageMetadataCopyStringValueWithPath", "10.8", _cGImageMetadataCopyStringValueWithPathErr)
	}
	return _cGImageMetadataCopyStringValueWithPath(metadata, parent, path), nil
}

// CGImageMetadataCopyStringValueWithPath searches the metadata for the specified tag, and returns its string value if it exists.
//
// It panics if CGImageMetadataCopyStringValueWithPath is unavailable at run time;
// use [TryCGImageMetadataCopyStringValueWithPath] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataCopyStringValueWithPath(_:_:_:)
func CGImageMetadataCopyStringValueWithPath(metadata CGImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TryCGImageMetadataCopyStringValueWithPath(metadata, parent, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataCopyTagMatchingImageProperty func(metadata CGImageMetadataRef, dictionaryName corefoundation.CFStringRef, propertyName corefoundation.CFStringRef) CGImageMetadataTagRef
var _cGImageMetadataCopyTagMatchingImagePropertyErr error

// TryCGImageMetadataCopyTagMatchingImageProperty is like [CGImageMetadataCopyTagMatchingImageProperty] but returns an error
// instead of panicking if CGImageMetadataCopyTagMatchingImageProperty is unavailable at run time.
func TryCGImageMetadataCopyTagMatchingImageProperty(metadata CGImageMetadataRef, dictionaryName corefoundation.CFStringRef, propertyName corefoundation.CFStringRef) (CGImageMetadataTagRef, error) {
	if _cGImageMetadataCopyTagMatchingImageProperty == nil {
		return *new(CGImageMetadataTagRef), symbolCallError("CGImageMetadataCopyTagMatchingImageProperty", "10.8", _cGImageMetadataCopyTagMatchingImagePropertyErr)
	}
	return _cGImageMetadataCopyTagMatchingImageProperty(metadata, dictionaryName, propertyName), nil
}

// CGImageMetadataCopyTagMatchingImageProperty searches for the specified image property and, if found, returns the corresponding tag object.
//
// It panics if CGImageMetadataCopyTagMatchingImageProperty is unavailable at run time;
// use [TryCGImageMetadataCopyTagMatchingImageProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataCopyTagMatchingImageProperty(_:_:_:)
func CGImageMetadataCopyTagMatchingImageProperty(metadata CGImageMetadataRef, dictionaryName corefoundation.CFStringRef, propertyName corefoundation.CFStringRef) CGImageMetadataTagRef {
	result, callErr := TryCGImageMetadataCopyTagMatchingImageProperty(metadata, dictionaryName, propertyName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataCopyTagWithPath func(metadata CGImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef) CGImageMetadataTagRef
var _cGImageMetadataCopyTagWithPathErr error

// TryCGImageMetadataCopyTagWithPath is like [CGImageMetadataCopyTagWithPath] but returns an error
// instead of panicking if CGImageMetadataCopyTagWithPath is unavailable at run time.
func TryCGImageMetadataCopyTagWithPath(metadata CGImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef) (CGImageMetadataTagRef, error) {
	if _cGImageMetadataCopyTagWithPath == nil {
		return *new(CGImageMetadataTagRef), symbolCallError("CGImageMetadataCopyTagWithPath", "10.8", _cGImageMetadataCopyTagWithPathErr)
	}
	return _cGImageMetadataCopyTagWithPath(metadata, parent, path), nil
}

// CGImageMetadataCopyTagWithPath searches for a specific metadata tag within a metadata collection.
//
// It panics if CGImageMetadataCopyTagWithPath is unavailable at run time;
// use [TryCGImageMetadataCopyTagWithPath] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataCopyTagWithPath(_:_:_:)
func CGImageMetadataCopyTagWithPath(metadata CGImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef) CGImageMetadataTagRef {
	result, callErr := TryCGImageMetadataCopyTagWithPath(metadata, parent, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataCopyTags func(metadata CGImageMetadataRef) corefoundation.CFArrayRef
var _cGImageMetadataCopyTagsErr error

// TryCGImageMetadataCopyTags is like [CGImageMetadataCopyTags] but returns an error
// instead of panicking if CGImageMetadataCopyTags is unavailable at run time.
func TryCGImageMetadataCopyTags(metadata CGImageMetadataRef) (corefoundation.CFArrayRef, error) {
	if _cGImageMetadataCopyTags == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGImageMetadataCopyTags", "10.8", _cGImageMetadataCopyTagsErr)
	}
	return _cGImageMetadataCopyTags(metadata), nil
}

// CGImageMetadataCopyTags returns an array of root-level metadata tags from the specified metadata object.
//
// It panics if CGImageMetadataCopyTags is unavailable at run time;
// use [TryCGImageMetadataCopyTags] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataCopyTags(_:)
func CGImageMetadataCopyTags(metadata CGImageMetadataRef) corefoundation.CFArrayRef {
	result, callErr := TryCGImageMetadataCopyTags(metadata)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataCreateFromXMPData func(data corefoundation.CFDataRef) CGImageMetadataRef
var _cGImageMetadataCreateFromXMPDataErr error

// TryCGImageMetadataCreateFromXMPData is like [CGImageMetadataCreateFromXMPData] but returns an error
// instead of panicking if CGImageMetadataCreateFromXMPData is unavailable at run time.
func TryCGImageMetadataCreateFromXMPData(data corefoundation.CFDataRef) (CGImageMetadataRef, error) {
	if _cGImageMetadataCreateFromXMPData == nil {
		return *new(CGImageMetadataRef), symbolCallError("CGImageMetadataCreateFromXMPData", "10.8", _cGImageMetadataCreateFromXMPDataErr)
	}
	return _cGImageMetadataCreateFromXMPData(data), nil
}

// CGImageMetadataCreateFromXMPData creates a collection of metadata tags from the specified XMP data.
//
// It panics if CGImageMetadataCreateFromXMPData is unavailable at run time;
// use [TryCGImageMetadataCreateFromXMPData] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataCreateFromXMPData(_:)
func CGImageMetadataCreateFromXMPData(data corefoundation.CFDataRef) CGImageMetadataRef {
	result, callErr := TryCGImageMetadataCreateFromXMPData(data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataCreateMutable func() CGMutableImageMetadataRef
var _cGImageMetadataCreateMutableErr error

// TryCGImageMetadataCreateMutable is like [CGImageMetadataCreateMutable] but returns an error
// instead of panicking if CGImageMetadataCreateMutable is unavailable at run time.
func TryCGImageMetadataCreateMutable() (CGMutableImageMetadataRef, error) {
	if _cGImageMetadataCreateMutable == nil {
		return *new(CGMutableImageMetadataRef), symbolCallError("CGImageMetadataCreateMutable", "10.8", _cGImageMetadataCreateMutableErr)
	}
	return _cGImageMetadataCreateMutable(), nil
}

// CGImageMetadataCreateMutable creates an empty, mutable image metdata opaque type.
//
// It panics if CGImageMetadataCreateMutable is unavailable at run time;
// use [TryCGImageMetadataCreateMutable] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataCreateMutable()
func CGImageMetadataCreateMutable() CGMutableImageMetadataRef {
	result, callErr := TryCGImageMetadataCreateMutable()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataCreateMutableCopy func(metadata CGImageMetadataRef) CGMutableImageMetadataRef
var _cGImageMetadataCreateMutableCopyErr error

// TryCGImageMetadataCreateMutableCopy is like [CGImageMetadataCreateMutableCopy] but returns an error
// instead of panicking if CGImageMetadataCreateMutableCopy is unavailable at run time.
func TryCGImageMetadataCreateMutableCopy(metadata CGImageMetadataRef) (CGMutableImageMetadataRef, error) {
	if _cGImageMetadataCreateMutableCopy == nil {
		return *new(CGMutableImageMetadataRef), symbolCallError("CGImageMetadataCreateMutableCopy", "10.8", _cGImageMetadataCreateMutableCopyErr)
	}
	return _cGImageMetadataCreateMutableCopy(metadata), nil
}

// CGImageMetadataCreateMutableCopy creates a deep, mutable copy of the specified metadata information.
//
// It panics if CGImageMetadataCreateMutableCopy is unavailable at run time;
// use [TryCGImageMetadataCreateMutableCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataCreateMutableCopy(_:)
func CGImageMetadataCreateMutableCopy(metadata CGImageMetadataRef) CGMutableImageMetadataRef {
	result, callErr := TryCGImageMetadataCreateMutableCopy(metadata)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataCreateXMPData func(metadata CGImageMetadataRef, options corefoundation.CFDictionaryRef) corefoundation.CFDataRef
var _cGImageMetadataCreateXMPDataErr error

// TryCGImageMetadataCreateXMPData is like [CGImageMetadataCreateXMPData] but returns an error
// instead of panicking if CGImageMetadataCreateXMPData is unavailable at run time.
func TryCGImageMetadataCreateXMPData(metadata CGImageMetadataRef, options corefoundation.CFDictionaryRef) (corefoundation.CFDataRef, error) {
	if _cGImageMetadataCreateXMPData == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CGImageMetadataCreateXMPData", "10.8", _cGImageMetadataCreateXMPDataErr)
	}
	return _cGImageMetadataCreateXMPData(metadata, options), nil
}

// CGImageMetadataCreateXMPData returns a data object that contains the metadata object’s contents serialized into the XMP format.
//
// It panics if CGImageMetadataCreateXMPData is unavailable at run time;
// use [TryCGImageMetadataCreateXMPData] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataCreateXMPData(_:_:)
func CGImageMetadataCreateXMPData(metadata CGImageMetadataRef, options corefoundation.CFDictionaryRef) corefoundation.CFDataRef {
	result, callErr := TryCGImageMetadataCreateXMPData(metadata, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataEnumerateTagsUsingBlock func(metadata CGImageMetadataRef, rootPath corefoundation.CFStringRef, options corefoundation.CFDictionaryRef, block unsafe.Pointer)
var _cGImageMetadataEnumerateTagsUsingBlockErr error

// TryCGImageMetadataEnumerateTagsUsingBlock is like [CGImageMetadataEnumerateTagsUsingBlock] but returns an error
// instead of panicking if CGImageMetadataEnumerateTagsUsingBlock is unavailable at run time.
func TryCGImageMetadataEnumerateTagsUsingBlock(metadata CGImageMetadataRef, rootPath corefoundation.CFStringRef, options corefoundation.CFDictionaryRef, block CGImageMetadataTagBlock) error {
	if _cGImageMetadataEnumerateTagsUsingBlock == nil {
		return symbolCallError("CGImageMetadataEnumerateTagsUsingBlock", "10.8", _cGImageMetadataEnumerateTagsUsingBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 corefoundation.CFStringRef, blockArg1 *CGImageMetadataTagRef) bool {
		return block(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	_cGImageMetadataEnumerateTagsUsingBlock(metadata, rootPath, options, _block0)
	return nil
}

// CGImageMetadataEnumerateTagsUsingBlock enumerates the tags of a metadata object and executes the specified block on each tag.
//
// It panics if CGImageMetadataEnumerateTagsUsingBlock is unavailable at run time;
// use [TryCGImageMetadataEnumerateTagsUsingBlock] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataEnumerateTagsUsingBlock(_:_:_:_:)
func CGImageMetadataEnumerateTagsUsingBlock(metadata CGImageMetadataRef, rootPath corefoundation.CFStringRef, options corefoundation.CFDictionaryRef, block CGImageMetadataTagBlock) {
	if callErr := TryCGImageMetadataEnumerateTagsUsingBlock(metadata, rootPath, options, block); callErr != nil {
		panic(callErr)
	}
}

var _cGImageMetadataGetTypeID func() uint
var _cGImageMetadataGetTypeIDErr error

// TryCGImageMetadataGetTypeID is like [CGImageMetadataGetTypeID] but returns an error
// instead of panicking if CGImageMetadataGetTypeID is unavailable at run time.
func TryCGImageMetadataGetTypeID() (uint, error) {
	if _cGImageMetadataGetTypeID == nil {
		return 0, symbolCallError("CGImageMetadataGetTypeID", "10.8", _cGImageMetadataGetTypeIDErr)
	}
	return _cGImageMetadataGetTypeID(), nil
}

// CGImageMetadataGetTypeID returns the type identifier for metadata objects.
//
// It panics if CGImageMetadataGetTypeID is unavailable at run time;
// use [TryCGImageMetadataGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataGetTypeID()
func CGImageMetadataGetTypeID() uint {
	result, callErr := TryCGImageMetadataGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataRegisterNamespaceForPrefix func(metadata CGMutableImageMetadataRef, xmlns corefoundation.CFStringRef, prefix corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool
var _cGImageMetadataRegisterNamespaceForPrefixErr error

// TryCGImageMetadataRegisterNamespaceForPrefix is like [CGImageMetadataRegisterNamespaceForPrefix] but returns an error
// instead of panicking if CGImageMetadataRegisterNamespaceForPrefix is unavailable at run time.
func TryCGImageMetadataRegisterNamespaceForPrefix(metadata CGMutableImageMetadataRef, xmlns corefoundation.CFStringRef, prefix corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _cGImageMetadataRegisterNamespaceForPrefix == nil {
		return false, symbolCallError("CGImageMetadataRegisterNamespaceForPrefix", "10.8", _cGImageMetadataRegisterNamespaceForPrefixErr)
	}
	return _cGImageMetadataRegisterNamespaceForPrefix(metadata, xmlns, prefix, err), nil
}

// CGImageMetadataRegisterNamespaceForPrefix registers the specified namespace and prefix with the metadata object.
//
// It panics if CGImageMetadataRegisterNamespaceForPrefix is unavailable at run time;
// use [TryCGImageMetadataRegisterNamespaceForPrefix] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataRegisterNamespaceForPrefix(_:_:_:_:)
func CGImageMetadataRegisterNamespaceForPrefix(metadata CGMutableImageMetadataRef, xmlns corefoundation.CFStringRef, prefix corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryCGImageMetadataRegisterNamespaceForPrefix(metadata, xmlns, prefix, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataRemoveTagWithPath func(metadata CGMutableImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef) bool
var _cGImageMetadataRemoveTagWithPathErr error

// TryCGImageMetadataRemoveTagWithPath is like [CGImageMetadataRemoveTagWithPath] but returns an error
// instead of panicking if CGImageMetadataRemoveTagWithPath is unavailable at run time.
func TryCGImageMetadataRemoveTagWithPath(metadata CGMutableImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef) (bool, error) {
	if _cGImageMetadataRemoveTagWithPath == nil {
		return false, symbolCallError("CGImageMetadataRemoveTagWithPath", "10.8", _cGImageMetadataRemoveTagWithPathErr)
	}
	return _cGImageMetadataRemoveTagWithPath(metadata, parent, path), nil
}

// CGImageMetadataRemoveTagWithPath removes the tag at the specified path from the metadata object.
//
// It panics if CGImageMetadataRemoveTagWithPath is unavailable at run time;
// use [TryCGImageMetadataRemoveTagWithPath] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataRemoveTagWithPath(_:_:_:)
func CGImageMetadataRemoveTagWithPath(metadata CGMutableImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef) bool {
	result, callErr := TryCGImageMetadataRemoveTagWithPath(metadata, parent, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataSetTagWithPath func(metadata CGMutableImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef, tag CGImageMetadataTagRef) bool
var _cGImageMetadataSetTagWithPathErr error

// TryCGImageMetadataSetTagWithPath is like [CGImageMetadataSetTagWithPath] but returns an error
// instead of panicking if CGImageMetadataSetTagWithPath is unavailable at run time.
func TryCGImageMetadataSetTagWithPath(metadata CGMutableImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef, tag CGImageMetadataTagRef) (bool, error) {
	if _cGImageMetadataSetTagWithPath == nil {
		return false, symbolCallError("CGImageMetadataSetTagWithPath", "10.8", _cGImageMetadataSetTagWithPathErr)
	}
	return _cGImageMetadataSetTagWithPath(metadata, parent, path, tag), nil
}

// CGImageMetadataSetTagWithPath sets the tag at the specified path in the metadata object.
//
// It panics if CGImageMetadataSetTagWithPath is unavailable at run time;
// use [TryCGImageMetadataSetTagWithPath] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataSetTagWithPath(_:_:_:_:)
func CGImageMetadataSetTagWithPath(metadata CGMutableImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef, tag CGImageMetadataTagRef) bool {
	result, callErr := TryCGImageMetadataSetTagWithPath(metadata, parent, path, tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataSetValueMatchingImageProperty func(metadata CGMutableImageMetadataRef, dictionaryName corefoundation.CFStringRef, propertyName corefoundation.CFStringRef, value corefoundation.CFTypeRef) bool
var _cGImageMetadataSetValueMatchingImagePropertyErr error

// TryCGImageMetadataSetValueMatchingImageProperty is like [CGImageMetadataSetValueMatchingImageProperty] but returns an error
// instead of panicking if CGImageMetadataSetValueMatchingImageProperty is unavailable at run time.
func TryCGImageMetadataSetValueMatchingImageProperty(metadata CGMutableImageMetadataRef, dictionaryName corefoundation.CFStringRef, propertyName corefoundation.CFStringRef, value corefoundation.CFTypeRef) (bool, error) {
	if _cGImageMetadataSetValueMatchingImageProperty == nil {
		return false, symbolCallError("CGImageMetadataSetValueMatchingImageProperty", "10.8", _cGImageMetadataSetValueMatchingImagePropertyErr)
	}
	return _cGImageMetadataSetValueMatchingImageProperty(metadata, dictionaryName, propertyName, value), nil
}

// CGImageMetadataSetValueMatchingImageProperty updates the value of the metadata tag assigned to the specified image property.
//
// It panics if CGImageMetadataSetValueMatchingImageProperty is unavailable at run time;
// use [TryCGImageMetadataSetValueMatchingImageProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataSetValueMatchingImageProperty(_:_:_:_:)
func CGImageMetadataSetValueMatchingImageProperty(metadata CGMutableImageMetadataRef, dictionaryName corefoundation.CFStringRef, propertyName corefoundation.CFStringRef, value corefoundation.CFTypeRef) bool {
	result, callErr := TryCGImageMetadataSetValueMatchingImageProperty(metadata, dictionaryName, propertyName, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataSetValueWithPath func(metadata CGMutableImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef, value corefoundation.CFTypeRef) bool
var _cGImageMetadataSetValueWithPathErr error

// TryCGImageMetadataSetValueWithPath is like [CGImageMetadataSetValueWithPath] but returns an error
// instead of panicking if CGImageMetadataSetValueWithPath is unavailable at run time.
func TryCGImageMetadataSetValueWithPath(metadata CGMutableImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef, value corefoundation.CFTypeRef) (bool, error) {
	if _cGImageMetadataSetValueWithPath == nil {
		return false, symbolCallError("CGImageMetadataSetValueWithPath", "10.8", _cGImageMetadataSetValueWithPathErr)
	}
	return _cGImageMetadataSetValueWithPath(metadata, parent, path, value), nil
}

// CGImageMetadataSetValueWithPath update the value of an existing metadata tag, or create a new tag using the specified information.
//
// It panics if CGImageMetadataSetValueWithPath is unavailable at run time;
// use [TryCGImageMetadataSetValueWithPath] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataSetValueWithPath(_:_:_:_:)
func CGImageMetadataSetValueWithPath(metadata CGMutableImageMetadataRef, parent CGImageMetadataTagRef, path corefoundation.CFStringRef, value corefoundation.CFTypeRef) bool {
	result, callErr := TryCGImageMetadataSetValueWithPath(metadata, parent, path, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataTagCopyName func(tag CGImageMetadataTagRef) corefoundation.CFStringRef
var _cGImageMetadataTagCopyNameErr error

// TryCGImageMetadataTagCopyName is like [CGImageMetadataTagCopyName] but returns an error
// instead of panicking if CGImageMetadataTagCopyName is unavailable at run time.
func TryCGImageMetadataTagCopyName(tag CGImageMetadataTagRef) (corefoundation.CFStringRef, error) {
	if _cGImageMetadataTagCopyName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGImageMetadataTagCopyName", "10.8", _cGImageMetadataTagCopyNameErr)
	}
	return _cGImageMetadataTagCopyName(tag), nil
}

// CGImageMetadataTagCopyName returns an immutable copy of the tag’s name.
//
// It panics if CGImageMetadataTagCopyName is unavailable at run time;
// use [TryCGImageMetadataTagCopyName] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataTagCopyName(_:)
func CGImageMetadataTagCopyName(tag CGImageMetadataTagRef) corefoundation.CFStringRef {
	result, callErr := TryCGImageMetadataTagCopyName(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataTagCopyNamespace func(tag CGImageMetadataTagRef) corefoundation.CFStringRef
var _cGImageMetadataTagCopyNamespaceErr error

// TryCGImageMetadataTagCopyNamespace is like [CGImageMetadataTagCopyNamespace] but returns an error
// instead of panicking if CGImageMetadataTagCopyNamespace is unavailable at run time.
func TryCGImageMetadataTagCopyNamespace(tag CGImageMetadataTagRef) (corefoundation.CFStringRef, error) {
	if _cGImageMetadataTagCopyNamespace == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGImageMetadataTagCopyNamespace", "10.8", _cGImageMetadataTagCopyNamespaceErr)
	}
	return _cGImageMetadataTagCopyNamespace(tag), nil
}

// CGImageMetadataTagCopyNamespace returns an immutable copy of the tag’s XMP namespace.
//
// It panics if CGImageMetadataTagCopyNamespace is unavailable at run time;
// use [TryCGImageMetadataTagCopyNamespace] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataTagCopyNamespace(_:)
func CGImageMetadataTagCopyNamespace(tag CGImageMetadataTagRef) corefoundation.CFStringRef {
	result, callErr := TryCGImageMetadataTagCopyNamespace(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataTagCopyPrefix func(tag CGImageMetadataTagRef) corefoundation.CFStringRef
var _cGImageMetadataTagCopyPrefixErr error

// TryCGImageMetadataTagCopyPrefix is like [CGImageMetadataTagCopyPrefix] but returns an error
// instead of panicking if CGImageMetadataTagCopyPrefix is unavailable at run time.
func TryCGImageMetadataTagCopyPrefix(tag CGImageMetadataTagRef) (corefoundation.CFStringRef, error) {
	if _cGImageMetadataTagCopyPrefix == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGImageMetadataTagCopyPrefix", "10.8", _cGImageMetadataTagCopyPrefixErr)
	}
	return _cGImageMetadataTagCopyPrefix(tag), nil
}

// CGImageMetadataTagCopyPrefix returns an immutable copy of the tag’s prefix.
//
// It panics if CGImageMetadataTagCopyPrefix is unavailable at run time;
// use [TryCGImageMetadataTagCopyPrefix] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataTagCopyPrefix(_:)
func CGImageMetadataTagCopyPrefix(tag CGImageMetadataTagRef) corefoundation.CFStringRef {
	result, callErr := TryCGImageMetadataTagCopyPrefix(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataTagCopyQualifiers func(tag CGImageMetadataTagRef) corefoundation.CFArrayRef
var _cGImageMetadataTagCopyQualifiersErr error

// TryCGImageMetadataTagCopyQualifiers is like [CGImageMetadataTagCopyQualifiers] but returns an error
// instead of panicking if CGImageMetadataTagCopyQualifiers is unavailable at run time.
func TryCGImageMetadataTagCopyQualifiers(tag CGImageMetadataTagRef) (corefoundation.CFArrayRef, error) {
	if _cGImageMetadataTagCopyQualifiers == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGImageMetadataTagCopyQualifiers", "10.8", _cGImageMetadataTagCopyQualifiersErr)
	}
	return _cGImageMetadataTagCopyQualifiers(tag), nil
}

// CGImageMetadataTagCopyQualifiers returns a shallow copy of the metadata tags that act as qualifiers for the current tag.
//
// It panics if CGImageMetadataTagCopyQualifiers is unavailable at run time;
// use [TryCGImageMetadataTagCopyQualifiers] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataTagCopyQualifiers(_:)
func CGImageMetadataTagCopyQualifiers(tag CGImageMetadataTagRef) corefoundation.CFArrayRef {
	result, callErr := TryCGImageMetadataTagCopyQualifiers(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataTagCopyValue func(tag CGImageMetadataTagRef) corefoundation.CFTypeRef
var _cGImageMetadataTagCopyValueErr error

// TryCGImageMetadataTagCopyValue is like [CGImageMetadataTagCopyValue] but returns an error
// instead of panicking if CGImageMetadataTagCopyValue is unavailable at run time.
func TryCGImageMetadataTagCopyValue(tag CGImageMetadataTagRef) (corefoundation.CFTypeRef, error) {
	if _cGImageMetadataTagCopyValue == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("CGImageMetadataTagCopyValue", "10.8", _cGImageMetadataTagCopyValueErr)
	}
	return _cGImageMetadataTagCopyValue(tag), nil
}

// CGImageMetadataTagCopyValue returns a shallow copy of the tag’s value, which is suitable only for reading.
//
// It panics if CGImageMetadataTagCopyValue is unavailable at run time;
// use [TryCGImageMetadataTagCopyValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataTagCopyValue(_:)
func CGImageMetadataTagCopyValue(tag CGImageMetadataTagRef) corefoundation.CFTypeRef {
	result, callErr := TryCGImageMetadataTagCopyValue(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataTagCreate func(xmlns corefoundation.CFStringRef, prefix corefoundation.CFStringRef, name corefoundation.CFStringRef, type_ CGImageMetadataType, value corefoundation.CFTypeRef) CGImageMetadataTagRef
var _cGImageMetadataTagCreateErr error

// TryCGImageMetadataTagCreate is like [CGImageMetadataTagCreate] but returns an error
// instead of panicking if CGImageMetadataTagCreate is unavailable at run time.
func TryCGImageMetadataTagCreate(xmlns corefoundation.CFStringRef, prefix corefoundation.CFStringRef, name corefoundation.CFStringRef, type_ CGImageMetadataType, value corefoundation.CFTypeRef) (CGImageMetadataTagRef, error) {
	if _cGImageMetadataTagCreate == nil {
		return *new(CGImageMetadataTagRef), symbolCallError("CGImageMetadataTagCreate", "10.8", _cGImageMetadataTagCreateErr)
	}
	return _cGImageMetadataTagCreate(xmlns, prefix, name, type_, value), nil
}

// CGImageMetadataTagCreate creates a new image metadata tag, and fills it with the specified information.
//
// It panics if CGImageMetadataTagCreate is unavailable at run time;
// use [TryCGImageMetadataTagCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataTagCreate(_:_:_:_:_:)
func CGImageMetadataTagCreate(xmlns corefoundation.CFStringRef, prefix corefoundation.CFStringRef, name corefoundation.CFStringRef, type_ CGImageMetadataType, value corefoundation.CFTypeRef) CGImageMetadataTagRef {
	result, callErr := TryCGImageMetadataTagCreate(xmlns, prefix, name, type_, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataTagGetType func(tag CGImageMetadataTagRef) CGImageMetadataType
var _cGImageMetadataTagGetTypeErr error

// TryCGImageMetadataTagGetType is like [CGImageMetadataTagGetType] but returns an error
// instead of panicking if CGImageMetadataTagGetType is unavailable at run time.
func TryCGImageMetadataTagGetType(tag CGImageMetadataTagRef) (CGImageMetadataType, error) {
	if _cGImageMetadataTagGetType == nil {
		return *new(CGImageMetadataType), symbolCallError("CGImageMetadataTagGetType", "10.8", _cGImageMetadataTagGetTypeErr)
	}
	return _cGImageMetadataTagGetType(tag), nil
}

// CGImageMetadataTagGetType returns the type of the metadata tag’s value.
//
// It panics if CGImageMetadataTagGetType is unavailable at run time;
// use [TryCGImageMetadataTagGetType] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataTagGetType(_:)
func CGImageMetadataTagGetType(tag CGImageMetadataTagRef) CGImageMetadataType {
	result, callErr := TryCGImageMetadataTagGetType(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMetadataTagGetTypeID func() uint
var _cGImageMetadataTagGetTypeIDErr error

// TryCGImageMetadataTagGetTypeID is like [CGImageMetadataTagGetTypeID] but returns an error
// instead of panicking if CGImageMetadataTagGetTypeID is unavailable at run time.
func TryCGImageMetadataTagGetTypeID() (uint, error) {
	if _cGImageMetadataTagGetTypeID == nil {
		return 0, symbolCallError("CGImageMetadataTagGetTypeID", "10.8", _cGImageMetadataTagGetTypeIDErr)
	}
	return _cGImageMetadataTagGetTypeID(), nil
}

// CGImageMetadataTagGetTypeID returns the type identifier for the image metadata tag opaque type
//
// It panics if CGImageMetadataTagGetTypeID is unavailable at run time;
// use [TryCGImageMetadataTagGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageMetadataTagGetTypeID()
func CGImageMetadataTagGetTypeID() uint {
	result, callErr := TryCGImageMetadataTagGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCopyAuxiliaryDataInfoAtIndex func(isrc CGImageSourceRef, index uintptr, auxiliaryImageDataType corefoundation.CFStringRef) corefoundation.CFDictionaryRef
var _cGImageSourceCopyAuxiliaryDataInfoAtIndexErr error

// TryCGImageSourceCopyAuxiliaryDataInfoAtIndex is like [CGImageSourceCopyAuxiliaryDataInfoAtIndex] but returns an error
// instead of panicking if CGImageSourceCopyAuxiliaryDataInfoAtIndex is unavailable at run time.
func TryCGImageSourceCopyAuxiliaryDataInfoAtIndex(isrc CGImageSourceRef, index uintptr, auxiliaryImageDataType corefoundation.CFStringRef) (corefoundation.CFDictionaryRef, error) {
	if _cGImageSourceCopyAuxiliaryDataInfoAtIndex == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGImageSourceCopyAuxiliaryDataInfoAtIndex", "10.13", _cGImageSourceCopyAuxiliaryDataInfoAtIndexErr)
	}
	return _cGImageSourceCopyAuxiliaryDataInfoAtIndex(isrc, index, auxiliaryImageDataType), nil
}

// CGImageSourceCopyAuxiliaryDataInfoAtIndex returns auxiliary data, such as mattes and depth information, that accompany the image.
//
// It panics if CGImageSourceCopyAuxiliaryDataInfoAtIndex is unavailable at run time;
// use [TryCGImageSourceCopyAuxiliaryDataInfoAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCopyAuxiliaryDataInfoAtIndex(_:_:_:)
func CGImageSourceCopyAuxiliaryDataInfoAtIndex(isrc CGImageSourceRef, index uintptr, auxiliaryImageDataType corefoundation.CFStringRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCGImageSourceCopyAuxiliaryDataInfoAtIndex(isrc, index, auxiliaryImageDataType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCopyMetadataAtIndex func(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) CGImageMetadataRef
var _cGImageSourceCopyMetadataAtIndexErr error

// TryCGImageSourceCopyMetadataAtIndex is like [CGImageSourceCopyMetadataAtIndex] but returns an error
// instead of panicking if CGImageSourceCopyMetadataAtIndex is unavailable at run time.
func TryCGImageSourceCopyMetadataAtIndex(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) (CGImageMetadataRef, error) {
	if _cGImageSourceCopyMetadataAtIndex == nil {
		return *new(CGImageMetadataRef), symbolCallError("CGImageSourceCopyMetadataAtIndex", "10.8", _cGImageSourceCopyMetadataAtIndexErr)
	}
	return _cGImageSourceCopyMetadataAtIndex(isrc, index, options), nil
}

// CGImageSourceCopyMetadataAtIndex.
//
// It panics if CGImageSourceCopyMetadataAtIndex is unavailable at run time;
// use [TryCGImageSourceCopyMetadataAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCopyMetadataAtIndex(_:_:_:)
func CGImageSourceCopyMetadataAtIndex(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) CGImageMetadataRef {
	result, callErr := TryCGImageSourceCopyMetadataAtIndex(isrc, index, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCopyProperties func(isrc CGImageSourceRef, options corefoundation.CFDictionaryRef) corefoundation.CFDictionaryRef
var _cGImageSourceCopyPropertiesErr error

// TryCGImageSourceCopyProperties is like [CGImageSourceCopyProperties] but returns an error
// instead of panicking if CGImageSourceCopyProperties is unavailable at run time.
func TryCGImageSourceCopyProperties(isrc CGImageSourceRef, options corefoundation.CFDictionaryRef) (corefoundation.CFDictionaryRef, error) {
	if _cGImageSourceCopyProperties == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGImageSourceCopyProperties", "10.4", _cGImageSourceCopyPropertiesErr)
	}
	return _cGImageSourceCopyProperties(isrc, options), nil
}

// CGImageSourceCopyProperties returns the properties of the image source.
//
// It panics if CGImageSourceCopyProperties is unavailable at run time;
// use [TryCGImageSourceCopyProperties] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCopyProperties(_:_:)
func CGImageSourceCopyProperties(isrc CGImageSourceRef, options corefoundation.CFDictionaryRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCGImageSourceCopyProperties(isrc, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCopyPropertiesAtIndex func(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) corefoundation.CFDictionaryRef
var _cGImageSourceCopyPropertiesAtIndexErr error

// TryCGImageSourceCopyPropertiesAtIndex is like [CGImageSourceCopyPropertiesAtIndex] but returns an error
// instead of panicking if CGImageSourceCopyPropertiesAtIndex is unavailable at run time.
func TryCGImageSourceCopyPropertiesAtIndex(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) (corefoundation.CFDictionaryRef, error) {
	if _cGImageSourceCopyPropertiesAtIndex == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGImageSourceCopyPropertiesAtIndex", "10.4", _cGImageSourceCopyPropertiesAtIndexErr)
	}
	return _cGImageSourceCopyPropertiesAtIndex(isrc, index, options), nil
}

// CGImageSourceCopyPropertiesAtIndex returns the properties of the image at a specified location in an image source.
//
// It panics if CGImageSourceCopyPropertiesAtIndex is unavailable at run time;
// use [TryCGImageSourceCopyPropertiesAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCopyPropertiesAtIndex(_:_:_:)
func CGImageSourceCopyPropertiesAtIndex(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCGImageSourceCopyPropertiesAtIndex(isrc, index, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCopyTypeIdentifiers func() corefoundation.CFArrayRef
var _cGImageSourceCopyTypeIdentifiersErr error

// TryCGImageSourceCopyTypeIdentifiers is like [CGImageSourceCopyTypeIdentifiers] but returns an error
// instead of panicking if CGImageSourceCopyTypeIdentifiers is unavailable at run time.
func TryCGImageSourceCopyTypeIdentifiers() (corefoundation.CFArrayRef, error) {
	if _cGImageSourceCopyTypeIdentifiers == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGImageSourceCopyTypeIdentifiers", "10.4", _cGImageSourceCopyTypeIdentifiersErr)
	}
	return _cGImageSourceCopyTypeIdentifiers(), nil
}

// CGImageSourceCopyTypeIdentifiers returns an array of uniform type identifiers that are supported for image sources.
//
// It panics if CGImageSourceCopyTypeIdentifiers is unavailable at run time;
// use [TryCGImageSourceCopyTypeIdentifiers] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCopyTypeIdentifiers()
func CGImageSourceCopyTypeIdentifiers() corefoundation.CFArrayRef {
	result, callErr := TryCGImageSourceCopyTypeIdentifiers()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCreateImageAtIndex func(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) coregraphics.CGImageRef
var _cGImageSourceCreateImageAtIndexErr error

// TryCGImageSourceCreateImageAtIndex is like [CGImageSourceCreateImageAtIndex] but returns an error
// instead of panicking if CGImageSourceCreateImageAtIndex is unavailable at run time.
func TryCGImageSourceCreateImageAtIndex(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) (coregraphics.CGImageRef, error) {
	if _cGImageSourceCreateImageAtIndex == nil {
		return *new(coregraphics.CGImageRef), symbolCallError("CGImageSourceCreateImageAtIndex", "10.4", _cGImageSourceCreateImageAtIndexErr)
	}
	return _cGImageSourceCreateImageAtIndex(isrc, index, options), nil
}

// CGImageSourceCreateImageAtIndex creates an image object from the data at the specified index in an image source.
//
// It panics if CGImageSourceCreateImageAtIndex is unavailable at run time;
// use [TryCGImageSourceCreateImageAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCreateImageAtIndex(_:_:_:)
func CGImageSourceCreateImageAtIndex(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) coregraphics.CGImageRef {
	result, callErr := TryCGImageSourceCreateImageAtIndex(isrc, index, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCreateIncremental func(options corefoundation.CFDictionaryRef) CGImageSourceRef
var _cGImageSourceCreateIncrementalErr error

// TryCGImageSourceCreateIncremental is like [CGImageSourceCreateIncremental] but returns an error
// instead of panicking if CGImageSourceCreateIncremental is unavailable at run time.
func TryCGImageSourceCreateIncremental(options corefoundation.CFDictionaryRef) (CGImageSourceRef, error) {
	if _cGImageSourceCreateIncremental == nil {
		return *new(CGImageSourceRef), symbolCallError("CGImageSourceCreateIncremental", "10.4", _cGImageSourceCreateIncrementalErr)
	}
	return _cGImageSourceCreateIncremental(options), nil
}

// CGImageSourceCreateIncremental creates an empty image source that you can use to accumulate incremental image data.
//
// It panics if CGImageSourceCreateIncremental is unavailable at run time;
// use [TryCGImageSourceCreateIncremental] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCreateIncremental(_:)
func CGImageSourceCreateIncremental(options corefoundation.CFDictionaryRef) CGImageSourceRef {
	result, callErr := TryCGImageSourceCreateIncremental(options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCreateThumbnailAtIndex func(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) coregraphics.CGImageRef
var _cGImageSourceCreateThumbnailAtIndexErr error

// TryCGImageSourceCreateThumbnailAtIndex is like [CGImageSourceCreateThumbnailAtIndex] but returns an error
// instead of panicking if CGImageSourceCreateThumbnailAtIndex is unavailable at run time.
func TryCGImageSourceCreateThumbnailAtIndex(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) (coregraphics.CGImageRef, error) {
	if _cGImageSourceCreateThumbnailAtIndex == nil {
		return *new(coregraphics.CGImageRef), symbolCallError("CGImageSourceCreateThumbnailAtIndex", "10.4", _cGImageSourceCreateThumbnailAtIndexErr)
	}
	return _cGImageSourceCreateThumbnailAtIndex(isrc, index, options), nil
}

// CGImageSourceCreateThumbnailAtIndex creates a thumbnail version of the image at the specified index in an image source.
//
// It panics if CGImageSourceCreateThumbnailAtIndex is unavailable at run time;
// use [TryCGImageSourceCreateThumbnailAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCreateThumbnailAtIndex(_:_:_:)
func CGImageSourceCreateThumbnailAtIndex(isrc CGImageSourceRef, index uintptr, options corefoundation.CFDictionaryRef) coregraphics.CGImageRef {
	result, callErr := TryCGImageSourceCreateThumbnailAtIndex(isrc, index, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCreateWithData func(data corefoundation.CFDataRef, options corefoundation.CFDictionaryRef) CGImageSourceRef
var _cGImageSourceCreateWithDataErr error

// TryCGImageSourceCreateWithData is like [CGImageSourceCreateWithData] but returns an error
// instead of panicking if CGImageSourceCreateWithData is unavailable at run time.
func TryCGImageSourceCreateWithData(data corefoundation.CFDataRef, options corefoundation.CFDictionaryRef) (CGImageSourceRef, error) {
	if _cGImageSourceCreateWithData == nil {
		return *new(CGImageSourceRef), symbolCallError("CGImageSourceCreateWithData", "10.4", _cGImageSourceCreateWithDataErr)
	}
	return _cGImageSourceCreateWithData(data, options), nil
}

// CGImageSourceCreateWithData creates an image source that reads from a Core Foundation data object.
//
// It panics if CGImageSourceCreateWithData is unavailable at run time;
// use [TryCGImageSourceCreateWithData] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCreateWithData(_:_:)
func CGImageSourceCreateWithData(data corefoundation.CFDataRef, options corefoundation.CFDictionaryRef) CGImageSourceRef {
	result, callErr := TryCGImageSourceCreateWithData(data, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCreateWithDataProvider func(provider coregraphics.CGDataProviderRef, options corefoundation.CFDictionaryRef) CGImageSourceRef
var _cGImageSourceCreateWithDataProviderErr error

// TryCGImageSourceCreateWithDataProvider is like [CGImageSourceCreateWithDataProvider] but returns an error
// instead of panicking if CGImageSourceCreateWithDataProvider is unavailable at run time.
func TryCGImageSourceCreateWithDataProvider(provider coregraphics.CGDataProviderRef, options corefoundation.CFDictionaryRef) (CGImageSourceRef, error) {
	if _cGImageSourceCreateWithDataProvider == nil {
		return *new(CGImageSourceRef), symbolCallError("CGImageSourceCreateWithDataProvider", "10.4", _cGImageSourceCreateWithDataProviderErr)
	}
	return _cGImageSourceCreateWithDataProvider(provider, options), nil
}

// CGImageSourceCreateWithDataProvider creates an image source that reads data from the specified data provider.
//
// It panics if CGImageSourceCreateWithDataProvider is unavailable at run time;
// use [TryCGImageSourceCreateWithDataProvider] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCreateWithDataProvider(_:_:)
func CGImageSourceCreateWithDataProvider(provider coregraphics.CGDataProviderRef, options corefoundation.CFDictionaryRef) CGImageSourceRef {
	result, callErr := TryCGImageSourceCreateWithDataProvider(provider, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceCreateWithURL func(url corefoundation.CFURLRef, options corefoundation.CFDictionaryRef) CGImageSourceRef
var _cGImageSourceCreateWithURLErr error

// TryCGImageSourceCreateWithURL is like [CGImageSourceCreateWithURL] but returns an error
// instead of panicking if CGImageSourceCreateWithURL is unavailable at run time.
func TryCGImageSourceCreateWithURL(url corefoundation.CFURLRef, options corefoundation.CFDictionaryRef) (CGImageSourceRef, error) {
	if _cGImageSourceCreateWithURL == nil {
		return *new(CGImageSourceRef), symbolCallError("CGImageSourceCreateWithURL", "10.4", _cGImageSourceCreateWithURLErr)
	}
	return _cGImageSourceCreateWithURL(url, options), nil
}

// CGImageSourceCreateWithURL creates an image source that reads from a location specified by a URL.
//
// It panics if CGImageSourceCreateWithURL is unavailable at run time;
// use [TryCGImageSourceCreateWithURL] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceCreateWithURL(_:_:)
func CGImageSourceCreateWithURL(url corefoundation.CFURLRef, options corefoundation.CFDictionaryRef) CGImageSourceRef {
	result, callErr := TryCGImageSourceCreateWithURL(url, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceGetCount func(isrc CGImageSourceRef) uintptr
var _cGImageSourceGetCountErr error

// TryCGImageSourceGetCount is like [CGImageSourceGetCount] but returns an error
// instead of panicking if CGImageSourceGetCount is unavailable at run time.
func TryCGImageSourceGetCount(isrc CGImageSourceRef) (uintptr, error) {
	if _cGImageSourceGetCount == nil {
		return 0, symbolCallError("CGImageSourceGetCount", "10.4", _cGImageSourceGetCountErr)
	}
	return _cGImageSourceGetCount(isrc), nil
}

// CGImageSourceGetCount returns the number of images (not including thumbnails) in the image source.
//
// It panics if CGImageSourceGetCount is unavailable at run time;
// use [TryCGImageSourceGetCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceGetCount(_:)
func CGImageSourceGetCount(isrc CGImageSourceRef) uintptr {
	result, callErr := TryCGImageSourceGetCount(isrc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceGetPrimaryImageIndex func(isrc CGImageSourceRef) uintptr
var _cGImageSourceGetPrimaryImageIndexErr error

// TryCGImageSourceGetPrimaryImageIndex is like [CGImageSourceGetPrimaryImageIndex] but returns an error
// instead of panicking if CGImageSourceGetPrimaryImageIndex is unavailable at run time.
func TryCGImageSourceGetPrimaryImageIndex(isrc CGImageSourceRef) (uintptr, error) {
	if _cGImageSourceGetPrimaryImageIndex == nil {
		return 0, symbolCallError("CGImageSourceGetPrimaryImageIndex", "10.14", _cGImageSourceGetPrimaryImageIndexErr)
	}
	return _cGImageSourceGetPrimaryImageIndex(isrc), nil
}

// CGImageSourceGetPrimaryImageIndex returns the index of the primary image for an High Efficiency Image File Format (HEIF) image.
//
// It panics if CGImageSourceGetPrimaryImageIndex is unavailable at run time;
// use [TryCGImageSourceGetPrimaryImageIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceGetPrimaryImageIndex(_:)
func CGImageSourceGetPrimaryImageIndex(isrc CGImageSourceRef) uintptr {
	result, callErr := TryCGImageSourceGetPrimaryImageIndex(isrc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceGetStatus func(isrc CGImageSourceRef) CGImageSourceStatus
var _cGImageSourceGetStatusErr error

// TryCGImageSourceGetStatus is like [CGImageSourceGetStatus] but returns an error
// instead of panicking if CGImageSourceGetStatus is unavailable at run time.
func TryCGImageSourceGetStatus(isrc CGImageSourceRef) (CGImageSourceStatus, error) {
	if _cGImageSourceGetStatus == nil {
		return *new(CGImageSourceStatus), symbolCallError("CGImageSourceGetStatus", "10.4", _cGImageSourceGetStatusErr)
	}
	return _cGImageSourceGetStatus(isrc), nil
}

// CGImageSourceGetStatus return the status of an image source.
//
// It panics if CGImageSourceGetStatus is unavailable at run time;
// use [TryCGImageSourceGetStatus] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceGetStatus(_:)
func CGImageSourceGetStatus(isrc CGImageSourceRef) CGImageSourceStatus {
	result, callErr := TryCGImageSourceGetStatus(isrc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceGetStatusAtIndex func(isrc CGImageSourceRef, index uintptr) CGImageSourceStatus
var _cGImageSourceGetStatusAtIndexErr error

// TryCGImageSourceGetStatusAtIndex is like [CGImageSourceGetStatusAtIndex] but returns an error
// instead of panicking if CGImageSourceGetStatusAtIndex is unavailable at run time.
func TryCGImageSourceGetStatusAtIndex(isrc CGImageSourceRef, index uintptr) (CGImageSourceStatus, error) {
	if _cGImageSourceGetStatusAtIndex == nil {
		return *new(CGImageSourceStatus), symbolCallError("CGImageSourceGetStatusAtIndex", "10.4", _cGImageSourceGetStatusAtIndexErr)
	}
	return _cGImageSourceGetStatusAtIndex(isrc, index), nil
}

// CGImageSourceGetStatusAtIndex returns the current status of an image at the specified location in the image source.
//
// It panics if CGImageSourceGetStatusAtIndex is unavailable at run time;
// use [TryCGImageSourceGetStatusAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceGetStatusAtIndex(_:_:)
func CGImageSourceGetStatusAtIndex(isrc CGImageSourceRef, index uintptr) CGImageSourceStatus {
	result, callErr := TryCGImageSourceGetStatusAtIndex(isrc, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceGetType func(isrc CGImageSourceRef) corefoundation.CFStringRef
var _cGImageSourceGetTypeErr error

// TryCGImageSourceGetType is like [CGImageSourceGetType] but returns an error
// instead of panicking if CGImageSourceGetType is unavailable at run time.
func TryCGImageSourceGetType(isrc CGImageSourceRef) (corefoundation.CFStringRef, error) {
	if _cGImageSourceGetType == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGImageSourceGetType", "10.4", _cGImageSourceGetTypeErr)
	}
	return _cGImageSourceGetType(isrc), nil
}

// CGImageSourceGetType returns the uniform type identifier of the source container.
//
// It panics if CGImageSourceGetType is unavailable at run time;
// use [TryCGImageSourceGetType] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceGetType(_:)
func CGImageSourceGetType(isrc CGImageSourceRef) corefoundation.CFStringRef {
	result, callErr := TryCGImageSourceGetType(isrc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceGetTypeID func() uint
var _cGImageSourceGetTypeIDErr error

// TryCGImageSourceGetTypeID is like [CGImageSourceGetTypeID] but returns an error
// instead of panicking if CGImageSourceGetTypeID is unavailable at run time.
func TryCGImageSourceGetTypeID() (uint, error) {
	if _cGImageSourceGetTypeID == nil {
		return 0, symbolCallError("CGImageSourceGetTypeID", "10.4", _cGImageSourceGetTypeIDErr)
	}
	return _cGImageSourceGetTypeID(), nil
}

// CGImageSourceGetTypeID returns the unique type identifier of an image source opaque type.
//
// It panics if CGImageSourceGetTypeID is unavailable at run time;
// use [TryCGImageSourceGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceGetTypeID()
func CGImageSourceGetTypeID() uint {
	result, callErr := TryCGImageSourceGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceRemoveCacheAtIndex func(isrc CGImageSourceRef, index uintptr)
var _cGImageSourceRemoveCacheAtIndexErr error

// TryCGImageSourceRemoveCacheAtIndex is like [CGImageSourceRemoveCacheAtIndex] but returns an error
// instead of panicking if CGImageSourceRemoveCacheAtIndex is unavailable at run time.
func TryCGImageSourceRemoveCacheAtIndex(isrc CGImageSourceRef, index uintptr) error {
	if _cGImageSourceRemoveCacheAtIndex == nil {
		return symbolCallError("CGImageSourceRemoveCacheAtIndex", "10.9", _cGImageSourceRemoveCacheAtIndexErr)
	}
	_cGImageSourceRemoveCacheAtIndex(isrc, index)
	return nil
}

// CGImageSourceRemoveCacheAtIndex.
//
// It panics if CGImageSourceRemoveCacheAtIndex is unavailable at run time;
// use [TryCGImageSourceRemoveCacheAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceRemoveCacheAtIndex(_:_:)
func CGImageSourceRemoveCacheAtIndex(isrc CGImageSourceRef, index uintptr) {
	if callErr := TryCGImageSourceRemoveCacheAtIndex(isrc, index); callErr != nil {
		panic(callErr)
	}
}

var _cGImageSourceSetAllowableTypes func(allowableTypes corefoundation.CFArrayRef) int32
var _cGImageSourceSetAllowableTypesErr error

// TryCGImageSourceSetAllowableTypes is like [CGImageSourceSetAllowableTypes] but returns an error
// instead of panicking if CGImageSourceSetAllowableTypes is unavailable at run time.
func TryCGImageSourceSetAllowableTypes(allowableTypes corefoundation.CFArrayRef) (int32, error) {
	if _cGImageSourceSetAllowableTypes == nil {
		return 0, symbolCallError("CGImageSourceSetAllowableTypes", "14.2", _cGImageSourceSetAllowableTypesErr)
	}
	return _cGImageSourceSetAllowableTypes(allowableTypes), nil
}

// CGImageSourceSetAllowableTypes restricts which image formats can be decoded in the current process.
//
// It panics if CGImageSourceSetAllowableTypes is unavailable at run time;
// use [TryCGImageSourceSetAllowableTypes] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceSetAllowableTypes(_:)
func CGImageSourceSetAllowableTypes(allowableTypes corefoundation.CFArrayRef) int32 {
	result, callErr := TryCGImageSourceSetAllowableTypes(allowableTypes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageSourceUpdateData func(isrc CGImageSourceRef, data corefoundation.CFDataRef, final bool)
var _cGImageSourceUpdateDataErr error

// TryCGImageSourceUpdateData is like [CGImageSourceUpdateData] but returns an error
// instead of panicking if CGImageSourceUpdateData is unavailable at run time.
func TryCGImageSourceUpdateData(isrc CGImageSourceRef, data corefoundation.CFDataRef, final bool) error {
	if _cGImageSourceUpdateData == nil {
		return symbolCallError("CGImageSourceUpdateData", "10.4", _cGImageSourceUpdateDataErr)
	}
	_cGImageSourceUpdateData(isrc, data, final)
	return nil
}

// CGImageSourceUpdateData updates the data in an incremental image source.
//
// It panics if CGImageSourceUpdateData is unavailable at run time;
// use [TryCGImageSourceUpdateData] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceUpdateData(_:_:_:)
func CGImageSourceUpdateData(isrc CGImageSourceRef, data corefoundation.CFDataRef, final bool) {
	if callErr := TryCGImageSourceUpdateData(isrc, data, final); callErr != nil {
		panic(callErr)
	}
}

var _cGImageSourceUpdateDataProvider func(isrc CGImageSourceRef, provider coregraphics.CGDataProviderRef, final bool)
var _cGImageSourceUpdateDataProviderErr error

// TryCGImageSourceUpdateDataProvider is like [CGImageSourceUpdateDataProvider] but returns an error
// instead of panicking if CGImageSourceUpdateDataProvider is unavailable at run time.
func TryCGImageSourceUpdateDataProvider(isrc CGImageSourceRef, provider coregraphics.CGDataProviderRef, final bool) error {
	if _cGImageSourceUpdateDataProvider == nil {
		return symbolCallError("CGImageSourceUpdateDataProvider", "10.4", _cGImageSourceUpdateDataProviderErr)
	}
	_cGImageSourceUpdateDataProvider(isrc, provider, final)
	return nil
}

// CGImageSourceUpdateDataProvider updates an incremental image source with a new data provider.
//
// It panics if CGImageSourceUpdateDataProvider is unavailable at run time;
// use [TryCGImageSourceUpdateDataProvider] to get an error instead.
//
// See: https://developer.apple.com/documentation/ImageIO/CGImageSourceUpdateDataProvider(_:_:_:)
func CGImageSourceUpdateDataProvider(isrc CGImageSourceRef, provider coregraphics.CGDataProviderRef, final bool) {
	if callErr := TryCGImageSourceUpdateDataProvider(isrc, provider, final); callErr != nil {
		panic(callErr)
	}
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cGAnimateImageAtURLWithBlock, &_cGAnimateImageAtURLWithBlockErr, frameworkHandle, "CGAnimateImageAtURLWithBlock", "10.15")
	registerFunc(&_cGAnimateImageDataWithBlock, &_cGAnimateImageDataWithBlockErr, frameworkHandle, "CGAnimateImageDataWithBlock", "10.15")
	registerFunc(&_cGImageDestinationAddAuxiliaryDataInfo, &_cGImageDestinationAddAuxiliaryDataInfoErr, frameworkHandle, "CGImageDestinationAddAuxiliaryDataInfo", "10.13")
	registerFunc(&_cGImageDestinationAddImage, &_cGImageDestinationAddImageErr, frameworkHandle, "CGImageDestinationAddImage", "10.4")
	registerFunc(&_cGImageDestinationAddImageAndMetadata, &_cGImageDestinationAddImageAndMetadataErr, frameworkHandle, "CGImageDestinationAddImageAndMetadata", "10.8")
	registerFunc(&_cGImageDestinationAddImageFromSource, &_cGImageDestinationAddImageFromSourceErr, frameworkHandle, "CGImageDestinationAddImageFromSource", "10.4")
	registerFunc(&_cGImageDestinationCopyImageSource, &_cGImageDestinationCopyImageSourceErr, frameworkHandle, "CGImageDestinationCopyImageSource", "10.8")
	registerFunc(&_cGImageDestinationCopyTypeIdentifiers, &_cGImageDestinationCopyTypeIdentifiersErr, frameworkHandle, "CGImageDestinationCopyTypeIdentifiers", "10.4")
	registerFunc(&_cGImageDestinationCreateWithData, &_cGImageDestinationCreateWithDataErr, frameworkHandle, "CGImageDestinationCreateWithData", "10.4")
	registerFunc(&_cGImageDestinationCreateWithDataConsumer, &_cGImageDestinationCreateWithDataConsumerErr, frameworkHandle, "CGImageDestinationCreateWithDataConsumer", "10.4")
	registerFunc(&_cGImageDestinationCreateWithURL, &_cGImageDestinationCreateWithURLErr, frameworkHandle, "CGImageDestinationCreateWithURL", "10.4")
	registerFunc(&_cGImageDestinationFinalize, &_cGImageDestinationFinalizeErr, frameworkHandle, "CGImageDestinationFinalize", "10.4")
	registerFunc(&_cGImageDestinationGetTypeID, &_cGImageDestinationGetTypeIDErr, frameworkHandle, "CGImageDestinationGetTypeID", "10.4")
	registerFunc(&_cGImageDestinationSetProperties, &_cGImageDestinationSetPropertiesErr, frameworkHandle, "CGImageDestinationSetProperties", "10.4")
	registerFunc(&_cGImageMetadataCopyStringValueWithPath, &_cGImageMetadataCopyStringValueWithPathErr, frameworkHandle, "CGImageMetadataCopyStringValueWithPath", "10.8")
	registerFunc(&_cGImageMetadataCopyTagMatchingImageProperty, &_cGImageMetadataCopyTagMatchingImagePropertyErr, frameworkHandle, "CGImageMetadataCopyTagMatchingImageProperty", "10.8")
	registerFunc(&_cGImageMetadataCopyTagWithPath, &_cGImageMetadataCopyTagWithPathErr, frameworkHandle, "CGImageMetadataCopyTagWithPath", "10.8")
	registerFunc(&_cGImageMetadataCopyTags, &_cGImageMetadataCopyTagsErr, frameworkHandle, "CGImageMetadataCopyTags", "10.8")
	registerFunc(&_cGImageMetadataCreateFromXMPData, &_cGImageMetadataCreateFromXMPDataErr, frameworkHandle, "CGImageMetadataCreateFromXMPData", "10.8")
	registerFunc(&_cGImageMetadataCreateMutable, &_cGImageMetadataCreateMutableErr, frameworkHandle, "CGImageMetadataCreateMutable", "10.8")
	registerFunc(&_cGImageMetadataCreateMutableCopy, &_cGImageMetadataCreateMutableCopyErr, frameworkHandle, "CGImageMetadataCreateMutableCopy", "10.8")
	registerFunc(&_cGImageMetadataCreateXMPData, &_cGImageMetadataCreateXMPDataErr, frameworkHandle, "CGImageMetadataCreateXMPData", "10.8")
	registerFunc(&_cGImageMetadataEnumerateTagsUsingBlock, &_cGImageMetadataEnumerateTagsUsingBlockErr, frameworkHandle, "CGImageMetadataEnumerateTagsUsingBlock", "10.8")
	registerFunc(&_cGImageMetadataGetTypeID, &_cGImageMetadataGetTypeIDErr, frameworkHandle, "CGImageMetadataGetTypeID", "10.8")
	registerFunc(&_cGImageMetadataRegisterNamespaceForPrefix, &_cGImageMetadataRegisterNamespaceForPrefixErr, frameworkHandle, "CGImageMetadataRegisterNamespaceForPrefix", "10.8")
	registerFunc(&_cGImageMetadataRemoveTagWithPath, &_cGImageMetadataRemoveTagWithPathErr, frameworkHandle, "CGImageMetadataRemoveTagWithPath", "10.8")
	registerFunc(&_cGImageMetadataSetTagWithPath, &_cGImageMetadataSetTagWithPathErr, frameworkHandle, "CGImageMetadataSetTagWithPath", "10.8")
	registerFunc(&_cGImageMetadataSetValueMatchingImageProperty, &_cGImageMetadataSetValueMatchingImagePropertyErr, frameworkHandle, "CGImageMetadataSetValueMatchingImageProperty", "10.8")
	registerFunc(&_cGImageMetadataSetValueWithPath, &_cGImageMetadataSetValueWithPathErr, frameworkHandle, "CGImageMetadataSetValueWithPath", "10.8")
	registerFunc(&_cGImageMetadataTagCopyName, &_cGImageMetadataTagCopyNameErr, frameworkHandle, "CGImageMetadataTagCopyName", "10.8")
	registerFunc(&_cGImageMetadataTagCopyNamespace, &_cGImageMetadataTagCopyNamespaceErr, frameworkHandle, "CGImageMetadataTagCopyNamespace", "10.8")
	registerFunc(&_cGImageMetadataTagCopyPrefix, &_cGImageMetadataTagCopyPrefixErr, frameworkHandle, "CGImageMetadataTagCopyPrefix", "10.8")
	registerFunc(&_cGImageMetadataTagCopyQualifiers, &_cGImageMetadataTagCopyQualifiersErr, frameworkHandle, "CGImageMetadataTagCopyQualifiers", "10.8")
	registerFunc(&_cGImageMetadataTagCopyValue, &_cGImageMetadataTagCopyValueErr, frameworkHandle, "CGImageMetadataTagCopyValue", "10.8")
	registerFunc(&_cGImageMetadataTagCreate, &_cGImageMetadataTagCreateErr, frameworkHandle, "CGImageMetadataTagCreate", "10.8")
	registerFunc(&_cGImageMetadataTagGetType, &_cGImageMetadataTagGetTypeErr, frameworkHandle, "CGImageMetadataTagGetType", "10.8")
	registerFunc(&_cGImageMetadataTagGetTypeID, &_cGImageMetadataTagGetTypeIDErr, frameworkHandle, "CGImageMetadataTagGetTypeID", "10.8")
	registerFunc(&_cGImageSourceCopyAuxiliaryDataInfoAtIndex, &_cGImageSourceCopyAuxiliaryDataInfoAtIndexErr, frameworkHandle, "CGImageSourceCopyAuxiliaryDataInfoAtIndex", "10.13")
	registerFunc(&_cGImageSourceCopyMetadataAtIndex, &_cGImageSourceCopyMetadataAtIndexErr, frameworkHandle, "CGImageSourceCopyMetadataAtIndex", "10.8")
	registerFunc(&_cGImageSourceCopyProperties, &_cGImageSourceCopyPropertiesErr, frameworkHandle, "CGImageSourceCopyProperties", "10.4")
	registerFunc(&_cGImageSourceCopyPropertiesAtIndex, &_cGImageSourceCopyPropertiesAtIndexErr, frameworkHandle, "CGImageSourceCopyPropertiesAtIndex", "10.4")
	registerFunc(&_cGImageSourceCopyTypeIdentifiers, &_cGImageSourceCopyTypeIdentifiersErr, frameworkHandle, "CGImageSourceCopyTypeIdentifiers", "10.4")
	registerFunc(&_cGImageSourceCreateImageAtIndex, &_cGImageSourceCreateImageAtIndexErr, frameworkHandle, "CGImageSourceCreateImageAtIndex", "10.4")
	registerFunc(&_cGImageSourceCreateIncremental, &_cGImageSourceCreateIncrementalErr, frameworkHandle, "CGImageSourceCreateIncremental", "10.4")
	registerFunc(&_cGImageSourceCreateThumbnailAtIndex, &_cGImageSourceCreateThumbnailAtIndexErr, frameworkHandle, "CGImageSourceCreateThumbnailAtIndex", "10.4")
	registerFunc(&_cGImageSourceCreateWithData, &_cGImageSourceCreateWithDataErr, frameworkHandle, "CGImageSourceCreateWithData", "10.4")
	registerFunc(&_cGImageSourceCreateWithDataProvider, &_cGImageSourceCreateWithDataProviderErr, frameworkHandle, "CGImageSourceCreateWithDataProvider", "10.4")
	registerFunc(&_cGImageSourceCreateWithURL, &_cGImageSourceCreateWithURLErr, frameworkHandle, "CGImageSourceCreateWithURL", "10.4")
	registerFunc(&_cGImageSourceGetCount, &_cGImageSourceGetCountErr, frameworkHandle, "CGImageSourceGetCount", "10.4")
	registerFunc(&_cGImageSourceGetPrimaryImageIndex, &_cGImageSourceGetPrimaryImageIndexErr, frameworkHandle, "CGImageSourceGetPrimaryImageIndex", "10.14")
	registerFunc(&_cGImageSourceGetStatus, &_cGImageSourceGetStatusErr, frameworkHandle, "CGImageSourceGetStatus", "10.4")
	registerFunc(&_cGImageSourceGetStatusAtIndex, &_cGImageSourceGetStatusAtIndexErr, frameworkHandle, "CGImageSourceGetStatusAtIndex", "10.4")
	registerFunc(&_cGImageSourceGetType, &_cGImageSourceGetTypeErr, frameworkHandle, "CGImageSourceGetType", "10.4")
	registerFunc(&_cGImageSourceGetTypeID, &_cGImageSourceGetTypeIDErr, frameworkHandle, "CGImageSourceGetTypeID", "10.4")
	registerFunc(&_cGImageSourceRemoveCacheAtIndex, &_cGImageSourceRemoveCacheAtIndexErr, frameworkHandle, "CGImageSourceRemoveCacheAtIndex", "10.9")
	registerFunc(&_cGImageSourceSetAllowableTypes, &_cGImageSourceSetAllowableTypesErr, frameworkHandle, "CGImageSourceSetAllowableTypes", "14.2")
	registerFunc(&_cGImageSourceUpdateData, &_cGImageSourceUpdateDataErr, frameworkHandle, "CGImageSourceUpdateData", "10.4")
	registerFunc(&_cGImageSourceUpdateDataProvider, &_cGImageSourceUpdateDataProviderErr, frameworkHandle, "CGImageSourceUpdateDataProvider", "10.4")
}
