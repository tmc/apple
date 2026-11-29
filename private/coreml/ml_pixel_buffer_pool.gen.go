// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLPixelBufferPool] class.
var (
	_MLPixelBufferPoolClass     MLPixelBufferPoolClass
	_MLPixelBufferPoolClassOnce sync.Once
)

func getMLPixelBufferPoolClass() MLPixelBufferPoolClass {
	_MLPixelBufferPoolClassOnce.Do(func() {
		_MLPixelBufferPoolClass = MLPixelBufferPoolClass{class: objc.GetClass("MLPixelBufferPool")}
	})
	return _MLPixelBufferPoolClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPixelBufferPoolClass returns the class object for MLPixelBufferPool.
func GetMLPixelBufferPoolClass() MLPixelBufferPoolClass {
	return getMLPixelBufferPoolClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPixelBufferPoolClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPixelBufferPoolClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPixelBufferPoolClass) Alloc() MLPixelBufferPool {
	rv := objc.SendIfResponds[MLPixelBufferPool](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLPixelBufferPool._pixelBufferPoolWithSizePixelFormatTypeError]
//   - [MLPixelBufferPool.CreatePixelBufferWithSizePixelFormatTypeError]
//   - [MLPixelBufferPool.PixelBufferPoolCache]
type MLPixelBufferPool struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPixelBufferPoolFromID constructs a [MLPixelBufferPool] from an objc.ID.
func MLPixelBufferPoolFromID(id objc.ID) MLPixelBufferPool {
	return MLPixelBufferPool{objectivec.Object{ID: id}}
}

// Ensure MLPixelBufferPool implements IMLPixelBufferPool.
var _ IMLPixelBufferPool = MLPixelBufferPool{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPixelBufferPool] class.
//
// # Methods
//
//   - [IMLPixelBufferPool._pixelBufferPoolWithSizePixelFormatTypeError]
//   - [IMLPixelBufferPool.CreatePixelBufferWithSizePixelFormatTypeError]
//   - [IMLPixelBufferPool.PixelBufferPoolCache]
type IMLPixelBufferPool interface {
	objectivec.IObject

	// Topic: Methods

	_pixelBufferPoolWithSizePixelFormatTypeError(size corefoundation.CGSize, type_ uint32) (corevideo.CVImageBufferRef, error)
	CreatePixelBufferWithSizePixelFormatTypeError(size corefoundation.CGSize, type_ uint32) (corevideo.CVImageBufferRef, error)
	PixelBufferPoolCache() foundation.INSDictionary
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPixelBufferPool) Init() MLPixelBufferPool {
	rv := objc.SendIfResponds[MLPixelBufferPool](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPixelBufferPool) Autorelease() MLPixelBufferPool {
	rv := objc.SendIfResponds[MLPixelBufferPool](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPixelBufferPool creates a new MLPixelBufferPool instance.
func NewMLPixelBufferPool() MLPixelBufferPool {
	class := getMLPixelBufferPoolClass()
	rv := objc.SendIfResponds[MLPixelBufferPool](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (m MLPixelBufferPool) _pixelBufferPoolWithSizePixelFormatTypeError(size corefoundation.CGSize, type_ uint32) (corevideo.CVImageBufferRef, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[corevideo.CVImageBufferRef](m.ID, objc.Sel("_pixelBufferPoolWithSize:pixelFormatType:error:"), size, type_, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(corevideo.CVImageBufferRef), foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// PixelBufferPoolWithSizePixelFormatTypeError is an exported wrapper for the private method _pixelBufferPoolWithSizePixelFormatTypeError.
func (m MLPixelBufferPool) PixelBufferPoolWithSizePixelFormatTypeError(size corefoundation.CGSize, type_ uint32) (corevideo.CVImageBufferRef, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_pixelBufferPoolWithSize:pixelFormatType:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_pixelBufferPoolWithSize:pixelFormatType:error:"}
		return *new(corevideo.CVImageBufferRef), err
	}
	return m._pixelBufferPoolWithSizePixelFormatTypeError(size, type_)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPixelBufferPoolWithSizePixelFormatTypeError reports whether the receiver responds to the private selector _pixelBufferPoolWithSize:pixelFormatType:error:.
func (m MLPixelBufferPool) CanPixelBufferPoolWithSizePixelFormatTypeError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_pixelBufferPoolWithSize:pixelFormatType:error:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPixelBufferPool) CreatePixelBufferWithSizePixelFormatTypeError(size corefoundation.CGSize, type_ uint32) (corevideo.CVImageBufferRef, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[corevideo.CVImageBufferRef](m.ID, objc.Sel("createPixelBufferWithSize:pixelFormatType:error:"), size, type_, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(corevideo.CVImageBufferRef), foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPixelBufferPool) PixelBufferPoolCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pixelBufferPoolCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
