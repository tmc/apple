// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WaitGroup] class.
var (
	_WaitGroupClass     WaitGroupClass
	_WaitGroupClassOnce sync.Once
)

func getWaitGroupClass() WaitGroupClass {
	_WaitGroupClassOnce.Do(func() {
		_WaitGroupClass = WaitGroupClass{class: objc.GetClass("_TtC6ktrace9WaitGroup")}
	})
	return _WaitGroupClass
}

// GetWaitGroupClass returns the class object for _TtC6ktrace9WaitGroup.
func GetWaitGroupClass() WaitGroupClass {
	return getWaitGroupClass()
}

type WaitGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WaitGroupClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WaitGroupClass) Alloc() WaitGroup {
	rv := objc.SendIfResponds[WaitGroup](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

type WaitGroup struct {
	objectivec.Object
}

// WaitGroupFromID constructs a [WaitGroup] from an objc.ID.
func WaitGroupFromID(id objc.ID) WaitGroup {
	return WaitGroup{objectivec.Object{ID: id}}
}

// NOTE: WaitGroup struct embeds objectivec.Object (parent type unavailable) but
// IWaitGroup embeds the parent interface; skip compile-time assertion.

// An interface definition for the [WaitGroup] class.
type IWaitGroup interface {
	objectivec.IObject
}

// Init initializes the instance.
func (w WaitGroup) Init() WaitGroup {
	rv := objc.SendIfResponds[WaitGroup](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WaitGroup) Autorelease() WaitGroup {
	rv := objc.SendIfResponds[WaitGroup](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWaitGroup creates a new WaitGroup instance.
func NewWaitGroup() WaitGroup {
	class := getWaitGroupClass()
	rv := objc.SendIfResponds[WaitGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}
