// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ReadPixelKernel] class.
var (
	_ReadPixelKernelClass     ReadPixelKernelClass
	_ReadPixelKernelClassOnce sync.Once
)

func getReadPixelKernelClass() ReadPixelKernelClass {
	_ReadPixelKernelClassOnce.Do(func() {
		_ReadPixelKernelClass = ReadPixelKernelClass{class: objc.GetClass("_TtC21GanacheImageProcessor15ReadPixelKernel")}
	})
	return _ReadPixelKernelClass
}

// GetReadPixelKernelClass returns the class object for _TtC21GanacheImageProcessor15ReadPixelKernel.
func GetReadPixelKernelClass() ReadPixelKernelClass {
	return getReadPixelKernelClass()
}

type ReadPixelKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc ReadPixelKernelClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc ReadPixelKernelClass) Alloc() ReadPixelKernel {
	rv := objc.SendIfResponds[ReadPixelKernel](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type ReadPixelKernel struct {
	objectivec.Object
}

// ReadPixelKernelFromID constructs a [ReadPixelKernel] from an objc.ID.
func ReadPixelKernelFromID(id objc.ID) ReadPixelKernel {
	return ReadPixelKernel{objectivec.Object{ID: id}}
}

// NOTE: ReadPixelKernel struct embeds objectivec.Object (parent type unavailable) but
// IReadPixelKernel embeds the parent interface; skip compile-time assertion.

// An interface definition for the [ReadPixelKernel] class.
type IReadPixelKernel interface {
	objectivec.IObject
}

// Init initializes the instance.
func (r ReadPixelKernel) Init() ReadPixelKernel {
	rv := objc.SendIfResponds[ReadPixelKernel](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r ReadPixelKernel) Autorelease() ReadPixelKernel {
	rv := objc.SendIfResponds[ReadPixelKernel](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewReadPixelKernel creates a new ReadPixelKernel instance.
func NewReadPixelKernel() ReadPixelKernel {
	class := getReadPixelKernelClass()
	rv := objc.SendIfResponds[ReadPixelKernel](objc.ID(class.class), objc.Sel("new"))
	return rv
}
