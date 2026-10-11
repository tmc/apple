// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WakeListener] class.
var (
	_WakeListenerClass     WakeListenerClass
	_WakeListenerClassOnce sync.Once
)

func getWakeListenerClass() WakeListenerClass {
	_WakeListenerClassOnce.Do(func() {
		_WakeListenerClass = WakeListenerClass{class: objc.GetClass("_TtC6ktrace12WakeListener")}
	})
	return _WakeListenerClass
}

// GetWakeListenerClass returns the class object for _TtC6ktrace12WakeListener.
func GetWakeListenerClass() WakeListenerClass {
	return getWakeListenerClass()
}

type WakeListenerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WakeListenerClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WakeListenerClass) Alloc() WakeListener {
	rv := objc.SendIfResponds[WakeListener](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

type WakeListener struct {
	objectivec.Object
}

// WakeListenerFromID constructs a [WakeListener] from an objc.ID.
func WakeListenerFromID(id objc.ID) WakeListener {
	return WakeListener{objectivec.Object{ID: id}}
}

// NOTE: WakeListener struct embeds objectivec.Object (parent type unavailable) but
// IWakeListener embeds the parent interface; skip compile-time assertion.

// An interface definition for the [WakeListener] class.
type IWakeListener interface {
	objectivec.IObject
}

// Init initializes the instance.
func (w WakeListener) Init() WakeListener {
	rv := objc.SendIfResponds[WakeListener](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WakeListener) Autorelease() WakeListener {
	rv := objc.SendIfResponds[WakeListener](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWakeListener creates a new WakeListener instance.
func NewWakeListener() WakeListener {
	class := getWakeListenerClass()
	rv := objc.SendIfResponds[WakeListener](objc.ID(class.class), objc.Sel("new"))
	return rv
}
