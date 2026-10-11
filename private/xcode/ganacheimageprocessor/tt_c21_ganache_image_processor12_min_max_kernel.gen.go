// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MinMaxKernel] class.
var (
	_MinMaxKernelClass     MinMaxKernelClass
	_MinMaxKernelClassOnce sync.Once
)

func getMinMaxKernelClass() MinMaxKernelClass {
	_MinMaxKernelClassOnce.Do(func() {
		_MinMaxKernelClass = MinMaxKernelClass{class: objc.GetClass("_TtC21GanacheImageProcessor12MinMaxKernel")}
	})
	return _MinMaxKernelClass
}

// GetMinMaxKernelClass returns the class object for _TtC21GanacheImageProcessor12MinMaxKernel.
func GetMinMaxKernelClass() MinMaxKernelClass {
	return getMinMaxKernelClass()
}

type MinMaxKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MinMaxKernelClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MinMaxKernelClass) Alloc() MinMaxKernel {
	rv := objc.SendIfResponds[MinMaxKernel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MinMaxKernel struct {
	objectivec.Object
}

// MinMaxKernelFromID constructs a [MinMaxKernel] from an objc.ID.
func MinMaxKernelFromID(id objc.ID) MinMaxKernel {
	return MinMaxKernel{objectivec.Object{ID: id}}
}

// NOTE: MinMaxKernel struct embeds objectivec.Object (parent type unavailable) but
// IMinMaxKernel embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MinMaxKernel] class.
type IMinMaxKernel interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MinMaxKernel) Init() MinMaxKernel {
	rv := objc.SendIfResponds[MinMaxKernel](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MinMaxKernel) Autorelease() MinMaxKernel {
	rv := objc.SendIfResponds[MinMaxKernel](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMinMaxKernel creates a new MinMaxKernel instance.
func NewMinMaxKernel() MinMaxKernel {
	class := getMinMaxKernelClass()
	rv := objc.SendIfResponds[MinMaxKernel](objc.ID(class.class), objc.Sel("new"))
	return rv
}
