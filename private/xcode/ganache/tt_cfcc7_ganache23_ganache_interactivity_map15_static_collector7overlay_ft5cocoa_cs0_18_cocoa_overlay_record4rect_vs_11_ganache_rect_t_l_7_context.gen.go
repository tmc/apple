// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Context] class.
var (
	_ContextClass     ContextClass
	_ContextClassOnce sync.Once
)

func getContextClass() ContextClass {
	_ContextClassOnce.Do(func() {
		_ContextClass = ContextClass{class: objc.GetClass("_TtCFCC7Ganache23GanacheInteractivityMap15StaticCollector7overlayFT5cocoaCS0_18CocoaOverlayRecord4rectVS_11GanacheRect_T_L_7Context")}
	})
	return _ContextClass
}

// GetContextClass returns the class object for _TtCFCC7Ganache23GanacheInteractivityMap15StaticCollector7overlayFT5cocoaCS0_18CocoaOverlayRecord4rectVS_11GanacheRect_T_L_7Context.
func GetContextClass() ContextClass {
	return getContextClass()
}

type ContextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc ContextClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc ContextClass) Alloc() Context {
	rv := objc.SendIfResponds[Context](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type Context struct {
	objectivec.Object
}

// ContextFromID constructs a [Context] from an objc.ID.
func ContextFromID(id objc.ID) Context {
	return Context{objectivec.Object{ID: id}}
}

// Ensure Context implements IContext.
var _ IContext = Context{}

// An interface definition for the [Context] class.
type IContext interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (c Context) Autorelease() Context {
	rv := objc.SendIfResponds[Context](c.ID, objc.Sel("autorelease"))
	return rv
}
