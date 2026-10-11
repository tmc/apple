// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TonemappingRangeKernel] class.
var (
	_TonemappingRangeKernelClass     TonemappingRangeKernelClass
	_TonemappingRangeKernelClassOnce sync.Once
)

func getTonemappingRangeKernelClass() TonemappingRangeKernelClass {
	_TonemappingRangeKernelClassOnce.Do(func() {
		_TonemappingRangeKernelClass = TonemappingRangeKernelClass{class: objc.GetClass("_TtC21GanacheImageProcessor22TonemappingRangeKernel")}
	})
	return _TonemappingRangeKernelClass
}

// GetTonemappingRangeKernelClass returns the class object for _TtC21GanacheImageProcessor22TonemappingRangeKernel.
func GetTonemappingRangeKernelClass() TonemappingRangeKernelClass {
	return getTonemappingRangeKernelClass()
}

type TonemappingRangeKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TonemappingRangeKernelClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TonemappingRangeKernelClass) Alloc() TonemappingRangeKernel {
	rv := objc.SendIfResponds[TonemappingRangeKernel](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

type TonemappingRangeKernel struct {
	objectivec.Object
}

// TonemappingRangeKernelFromID constructs a [TonemappingRangeKernel] from an objc.ID.
func TonemappingRangeKernelFromID(id objc.ID) TonemappingRangeKernel {
	return TonemappingRangeKernel{objectivec.Object{ID: id}}
}

// NOTE: TonemappingRangeKernel struct embeds objectivec.Object (parent type unavailable) but
// ITonemappingRangeKernel embeds the parent interface; skip compile-time assertion.

// An interface definition for the [TonemappingRangeKernel] class.
type ITonemappingRangeKernel interface {
	objectivec.IObject
}

// Init initializes the instance.
func (t TonemappingRangeKernel) Init() TonemappingRangeKernel {
	rv := objc.SendIfResponds[TonemappingRangeKernel](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TonemappingRangeKernel) Autorelease() TonemappingRangeKernel {
	rv := objc.SendIfResponds[TonemappingRangeKernel](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewTonemappingRangeKernel creates a new TonemappingRangeKernel instance.
func NewTonemappingRangeKernel() TonemappingRangeKernel {
	class := getTonemappingRangeKernelClass()
	rv := objc.SendIfResponds[TonemappingRangeKernel](objc.ID(class.class), objc.Sel("new"))
	return rv
}
