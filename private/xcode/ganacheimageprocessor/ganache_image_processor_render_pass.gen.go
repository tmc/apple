// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorRenderPass] class.
var (
	_GanacheImageProcessorRenderPassClass     GanacheImageProcessorRenderPassClass
	_GanacheImageProcessorRenderPassClassOnce sync.Once
)

func getGanacheImageProcessorRenderPassClass() GanacheImageProcessorRenderPassClass {
	_GanacheImageProcessorRenderPassClassOnce.Do(func() {
		_GanacheImageProcessorRenderPassClass = GanacheImageProcessorRenderPassClass{class: objc.GetClass("GanacheImageProcessor.RenderPass")}
	})
	return _GanacheImageProcessorRenderPassClass
}

// GetGanacheImageProcessorRenderPassClass returns the class object for GanacheImageProcessor.RenderPass.
func GetGanacheImageProcessorRenderPassClass() GanacheImageProcessorRenderPassClass {
	return getGanacheImageProcessorRenderPassClass()
}

type GanacheImageProcessorRenderPassClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorRenderPassClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorRenderPassClass) Alloc() GanacheImageProcessorRenderPass {
	rv := objc.SendIfResponds[GanacheImageProcessorRenderPass](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorRenderPass struct {
	objectivec.Object
}

// GanacheImageProcessorRenderPassFromID constructs a [GanacheImageProcessorRenderPass] from an objc.ID.
func GanacheImageProcessorRenderPassFromID(id objc.ID) GanacheImageProcessorRenderPass {
	return GanacheImageProcessorRenderPass{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorRenderPass implements IGanacheImageProcessorRenderPass.
var _ IGanacheImageProcessorRenderPass = GanacheImageProcessorRenderPass{}

// An interface definition for the [GanacheImageProcessorRenderPass] class.
type IGanacheImageProcessorRenderPass interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorRenderPass) Autorelease() GanacheImageProcessorRenderPass {
	rv := objc.SendIfResponds[GanacheImageProcessorRenderPass](g.ID, objc.Sel("autorelease"))
	return rv
}
