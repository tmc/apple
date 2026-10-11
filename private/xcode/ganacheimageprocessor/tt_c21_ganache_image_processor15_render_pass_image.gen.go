// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [RenderPassImage] class.
var (
	_RenderPassImageClass     RenderPassImageClass
	_RenderPassImageClassOnce sync.Once
)

func getRenderPassImageClass() RenderPassImageClass {
	_RenderPassImageClassOnce.Do(func() {
		_RenderPassImageClass = RenderPassImageClass{class: objc.GetClass("_TtC21GanacheImageProcessor15RenderPassImage")}
	})
	return _RenderPassImageClass
}

// GetRenderPassImageClass returns the class object for _TtC21GanacheImageProcessor15RenderPassImage.
func GetRenderPassImageClass() RenderPassImageClass {
	return getRenderPassImageClass()
}

type RenderPassImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc RenderPassImageClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc RenderPassImageClass) Alloc() RenderPassImage {
	rv := objc.SendIfResponds[RenderPassImage](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type RenderPassImage struct {
	RenderPass
}

// RenderPassImageFromID constructs a [RenderPassImage] from an objc.ID.
func RenderPassImageFromID(id objc.ID) RenderPassImage {
	return RenderPassImage{RenderPass: RenderPassFromID(id)}
}

// Ensure RenderPassImage implements IRenderPassImage.
var _ IRenderPassImage = RenderPassImage{}

// An interface definition for the [RenderPassImage] class.
type IRenderPassImage interface {
	IRenderPass
}

// Init initializes the instance.
func (r RenderPassImage) Init() RenderPassImage {
	rv := objc.SendIfResponds[RenderPassImage](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r RenderPassImage) Autorelease() RenderPassImage {
	rv := objc.SendIfResponds[RenderPassImage](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewRenderPassImage creates a new RenderPassImage instance.
func NewRenderPassImage() RenderPassImage {
	class := getRenderPassImageClass()
	rv := objc.SendIfResponds[RenderPassImage](objc.ID(class.class), objc.Sel("new"))
	return rv
}
