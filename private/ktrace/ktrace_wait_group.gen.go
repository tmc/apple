// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KtraceWaitGroup] class.
var (
	_KtraceWaitGroupClass     KtraceWaitGroupClass
	_KtraceWaitGroupClassOnce sync.Once
)

func getKtraceWaitGroupClass() KtraceWaitGroupClass {
	_KtraceWaitGroupClassOnce.Do(func() {
		_KtraceWaitGroupClass = KtraceWaitGroupClass{class: objc.GetClass("ktrace.WaitGroup")}
	})
	return _KtraceWaitGroupClass
}

// GetKtraceWaitGroupClass returns the class object for ktrace.WaitGroup.
func GetKtraceWaitGroupClass() KtraceWaitGroupClass {
	return getKtraceWaitGroupClass()
}

type KtraceWaitGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KtraceWaitGroupClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KtraceWaitGroupClass) Alloc() KtraceWaitGroup {
	rv := objc.SendIfResponds[KtraceWaitGroup](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

type KtraceWaitGroup struct {
	objectivec.Object
}

// KtraceWaitGroupFromID constructs a [KtraceWaitGroup] from an objc.ID.
func KtraceWaitGroupFromID(id objc.ID) KtraceWaitGroup {
	return KtraceWaitGroup{objectivec.Object{ID: id}}
}

// Ensure KtraceWaitGroup implements IKtraceWaitGroup.
var _ IKtraceWaitGroup = KtraceWaitGroup{}

// An interface definition for the [KtraceWaitGroup] class.
type IKtraceWaitGroup interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KtraceWaitGroup) Autorelease() KtraceWaitGroup {
	rv := objc.SendIfResponds[KtraceWaitGroup](k.ID, objc.Sel("autorelease"))
	return rv
}
