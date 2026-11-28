// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorMinMaxKernel] class.
var (
	_GanacheImageProcessorMinMaxKernelClass     GanacheImageProcessorMinMaxKernelClass
	_GanacheImageProcessorMinMaxKernelClassOnce sync.Once
)

func getGanacheImageProcessorMinMaxKernelClass() GanacheImageProcessorMinMaxKernelClass {
	_GanacheImageProcessorMinMaxKernelClassOnce.Do(func() {
		_GanacheImageProcessorMinMaxKernelClass = GanacheImageProcessorMinMaxKernelClass{class: objc.GetClass("GanacheImageProcessor.MinMaxKernel")}
	})
	return _GanacheImageProcessorMinMaxKernelClass
}

// GetGanacheImageProcessorMinMaxKernelClass returns the class object for GanacheImageProcessor.MinMaxKernel.
func GetGanacheImageProcessorMinMaxKernelClass() GanacheImageProcessorMinMaxKernelClass {
	return getGanacheImageProcessorMinMaxKernelClass()
}

type GanacheImageProcessorMinMaxKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorMinMaxKernelClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorMinMaxKernelClass) Alloc() GanacheImageProcessorMinMaxKernel {
	rv := objc.SendIfResponds[GanacheImageProcessorMinMaxKernel](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorMinMaxKernel struct {
	objectivec.Object
}

// GanacheImageProcessorMinMaxKernelFromID constructs a [GanacheImageProcessorMinMaxKernel] from an objc.ID.
func GanacheImageProcessorMinMaxKernelFromID(id objc.ID) GanacheImageProcessorMinMaxKernel {
	return GanacheImageProcessorMinMaxKernel{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorMinMaxKernel implements IGanacheImageProcessorMinMaxKernel.
var _ IGanacheImageProcessorMinMaxKernel = GanacheImageProcessorMinMaxKernel{}

// An interface definition for the [GanacheImageProcessorMinMaxKernel] class.
type IGanacheImageProcessorMinMaxKernel interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorMinMaxKernel) Autorelease() GanacheImageProcessorMinMaxKernel {
	rv := objc.SendIfResponds[GanacheImageProcessorMinMaxKernel](g.ID, objc.Sel("autorelease"))
	return rv
}
