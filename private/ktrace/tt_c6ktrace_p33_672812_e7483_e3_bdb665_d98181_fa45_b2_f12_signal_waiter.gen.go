// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignalWaiter] class.
var (
	_SignalWaiterClass     SignalWaiterClass
	_SignalWaiterClassOnce sync.Once
)

func getSignalWaiterClass() SignalWaiterClass {
	_SignalWaiterClassOnce.Do(func() {
		_SignalWaiterClass = SignalWaiterClass{class: objc.GetClass("_TtC6ktraceP33_672812E7483E3BDB665D98181FA45B2F12SignalWaiter")}
	})
	return _SignalWaiterClass
}

// GetSignalWaiterClass returns the class object for _TtC6ktraceP33_672812E7483E3BDB665D98181FA45B2F12SignalWaiter.
func GetSignalWaiterClass() SignalWaiterClass {
	return getSignalWaiterClass()
}

type SignalWaiterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignalWaiterClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignalWaiterClass) Alloc() SignalWaiter {
	rv := objc.SendIfResponds[SignalWaiter](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignalWaiter struct {
	objectivec.Object
}

// SignalWaiterFromID constructs a [SignalWaiter] from an objc.ID.
func SignalWaiterFromID(id objc.ID) SignalWaiter {
	return SignalWaiter{objectivec.Object{ID: id}}
}

// Ensure SignalWaiter implements ISignalWaiter.
var _ ISignalWaiter = SignalWaiter{}

// An interface definition for the [SignalWaiter] class.
type ISignalWaiter interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignalWaiter) Autorelease() SignalWaiter {
	rv := objc.SendIfResponds[SignalWaiter](s.ID, objc.Sel("autorelease"))
	return rv
}
