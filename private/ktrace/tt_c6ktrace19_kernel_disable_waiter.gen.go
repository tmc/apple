// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KernelDisableWaiter] class.
var (
	_KernelDisableWaiterClass     KernelDisableWaiterClass
	_KernelDisableWaiterClassOnce sync.Once
)

func getKernelDisableWaiterClass() KernelDisableWaiterClass {
	_KernelDisableWaiterClassOnce.Do(func() {
		_KernelDisableWaiterClass = KernelDisableWaiterClass{class: objc.GetClass("_TtC6ktrace19KernelDisableWaiter")}
	})
	return _KernelDisableWaiterClass
}

// GetKernelDisableWaiterClass returns the class object for _TtC6ktrace19KernelDisableWaiter.
func GetKernelDisableWaiterClass() KernelDisableWaiterClass {
	return getKernelDisableWaiterClass()
}

type KernelDisableWaiterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KernelDisableWaiterClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KernelDisableWaiterClass) Alloc() KernelDisableWaiter {
	rv := objc.SendIfResponds[KernelDisableWaiter](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

type KernelDisableWaiter struct {
	objectivec.Object
}

// KernelDisableWaiterFromID constructs a [KernelDisableWaiter] from an objc.ID.
func KernelDisableWaiterFromID(id objc.ID) KernelDisableWaiter {
	return KernelDisableWaiter{objectivec.Object{ID: id}}
}

// NOTE: KernelDisableWaiter struct embeds objectivec.Object (parent type unavailable) but
// IKernelDisableWaiter embeds the parent interface; skip compile-time assertion.

// An interface definition for the [KernelDisableWaiter] class.
type IKernelDisableWaiter interface {
	objectivec.IObject
}

// Init initializes the instance.
func (k KernelDisableWaiter) Init() KernelDisableWaiter {
	rv := objc.SendIfResponds[KernelDisableWaiter](k.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KernelDisableWaiter) Autorelease() KernelDisableWaiter {
	rv := objc.SendIfResponds[KernelDisableWaiter](k.ID, objc.Sel("autorelease"))
	return rv
}

// NewKernelDisableWaiter creates a new KernelDisableWaiter instance.
func NewKernelDisableWaiter() KernelDisableWaiter {
	class := getKernelDisableWaiterClass()
	rv := objc.SendIfResponds[KernelDisableWaiter](objc.ID(class.class), objc.Sel("new"))
	return rv
}
