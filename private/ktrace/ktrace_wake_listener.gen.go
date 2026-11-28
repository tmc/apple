// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KtraceWakeListener] class.
var (
	_KtraceWakeListenerClass     KtraceWakeListenerClass
	_KtraceWakeListenerClassOnce sync.Once
)

func getKtraceWakeListenerClass() KtraceWakeListenerClass {
	_KtraceWakeListenerClassOnce.Do(func() {
		_KtraceWakeListenerClass = KtraceWakeListenerClass{class: objc.GetClass("ktrace.WakeListener")}
	})
	return _KtraceWakeListenerClass
}

// GetKtraceWakeListenerClass returns the class object for ktrace.WakeListener.
func GetKtraceWakeListenerClass() KtraceWakeListenerClass {
	return getKtraceWakeListenerClass()
}

type KtraceWakeListenerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KtraceWakeListenerClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KtraceWakeListenerClass) Alloc() KtraceWakeListener {
	rv := objc.SendIfResponds[KtraceWakeListener](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

type KtraceWakeListener struct {
	objectivec.Object
}

// KtraceWakeListenerFromID constructs a [KtraceWakeListener] from an objc.ID.
func KtraceWakeListenerFromID(id objc.ID) KtraceWakeListener {
	return KtraceWakeListener{objectivec.Object{ID: id}}
}

// Ensure KtraceWakeListener implements IKtraceWakeListener.
var _ IKtraceWakeListener = KtraceWakeListener{}

// An interface definition for the [KtraceWakeListener] class.
type IKtraceWakeListener interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KtraceWakeListener) Autorelease() KtraceWakeListener {
	rv := objc.SendIfResponds[KtraceWakeListener](k.ID, objc.Sel("autorelease"))
	return rv
}
