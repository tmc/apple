// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [RenderPass] class.
var (
	_RenderPassClass     RenderPassClass
	_RenderPassClassOnce sync.Once
)

func getRenderPassClass() RenderPassClass {
	_RenderPassClassOnce.Do(func() {
		_RenderPassClass = RenderPassClass{class: objc.GetClass("_TtC21GanacheImageProcessor10RenderPass")}
	})
	return _RenderPassClass
}

// GetRenderPassClass returns the class object for _TtC21GanacheImageProcessor10RenderPass.
func GetRenderPassClass() RenderPassClass {
	return getRenderPassClass()
}

type RenderPassClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc RenderPassClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc RenderPassClass) Alloc() RenderPass {
	rv := objc.SendIfResponds[RenderPass](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type RenderPass struct {
	objectivec.Object
}

// RenderPassFromID constructs a [RenderPass] from an objc.ID.
func RenderPassFromID(id objc.ID) RenderPass {
	return RenderPass{objectivec.Object{ID: id}}
}

// NOTE: RenderPass struct embeds objectivec.Object (parent type unavailable) but
// IRenderPass embeds the parent interface; skip compile-time assertion.

// An interface definition for the [RenderPass] class.
type IRenderPass interface {
	objectivec.IObject
}

// Init initializes the instance.
func (r RenderPass) Init() RenderPass {
	rv := objc.SendIfResponds[RenderPass](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r RenderPass) Autorelease() RenderPass {
	rv := objc.SendIfResponds[RenderPass](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewRenderPass creates a new RenderPass instance.
func NewRenderPass() RenderPass {
	class := getRenderPassClass()
	rv := objc.SendIfResponds[RenderPass](objc.ID(class.class), objc.Sel("new"))
	return rv
}
