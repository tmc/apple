// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KtraceKernelDisableWaiter] class.
var (
	_KtraceKernelDisableWaiterClass     KtraceKernelDisableWaiterClass
	_KtraceKernelDisableWaiterClassOnce sync.Once
)

func getKtraceKernelDisableWaiterClass() KtraceKernelDisableWaiterClass {
	_KtraceKernelDisableWaiterClassOnce.Do(func() {
		_KtraceKernelDisableWaiterClass = KtraceKernelDisableWaiterClass{class: objc.GetClass("ktrace.KernelDisableWaiter")}
	})
	return _KtraceKernelDisableWaiterClass
}

// GetKtraceKernelDisableWaiterClass returns the class object for ktrace.KernelDisableWaiter.
func GetKtraceKernelDisableWaiterClass() KtraceKernelDisableWaiterClass {
	return getKtraceKernelDisableWaiterClass()
}

type KtraceKernelDisableWaiterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KtraceKernelDisableWaiterClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KtraceKernelDisableWaiterClass) Alloc() KtraceKernelDisableWaiter {
	rv := objc.SendIfResponds[KtraceKernelDisableWaiter](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

type KtraceKernelDisableWaiter struct {
	objectivec.Object
}

// KtraceKernelDisableWaiterFromID constructs a [KtraceKernelDisableWaiter] from an objc.ID.
func KtraceKernelDisableWaiterFromID(id objc.ID) KtraceKernelDisableWaiter {
	return KtraceKernelDisableWaiter{objectivec.Object{ID: id}}
}

// Ensure KtraceKernelDisableWaiter implements IKtraceKernelDisableWaiter.
var _ IKtraceKernelDisableWaiter = KtraceKernelDisableWaiter{}

// An interface definition for the [KtraceKernelDisableWaiter] class.
type IKtraceKernelDisableWaiter interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KtraceKernelDisableWaiter) Autorelease() KtraceKernelDisableWaiter {
	rv := objc.SendIfResponds[KtraceKernelDisableWaiter](k.ID, objc.Sel("autorelease"))
	return rv
}
