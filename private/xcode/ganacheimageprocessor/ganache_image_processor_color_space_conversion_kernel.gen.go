// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorColorSpaceConversionKernel] class.
var (
	_GanacheImageProcessorColorSpaceConversionKernelClass     GanacheImageProcessorColorSpaceConversionKernelClass
	_GanacheImageProcessorColorSpaceConversionKernelClassOnce sync.Once
)

func getGanacheImageProcessorColorSpaceConversionKernelClass() GanacheImageProcessorColorSpaceConversionKernelClass {
	_GanacheImageProcessorColorSpaceConversionKernelClassOnce.Do(func() {
		_GanacheImageProcessorColorSpaceConversionKernelClass = GanacheImageProcessorColorSpaceConversionKernelClass{class: objc.GetClass("GanacheImageProcessor.ColorSpaceConversionKernel")}
	})
	return _GanacheImageProcessorColorSpaceConversionKernelClass
}

// GetGanacheImageProcessorColorSpaceConversionKernelClass returns the class object for GanacheImageProcessor.ColorSpaceConversionKernel.
func GetGanacheImageProcessorColorSpaceConversionKernelClass() GanacheImageProcessorColorSpaceConversionKernelClass {
	return getGanacheImageProcessorColorSpaceConversionKernelClass()
}

type GanacheImageProcessorColorSpaceConversionKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorColorSpaceConversionKernelClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorColorSpaceConversionKernelClass) Alloc() GanacheImageProcessorColorSpaceConversionKernel {
	rv := objc.SendIfResponds[GanacheImageProcessorColorSpaceConversionKernel](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorColorSpaceConversionKernel struct {
	objectivec.Object
}

// GanacheImageProcessorColorSpaceConversionKernelFromID constructs a [GanacheImageProcessorColorSpaceConversionKernel] from an objc.ID.
func GanacheImageProcessorColorSpaceConversionKernelFromID(id objc.ID) GanacheImageProcessorColorSpaceConversionKernel {
	return GanacheImageProcessorColorSpaceConversionKernel{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorColorSpaceConversionKernel implements IGanacheImageProcessorColorSpaceConversionKernel.
var _ IGanacheImageProcessorColorSpaceConversionKernel = GanacheImageProcessorColorSpaceConversionKernel{}

// An interface definition for the [GanacheImageProcessorColorSpaceConversionKernel] class.
type IGanacheImageProcessorColorSpaceConversionKernel interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorColorSpaceConversionKernel) Autorelease() GanacheImageProcessorColorSpaceConversionKernel {
	rv := objc.SendIfResponds[GanacheImageProcessorColorSpaceConversionKernel](g.ID, objc.Sel("autorelease"))
	return rv
}
