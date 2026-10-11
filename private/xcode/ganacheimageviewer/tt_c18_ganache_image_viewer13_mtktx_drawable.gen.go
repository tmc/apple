// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTKTXDrawable] class.
var (
	_MTKTXDrawableClass     MTKTXDrawableClass
	_MTKTXDrawableClassOnce sync.Once
)

func getMTKTXDrawableClass() MTKTXDrawableClass {
	_MTKTXDrawableClassOnce.Do(func() {
		_MTKTXDrawableClass = MTKTXDrawableClass{class: objc.GetClass("_TtC18GanacheImageViewer13MTKTXDrawable")}
	})
	return _MTKTXDrawableClass
}

// GetMTKTXDrawableClass returns the class object for _TtC18GanacheImageViewer13MTKTXDrawable.
func GetMTKTXDrawableClass() MTKTXDrawableClass {
	return getMTKTXDrawableClass()
}

type MTKTXDrawableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTKTXDrawableClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTKTXDrawableClass) Alloc() MTKTXDrawable {
	rv := objc.SendIfResponds[MTKTXDrawable](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MTKTXDrawable struct {
	objectivec.Object
}

// MTKTXDrawableFromID constructs a [MTKTXDrawable] from an objc.ID.
func MTKTXDrawableFromID(id objc.ID) MTKTXDrawable {
	return MTKTXDrawable{objectivec.Object{ID: id}}
}

// NOTE: MTKTXDrawable struct embeds objectivec.Object (parent type unavailable) but
// IMTKTXDrawable embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MTKTXDrawable] class.
type IMTKTXDrawable interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MTKTXDrawable) Init() MTKTXDrawable {
	rv := objc.SendIfResponds[MTKTXDrawable](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTKTXDrawable) Autorelease() MTKTXDrawable {
	rv := objc.SendIfResponds[MTKTXDrawable](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTKTXDrawable creates a new MTKTXDrawable instance.
func NewMTKTXDrawable() MTKTXDrawable {
	class := getMTKTXDrawableClass()
	rv := objc.SendIfResponds[MTKTXDrawable](objc.ID(class.class), objc.Sel("new"))
	return rv
}
