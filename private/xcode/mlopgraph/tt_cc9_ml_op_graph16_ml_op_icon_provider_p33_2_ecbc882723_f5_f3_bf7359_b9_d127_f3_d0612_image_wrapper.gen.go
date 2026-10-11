// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ImageWrapper] class.
var (
	_ImageWrapperClass     ImageWrapperClass
	_ImageWrapperClassOnce sync.Once
)

func getImageWrapperClass() ImageWrapperClass {
	_ImageWrapperClassOnce.Do(func() {
		_ImageWrapperClass = ImageWrapperClass{class: objc.GetClass("_TtCC9MLOpGraph16MLOpIconProviderP33_2ECBC882723F5F3BF7359B9D127F3D0612ImageWrapper")}
	})
	return _ImageWrapperClass
}

// GetImageWrapperClass returns the class object for _TtCC9MLOpGraph16MLOpIconProviderP33_2ECBC882723F5F3BF7359B9D127F3D0612ImageWrapper.
func GetImageWrapperClass() ImageWrapperClass {
	return getImageWrapperClass()
}

type ImageWrapperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ic ImageWrapperClass) Class() objc.Class {
	return ic.class
}

// Alloc allocates memory for a new instance of the class.
func (ic ImageWrapperClass) Alloc() ImageWrapper {
	rv := objc.SendIfResponds[ImageWrapper](objc.ID(ic.class), objc.Sel("alloc"))
	return rv
}

type ImageWrapper struct {
	objectivec.Object
}

// ImageWrapperFromID constructs a [ImageWrapper] from an objc.ID.
func ImageWrapperFromID(id objc.ID) ImageWrapper {
	return ImageWrapper{objectivec.Object{ID: id}}
}

// Ensure ImageWrapper implements IImageWrapper.
var _ IImageWrapper = ImageWrapper{}

// An interface definition for the [ImageWrapper] class.
type IImageWrapper interface {
	objectivec.IObject
}

// Init initializes the instance.
func (i ImageWrapper) Init() ImageWrapper {
	rv := objc.SendIfResponds[ImageWrapper](i.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (i ImageWrapper) Autorelease() ImageWrapper {
	rv := objc.SendIfResponds[ImageWrapper](i.ID, objc.Sel("autorelease"))
	return rv
}

// NewImageWrapper creates a new ImageWrapper instance.
func NewImageWrapper() ImageWrapper {
	class := getImageWrapperClass()
	rv := objc.SendIfResponds[ImageWrapper](objc.ID(class.class), objc.Sel("new"))
	return rv
}
