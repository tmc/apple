// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Impl] class.
var (
	_ImplClass     ImplClass
	_ImplClassOnce sync.Once
)

func getImplClass() ImplClass {
	_ImplClassOnce.Do(func() {
		_ImplClass = ImplClass{class: objc.GetClass("_TtCC7Ganache28GanacheTextAssistantRendererP33_3E1BB0B4B960520F3737840BB48AD5244Impl")}
	})
	return _ImplClass
}

// GetImplClass returns the class object for _TtCC7Ganache28GanacheTextAssistantRendererP33_3E1BB0B4B960520F3737840BB48AD5244Impl.
func GetImplClass() ImplClass {
	return getImplClass()
}

type ImplClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ic ImplClass) Class() objc.Class {
	return ic.class
}

// Alloc allocates memory for a new instance of the class.
func (ic ImplClass) Alloc() Impl {
	rv := objc.SendIfResponds[Impl](objc.ID(ic.class), objc.Sel("alloc"))
	return rv
}

type Impl struct {
	objectivec.Object
}

// ImplFromID constructs a [Impl] from an objc.ID.
func ImplFromID(id objc.ID) Impl {
	return Impl{objectivec.Object{ID: id}}
}

// Ensure Impl implements IImpl.
var _ IImpl = Impl{}

// An interface definition for the [Impl] class.
type IImpl interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (i Impl) Autorelease() Impl {
	rv := objc.SendIfResponds[Impl](i.ID, objc.Sel("autorelease"))
	return rv
}
