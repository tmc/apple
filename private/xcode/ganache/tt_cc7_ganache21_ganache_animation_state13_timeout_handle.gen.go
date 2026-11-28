// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TimeoutHandle] class.
var (
	_TimeoutHandleClass     TimeoutHandleClass
	_TimeoutHandleClassOnce sync.Once
)

func getTimeoutHandleClass() TimeoutHandleClass {
	_TimeoutHandleClassOnce.Do(func() {
		_TimeoutHandleClass = TimeoutHandleClass{class: objc.GetClass("_TtCC7Ganache21GanacheAnimationState13TimeoutHandle")}
	})
	return _TimeoutHandleClass
}

// GetTimeoutHandleClass returns the class object for _TtCC7Ganache21GanacheAnimationState13TimeoutHandle.
func GetTimeoutHandleClass() TimeoutHandleClass {
	return getTimeoutHandleClass()
}

type TimeoutHandleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TimeoutHandleClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TimeoutHandleClass) Alloc() TimeoutHandle {
	rv := objc.SendIfResponds[TimeoutHandle](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

type TimeoutHandle struct {
	objectivec.Object
}

// TimeoutHandleFromID constructs a [TimeoutHandle] from an objc.ID.
func TimeoutHandleFromID(id objc.ID) TimeoutHandle {
	return TimeoutHandle{objectivec.Object{ID: id}}
}

// Ensure TimeoutHandle implements ITimeoutHandle.
var _ ITimeoutHandle = TimeoutHandle{}

// An interface definition for the [TimeoutHandle] class.
type ITimeoutHandle interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TimeoutHandle) Autorelease() TimeoutHandle {
	rv := objc.SendIfResponds[TimeoutHandle](t.ID, objc.Sel("autorelease"))
	return rv
}
