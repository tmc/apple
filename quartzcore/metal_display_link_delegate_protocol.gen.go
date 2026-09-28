// Code generated from Apple documentation for QuartzCore. DO NOT EDIT.

package quartzcore

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol your app implements to respond to callbacks from Core Animation for a Metal display link.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAMetalDisplayLinkDelegate
type CAMetalDisplayLinkDelegate interface {
	objectivec.IObject

	// A method the system calls to notify your app when it plans to update the display.
	//
	// See: https://developer.apple.com/documentation/QuartzCore/CAMetalDisplayLinkDelegate/metalDisplayLink(_:needsUpdate:)
	MetalDisplayLinkNeedsUpdate(link ICAMetalDisplayLink, update ICAMetalDisplayLinkUpdate)
}

// CAMetalDisplayLinkDelegateObject wraps an existing Objective-C object that conforms to the CAMetalDisplayLinkDelegate protocol.
type CAMetalDisplayLinkDelegateObject struct {
	objectivec.Object
}

func (o CAMetalDisplayLinkDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// CAMetalDisplayLinkDelegateObjectFromID constructs a [CAMetalDisplayLinkDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CAMetalDisplayLinkDelegateObjectFromID(id objc.ID) CAMetalDisplayLinkDelegateObject {
	return CAMetalDisplayLinkDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// A method the system calls to notify your app when it plans to update the
// display.
//
// link: A Metal display link instance the system notifies.
//
// update: An update instance that contains the time the system intends to update the
// display, a [CAMetalDrawable] instance, and a deadline to call its
// [present()] method.
//
// # Discussion
//
// In this method’s implementation, perform your app’s rendering on the
// [Layer] or [Texture] of the `update` instance’s
// [CAMetalDisplayLinkUpdate.Drawable] property. Before calling [present()],
// encode all your Metal commands to the `link` parameter’s [MTLDevice]. The
// GPU has additional time to complete running your commands before the frame
// displays on screen, determined by the value of the `link` parameter’s
// [CAMetalDisplayLink.PreferredFrameLatency] property.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAMetalDisplayLinkDelegate/metalDisplayLink(_:needsUpdate:)
//
// [present()]: https://developer.apple.com/documentation/Metal/MTLDrawable/present()
// [MTLDevice]: https://developer.apple.com/documentation/Metal/MTLDevice
//
// [present()]: https://developer.apple.com/documentation/Metal/MTLDrawable/present()
func (o CAMetalDisplayLinkDelegateObject) MetalDisplayLinkNeedsUpdate(link ICAMetalDisplayLink, update ICAMetalDisplayLinkUpdate) {
	objc.Send[struct{}](o.ID, objc.Sel("metalDisplayLink:needsUpdate:"), link, update)
}

// CAMetalDisplayLinkDelegateConfig holds optional typed callbacks for [CAMetalDisplayLinkDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/quartzcore/cametaldisplaylinkdelegate
type CAMetalDisplayLinkDelegateConfig struct {

	// Receiving Display Updates
	// MetalDisplayLinkNeedsUpdate — A method the system calls to notify your app when it plans to update the display.
	MetalDisplayLinkNeedsUpdate func(link CAMetalDisplayLink, update CAMetalDisplayLinkUpdate)
}

// NewCAMetalDisplayLinkDelegate creates an Objective-C object implementing the [CAMetalDisplayLinkDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [CAMetalDisplayLinkDelegateObject] satisfies the [CAMetalDisplayLinkDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/quartzcore/cametaldisplaylinkdelegate
func NewCAMetalDisplayLinkDelegate(config CAMetalDisplayLinkDelegateConfig) CAMetalDisplayLinkDelegateObject {
	instance, err := delegateClassCAMetalDisplayLinkDelegate.New(&config, []bool{
		config.MetalDisplayLinkNeedsUpdate != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewCAMetalDisplayLinkDelegate: %v", err))
	}
	return CAMetalDisplayLinkDelegateObjectFromID(instance)
}

// delegateClassCAMetalDisplayLinkDelegate holds the Objective-C classes behind
// [NewCAMetalDisplayLinkDelegate]. Its methods are shared by every object and find the
// object's [CAMetalDisplayLinkDelegateConfig] with [objc.DelegateConfig].
var delegateClassCAMetalDisplayLinkDelegate = objc.NewDelegateClass("CAMetalDisplayLinkDelegate",
	objc.DelegateMethod{
		Selector: "metalDisplayLink:needsUpdate:",
		Fn: func(self objc.ID, _cmd objc.SEL, linkID objc.ID, updateID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*CAMetalDisplayLinkDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.MetalDisplayLinkNeedsUpdate == nil {
				return
			}
			fn := _delegateConfig.MetalDisplayLinkNeedsUpdate
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("CAMetalDisplayLinkDelegate", "metalDisplayLink:needsUpdate:")
				}
			}()
			link := CAMetalDisplayLinkFromID(linkID)
			update := CAMetalDisplayLinkUpdateFromID(updateID)
			fn(link, update)
			_delegateDone = true
		},
	},
)
