// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [RenderList] class.
var (
	_RenderListClass     RenderListClass
	_RenderListClassOnce sync.Once
)

func getRenderListClass() RenderListClass {
	_RenderListClassOnce.Do(func() {
		_RenderListClass = RenderListClass{class: objc.GetClass("_TtCC7Ganache28GanacheTextAssistantRenderer10RenderList")}
	})
	return _RenderListClass
}

// GetRenderListClass returns the class object for _TtCC7Ganache28GanacheTextAssistantRenderer10RenderList.
func GetRenderListClass() RenderListClass {
	return getRenderListClass()
}

type RenderListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc RenderListClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc RenderListClass) Alloc() RenderList {
	rv := objc.SendIfResponds[RenderList](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type RenderList struct {
	objectivec.Object
}

// RenderListFromID constructs a [RenderList] from an objc.ID.
func RenderListFromID(id objc.ID) RenderList {
	return RenderList{objectivec.Object{ID: id}}
}

// Ensure RenderList implements IRenderList.
var _ IRenderList = RenderList{}

// An interface definition for the [RenderList] class.
type IRenderList interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (r RenderList) Autorelease() RenderList {
	rv := objc.SendIfResponds[RenderList](r.ID, objc.Sel("autorelease"))
	return rv
}
