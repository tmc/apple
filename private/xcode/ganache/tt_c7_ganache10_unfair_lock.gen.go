// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [UnfairLock] class.
var (
	_UnfairLockClass     UnfairLockClass
	_UnfairLockClassOnce sync.Once
)

func getUnfairLockClass() UnfairLockClass {
	_UnfairLockClassOnce.Do(func() {
		_UnfairLockClass = UnfairLockClass{class: objc.GetClass("_TtC7Ganache10UnfairLock")}
	})
	return _UnfairLockClass
}

// GetUnfairLockClass returns the class object for _TtC7Ganache10UnfairLock.
func GetUnfairLockClass() UnfairLockClass {
	return getUnfairLockClass()
}

type UnfairLockClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (uc UnfairLockClass) Class() objc.Class {
	return uc.class
}

// Alloc allocates memory for a new instance of the class.
func (uc UnfairLockClass) Alloc() UnfairLock {
	rv := objc.SendIfResponds[UnfairLock](objc.ID(uc.class), objc.Sel("alloc"))
	return rv
}

type UnfairLock struct {
	objectivec.Object
}

// UnfairLockFromID constructs a [UnfairLock] from an objc.ID.
func UnfairLockFromID(id objc.ID) UnfairLock {
	return UnfairLock{objectivec.Object{ID: id}}
}

// NOTE: UnfairLock struct embeds objectivec.Object (parent type unavailable) but
// IUnfairLock embeds the parent interface; skip compile-time assertion.

// An interface definition for the [UnfairLock] class.
type IUnfairLock interface {
	objectivec.IObject
}

// Init initializes the instance.
func (u UnfairLock) Init() UnfairLock {
	rv := objc.SendIfResponds[UnfairLock](u.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (u UnfairLock) Autorelease() UnfairLock {
	rv := objc.SendIfResponds[UnfairLock](u.ID, objc.Sel("autorelease"))
	return rv
}

// NewUnfairLock creates a new UnfairLock instance.
func NewUnfairLock() UnfairLock {
	class := getUnfairLockClass()
	rv := objc.SendIfResponds[UnfairLock](objc.ID(class.class), objc.Sel("new"))
	return rv
}
