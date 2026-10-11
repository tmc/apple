// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CommandWaiter] class.
var (
	_CommandWaiterClass     CommandWaiterClass
	_CommandWaiterClassOnce sync.Once
)

func getCommandWaiterClass() CommandWaiterClass {
	_CommandWaiterClassOnce.Do(func() {
		_CommandWaiterClass = CommandWaiterClass{class: objc.GetClass("_TtC6ktrace13CommandWaiter")}
	})
	return _CommandWaiterClass
}

// GetCommandWaiterClass returns the class object for _TtC6ktrace13CommandWaiter.
func GetCommandWaiterClass() CommandWaiterClass {
	return getCommandWaiterClass()
}

type CommandWaiterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CommandWaiterClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CommandWaiterClass) Alloc() CommandWaiter {
	rv := objc.SendIfResponds[CommandWaiter](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CommandWaiter struct {
	objectivec.Object
}

// CommandWaiterFromID constructs a [CommandWaiter] from an objc.ID.
func CommandWaiterFromID(id objc.ID) CommandWaiter {
	return CommandWaiter{objectivec.Object{ID: id}}
}

// NOTE: CommandWaiter struct embeds objectivec.Object (parent type unavailable) but
// ICommandWaiter embeds the parent interface; skip compile-time assertion.

// An interface definition for the [CommandWaiter] class.
type ICommandWaiter interface {
	objectivec.IObject
}

// Init initializes the instance.
func (c CommandWaiter) Init() CommandWaiter {
	rv := objc.SendIfResponds[CommandWaiter](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CommandWaiter) Autorelease() CommandWaiter {
	rv := objc.SendIfResponds[CommandWaiter](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCommandWaiter creates a new CommandWaiter instance.
func NewCommandWaiter() CommandWaiter {
	class := getCommandWaiterClass()
	rv := objc.SendIfResponds[CommandWaiter](objc.ID(class.class), objc.Sel("new"))
	return rv
}
