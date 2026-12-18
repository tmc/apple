// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PixelBufferPoolKey] class.
var (
	_PixelBufferPoolKeyClass     PixelBufferPoolKeyClass
	_PixelBufferPoolKeyClassOnce sync.Once
)

func getPixelBufferPoolKeyClass() PixelBufferPoolKeyClass {
	_PixelBufferPoolKeyClassOnce.Do(func() {
		_PixelBufferPoolKeyClass = PixelBufferPoolKeyClass{class: objc.GetClass("PixelBufferPoolKey")}
	})
	return _PixelBufferPoolKeyClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetPixelBufferPoolKeyClass returns the class object for PixelBufferPoolKey.
func GetPixelBufferPoolKeyClass() PixelBufferPoolKeyClass {
	return getPixelBufferPoolKeyClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type PixelBufferPoolKeyClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (pc PixelBufferPoolKeyClass) Class() objc.Class {
	return pc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (pc PixelBufferPoolKeyClass) Alloc() PixelBufferPoolKey {
	rv := objc.SendIfResponds[PixelBufferPoolKey](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [PixelBufferPoolKey.FrameSize]
//   - [PixelBufferPoolKey.PixelFormatType]
//   - [PixelBufferPoolKey.InitWithSizePixelFormatType]
type PixelBufferPoolKey struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PixelBufferPoolKeyFromID constructs a [PixelBufferPoolKey] from an objc.ID.
func PixelBufferPoolKeyFromID(id objc.ID) PixelBufferPoolKey {
	return PixelBufferPoolKey{objectivec.Object{ID: id}}
}

// Ensure PixelBufferPoolKey implements IPixelBufferPoolKey.
var _ IPixelBufferPoolKey = PixelBufferPoolKey{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [PixelBufferPoolKey] class.
//
// # Methods
//
//   - [IPixelBufferPoolKey.FrameSize]
//   - [IPixelBufferPoolKey.PixelFormatType]
//   - [IPixelBufferPoolKey.InitWithSizePixelFormatType]
type IPixelBufferPoolKey interface {
	objectivec.IObject

	// Topic: Methods

	FrameSize() corefoundation.CGSize
	PixelFormatType() uint32
	InitWithSizePixelFormatType(size corefoundation.CGSize, type_ uint32) PixelBufferPoolKey
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (p PixelBufferPoolKey) Init() PixelBufferPoolKey {
	rv := objc.SendIfResponds[PixelBufferPoolKey](p.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (p PixelBufferPoolKey) Autorelease() PixelBufferPoolKey {
	rv := objc.SendIfResponds[PixelBufferPoolKey](p.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewPixelBufferPoolKey creates a new PixelBufferPoolKey instance.
func NewPixelBufferPoolKey() PixelBufferPoolKey {
	class := getPixelBufferPoolKeyClass()
	rv := objc.SendIfResponds[PixelBufferPoolKey](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewPixelBufferPoolKeyWithSizePixelFormatType(size corefoundation.CGSize, type_ uint32) PixelBufferPoolKey {
	instance := getPixelBufferPoolKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSize:pixelFormatType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PixelBufferPoolKey{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSize:pixelFormatType:"), size, type_)
	return PixelBufferPoolKeyFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (p PixelBufferPoolKey) InitWithSizePixelFormatType(size corefoundation.CGSize, type_ uint32) PixelBufferPoolKey {
	rv := objc.SendIfResponds[PixelBufferPoolKey](p.ID, objc.Sel("initWithSize:pixelFormatType:"), size, type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (p PixelBufferPoolKey) FrameSize() corefoundation.CGSize {
	rv := objc.SendIfResponds[corefoundation.CGSize](p.ID, objc.Sel("frameSize"))
	return corefoundation.CGSize(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (p PixelBufferPoolKey) PixelFormatType() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("pixelFormatType"))
	return rv
}
