// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"fmt"

	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// SPI: undocumented; may change or disappear between OS releases.
//
// CALayerDelegate protocol.
type CALayerDelegate interface {
	objectivec.IObject

	// ActionForLayerForKey protocol.
	ActionForLayerForKey(layer objectivec.IObject, key objectivec.IObject) objectivec.IObject

	// DisplayLayer protocol.
	DisplayLayer(layer objectivec.IObject)

	// DrawLayerInContext protocol.
	DrawLayerInContext(layer objectivec.IObject, context coregraphics.CGContextRef)

	// LayerWillDraw protocol.
	LayerWillDraw(draw objectivec.IObject)

	// LayoutSublayersOfLayer protocol.
	LayoutSublayersOfLayer(layer objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CALayerDelegateObject wraps an existing Objective-C object that conforms to the CALayerDelegate protocol.
type CALayerDelegateObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CALayerDelegateObjectFromID constructs a [CALayerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CALayerDelegateObjectFromID(id objc.ID) CALayerDelegateObject {
	return CALayerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) ActionForLayerForKey(layer objectivec.IObject, key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("actionForLayer:forKey:"), layer, key)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) DisplayLayer(layer objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("displayLayer:"), layer)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) DrawLayerInContext(layer objectivec.IObject, context coregraphics.CGContextRef) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("drawLayer:inContext:"), layer, context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) LayerWillDraw(draw objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("layerWillDraw:"), draw)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) LayoutSublayersOfLayer(layer objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("layoutSublayersOfLayer:"), layer)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CALayerDelegateConfig holds optional typed callbacks for [CALayerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type CALayerDelegateConfig struct {

	// Other Methods
	DisplayLayer           func(layer objectivec.IObject)
	LayerWillDraw          func(draw objectivec.IObject)
	LayoutSublayersOfLayer func(layer objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCALayerDelegate creates an Objective-C object implementing the [CALayerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [CALayerDelegateObject] satisfies the [CALayerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewCALayerDelegate(config CALayerDelegateConfig) CALayerDelegateObject {
	instance, err := delegateClassCALayerDelegate.New(&config, []bool{
		config.DisplayLayer != nil,
		config.LayerWillDraw != nil,
		config.LayoutSublayersOfLayer != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewCALayerDelegate: %v", err))
	}
	return CALayerDelegateObjectFromID(instance)
}

// delegateClassCALayerDelegate holds the Objective-C classes behind
// [NewCALayerDelegate]. Its methods are shared by every object and find the
// object's [CALayerDelegateConfig] with [objc.DelegateConfig].
var delegateClassCALayerDelegate = objc.NewDelegateClass("CALayerDelegate",
	objc.DelegateMethod{
		Selector: "displayLayer:",
		Fn: func(self objc.ID, _cmd objc.SEL, layerID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*CALayerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DisplayLayer == nil {
				return
			}
			fn := _delegateConfig.DisplayLayer
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("CALayerDelegate", "displayLayer:")
				}
			}()
			layer := objectivec.ObjectFromID(layerID)
			fn(layer)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "layerWillDraw:",
		Fn: func(self objc.ID, _cmd objc.SEL, drawID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*CALayerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.LayerWillDraw == nil {
				return
			}
			fn := _delegateConfig.LayerWillDraw
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("CALayerDelegate", "layerWillDraw:")
				}
			}()
			draw := objectivec.ObjectFromID(drawID)
			fn(draw)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "layoutSublayersOfLayer:",
		Fn: func(self objc.ID, _cmd objc.SEL, layerID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*CALayerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.LayoutSublayersOfLayer == nil {
				return
			}
			fn := _delegateConfig.LayoutSublayersOfLayer
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("CALayerDelegate", "layoutSublayersOfLayer:")
				}
			}()
			layer := objectivec.ObjectFromID(layerID)
			fn(layer)
			_delegateDone = true
		},
	},
)
