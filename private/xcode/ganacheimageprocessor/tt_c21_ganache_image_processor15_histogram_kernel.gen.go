// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [HistogramKernel] class.
var (
	_HistogramKernelClass     HistogramKernelClass
	_HistogramKernelClassOnce sync.Once
)

func getHistogramKernelClass() HistogramKernelClass {
	_HistogramKernelClassOnce.Do(func() {
		_HistogramKernelClass = HistogramKernelClass{class: objc.GetClass("_TtC21GanacheImageProcessor15HistogramKernel")}
	})
	return _HistogramKernelClass
}

// GetHistogramKernelClass returns the class object for _TtC21GanacheImageProcessor15HistogramKernel.
func GetHistogramKernelClass() HistogramKernelClass {
	return getHistogramKernelClass()
}

type HistogramKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (hc HistogramKernelClass) Class() objc.Class {
	return hc.class
}

// Alloc allocates memory for a new instance of the class.
func (hc HistogramKernelClass) Alloc() HistogramKernel {
	rv := objc.SendIfResponds[HistogramKernel](objc.ID(hc.class), objc.Sel("alloc"))
	return rv
}

type HistogramKernel struct {
	objectivec.Object
}

// HistogramKernelFromID constructs a [HistogramKernel] from an objc.ID.
func HistogramKernelFromID(id objc.ID) HistogramKernel {
	return HistogramKernel{objectivec.Object{ID: id}}
}

// NOTE: HistogramKernel struct embeds objectivec.Object (parent type unavailable) but
// IHistogramKernel embeds the parent interface; skip compile-time assertion.

// An interface definition for the [HistogramKernel] class.
type IHistogramKernel interface {
	objectivec.IObject
}

// Init initializes the instance.
func (h HistogramKernel) Init() HistogramKernel {
	rv := objc.SendIfResponds[HistogramKernel](h.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (h HistogramKernel) Autorelease() HistogramKernel {
	rv := objc.SendIfResponds[HistogramKernel](h.ID, objc.Sel("autorelease"))
	return rv
}

// NewHistogramKernel creates a new HistogramKernel instance.
func NewHistogramKernel() HistogramKernel {
	class := getHistogramKernelClass()
	rv := objc.SendIfResponds[HistogramKernel](objc.ID(class.class), objc.Sel("new"))
	return rv
}
