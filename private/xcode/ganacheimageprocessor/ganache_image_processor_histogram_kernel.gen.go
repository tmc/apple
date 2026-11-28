// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorHistogramKernel] class.
var (
	_GanacheImageProcessorHistogramKernelClass     GanacheImageProcessorHistogramKernelClass
	_GanacheImageProcessorHistogramKernelClassOnce sync.Once
)

func getGanacheImageProcessorHistogramKernelClass() GanacheImageProcessorHistogramKernelClass {
	_GanacheImageProcessorHistogramKernelClassOnce.Do(func() {
		_GanacheImageProcessorHistogramKernelClass = GanacheImageProcessorHistogramKernelClass{class: objc.GetClass("GanacheImageProcessor.HistogramKernel")}
	})
	return _GanacheImageProcessorHistogramKernelClass
}

// GetGanacheImageProcessorHistogramKernelClass returns the class object for GanacheImageProcessor.HistogramKernel.
func GetGanacheImageProcessorHistogramKernelClass() GanacheImageProcessorHistogramKernelClass {
	return getGanacheImageProcessorHistogramKernelClass()
}

type GanacheImageProcessorHistogramKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorHistogramKernelClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorHistogramKernelClass) Alloc() GanacheImageProcessorHistogramKernel {
	rv := objc.SendIfResponds[GanacheImageProcessorHistogramKernel](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorHistogramKernel struct {
	objectivec.Object
}

// GanacheImageProcessorHistogramKernelFromID constructs a [GanacheImageProcessorHistogramKernel] from an objc.ID.
func GanacheImageProcessorHistogramKernelFromID(id objc.ID) GanacheImageProcessorHistogramKernel {
	return GanacheImageProcessorHistogramKernel{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorHistogramKernel implements IGanacheImageProcessorHistogramKernel.
var _ IGanacheImageProcessorHistogramKernel = GanacheImageProcessorHistogramKernel{}

// An interface definition for the [GanacheImageProcessorHistogramKernel] class.
type IGanacheImageProcessorHistogramKernel interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorHistogramKernel) Autorelease() GanacheImageProcessorHistogramKernel {
	rv := objc.SendIfResponds[GanacheImageProcessorHistogramKernel](g.ID, objc.Sel("autorelease"))
	return rv
}
