// Code generated from Apple documentation for QuartzCore. DO NOT EDIT.

package quartzcore

import (
	"sync"

	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CAOpenGLLayer] class.
var (
	_CAOpenGLLayerClass     CAOpenGLLayerClass
	_CAOpenGLLayerClassOnce sync.Once
)

func getCAOpenGLLayerClass() CAOpenGLLayerClass {
	_CAOpenGLLayerClassOnce.Do(func() {
		_CAOpenGLLayerClass = CAOpenGLLayerClass{class: objc.GetClass("CAOpenGLLayer")}
	})
	return _CAOpenGLLayerClass
}

// GetCAOpenGLLayerClass returns the class object for CAOpenGLLayer.
func GetCAOpenGLLayerClass() CAOpenGLLayerClass {
	return getCAOpenGLLayerClass()
}

type CAOpenGLLayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CAOpenGLLayerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CAOpenGLLayerClass) Alloc() CAOpenGLLayer {
	rv := objc.Send[CAOpenGLLayer](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// A layer that provides a layer suitable for rendering OpenGL content.
//
// # Overview
//
// To provide OpenGL content you subclass [CAOpenGLLayer] and override
// [draw(inCGLContext:pixelFormat:forLayerTime:displayTime:)]. You can specify
// that the OpenGL content is static by setting the
// [CAOpenGLLayer.Asynchronous] property to false.
//
// # Determining Layer Properties
//
//   - [CAOpenGLLayer.Colorspace]: The layer’s colorspace in Core Graphics.
//   - [CAOpenGLLayer.SetColorspace]
//
// # Drawing Layer Content
//
//   - [CAOpenGLLayer.IsAsynchronous]: Determines when the contents of the layer are updated.
//   - [CAOpenGLLayer.SetAsynchronous]
//
// See: https://developer.apple.com/documentation/QuartzCore/CAOpenGLLayer
//
// [draw(inCGLContext:pixelFormat:forLayerTime:displayTime:)]: https://developer.apple.com/documentation/QuartzCore/CAOpenGLLayer/draw(inCGLContext:pixelFormat:forLayerTime:displayTime:)
type CAOpenGLLayer struct {
	CALayer
}

// CAOpenGLLayerFromID constructs a [CAOpenGLLayer] from an objc.ID.
//
// A layer that provides a layer suitable for rendering OpenGL content.
func CAOpenGLLayerFromID(id objc.ID) CAOpenGLLayer {
	return CAOpenGLLayer{CALayer: CALayerFromID(id)}
}

// NOTE: CAOpenGLLayer adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [CAOpenGLLayer] class.
//
// # Determining Layer Properties
//
//   - [ICAOpenGLLayer.Colorspace]: The layer’s colorspace in Core Graphics.
//   - [ICAOpenGLLayer.SetColorspace]
//
// # Drawing Layer Content
//
//   - [ICAOpenGLLayer.IsAsynchronous]: Determines when the contents of the layer are updated.
//   - [ICAOpenGLLayer.SetAsynchronous]
//
// See: https://developer.apple.com/documentation/QuartzCore/CAOpenGLLayer
type ICAOpenGLLayer interface {
	ICALayer

	// Topic: Determining Layer Properties

	// The layer’s colorspace in Core Graphics.
	Colorspace() coregraphics.CGColorSpaceRef
	SetColorspace(value coregraphics.CGColorSpaceRef)

	// Topic: Drawing Layer Content

	// Determines when the contents of the layer are updated.
	IsAsynchronous() bool
	SetAsynchronous(value bool)
}

// Init initializes the instance.
func (o CAOpenGLLayer) Init() CAOpenGLLayer {
	rv := objc.Send[CAOpenGLLayer](o.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (o CAOpenGLLayer) Autorelease() CAOpenGLLayer {
	rv := objc.Send[CAOpenGLLayer](o.ID, objc.Sel("autorelease"))
	return rv
}

// NewCAOpenGLLayer creates a new CAOpenGLLayer instance.
func NewCAOpenGLLayer() CAOpenGLLayer {
	class := getCAOpenGLLayerClass()
	rv := objc.Send[CAOpenGLLayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewCAOpenGLLayer] instead.
//
//go:fix inline
func NewOpenGLLayer() CAOpenGLLayer {
	return NewCAOpenGLLayer()
}

// Override to copy or initialize custom fields of the specified layer.
//
// layer: The layer from which custom fields should be copied.
//
// # Return Value
//
// A layer instance with any custom instance variables copied from `layer`.
//
// # Discussion
//
// This initializer is used to create shadow copies of layers, for example,
// for the [CALayer.PresentationLayer] method. Using this method in any other
// situation will produce undefined behavior. For example, do not use this
// method to initialize a new layer with an existing layer’s content.
//
// If you are implementing a custom layer subclass, you can override this
// method and use it to copy the values of instance variables into the new
// object. Subclasses should always invoke the superclass implementation.
//
// This method is the designated initializer for layer objects in the
// presentation layer.
//
// See: https://developer.apple.com/documentation/QuartzCore/CALayer/init(layer:)
func NewCAOpenGLLayerWithLayer(layer objectivec.IObject) CAOpenGLLayer {
	instance := getCAOpenGLLayerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithLayer:"), layer)
	return CAOpenGLLayerFromID(rv)
}

// Deprecated: Use [NewCAOpenGLLayerWithLayer] instead.
//
//go:fix inline
func NewOpenGLLayerWithLayer(layer objectivec.IObject) CAOpenGLLayer {
	return NewCAOpenGLLayerWithLayer(layer)
}

// The layer’s colorspace in Core Graphics.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAOpenGLLayer/colorspace
func (o CAOpenGLLayer) Colorspace() coregraphics.CGColorSpaceRef {
	rv := objc.Send[coregraphics.CGColorSpaceRef](o.ID, objc.Sel("colorspace"))
	return coregraphics.CGColorSpaceRef(rv)
}
func (o CAOpenGLLayer) SetColorspace(value coregraphics.CGColorSpaceRef) {
	objc.Send[struct{}](o.ID, objc.Sel("setColorspace:"), value)
}

// Determines when the contents of the layer are updated.
//
// # Discussion
//
// If false, the contents of the layer are updated only in response to
// receiving a [CALayer.SetNeedsDisplay] message. When true, the receiver’s
// [canDraw(inCGLContext:pixelFormat:forLayerTime:displayTime:)] is called
// periodically to determine if the OpenGL content should be updated.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAOpenGLLayer/isAsynchronous
//
// [canDraw(inCGLContext:pixelFormat:forLayerTime:displayTime:)]: https://developer.apple.com/documentation/QuartzCore/CAOpenGLLayer/canDraw(inCGLContext:pixelFormat:forLayerTime:displayTime:)
func (o CAOpenGLLayer) IsAsynchronous() bool {
	rv := objc.Send[bool](o.ID, objc.Sel("isAsynchronous"))
	return rv
}
func (o CAOpenGLLayer) SetAsynchronous(value bool) {
	objc.Send[struct{}](o.ID, objc.Sel("setAsynchronous:"), value)
}
