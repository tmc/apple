// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ColorSpaceConversionKernel] class.
var (
	_ColorSpaceConversionKernelClass     ColorSpaceConversionKernelClass
	_ColorSpaceConversionKernelClassOnce sync.Once
)

func getColorSpaceConversionKernelClass() ColorSpaceConversionKernelClass {
	_ColorSpaceConversionKernelClassOnce.Do(func() {
		_ColorSpaceConversionKernelClass = ColorSpaceConversionKernelClass{class: objc.GetClass("_TtC21GanacheImageProcessor26ColorSpaceConversionKernel")}
	})
	return _ColorSpaceConversionKernelClass
}

// GetColorSpaceConversionKernelClass returns the class object for _TtC21GanacheImageProcessor26ColorSpaceConversionKernel.
func GetColorSpaceConversionKernelClass() ColorSpaceConversionKernelClass {
	return getColorSpaceConversionKernelClass()
}

type ColorSpaceConversionKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc ColorSpaceConversionKernelClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc ColorSpaceConversionKernelClass) Alloc() ColorSpaceConversionKernel {
	rv := objc.SendIfResponds[ColorSpaceConversionKernel](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type ColorSpaceConversionKernel struct {
	objectivec.Object
}

// ColorSpaceConversionKernelFromID constructs a [ColorSpaceConversionKernel] from an objc.ID.
func ColorSpaceConversionKernelFromID(id objc.ID) ColorSpaceConversionKernel {
	return ColorSpaceConversionKernel{objectivec.Object{ID: id}}
}

// NOTE: ColorSpaceConversionKernel struct embeds objectivec.Object (parent type unavailable) but
// IColorSpaceConversionKernel embeds the parent interface; skip compile-time assertion.

// An interface definition for the [ColorSpaceConversionKernel] class.
type IColorSpaceConversionKernel interface {
	objectivec.IObject
}

// Init initializes the instance.
func (c ColorSpaceConversionKernel) Init() ColorSpaceConversionKernel {
	rv := objc.SendIfResponds[ColorSpaceConversionKernel](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c ColorSpaceConversionKernel) Autorelease() ColorSpaceConversionKernel {
	rv := objc.SendIfResponds[ColorSpaceConversionKernel](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewColorSpaceConversionKernel creates a new ColorSpaceConversionKernel instance.
func NewColorSpaceConversionKernel() ColorSpaceConversionKernel {
	class := getColorSpaceConversionKernelClass()
	rv := objc.SendIfResponds[ColorSpaceConversionKernel](objc.ID(class.class), objc.Sel("new"))
	return rv
}
