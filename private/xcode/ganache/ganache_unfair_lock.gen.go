// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheUnfairLock] class.
var (
	_GanacheUnfairLockClass     GanacheUnfairLockClass
	_GanacheUnfairLockClassOnce sync.Once
)

func getGanacheUnfairLockClass() GanacheUnfairLockClass {
	_GanacheUnfairLockClassOnce.Do(func() {
		_GanacheUnfairLockClass = GanacheUnfairLockClass{class: objc.GetClass("Ganache.UnfairLock")}
	})
	return _GanacheUnfairLockClass
}

// GetGanacheUnfairLockClass returns the class object for Ganache.UnfairLock.
func GetGanacheUnfairLockClass() GanacheUnfairLockClass {
	return getGanacheUnfairLockClass()
}

type GanacheUnfairLockClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheUnfairLockClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheUnfairLockClass) Alloc() GanacheUnfairLock {
	rv := objc.SendIfResponds[GanacheUnfairLock](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheUnfairLock struct {
	objectivec.Object
}

// GanacheUnfairLockFromID constructs a [GanacheUnfairLock] from an objc.ID.
func GanacheUnfairLockFromID(id objc.ID) GanacheUnfairLock {
	return GanacheUnfairLock{objectivec.Object{ID: id}}
}

// Ensure GanacheUnfairLock implements IGanacheUnfairLock.
var _ IGanacheUnfairLock = GanacheUnfairLock{}

// An interface definition for the [GanacheUnfairLock] class.
type IGanacheUnfairLock interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheUnfairLock) Autorelease() GanacheUnfairLock {
	rv := objc.SendIfResponds[GanacheUnfairLock](g.ID, objc.Sel("autorelease"))
	return rv
}
