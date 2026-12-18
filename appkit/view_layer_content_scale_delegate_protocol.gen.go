// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/quartzcore"
)

var _ = fmt.Sprintf

// An optional layer delegate method for handling resolution changes.
//
// See: https://developer.apple.com/documentation/AppKit/NSViewLayerContentScaleDelegate
type NSViewLayerContentScaleDelegate interface {
	objectivec.IObject
}

// NSViewLayerContentScaleDelegateObject wraps an existing Objective-C object that conforms to the NSViewLayerContentScaleDelegate protocol.
type NSViewLayerContentScaleDelegateObject struct {
	objectivec.Object
}

func (o NSViewLayerContentScaleDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSViewLayerContentScaleDelegateObjectFromID constructs a [NSViewLayerContentScaleDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSViewLayerContentScaleDelegateObjectFromID(id objc.ID) NSViewLayerContentScaleDelegateObject {
	return NSViewLayerContentScaleDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Notifies you when a resolution changes occurs for the window that hosts the
// layer.
//
// layer: The layer whose scale and content might need updating.
//
// newScale: The new scale of the window.
//
// window: The window that hosts the layer.
//
// # Return Value
//
// A Boolean value that specifies whether to change the layer’s
// `contentsScale` property.
//
// # Discussion
//
// When a resolution change occurs for a given window, the system traverses
// the layer trees in that window to decide what action, if any, to take for
// each layer. The system queries the layer’s delegate to determine whether
// to change the layer’s `contentsScale` property to the new scale (either
// `2.0` or `1.0`).
//
// Note that you don’t need to manage [NSImage] contents and that this
// method is not called on the delegate of a layer whose content is an
// [NSImage] object.
//
// If the delegate returns true, it should make any corresponding changes to
// the layer’s properties, as required by the resolution change. For
// example, a layer whose contents contain a CGImage object needs to determine
// whether an alternate CGImage object is available for the new scale factor.
// If the delegate finds a suitable CGImage object, then in addition to
// returning true, it should set the appropriate CGImage object as the
// layer’s new contents.
//
// See: https://developer.apple.com/documentation/AppKit/NSViewLayerContentScaleDelegate/layer(_:shouldInheritContentsScale:from:)
func (o NSViewLayerContentScaleDelegateObject) LayerShouldInheritContentsScaleFromWindow(layer quartzcore.CALayer, newScale float64, window INSWindow) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("layer:shouldInheritContentsScale:fromWindow:"), layer, newScale, window)
	return rv
}

// NSViewLayerContentScaleDelegateConfig holds optional typed callbacks for [NSViewLayerContentScaleDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsviewlayercontentscaledelegate
type NSViewLayerContentScaleDelegateConfig struct {

	// Other Methods
	// LayerShouldInheritContentsScaleFromWindow — Notifies you when a resolution changes occurs for the window that hosts the layer.
	LayerShouldInheritContentsScaleFromWindow func(layer quartzcore.CALayer, newScale float64, window NSWindow) bool
}

// NewNSViewLayerContentScaleDelegate creates an Objective-C object implementing the [NSViewLayerContentScaleDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSViewLayerContentScaleDelegateObject] satisfies the [NSViewLayerContentScaleDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsviewlayercontentscaledelegate
func NewNSViewLayerContentScaleDelegate(config NSViewLayerContentScaleDelegateConfig) NSViewLayerContentScaleDelegateObject {
	instance, err := delegateClassNSViewLayerContentScaleDelegate.New(&config, []bool{
		config.LayerShouldInheritContentsScaleFromWindow != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSViewLayerContentScaleDelegate: %v", err))
	}
	return NSViewLayerContentScaleDelegateObjectFromID(instance)
}

// delegateClassNSViewLayerContentScaleDelegate holds the Objective-C classes behind
// [NewNSViewLayerContentScaleDelegate]. Its methods are shared by every object and find the
// object's [NSViewLayerContentScaleDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSViewLayerContentScaleDelegate = objc.NewDelegateClass("NSViewLayerContentScaleDelegate",
	objc.DelegateMethod{
		Selector: "layer:shouldInheritContentsScale:fromWindow:",
		Fn: func(self objc.ID, _cmd objc.SEL, layerID objc.ID, newScale float64, windowID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSViewLayerContentScaleDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.LayerShouldInheritContentsScaleFromWindow == nil {
				return
			}
			fn := _delegateConfig.LayerShouldInheritContentsScaleFromWindow
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSViewLayerContentScaleDelegate", "layer:shouldInheritContentsScale:fromWindow:")
				}
			}()
			layer := quartzcore.CALayerFromID(layerID)
			window := NSWindowFromID(windowID)
			_delegateResult = fn(layer, newScale, window)
			_delegateDone = true
			return _delegateResult
		},
	},
)
