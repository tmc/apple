// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMetalDrawable] class.
var (
	_GTMetalDrawableClass     GTMetalDrawableClass
	_GTMetalDrawableClassOnce sync.Once
)

func getGTMetalDrawableClass() GTMetalDrawableClass {
	_GTMetalDrawableClassOnce.Do(func() {
		_GTMetalDrawableClass = GTMetalDrawableClass{class: objc.GetClass("GTMetalDrawable")}
	})
	return _GTMetalDrawableClass
}

// GetGTMetalDrawableClass returns the class object for GTMetalDrawable.
func GetGTMetalDrawableClass() GTMetalDrawableClass {
	return getGTMetalDrawableClass()
}

type GTMetalDrawableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMetalDrawableClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMetalDrawableClass) Alloc() GTMetalDrawable {
	rv := objc.SendIfResponds[GTMetalDrawable](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMetalDrawable.Texture]
//   - [GTMetalDrawable.InitWithObjectMapTextureStreamRef]
//   - [GTMetalDrawable.InitWithTexture]
type GTMetalDrawable struct {
	objectivec.Object
}

// GTMetalDrawableFromID constructs a [GTMetalDrawable] from an objc.ID.
func GTMetalDrawableFromID(id objc.ID) GTMetalDrawable {
	return GTMetalDrawable{objectivec.Object{ID: id}}
}

// Ensure GTMetalDrawable implements IGTMetalDrawable.
var _ IGTMetalDrawable = GTMetalDrawable{}

// An interface definition for the [GTMetalDrawable] class.
//
// # Methods
//
//   - [IGTMetalDrawable.Texture]
//   - [IGTMetalDrawable.InitWithObjectMapTextureStreamRef]
//   - [IGTMetalDrawable.InitWithTexture]
type IGTMetalDrawable interface {
	objectivec.IObject

	// Topic: Methods

	Texture() objectivec.IObject
	InitWithObjectMapTextureStreamRef(map_ objectivec.IObject, ref uint64) GTMetalDrawable
	InitWithTexture(texture objectivec.IObject) GTMetalDrawable
}

// Init initializes the instance.
func (g GTMetalDrawable) Init() GTMetalDrawable {
	rv := objc.SendIfResponds[GTMetalDrawable](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMetalDrawable) Autorelease() GTMetalDrawable {
	rv := objc.SendIfResponds[GTMetalDrawable](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMetalDrawable creates a new GTMetalDrawable instance.
func NewGTMetalDrawable() GTMetalDrawable {
	class := getGTMetalDrawableClass()
	rv := objc.SendIfResponds[GTMetalDrawable](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMetalDrawableWithObjectMapTextureStreamRef(map_ objectivec.IObject, ref uint64) GTMetalDrawable {
	instance := getGTMetalDrawableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObjectMap:textureStreamRef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMetalDrawable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjectMap:textureStreamRef:"), map_, ref)
	return GTMetalDrawableFromID(rv)
}

func NewGTMetalDrawableWithTexture(texture objectivec.IObject) GTMetalDrawable {
	instance := getGTMetalDrawableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTexture:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMetalDrawable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTexture:"), texture)
	return GTMetalDrawableFromID(rv)
}

func (g GTMetalDrawable) Texture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("texture"))
	return objectivec.Object{ID: rv}
}
func (g GTMetalDrawable) InitWithObjectMapTextureStreamRef(map_ objectivec.IObject, ref uint64) GTMetalDrawable {
	rv := objc.SendIfResponds[GTMetalDrawable](g.ID, objc.Sel("initWithObjectMap:textureStreamRef:"), map_, ref)
	return rv
}
func (g GTMetalDrawable) InitWithTexture(texture objectivec.IObject) GTMetalDrawable {
	rv := objc.SendIfResponds[GTMetalDrawable](g.ID, objc.Sel("initWithTexture:"), texture)
	return rv
}
