// Code generated from Apple documentation for MetalKit. DO NOT EDIT.

package metalkit

import (
	"fmt"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Methods for responding to a MetalKit view’s drawing and resizing events.
//
// See: https://developer.apple.com/documentation/MetalKit/MTKViewDelegate
type MTKViewDelegate interface {
	objectivec.IObject

	// Updates the view’s contents upon receiving a change in layout, resolution, or size.
	//
	// See: https://developer.apple.com/documentation/MetalKit/MTKViewDelegate/mtkView(_:drawableSizeWillChange:)
	MtkViewDrawableSizeWillChange(view IMTKView, size corefoundation.CGSize)

	// Draws the view’s contents.
	//
	// See: https://developer.apple.com/documentation/MetalKit/MTKViewDelegate/draw(in:)
	DrawInMTKView(view IMTKView)
}

// MTKViewDelegateObject wraps an existing Objective-C object that conforms to the MTKViewDelegate protocol.
type MTKViewDelegateObject struct {
	objectivec.Object
}

func (o MTKViewDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTKViewDelegateObjectFromID constructs a [MTKViewDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTKViewDelegateObjectFromID(id objc.ID) MTKViewDelegateObject {
	return MTKViewDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Updates the view’s contents upon receiving a change in layout,
// resolution, or size.
//
// view: The view requesting that its contents be updated.
//
// size: The view’s new drawable size.
//
// # Discussion
//
// Use this method to recompute any view or projection matrices, or to
// regenerate any buffers to be compatible with the view’s new size.
//
// See: https://developer.apple.com/documentation/MetalKit/MTKViewDelegate/mtkView(_:drawableSizeWillChange:)
func (o MTKViewDelegateObject) MtkViewDrawableSizeWillChange(view IMTKView, size corefoundation.CGSize) {
	objc.Send[struct{}](o.ID, objc.Sel("mtkView:drawableSizeWillChange:"), view, size)
}

// Draws the view’s contents.
//
// view: The view requesting that its contents be redrawn.
//
// # Discussion
//
// This method is called on the delegate when it is asked to render into the
// view.
//
// See: https://developer.apple.com/documentation/MetalKit/MTKViewDelegate/draw(in:)
func (o MTKViewDelegateObject) DrawInMTKView(view IMTKView) {
	objc.Send[struct{}](o.ID, objc.Sel("drawInMTKView:"), view)
}

// MTKViewDelegateConfig holds optional typed callbacks for [MTKViewDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/metalkit/mtkviewdelegate
type MTKViewDelegateConfig struct {

	// Other Methods
	// DrawInMTKView — Draws the view’s contents.
	DrawInMTKView func(view MTKView)
}

// NewMTKViewDelegate creates an Objective-C object implementing the [MTKViewDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [MTKViewDelegateObject] satisfies the [MTKViewDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/metalkit/mtkviewdelegate
func NewMTKViewDelegate(config MTKViewDelegateConfig) MTKViewDelegateObject {
	instance, err := delegateClassMTKViewDelegate.New(&config, []bool{
		config.DrawInMTKView != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewMTKViewDelegate: %v", err))
	}
	return MTKViewDelegateObjectFromID(instance)
}

// delegateClassMTKViewDelegate holds the Objective-C classes behind
// [NewMTKViewDelegate]. Its methods are shared by every object and find the
// object's [MTKViewDelegateConfig] with [objc.DelegateConfig].
var delegateClassMTKViewDelegate = objc.NewDelegateClass("MTKViewDelegate",
	objc.DelegateMethod{
		Selector: "drawInMTKView:",
		Fn: func(self objc.ID, _cmd objc.SEL, viewID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTKViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DrawInMTKView == nil {
				return
			}
			fn := _delegateConfig.DrawInMTKView
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTKViewDelegate", "drawInMTKView:")
				}
			}()
			view := MTKViewFromID(viewID)
			fn(view)
			_delegateDone = true
		},
	},
)
