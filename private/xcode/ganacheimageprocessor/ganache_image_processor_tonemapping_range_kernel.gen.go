// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorTonemappingRangeKernel] class.
var (
	_GanacheImageProcessorTonemappingRangeKernelClass     GanacheImageProcessorTonemappingRangeKernelClass
	_GanacheImageProcessorTonemappingRangeKernelClassOnce sync.Once
)

func getGanacheImageProcessorTonemappingRangeKernelClass() GanacheImageProcessorTonemappingRangeKernelClass {
	_GanacheImageProcessorTonemappingRangeKernelClassOnce.Do(func() {
		_GanacheImageProcessorTonemappingRangeKernelClass = GanacheImageProcessorTonemappingRangeKernelClass{class: objc.GetClass("GanacheImageProcessor.TonemappingRangeKernel")}
	})
	return _GanacheImageProcessorTonemappingRangeKernelClass
}

// GetGanacheImageProcessorTonemappingRangeKernelClass returns the class object for GanacheImageProcessor.TonemappingRangeKernel.
func GetGanacheImageProcessorTonemappingRangeKernelClass() GanacheImageProcessorTonemappingRangeKernelClass {
	return getGanacheImageProcessorTonemappingRangeKernelClass()
}

type GanacheImageProcessorTonemappingRangeKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorTonemappingRangeKernelClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorTonemappingRangeKernelClass) Alloc() GanacheImageProcessorTonemappingRangeKernel {
	rv := objc.SendIfResponds[GanacheImageProcessorTonemappingRangeKernel](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorTonemappingRangeKernel struct {
	objectivec.Object
}

// GanacheImageProcessorTonemappingRangeKernelFromID constructs a [GanacheImageProcessorTonemappingRangeKernel] from an objc.ID.
func GanacheImageProcessorTonemappingRangeKernelFromID(id objc.ID) GanacheImageProcessorTonemappingRangeKernel {
	return GanacheImageProcessorTonemappingRangeKernel{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorTonemappingRangeKernel implements IGanacheImageProcessorTonemappingRangeKernel.
var _ IGanacheImageProcessorTonemappingRangeKernel = GanacheImageProcessorTonemappingRangeKernel{}

// An interface definition for the [GanacheImageProcessorTonemappingRangeKernel] class.
type IGanacheImageProcessorTonemappingRangeKernel interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorTonemappingRangeKernel) Autorelease() GanacheImageProcessorTonemappingRangeKernel {
	rv := objc.SendIfResponds[GanacheImageProcessorTonemappingRangeKernel](g.ID, objc.Sel("autorelease"))
	return rv
}
