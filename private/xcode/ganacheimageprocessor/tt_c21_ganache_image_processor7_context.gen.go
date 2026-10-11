// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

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
		_ContextClass = ContextClass{class: objc.GetClass("_TtC21GanacheImageProcessor7Context")}
	})
	return _ContextClass
}

// GetContextClass returns the class object for _TtC21GanacheImageProcessor7Context.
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

// NOTE: Context struct embeds objectivec.Object (parent type unavailable) but
// IContext embeds the parent interface; skip compile-time assertion.

// An interface definition for the [Context] class.
type IContext interface {
	objectivec.IObject
}

// Init initializes the instance.
func (c Context) Init() Context {
	rv := objc.SendIfResponds[Context](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c Context) Autorelease() Context {
	rv := objc.SendIfResponds[Context](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewContext creates a new Context instance.
func NewContext() Context {
	class := getContextClass()
	rv := objc.SendIfResponds[Context](objc.ID(class.class), objc.Sel("new"))
	return rv
}
