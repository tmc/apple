// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorReadPixelKernel] class.
var (
	_GanacheImageProcessorReadPixelKernelClass     GanacheImageProcessorReadPixelKernelClass
	_GanacheImageProcessorReadPixelKernelClassOnce sync.Once
)

func getGanacheImageProcessorReadPixelKernelClass() GanacheImageProcessorReadPixelKernelClass {
	_GanacheImageProcessorReadPixelKernelClassOnce.Do(func() {
		_GanacheImageProcessorReadPixelKernelClass = GanacheImageProcessorReadPixelKernelClass{class: objc.GetClass("GanacheImageProcessor.ReadPixelKernel")}
	})
	return _GanacheImageProcessorReadPixelKernelClass
}

// GetGanacheImageProcessorReadPixelKernelClass returns the class object for GanacheImageProcessor.ReadPixelKernel.
func GetGanacheImageProcessorReadPixelKernelClass() GanacheImageProcessorReadPixelKernelClass {
	return getGanacheImageProcessorReadPixelKernelClass()
}

type GanacheImageProcessorReadPixelKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorReadPixelKernelClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorReadPixelKernelClass) Alloc() GanacheImageProcessorReadPixelKernel {
	rv := objc.SendIfResponds[GanacheImageProcessorReadPixelKernel](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorReadPixelKernel struct {
	objectivec.Object
}

// GanacheImageProcessorReadPixelKernelFromID constructs a [GanacheImageProcessorReadPixelKernel] from an objc.ID.
func GanacheImageProcessorReadPixelKernelFromID(id objc.ID) GanacheImageProcessorReadPixelKernel {
	return GanacheImageProcessorReadPixelKernel{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorReadPixelKernel implements IGanacheImageProcessorReadPixelKernel.
var _ IGanacheImageProcessorReadPixelKernel = GanacheImageProcessorReadPixelKernel{}

// An interface definition for the [GanacheImageProcessorReadPixelKernel] class.
type IGanacheImageProcessorReadPixelKernel interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorReadPixelKernel) Autorelease() GanacheImageProcessorReadPixelKernel {
	rv := objc.SendIfResponds[GanacheImageProcessorReadPixelKernel](g.ID, objc.Sel("autorelease"))
	return rv
}
