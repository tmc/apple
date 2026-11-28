// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PartialRenderList] class.
var (
	_PartialRenderListClass     PartialRenderListClass
	_PartialRenderListClassOnce sync.Once
)

func getPartialRenderListClass() PartialRenderListClass {
	_PartialRenderListClassOnce.Do(func() {
		_PartialRenderListClass = PartialRenderListClass{class: objc.GetClass("_TtCC7Ganache28GanacheTextAssistantRenderer17PartialRenderList")}
	})
	return _PartialRenderListClass
}

// GetPartialRenderListClass returns the class object for _TtCC7Ganache28GanacheTextAssistantRenderer17PartialRenderList.
func GetPartialRenderListClass() PartialRenderListClass {
	return getPartialRenderListClass()
}

type PartialRenderListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PartialRenderListClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PartialRenderListClass) Alloc() PartialRenderList {
	rv := objc.SendIfResponds[PartialRenderList](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PartialRenderList struct {
	objectivec.Object
}

// PartialRenderListFromID constructs a [PartialRenderList] from an objc.ID.
func PartialRenderListFromID(id objc.ID) PartialRenderList {
	return PartialRenderList{objectivec.Object{ID: id}}
}

// Ensure PartialRenderList implements IPartialRenderList.
var _ IPartialRenderList = PartialRenderList{}

// An interface definition for the [PartialRenderList] class.
type IPartialRenderList interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PartialRenderList) Autorelease() PartialRenderList {
	rv := objc.SendIfResponds[PartialRenderList](p.ID, objc.Sel("autorelease"))
	return rv
}
