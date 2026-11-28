// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Run] class.
var (
	_RunClass     RunClass
	_RunClassOnce sync.Once
)

func getRunClass() RunClass {
	_RunClassOnce.Do(func() {
		_RunClass = RunClass{class: objc.GetClass("_TtCCC7Ganache28GanacheTextAssistantRenderer30IntermediateRepresentationLineP33_3E1BB0B4B960520F3737840BB48AD5243Run")}
	})
	return _RunClass
}

// GetRunClass returns the class object for _TtCCC7Ganache28GanacheTextAssistantRenderer30IntermediateRepresentationLineP33_3E1BB0B4B960520F3737840BB48AD5243Run.
func GetRunClass() RunClass {
	return getRunClass()
}

type RunClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc RunClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc RunClass) Alloc() Run {
	rv := objc.SendIfResponds[Run](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type Run struct {
	objectivec.Object
}

// RunFromID constructs a [Run] from an objc.ID.
func RunFromID(id objc.ID) Run {
	return Run{objectivec.Object{ID: id}}
}

// Ensure Run implements IRun.
var _ IRun = Run{}

// An interface definition for the [Run] class.
type IRun interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (r Run) Autorelease() Run {
	rv := objc.SendIfResponds[Run](r.ID, objc.Sel("autorelease"))
	return rv
}
