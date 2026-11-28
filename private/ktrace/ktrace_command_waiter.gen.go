// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KtraceCommandWaiter] class.
var (
	_KtraceCommandWaiterClass     KtraceCommandWaiterClass
	_KtraceCommandWaiterClassOnce sync.Once
)

func getKtraceCommandWaiterClass() KtraceCommandWaiterClass {
	_KtraceCommandWaiterClassOnce.Do(func() {
		_KtraceCommandWaiterClass = KtraceCommandWaiterClass{class: objc.GetClass("ktrace.CommandWaiter")}
	})
	return _KtraceCommandWaiterClass
}

// GetKtraceCommandWaiterClass returns the class object for ktrace.CommandWaiter.
func GetKtraceCommandWaiterClass() KtraceCommandWaiterClass {
	return getKtraceCommandWaiterClass()
}

type KtraceCommandWaiterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KtraceCommandWaiterClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KtraceCommandWaiterClass) Alloc() KtraceCommandWaiter {
	rv := objc.SendIfResponds[KtraceCommandWaiter](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

type KtraceCommandWaiter struct {
	objectivec.Object
}

// KtraceCommandWaiterFromID constructs a [KtraceCommandWaiter] from an objc.ID.
func KtraceCommandWaiterFromID(id objc.ID) KtraceCommandWaiter {
	return KtraceCommandWaiter{objectivec.Object{ID: id}}
}

// Ensure KtraceCommandWaiter implements IKtraceCommandWaiter.
var _ IKtraceCommandWaiter = KtraceCommandWaiter{}

// An interface definition for the [KtraceCommandWaiter] class.
type IKtraceCommandWaiter interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KtraceCommandWaiter) Autorelease() KtraceCommandWaiter {
	rv := objc.SendIfResponds[KtraceCommandWaiter](k.ID, objc.Sel("autorelease"))
	return rv
}
