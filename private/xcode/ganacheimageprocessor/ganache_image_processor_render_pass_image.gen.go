// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheImageProcessorRenderPassImage] class.
var (
	_GanacheImageProcessorRenderPassImageClass     GanacheImageProcessorRenderPassImageClass
	_GanacheImageProcessorRenderPassImageClassOnce sync.Once
)

func getGanacheImageProcessorRenderPassImageClass() GanacheImageProcessorRenderPassImageClass {
	_GanacheImageProcessorRenderPassImageClassOnce.Do(func() {
		_GanacheImageProcessorRenderPassImageClass = GanacheImageProcessorRenderPassImageClass{class: objc.GetClass("GanacheImageProcessor.RenderPassImage")}
	})
	return _GanacheImageProcessorRenderPassImageClass
}

// GetGanacheImageProcessorRenderPassImageClass returns the class object for GanacheImageProcessor.RenderPassImage.
func GetGanacheImageProcessorRenderPassImageClass() GanacheImageProcessorRenderPassImageClass {
	return getGanacheImageProcessorRenderPassImageClass()
}

type GanacheImageProcessorRenderPassImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorRenderPassImageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorRenderPassImageClass) Alloc() GanacheImageProcessorRenderPassImage {
	rv := objc.SendIfResponds[GanacheImageProcessorRenderPassImage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorRenderPassImage struct {
	GanacheImageProcessorRenderPass
}

// GanacheImageProcessorRenderPassImageFromID constructs a [GanacheImageProcessorRenderPassImage] from an objc.ID.
func GanacheImageProcessorRenderPassImageFromID(id objc.ID) GanacheImageProcessorRenderPassImage {
	return GanacheImageProcessorRenderPassImage{GanacheImageProcessorRenderPass: GanacheImageProcessorRenderPassFromID(id)}
}

// Ensure GanacheImageProcessorRenderPassImage implements IGanacheImageProcessorRenderPassImage.
var _ IGanacheImageProcessorRenderPassImage = GanacheImageProcessorRenderPassImage{}

// An interface definition for the [GanacheImageProcessorRenderPassImage] class.
type IGanacheImageProcessorRenderPassImage interface {
	IGanacheImageProcessorRenderPass
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorRenderPassImage) Autorelease() GanacheImageProcessorRenderPassImage {
	rv := objc.SendIfResponds[GanacheImageProcessorRenderPassImage](g.ID, objc.Sel("autorelease"))
	return rv
}
